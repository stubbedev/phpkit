package twig

import (
	"bytes"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	packageTwigBundle = "symfony/twig-bundle"

	configFile     = "config/packages/twig.yaml"
	keyTwig        = "twig"
	keyDefaultPath = "default_path"
	keyPaths       = "paths"
	keyGlobals     = "globals"
	projectDir     = "%kernel.project_dir%"
	templatesDir   = "templates"
	serviceMark    = "@"
	parameterMark  = "%"

	globalApp       = "app"
	classOfVariable = `Symfony\Bridge\Twig\AppVariable`

	wordAttribute = "AsTwig"
	wordFilter    = "TwigFilter"
	wordFunction  = "TwigFunction"
	wordTest      = "TwigTest"
	wordOperator  = "BinaryOperatorExpressionParser"
	wordLoader    = "FilesystemLoader"
	wordBundle    = "Bundle"
	wordTag       = "getTag"
	wordGlobal    = methodAddGlobal
	wordGlobals   = methodGlobals
	wordLive      = "AsLiveComponent"
	wordLoading   = `Twig\Loader`
)

var needles = [...]string{wordAttribute, wordFilter, wordFunction, wordTest, wordOperator, wordLoader, wordBundle, wordTag, wordGlobal, wordGlobals, wordLive, wordLoading, methodPrependConfig}

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool {
	return slices.ContainsFunc(needles[:], func(needle string) bool { return bytes.Contains(src, []byte(needle)) })
}

// App is what an application adds to Twig.
type App struct {
	autoload  *composer.Autoload
	arena     *types.Arena
	callables []registered
	additions syntax.Additions
	// tags are the names of those that extensions add.
	tags       []string
	globals    []global
	components components
	roots      []root
	bundles    bundles
	// above are the classes that those of the project extend and that were looked up, by what they
	// extend in turn, or by nothing.
	above map[string]extending
	fsys  fs.FS
	// unsure are the namespaces that may have templates in other places than the roots, and elsewhere
	// tells that every one may.
	unsure    map[string]bool
	elsewhere bool
	// reading has the types of the file that is scanned.
	reading *types.Arena
}

// Discover reads the extensions of the packages that ask for Twig and those of the project, which come
// before the ones of Twig itself and of each other in this order.
func Discover(p plugins.Project) (*App, error) {
	app := &App{fsys: p.Host.FS, autoload: p.Autoload, arena: types.NewArena(), reading: types.NewArena(), bundles: bundles{}, above: map[string]extending{}}
	var packaged, own []string
	extending := extendingPackages(p)
	for _, path := range p.Sources {
		if !p.Autoload.Vendored(path) {
			own = append(own, path)
		} else if slices.ContainsFunc(extending, func(dir string) bool { return hostfs.Same(dir, path) || within(dir, path) }) {
			packaged = append(packaged, path)
		}
	}
	files := hostfs.NewReader(p.Host.FS)
	if err := phpfile.Sift(files, packaged, Reads, app.scan); err != nil {
		return nil, err
	}
	clear(app.bundles)
	if err := phpfile.Sift(files, own, Reads, app.scan); err != nil {
		return nil, err
	}
	if p.Installs(packageTwigBundle) {
		if err := app.readBundle(p.Host.FS, files); err != nil {
			return nil, err
		}
		app.readBridge(p)
	}
	if p.Installs(packageComponents) {
		if err := app.readComponents(p.Host.FS); err != nil {
			return nil, err
		}
	}
	app.reading = nil
	app.arena.Freeze()
	return app, nil
}

func within(dir, path string) bool {
	_, in := hostfs.Within(dir, path)
	return in
}

// extendingPackages gives the directories of the packages that may have extensions.
func extendingPackages(p plugins.Project) (dirs []string) {
	for _, one := range p.Packages {
		if slices.Contains(one.Requires, packageTwig) {
			dirs = append(dirs, one.Dir)
		}
	}
	return dirs
}

// readBundle reads what the bundle of Symfony is told and does by itself.
func (app *App) readBundle(fsys fs.FS, files *hostfs.Reader) error {
	app.addGlobal(globalApp, app.arena.Named(classOfVariable, types.Exact))
	dir := app.autoload.Dir()
	base := filepath.Join(dir, templatesDir)
	src, err := hostfs.ReadString(fsys, filepath.Join(dir, filepath.FromSlash(configFile)))
	if err != nil && !isAbsent(err) {
		return hostfs.ReadError(configFile, err)
	}
	if app.configuredElsewhere(fsys) {
		app.anywhere()
	}
	yaml.Read(src, func(doc yaml.Node) {
		config, _ := doc.Get(keyTwig)
		if path, ok := config.Get(keyDefaultPath); ok {
			base = app.configured(path.Text)
		}
		paths, _ := config.Get(keyPaths)
		for _, it := range paths.Items {
			if path := it.Key; path != token.TextNone {
				app.root(app.configured(path), it.Value.Text)
			} else {
				app.root(app.configured(it.Value.Text), token.TextNone)
			}
		}
		globals, _ := config.Get(keyGlobals)
		for _, it := range globals.Items {
			app.addGlobal(it.Key, app.configuredValue(it.Value))
		}
	})
	app.root(base, token.TextNone)
	return app.readBundles(fsys, files, base)
}

func (app *App) configured(path string) string {
	path = strings.ReplaceAll(path, projectDir, app.autoload.Dir())
	if !filepath.IsAbs(path) {
		path = filepath.Join(app.autoload.Dir(), path)
	}
	return filepath.Clean(path)
}

// configuredValue gives the type of a global that is a text. What a service or a parameter gives is not
// written there.
func (app *App) configuredValue(n yaml.Node) types.Type {
	if n.Kind != yaml.Quoted || strings.HasPrefix(n.Text, serviceMark) || strings.Contains(n.Text, parameterMark) {
		return types.Type{}
	}
	return app.arena.String(0)
}
