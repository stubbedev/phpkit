package symfony

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	cacheDir         = "var/cache/dev"
	containerSuffix  = "Container.xml"
	servicesYAML     = "config/services.yaml"
	aliasOptionalTag = "?"
)

// Option adjusts what Discover reads.
type Option func(*App)

// Container names the compiled container to read, in place of the one in
// var/cache/dev.
func Container(path string) Option { return func(app *App) { app.container = path } }

// VaryingContainer says that the code also runs with other containers than the
// one that is read, so that what has() and hasParameter() answer is not known.
func VaryingContainer() Option { return func(app *App) { app.varying = true } }

type App struct {
	container  string
	arena      *types.Arena
	compiled   bool
	varying    bool
	services   map[string]string
	private    map[string]struct{}
	parameters map[string]types.Type
	commands   []command
	defaults   definition
	forms      map[string]Form
	handlers   []Handler
	// built are the services that code of the project registers under ids that it computes.
	built []builtService
	// coded are the classes of the services that code registers, which are empty where the code does not tell one class.
	coded map[string]string
}

func Discover(p plugins.Project, options ...Option) (*App, error) {
	app := &App{
		arena: types.NewArena(), services: map[string]string{}, coded: map[string]string{}, private: map[string]struct{}{},
		parameters: map[string]types.Type{}, forms: map[string]Form{},
	}
	for _, option := range options {
		option(app)
	}
	aliases := map[string]string{}
	if err := app.readConfig(p, aliases); err != nil {
		return nil, err
	}
	app.resolveAliases(aliases)
	if err := app.readApplication(p.Host.FS, p.Autoload); err != nil {
		return nil, err
	}
	own := make([]string, 0, len(p.Sources))
	for _, path := range p.Sources {
		if !p.Autoload.Vendored(path) {
			own = append(own, path)
		}
	}
	reading := coding.Reading[findings]{By: name, Reads: Reads, Find: find, Code: (*findings).code, Take: app.take}
	if app.compiled {
		reading.By, reading.Find = compiledName, findCompiled
	}
	if err := reading.Over(hostfs.NewReader(p.Host.FS), own); err != nil {
		return nil, err
	}
	app.arena.Freeze()
	return app, nil
}

func (app *App) readConfig(p plugins.Project, aliases map[string]string) error {
	path := app.container
	if path == token.TextNone {
		found, err := compiledContainer(p.Host.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(cacheDir)))
		if err != nil {
			return err
		}
		path = found
	}
	if path == token.TextNone {
		return app.readServicesFile(p.Host.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(servicesYAML)), aliases)
	}
	src, err := hostfs.ReadString(p.Host.FS, path)
	if err != nil {
		return hostfs.ReadError(path, err)
	}
	app.compiled = true
	app.readContainer(src, aliases)
	return nil
}

func compiledContainer(fsys fs.FS, dir string) (string, error) {
	entries, err := fs.ReadDir(fsys, hostfs.Name(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return token.TextNone, nil
	}
	if err != nil {
		return token.TextNone, hostfs.ReadError(dir, err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), containerSuffix) {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return token.TextNone, nil
}

func (app *App) readServicesFile(fsys fs.FS, path string, aliases map[string]string) error {
	src, err := hostfs.ReadString(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return hostfs.ReadError(path, err)
	}
	return app.readServicesYAML(path, src, aliases)
}

func (app *App) resolveAliases(aliases map[string]string) {
	for id := range aliases {
		app.resolveAlias(aliases, id)
	}
}

// resolveAlias gives the class of what an alias leads to, and takes it out of those that are left.
// One that leads back to itself has none.
func (app *App) resolveAlias(aliases map[string]string, id string) string {
	target, ok := aliases[id]
	if !ok {
		if class, known := app.services[id]; known {
			return class
		}
		return id
	}
	delete(aliases, id)
	app.services[id] = token.TextNone
	class := app.resolveAlias(aliases, target)
	app.services[id] = class
	return class
}
