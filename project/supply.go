package project

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// ClassSource gives the source of a class that no file declares, when it is asked for the
// class. What it gives does not bind closures into the scope of another class, as nobody
// knows of them before that. SupplyErrors reports a class that does, but one that was never
// asked for is not checked.
type ClassSource func(name string) (path, src string, ok bool)

// SuppliedFile is what a SuppliedReader makes of a file.
type SuppliedFile interface{ Path() string }

// SuppliedReader reads more of a supplied file than its symbols, while it is parsed for these.
// What it gives must not hold the tree or the names, which are used again.
type SuppliedReader func(path, src string, tree *ast.File, resolved *names.Table, table *symbols.Table) SuppliedFile

// reading is all that is taken from a supplied file, which only its path and source decide.
type reading struct {
	src   string
	table *symbols.Table
	bound []string
	file  SuppliedFile
	err   error
}

type suppliedClass struct {
	*reading
	decl Decl[symbols.ClassSymbol]
	err  error
}

const keyBuffer = 256

type supplies struct {
	mu     sync.Mutex
	source ClassSource
	reader SuppliedReader
	byName map[string]suppliedClass
	byPath map[string]string
	// read stays while other files change, as the source may give the same again.
	read map[string]*reading
	// asked has what was given for each name, by its key, until SuppliedAnew finds something else.
	asked map[string]suppliedAnswer
}

// suppliedAnswer is what the source gave for a name, with nil for one of which it gives no class.
type suppliedAnswer struct {
	name, path string
	*reading
}

// SupplyClasses asks s for the classes that no file declares, and has their files read by r too,
// unless that is nil.
func (x *Index) SupplyClasses(s ClassSource, r SuppliedReader) {
	x.supply.mu.Lock()
	defer x.supply.mu.Unlock()
	x.supply.source, x.supply.reader, x.supply.read, x.supply.asked = s, r, nil, nil
	x.supply.forget()
}

func (s *supplies) forget() { s.byName, s.byPath = nil, nil }

func (x *Index) forgetSupplied() {
	x.supply.mu.Lock()
	defer x.supply.mu.Unlock()
	x.supply.forget()
}

// SuppliedClass is a class that SupplyClasses made for somebody who asked for it, or the name of one that it does not make,
// without a path.
type SuppliedClass struct{ Name, Path, Src string }

// SuppliedClasses gives what was asked for so far, sorted by name.
func (x *Index) SuppliedClasses() []SuppliedClass {
	x.supply.mu.Lock()
	defer x.supply.mu.Unlock()
	var made []SuppliedClass
	for _, one := range x.supply.asked {
		class := SuppliedClass{Name: one.name}
		if one.reading != nil {
			class.Path, class.Src = one.path, one.src
		}
		made = append(made, class)
	}
	slices.SortFunc(made, func(a, b SuppliedClass) int { return strings.Compare(a.Name, b.Name) })
	return made
}

// SuppliedVersion is a class file that SupplyClasses made, or one without a table where it makes none.
type SuppliedVersion struct {
	Table *symbols.Table
	File  SuppliedFile
}

func (a suppliedAnswer) version() SuppliedVersion {
	if a.reading == nil {
		return SuppliedVersion{}
	}
	return SuppliedVersion{a.table, a.file}
}

// SuppliedChange is what was given to who asked for a class that no file declares, and what would be given now.
type SuppliedChange struct {
	Path    string
	Was, Is SuppliedVersion
}

// SuppliedAnew gives what was asked for and would be given otherwise now, sorted by name. That is then what was given. A class that
// a file came to declare is told of with that.
func (x *Index) SuppliedAnew() []SuppliedChange {
	s := &x.supply
	s.mu.Lock()
	asked := maps.Clone(s.asked)
	s.mu.Unlock()
	var changes []SuppliedChange
	for _, key := range slices.Sorted(maps.Keys(asked)) {
		was := asked[key]
		now := suppliedAnswer{name: was.name}
		if d, found := x.Class(was.name); found {
			read, supplied := x.suppliedAt(d.Path)
			if !supplied {
				continue
			}
			now.path, now.reading = d.Path, read
		}
		if now == was {
			continue
		}
		changes = append(changes, SuppliedChange{cmp.Or(now.path, was.path), was.version(), now.version()})
		s.mu.Lock()
		s.asked[key] = now
		s.mu.Unlock()
	}
	return changes
}

