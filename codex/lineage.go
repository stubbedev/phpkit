package codex

import (
	"cmp"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
)

// kinship tells how a class is built on another one.
type kinship uint8

const (
	extending kinship = 1 << iota
	implementing
	using
	standingFor

	subtyping = extending | implementing
)

// Heir is a class or trait of one of some files that names another one that it is built on. It refers to nothing, so that
// a codebase can go on with those of another one.
type Heir struct {
	above       ask
	file, class uint32
	as          kinship
	_           [3]byte
}

func (h Heir) compare(other Heir) int {
	return cmp.Or(cmp.Compare(h.above, other.above), cmp.Compare(h.file, other.file), cmp.Compare(h.class, other.class), cmp.Compare(h.as, other.as))
}

// heirs are all that the classes of some files name to be built on, sorted. None of it is written to anymore.
type heirs struct {
	files []*File
	all   []Heir
}

func heirsIn(files []*File) heirs {
	classes := 0
	for _, f := range files {
		if f != nil {
			classes += len(f.classes)
		}
	}
	found := make([]Heir, 0, 2*classes)
	for i, f := range files {
		found = f.appendHeirs(found, uint32(i))
	}
	slices.SortFunc(found, Heir.compare)
	return heirs{files, found}
}

func (f *File) appendHeirs(found []Heir, file uint32) []Heir {
	if f == nil {
		return found
	}
	for class := range f.Classes() {
		for name, as := range class.builtOn {
			found = append(found, Heir{above: ofClass.about(lexer.TrimLeadingSeparator(name)), file: file, class: class.i, as: as})
		}
	}
	return found
}

// with gives the heirs where a file is another one, or there or gone.
func (h heirs) with(was, is *File) heirs {
	files, at := slices.Clone(h.files), -1
	if was != nil {
		at = slices.Index(files, was)
	}
	if at < 0 {
		at, files = len(files), append(files, nil)
	}
	files[at] = is
	before, after := was.appendHeirs(nil, uint32(at)), is.appendHeirs(nil, uint32(at))
	if slices.Equal(before, after) {
		return heirs{files, h.all}
	}
	all := slices.Grow(make([]Heir, 0, len(h.all)), len(h.all)+len(after))
	for _, one := range h.all {
		if one.file != uint32(at) {
			all = append(all, one)
		}
	}
	for _, one := range after {
		place, _ := slices.BinarySearchFunc(all, one, Heir.compare)
		all = slices.Insert(all, place, one)
	}
	return heirs{files, all}
}

// naming gives the classes and traits that name one to be built on it, with how they are. It is another one with the same
// hash in rare cases.
func (h heirs) naming(above ask) iter.Seq2[ClassLike, kinship] {
	return func(yield func(ClassLike, kinship) bool) {
		at, _ := slices.BinarySearchFunc(h.all, above, func(k Heir, of ask) int { return cmp.Compare(k.above, of) })
		for ; at < len(h.all) && h.all[at].above == above; at++ {
			if k := h.all[at]; !yield(ClassLike{h.files[k.file], k.class}, k.as) {
				return
			}
		}
	}
}

// of gives the classes and traits that name a class to be built on it in one of the ways.
func (h heirs) of(name string, as kinship) iter.Seq[ClassLike] {
	return func(yield func(ClassLike) bool) {
		for class, by := range h.naming(ofClass.about(name)) {
			if by&as != 0 && class.names(name, by) && !yield(class) {
				return
			}
		}
	}
}

// kin is a class or trait that is built on another one, or a name that stands for it. It
// adapts when it may give what it uses another name, and is itself a trait or not.
type kin struct {
	above, below ask
	as           kinship
	adapts       bool
	trait        bool
}

func (c ClassLike) kin(above ask, as kinship) kin {
	return kin{above: above, below: ofClass.about(c.Name()), as: as, adapts: c.NumAdaptations() > 0, trait: c.Kind() == symbols.Trait}
}

// kin gives how the classes of the file are built on others.
func (f *File) kin() (held []kin) {
	if f == nil {
		return nil
	}
	for class := range f.Classes() {
		for name, as := range class.builtOn {
			held = append(held, class.kin(ofClass.about(lexer.TrimLeadingSeparator(name)), as))
		}
	}
	return held
}

// lineage tells of all classes on which others they are built, and which names stand for others.
type lineage struct {
	held [2]heirs
	// beside are those that are of no file, as of the names that stand for others and of the classes that are supplied on demand.
	beside []kin
}

func (c *declarations) lineageOf() lineage {
	if c.standing == nil {
		c.standing = []kin{}
		for _, s := range c.files {
			for i := range s.numAliases() {
				alias := s.table.AliasAt(i)
				c.standing = append(c.standing, kin{above: ofClass.about(lexer.TrimLeadingSeparator(alias.Original())), below: ofClass.about(lexer.TrimLeadingSeparator(alias.Name())), as: standingFor})
			}
		}
	}
	beside := c.standing
	if c.supplying {
		beside = slices.Clip(beside)
		for _, supplied := range c.index.SuppliedFiles() {
			beside = append(beside, supplied.(*File).kin()...)
		}
	}
	return lineage{[...]heirs{c.declared.heirsOf(c.files), c.builtinHeirs()}, beside}
}

// under gives those that are built on a class.
func (l lineage) under(class ask) iter.Seq[kin] {
	return func(yield func(kin) bool) {
		for _, held := range l.held {
			for below, as := range held.naming(class) {
				if !yield(below.kin(class, as)) {
					return
				}
			}
		}
		for _, k := range l.beside {
			if k.above == class && !yield(k) {
				return
			}
		}
	}
}

// all gives all of it.
func (l lineage) all() []kin {
	all := slices.Clone(l.beside)
	for _, held := range l.held {
		for _, k := range held.all {
			all = append(all, ClassLike{held.files[k.file], k.class}.kin(k.above, k.as))
		}
	}
	return all
}

// over adds to the classes all that they are built on in one of the ways, or stand for.
func over(all []kin, classes map[ask]struct{}, as kinship) {
	for grown := true; grown; {
		grown = false
		for _, k := range all {
			if k.as&(as|standingFor) == 0 {
				continue
			}
			if _, below := classes[k.below]; !below {
				continue
			}
			if _, known := classes[k.above]; !known {
				classes[k.above], grown = struct{}{}, true
			}
		}
	}
}
