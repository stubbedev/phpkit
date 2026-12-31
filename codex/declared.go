package codex

import (
	"cmp"
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// declared keeps what was asked of all files of the project over their changes, and has the part
// of one file replaced when that changes. Heirs are none until they are asked for, and methods
// holds what declares those that were asked for, by their lower-case names. Aliases are the names
// that class_alias() gives to each class, until a file declares something else than before.
type declared struct {
	lock  sync.Mutex
	heirs heirs
	// methods holds the classes that were asked for by a method, and byMethod all of them, once
	// so many were asked for that going through all files for each costs more.
	methods  map[string][]ClassLike
	byMethod methodIndex
	aliases  map[string][]string
}

// fewMethods are so few that no index of all is worth it.
const fewMethods = 4

// methodIndex has the classes of some files by the hashes of the methods that they declare.
type methodIndex struct {
	files []*File
	at    []methodPlace
}

type methodPlace struct{ hash, file, class uint32 }

func indexMethods(files map[string]source) methodIndex {
	index := methodIndex{files: make([]*File, 0, len(files))}
	for _, s := range files {
		if s.file == nil {
			continue
		}
		at := uint32(len(index.files))
		index.files = append(index.files, s.file)
		for class := range s.file.Classes() {
			for m := range class.members() {
				if m.Kind() == symbols.Method {
					index.at = append(index.at, methodPlace{hashMember(symbols.Method, m.Name()), at, class.i})
				}
			}
		}
	}
	slices.SortFunc(index.at, func(x, y methodPlace) int { return cmp.Compare(x.hash, y.hash) })
	return index
}

func (x methodIndex) declaring(method string) (found []ClassLike) {
	hash := hashMember(symbols.Method, method)
	first, _ := slices.BinarySearchFunc(x.at, hash, func(p methodPlace, hash uint32) int { return cmp.Compare(p.hash, hash) })
	for _, p := range x.at[first:] {
		if p.hash != hash {
			break
		}
		if class := (ClassLike{x.files[p.file], p.class}); class.declares(method) {
			found = append(found, class)
		}
	}
	return found
}

func (c ClassLike) declares(method string) bool {
	for m := range c.members() {
		if m.Kind() == symbols.Method && token.EqualFoldASCII(m.Name(), method) {
			return true
		}
	}
	return false
}

func (d *declared) heirsOf(files map[string]source) heirs {
	d.lock.Lock()
	defer d.lock.Unlock()
	if d.heirs == nil {
		held := make([]*File, 0, len(files))
		for _, s := range files {
			if s.file != nil {
				held = append(held, s.file)
			}
		}
		d.heirs = heirsIn(held...)
	}
	return d.heirs
}

func (d *declared) declaring(method string, files map[string]source) []ClassLike {
	d.lock.Lock()
	defer d.lock.Unlock()
	found, asked := d.methods[method]
	if asked {
		return found
	}
	if d.methods == nil {
		d.methods = map[string][]ClassLike{}
	}
	if len(d.methods) < fewMethods {
		for _, s := range files {
			found = s.file.appendDeclaring(found, method)
		}
	} else {
		if d.byMethod.files == nil {
			d.byMethod = indexMethods(files)
		}
		found = d.byMethod.declaring(method)
	}
	d.methods[method] = found
	return found
}

func (f *File) appendDeclaring(found []ClassLike, method string) []ClassLike {
	if f == nil {
		return found
	}
	for class := range f.Classes() {
		if class.declares(method) {
			found = append(found, class)
		}
	}
	return found
}

// aliasesOf is asked for by one at a time, and find asks the codebase itself.
func (d *declared) aliasesOf(find func() map[string][]string) map[string][]string {
	d.lock.Lock()
	held := d.aliases
	d.lock.Unlock()
	if held != nil {
		return held
	}
	found := find()
	d.lock.Lock()
	defer d.lock.Unlock()
	d.aliases = found
	return found
}

// chosenAnew lets go of what rests on which declaration of a name PHP takes.
func (d *declared) chosenAnew() {
	d.lock.Lock()
	defer d.lock.Unlock()
	d.aliases = nil
}

// replace is called while nothing reads what the codebase holds.
func (d *declared) replace(was, is *File) {
	d.lock.Lock()
	defer d.lock.Unlock()
	if d.heirs != nil {
		d.heirs = slices.DeleteFunc(d.heirs, func(h heir) bool { return h.class.File() == was })
		if is != nil {
			for _, h := range heirsIn(is) {
				at, _ := slices.BinarySearchFunc(d.heirs, h.above, func(k heir, of ask) int { return cmp.Compare(k.above, of) })
				d.heirs = slices.Insert(d.heirs, at, h)
			}
		}
	}
	d.byMethod = methodIndex{}
	for method, found := range d.methods {
		found = slices.DeleteFunc(found, func(class ClassLike) bool { return class.File() == was })
		d.methods[method] = is.appendDeclaring(found, method)
	}
}
