package symfony

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	cacheDir         = "var/cache/dev"
	containerSuffix  = "Container.xml"
	servicesYAML     = "config/services.yaml"
	maxAliasHops     = 32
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

type handler struct {
	class, method, message string
}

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
	forms      map[string]string
	handlers   []handler
}

func Discover(p plugins.Project, options ...Option) (*App, error) {
	app := &App{
		arena: types.NewArena(), services: map[string]string{}, private: map[string]struct{}{},
		parameters: map[string]types.Type{}, forms: map[string]string{},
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
	vendor := p.Autoload.VendorDir()
	own := make([]string, 0, len(p.Sources))
	for _, path := range p.Sources {
		if _, inVendor := hostfs.Within(vendor, path); !inVendor {
			own = append(own, path)
		}
	}
	if err := phpfile.Scan(hostfs.NewReader(p.Host.FS), own, Reads, app.scan); err != nil {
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
	for id, target := range aliases {
		for range maxAliasHops {
			next, ok := aliases[target]
			if !ok {
				break
			}
			target = next
		}
		class, ok := app.services[target]
		if !ok {
			class = target
		}
		app.services[id] = class
	}
}