// SuppliedFiles gives what the reader made of the classes that were given to somebody, in no order.
func (x *Index) SuppliedFiles() []SuppliedFile {
	s := &x.supply
	s.mu.Lock()
	defer s.mu.Unlock()
	var files []SuppliedFile
	for _, one := range s.asked {
		if one.reading != nil {
			files = append(files, one.file)
		}
	}
	return files
}

// Supplied gives the source of a class file that SupplyClasses made.
func (x *Index) Supplied(path string) (string, bool) {
	r, ok := x.suppliedAt(path)
	if !ok {
		return token.TextNone, false
	}
	return r.src, true
}

// SuppliedFile gives what the reader made of a class file that SupplyClasses made.
func (x *Index) SuppliedFile(path string) (SuppliedFile, bool) {
	r, ok := x.suppliedAt(path)
	if !ok {
		return nil, false
	}
	return r.file, true
}

func (x *Index) suppliedAt(path string) (*reading, bool) {
	s := &x.supply
	s.mu.Lock()
	defer s.mu.Unlock()
	name, ok := s.byPath[hostfs.Key(path)]
	return s.byName[name].reading, ok
}

func (x *Index) supplied(name string) (Decl[symbols.ClassSymbol], bool) {
	s := &x.supply
	var buf [keyBuffer]byte
	key := names.AppendKey(buf[:0], names.Class, name)
	s.mu.Lock()
	source, reader := s.source, s.reader
	got, seen := s.byName[string(key)]
	s.mu.Unlock()
	if source == nil || seen {
		return got.decl, got.reading != nil
	}
	got = x.supplyClass(source, reader, name)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byName == nil {
		s.byName, s.byPath = map[string]suppliedClass{}, map[string]string{}
	}
	s.byName[string(key)] = got
	if _, before := s.asked[string(key)]; !before {
		if s.asked == nil {
			s.asked = map[string]suppliedAnswer{}
		}
		s.asked[string(key)] = suppliedAnswer{strings.Clone(name), got.decl.Path, got.reading}
	}
	if got.reading != nil {
		s.byPath[hostfs.Key(got.decl.Path)] = string(key)
	}
	return got.decl, got.reading != nil
}

func (x *Index) supplyClass(source ClassSource, reader SuppliedReader, name string) suppliedClass {
	path, src, ok := source(name)
	if !ok {
		return suppliedClass{}
	}
	r := x.readSupplied(path, src, reader)
	if r.err != nil {
		return suppliedClass{err: fmt.Errorf(errSupplied, name, path, r.err)}
	}
	for i := range r.table.NumClasses() {
		if c := r.table.ClassAt(i); names.SameName(names.Class, c.Name(), name) {
			return suppliedClass{reading: r, decl: Decl[symbols.ClassSymbol]{path, c}, err: bindingErrors(name, path, r.bound)}
		}
	}
	return suppliedClass{err: fmt.Errorf(errSuppliedElsewhere, path, name)}
}

func (x *Index) readSupplied(path, src string, reader SuppliedReader) *reading {
	s, key := &x.supply, hostfs.Key(path)
	s.mu.Lock()
	r, ok := s.read[key]
	s.mu.Unlock()
	if ok && r.src == src {
		return r
	}
	r = &reading{src: src}
	r.err = parser.Inspect(src, x.version, func(tree *ast.File) {
		names.Inspect(tree, src, func(resolved *names.Table) {
			r.table = symbols.BuildHeads(tree, src, resolved)
			r.bound = boundScopes(tree, src, resolved, r.table)
			if reader != nil {
				r.file = reader(path, src, tree, resolved, r.table)
			}
		})
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.read == nil {
		s.read = map[string]*reading{}
	}
	s.read[key] = r
	return r
}

func bindingErrors(name, path string, bound []string) error {
	errs := make([]error, len(bound))
	for i, scope := range bound {
		errs[i] = fmt.Errorf(errSuppliedBinding, name, path, scope)
	}
	return errors.Join(errs...)
}

// SupplyErrors joins what went wrong while classes were supplied.
func (x *Index) SupplyErrors() error {
	s := &x.supply
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(s.byName)) {
		errs = append(errs, s.byName[key].err)
	}
	return errors.Join(errs...)
}
