package doctrine

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/token"
)

type manager uint8

const (
	orm manager = iota
	odm
)

type link uint8

const (
	scalarField link = iota
	toOne
	toMany
)

type constRef struct {
	class, name string
}

type field struct {
	name     string
	typ      constRef
	enum     string
	target   string
	link     link
	nullable bool
}

type entity struct {
	class      string
	repository string
	manager    manager
	superclass bool
	fields     []field
}

type App struct {
	entities []entity
}

func Discover(p plugins.Project) (*App, error) {
	mappings, err := xmlMappings(p.Host.FS, filepath.Join(p.Autoload.Dir(), filepath.FromSlash(mappingsDir)))
	if err != nil {
		return nil, err
	}
	m := &App{}
	reading := coding.Reading[App]{By: name, Find: find, Code: (*App).code, Reads: Reads, Take: m.take}
	if err := reading.Over(hostfs.NewReader(p.Host.FS), p.Sources); err != nil {
		return nil, err
	}
	for _, path := range mappings {
		src, err := hostfs.ReadString(p.Host.FS, path)
		if err != nil {
			return nil, hostfs.ReadError(path, err)
		}
		if err := m.readXML(path, src); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func xmlMappings(fsys fs.FS, dir string) ([]string, error) {
	var out []string
	err := hostfs.Walk(fsys, dir, func(path string, isDir bool) bool {
		if !isDir && hostfs.HasSuffix(path, xmlExtension) {
			out = append(out, strings.Clone(path))
		}
		return true
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, hostfs.ReadError(dir, err)
	}
	slices.Sort(out)
	return out, nil
}

var classMarkers = [...]string{markerEntity, markerMappedSuperclass, markerDocument}

// Reads reports whether Discover reads a source with this text.
func Reads(src []byte) bool { return declaresMapping(memory.BorrowString(src)) }

func declaresMapping(src string) bool {
	if !strings.Contains(src, nsORMNeedle) && !strings.Contains(src, nsODMNeedle) {
		return false
	}
	for _, marker := range classMarkers {
		for i := 0; ; {
			at := strings.Index(src[i:], marker)
			if at < 0 {
				break
			}
			at += i
			if markerStart(src, at) {
				return true
			}
			i = at + len(marker)
		}
	}
	return false
}

func markerStart(src string, at int) bool {
	for at > 0 && nameByte(src[at-1]) {
		at--
	}
	for at > 0 && src[at-1] == token.CharSpace {
		at--
	}
	if at == 0 {
		return false
	}
	switch src[at-1] {
	case token.CharAt, token.CharLeftBracket, token.CharComma:
		return true
	}
	return false
}

func (m *App) add(e entity) {
	if e.class == token.TextNone {
		return
	}
	m.entities = append(m.entities, e)
}

func qualifyClass(namespace, class string) string {
	if class == token.TextNone {
		return token.TextNone
	}
	return qualify(namespace, class)
}

func namespaceOf(class string) string {
	namespace, _, found := strings.CutLast(class, token.TextNamespaceSeparator)
	if !found {
		return token.TextNone
	}
	return namespace
}

func qualify(namespace, class string) string {
	if namespace == token.TextNone || strings.Contains(class, token.TextNamespaceSeparator) {
		return strings.TrimPrefix(class, token.TextNamespaceSeparator)
	}
	return namespace + token.TextNamespaceSeparator + class
}
