package laravel

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	viewConfig            = functionView + token.TextSourceExtension
	viewPathsKey          = "paths"
	methodAddLocation     = "addLocation"
	methodPrependLocation = "prependLocation"
	methodSetFinder       = "setFinder"
	methodAddExtension    = "addExtension"
	viewFinder            = "view.finder"
	paramLocation         = "location"
	ownNamespace          = `Illuminate\`
	codeUnknownView       = "laravel-unknown-view"
	msgUnknownView        = `view "%s" does not exist`
)

var unknownView = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeUnknownView, Format: msgUnknownView})

// located finds a directory with views of the application itself, whatever object is told of it. One
// that is not known, and anything that finds views in another way, makes any view possible.
func (r registrar) located(method string) {
	switch {
	case strings.EqualFold(method, methodAddLocation), strings.EqualFold(method, methodPrependLocation):
		if dir, ok := r.argument(0, paramLocation).Text(); ok {
			r.add(registersLocation, token.TextNone, dir)
			return
		}
	case !strings.EqualFold(method, methodSetFinder) && !strings.EqualFold(method, methodAddExtension):
		return
	}
	r.add(registersLocation, token.TextNone, token.TextNone)
}

// viewPaths gives the directories with the views of the application, and whether they are all.
func (app *App) viewPaths(fsys fs.FS) (dirs []string, whole bool, err error) {
	path := app.installed.ConfigPaths(viewConfig)[0]
	f, err := phpfile.Open(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{filepath.Join(app.installed.Autoload.Dir(), resourcesDir, viewsDir)}, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	config, notStatic := f.Returned()
	if notStatic != nil {
		return nil, false, nil
	}
	x, ok := f.Item(config, viewPathsKey)
	if !ok {
		return []string{filepath.Join(app.installed.Autoload.Dir(), resourcesDir, viewsDir)}, true, nil
	}
	in := consteval.New(f.Src, f.Names, app.loading.env.Options(f.Name))
	paths := in.Eval(x)
	whole = paths.Kind() == consteval.Array
	for _, item := range paths.Items().All() {
		dir, ok := item.Value.Text()
		if whole = whole && ok; ok {
			dirs = append(dirs, app.loading.env.Absolute(dir))
		}
	}
	return dirs, whole, nil
}

// views knows which views there are.
type views struct {
	fsys  fs.FS
	roots []templateRoot
	// unsure are the beginnings of names that may be found in other places than the roots, where
	// that of a namespace alone stands for every namespace.
	unsure map[string]bool
}

// missing tells that no file has the name. A namespace that nothing is known to register says nothing.
func (v views) missing(name string) bool {
	prefix, rest := token.TextNone, name
	if namespace, after, ok := strings.Cut(name, namespaceSeparator); ok {
		prefix, rest = namespace+namespaceSeparator, after
	}
	if rest == token.TextNone || v.unsure[prefix] || prefix != token.TextNone && v.unsure[namespaceSeparator] {
		return false
	}
	below, known := filepath.FromSlash(strings.ReplaceAll(rest, keySeparator, slash)), false
	for _, root := range v.roots {
		if !slices.Contains(root.prefixes, prefix) {
			continue
		}
		known = true
		for _, extension := range viewExtensions {
			if _, err := fs.Stat(v.fsys, hostfs.Name(filepath.Join(root.dir, below+extension))); !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		}
	}
	return known
}

// mayLack are what takes the name of a view that there need not be.
var mayLack = []string{directiveIncludeIf, methodExists}

// viewChecks reports the names of views that nothing in the project has.
func (r *resolver) viewChecks() (all []extension.Check) {
	for _, t := range takings {
		if t.Kind != naming.View {
			continue
		}
		var on []analyzer.Callee
		for _, class := range t.Classes {
			for _, function := range t.Functions {
				if !slices.Contains(mayLack, function) {
					on = append(on, analyzer.Callee{Class: class, Name: function})
				}
			}
		}
		all = append(all, extension.Check{On: on, Run: func(c analyzer.Call) {
			if len(c.Args) <= t.Parameter || c.Names[t.Parameter] != token.TextNone || c.Args[t.Parameter].Kind() != types.KindStringLit {
				return
			}
			if name := c.Args[t.Parameter].Literal(); r.app.views.missing(name) {
				c.Report(unknownView, t.Parameter, name)
			}
		}})
	}
	return all
}
