package laravel

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	keyArg   = 0
	keyParam = "key"
)

// texts knows which keys of translations have a text, where the others may have an array. It reads
// the files of a group when a key of it is asked for first.
type texts struct {
	fsys   fs.FS
	dirs   []string
	mu     sync.Mutex
	groups map[string]translated
}

// translated is what a group has below its keys that is no text.
type translated struct {
	arrays map[string]bool
	// unknown are the keys with a value that is not written there, which may be an array.
	unknown map[string]bool
	// exists tells of a file of the group, whose name alone gives an array.
	exists bool
	// unread tells of a file that does not say what it returns.
	unread bool
}

func newTexts(fsys fs.FS, dirs []string) *texts {
	return &texts{fsys: fsys, dirs: dirs, groups: map[string]translated{}}
}

// holds tells whether a key gives a text in every language, which it does also where none has it.
func (t *texts) holds(key string) bool {
	if strings.Contains(key, namespaceSeparator) {
		return false
	}
	name, item, within := strings.Cut(key, keySeparator)
	group := t.group(name)
	switch {
	case !group.exists:
		return true
	case !within, group.unread:
		return false
	}
	for at := range len(item) {
		if item[at] == token.CharDot && group.unknown[item[:at]] {
			return false
		}
	}
	return !group.arrays[item] && !group.unknown[item]
}

func (t *texts) group(name string) translated {
	t.mu.Lock()
	defer t.mu.Unlock()
	found, known := t.groups[name]
	if !known {
		found = t.read(name)
		t.groups[strings.Clone(name)] = found
	}
	return found
}

func (t *texts) read(name string) translated {
	out := translated{arrays: map[string]bool{}, unknown: map[string]bool{}}
	for _, dir := range t.dirs {
		languages, err := fs.ReadDir(t.fsys, hostfs.Name(dir))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return translated{exists: true, unread: true}
		}
		for _, language := range languages {
			if language.Type().IsRegular() {
				continue
			}
			path := filepath.Join(dir, language.Name(), filepath.FromSlash(name)+token.TextSourceExtension)
			src, err := hostfs.ReadString(t.fsys, path)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			out.exists = true
			if err != nil || phpfile.Inspect(path, src, out.file) != nil {
				out.unread = true
			}
		}
	}
	return out
}

func (t *translated) file(f *phpfile.File) {
	array, err := f.Returned()
	if err != nil {
		t.unread = true
		return
	}
	t.items(f, token.TextNone, array)
}

func (t *translated) items(f *phpfile.File, above string, array ast.Array) {
	for _, item := range array.Items().All() {
		key, ok := token.TextNone, false
		if !item.Key().IsNil() {
			key, ok = f.Text(item.Key())
		}
		if !ok {
			t.unread = t.unread || !item.Value().IsNil()
			continue
		}
		name := above + key
		if below, ok := ast.As[ast.Array](item.Value()); ok {
			t.arrays[name] = true
			t.items(f, name+keySeparator, below)
		} else if _, text := f.Text(item.Value()); !text {
			t.unknown[name] = true
		}
	}
}

func (r *resolver) translation(c analyzer.Call) (types.Type, bool) {
	given := extension.ArgNamed(c, keyArg, keyParam)
	if given.IsNil() {
		return types.Type{}, false
	}
	key, ok := extension.Text(given)
	if !ok || !r.app.texts.holds(key) {
		return types.Type{}, false
	}
	return c.Arena.String(0), true
}
