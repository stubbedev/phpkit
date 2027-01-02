package project

import (
	"slices"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/namehash"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Decl is a declaration and the file it is in.
type Decl[S any] struct {
	Path   string
	Symbol S
}

type named interface{ Name() string }

type declaration interface {
	named
	located
}

// declared finds the symbols of one kind by their names. Those of a name follow each other by the paths of their files.
type declared[S named] struct {
	chains
	sym    names.Symbol
	count  func(*symbols.Table) uint32
	symbol func(*symbols.Table, uint32) S
}

func (d *declared[S]) addAll(files []indexed, file fileID) {
	t := files[file].table
	for i := range d.count(t) {
		d.add(files, file, i, d.symbol(t, i).Name())
	}
}

func (d *declared[S]) removeAll(files []indexed, file fileID) {
	t := files[file].table
	for i := range d.count(t) {
		d.remove(file, d.hash(d.symbol(t, i).Name()))
	}
}

func (d *declared[S]) hash(name string) uint32 { return namehash.Of(uint32(d.sym), name) }

func (d *declared[S]) named(name string) entryRef { return d.first(d.hash(name)) }

func (d *declared[S]) add(files []indexed, file fileID, symbol uint32, name string) {
	h, path, before := d.hash(name), files[file].path, endOfList
	for r := d.first(h); r != endOfList && files[d.entry(r).file].path <= path; r = d.after(r) {
		before = r
	}
	d.insert(entry{hash: h, file: file, symbol: symbol}, before)
}

func (d *declared[S]) matching(files []indexed, r entryRef, name string) (Decl[S], entryRef, bool) {
	for ; r != endOfList; r = d.after(r) {
		e := d.entry(r)
		f := files[e.file]
		if s := d.symbol(f.table, e.symbol); names.SameName(d.sym, s.Name(), name) {
			return Decl[S]{f.path, s}, d.after(r), true
		}
	}
	return Decl[S]{}, endOfList, false
}

func (d *declared[S]) matches(files []indexed, name string) []Decl[S] {
	var all []Decl[S]
	for decl, next, ok := d.matching(files, d.named(name), name); ok; decl, next, ok = d.matching(files, next, name) {
		all = append(all, decl)
	}
	return all
}

// once tells whether there is one declaration of a name, and no more.
func (d *declared[S]) once(files []indexed, name string) bool {
	_, next, ok := d.matching(files, d.named(name), name)
	if !ok {
		return false
	}
	_, _, more := d.matching(files, next, name)
	return !more
}

func chosen[S declaration](d *declared[S], files []indexed, name, from string, p policy[S], order precedence) (Decl[S], bool) {
	first, next, ok := d.matching(files, d.named(name), name)
	if !ok {
		return Decl[S]{}, false
	}
	var builtin, own Decl[S]
	several := false
	for decl, more := first, true; more; decl, next, more = d.matching(files, next, name) {
		switch {
		case decl.Path == builtins.Path && p.yields == nil:
			return decl, true
		case decl.Path == builtins.Path:
			builtin = decl
		case own.Path == token.TextNone:
			own = decl
		default:
			several = several || decl.Path != own.Path
		}
	}
	yielded := builtin.Path != token.TextNone
	switch {
	case own.Path == token.TextNone, yielded && !p.yields(builtin.Symbol, own.Symbol):
		return builtin, true
	case !several:
		return own, true
	}
	all := d.matches(files, name)
	if yielded {
		all = slices.DeleteFunc(all, func(decl Decl[S]) bool { return decl.Path == builtins.Path })
	}
	return choose(all, from, p, order)
}

// yieldsFunction tells whether a project that has a function of its own runs without the extension that has another one of
// that name. One with the same parameters stands in for the one of the extension, which says more about it.
func yieldsFunction(builtin, own symbols.FunctionSymbol) bool {
	return builtins.OptionalFunction(builtin.Name()) && !builtin.TakesAs(own)
}
