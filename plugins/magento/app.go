package magento

import (
	"cmp"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/token"
)

const (
	appDir         = "app"
	codeDir        = "code"
	etcDir         = "etc"
	generatedDir   = "generated"
	registration   = "registration.php"
	registerMethod = "register"
	moduleType     = "MODULE"
	registerArgs   = 2
	moduleGrain    = 1
)

type attribute struct {
	method, param, typ string
}

type extension struct {
	of         string
	attributes []attribute
}

type preference struct {
	of, typ string
}

type interception struct {
	of, by string
}

type config struct {
	plugins     []interception
	preferences []preference
	extensions  []extension
}

type module struct {
	name string
	config
}

type App struct {
	generated   string
	preferences map[string]preference
	extended    map[string]extension
	// plugins has the classes whose methods each one runs around.
	plugins map[string][]string
}

func Discover(p plugins.Project) (*App, error) {
	root := p.Autoload.Dir()
	paths, err := registrations(p.Host.FS, root, p.Autoload)
	if err != nil {
		return nil, err
	}
	modules := make([]module, len(paths))
	errs := make([]error, len(paths))
	parallel.For(len(paths), moduleGrain, func(int) func(int) {
		return func(i int) { modules[i], errs[i] = readModule(p.Host.FS, paths[i]) }
	})
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	global, err := readConfig(p.Host.FS, filepath.Join(root, appDir, etcDir))
	if err != nil {
		return nil, err
	}
	modules = slices.DeleteFunc(modules, func(m module) bool { return m.name == token.TextNone })
	slices.SortFunc(modules, func(a, b module) int { return cmp.Compare(a.name, b.name) })
	app := &App{generated: filepath.Join(root, generatedDir, codeDir), preferences: map[string]preference{}, extended: map[string]extension{}, plugins: map[string][]string{}}
	app.merge(global)
	for _, m := range modules {
		app.merge(m.config)
	}
	return app, nil
}

func (app *App) merge(c config) {
	for _, p := range c.preferences {
		app.preferences[token.ToLowerASCII(p.of)] = p
	}
	for _, p := range c.plugins {
		key := token.ToLowerASCII(p.by)
		app.plugins[key] = append(app.plugins[key], p.of)
	}
	for _, e := range c.extensions {
		key := token.ToLowerASCII(e.of)
		all := app.extended[key]
		app.extended[key] = extension{of: e.of, attributes: append(all.attributes, e.attributes...)}
	}
}

func registrations(fsys fs.FS, root string, autoload *composer.Autoload) ([]string, error) {
	var paths []string
	code := filepath.Join(root, appDir, codeDir)
	vendors, err := fs.ReadDir(fsys, hostfs.Name(code))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, hostfs.ReadError(code, err)
	}
	for _, vendor := range vendors {
		dir := filepath.Join(code, vendor.Name())
		modules, err := fs.ReadDir(fsys, hostfs.Name(dir))
		if err != nil {
			return nil, hostfs.ReadError(dir, err)
		}
		for _, m := range modules {
			paths = append(paths, filepath.Join(dir, m.Name(), registration))
		}
	}
	for _, f := range autoload.Files() {
		if filepath.Base(f) == registration {
			paths = append(paths, f)
		}
	}
	slices.SortFunc(paths, func(a, b string) int { return cmp.Compare(hostfs.Key(a), hostfs.Key(b)) })
	return slices.CompactFunc(paths, hostfs.Same), nil
}

func readModule(fsys fs.FS, path string) (module, error) {
	src, err := hostfs.ReadString(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return module{}, nil
	}
	if err != nil {
		return module{}, hostfs.ReadError(path, err)
	}
	name, err := registered(path, src)
	if err != nil || name == token.TextNone {
		return module{}, err
	}
	c, err := readConfig(fsys, filepath.Join(filepath.Dir(path), etcDir))
	return module{name: name, config: c}, err
}

func registered(path, src string) (string, error) {
	name := token.TextNone
	err := phpfile.Inspect(path, src, func(f *phpfile.File) {
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			if call, ok := ast.As[ast.StaticCall](n); ok {
				name = moduleOf(f, call)
			}
			return name == token.TextNone
		})
	})
	return name, err
}

func moduleOf(f *phpfile.File, call ast.StaticCall) string {
	args := call.Args().Args()
	if f.ClassName(call.Class()) != classComponentRegistrar || !f.Is(call.Name(), registerMethod) || args.Len() < registerArgs {
		return token.TextNone
	}
	kind, ok := ast.As[ast.ClassConstFetch](args.At(0).Value())
	if !ok || kind.Name().Span().Text(f.Src) != moduleType {
		return token.TextNone
	}
	name, _ := f.Literal(args.At(1).Value())
	return strings.Clone(name)
}
