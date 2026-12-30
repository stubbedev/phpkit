package nette

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/neon"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
)

const (
	configDir     = "config"
	appDir        = "app"
	neonExtension = ".neon"
	includesKey   = "includes"
	typeKey       = "type"
	implementKey  = "implement"
	createKey     = "create"
	factoryKey    = "factory"
	argumentsOpen = "("
	listOpen      = "["
)

var definitionKeys = [...]string{typeKey, extension.ServiceClassKey, implementKey, createKey, factoryKey}

type service struct {
	class  string
	method string
}

type App struct {
	services map[string]service
}

func Discover(p plugins.Project) (*App, error) {
	d := discovery{fsys: p.Host.FS, app: &App{services: map[string]service{}}, seen: map[string]bool{}}
	root := p.Autoload.Dir()
	for _, dir := range [...]string{filepath.Join(root, configDir), filepath.Join(root, appDir, configDir)} {
		if err := d.dir(dir); err != nil {
			return nil, err
		}
	}
	return d.app, nil
}

type discovery struct {
	fsys fs.FS
	app  *App
	seen map[string]bool
}

func (d *discovery) dir(dir string) error {
	entries, err := fs.ReadDir(d.fsys, hostfs.Name(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return hostfs.ReadError(dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), neonExtension) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if err := d.file(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func (d *discovery) file(path string) error {
	if d.seen[path] {
		return nil
	}
	d.seen[path] = true
	src, err := hostfs.ReadString(d.fsys, path)
	if err != nil {
		return hostfs.ReadError(path, err)
	}
	entries := neon.Parse(src)
	for i, e := range entries {
		if e.Parent != neon.NoParent {
			continue
		}
		switch e.Key {
		case includesKey:
			for _, inc := range neon.Children(entries, i) {
				if err := d.file(filepath.Join(filepath.Dir(path), filepath.FromSlash(entries[inc].Value))); err != nil {
					return err
				}
			}
		case extension.ServicesKey:
			d.services(entries, i)
		}
	}
	return nil
}

func (d *discovery) services(entries []neon.Entry, section int) {
	for i := section + 1; i < len(entries); i++ {
		e := entries[i]
		if e.Parent != section || e.Item {
			continue
		}
		if s, ok := definition(entries, i); ok {
			d.app.services[strings.Clone(e.Key)] = s
		}
	}
}

func definition(entries []neon.Entry, at int) (service, bool) {
	if v := entries[at].Value; v != token.TextNone {
		return entity(v)
	}
	fields := neon.Children(entries, at)
	for _, key := range definitionKeys {
		for _, f := range fields {
			if f := entries[f]; f.Key == key && f.Value != token.TextNone {
				return entity(f.Value)
			}
		}
	}
	return service{}, false
}

func entity(v string) (service, bool) {
	v, _, _ = strings.Cut(v, argumentsOpen)
	if strings.HasPrefix(v, extension.ServiceReference) || strings.HasPrefix(v, listOpen) || strings.Contains(v, extension.ParameterMark) {
		return service{}, false
	}
	class, method, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), token.TextNamespaceSeparator), token.TextDoubleColon)
	if class == token.TextNone {
		return service{}, false
	}
	return service{class: strings.Clone(class), method: strings.Clone(method)}, true
}
