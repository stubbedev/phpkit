package project

import (
	"fmt"
	"io"
	"iter"
	"reflect"
	"slices"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/internal/cache"
	"github.com/stubbedev/phpkit/internal/namehash"
	"github.com/stubbedev/phpkit/symbols"
)

const (
	tablesOfPlaces   = 5
	sectionsPerTable = 2
)

// Places are where an index finds its files and all that they and PHP itself declare, for Index.Restore. They have the files by their
// order in Index.Files. Each is of records without pointers, and begins at a multiple of 4 bytes.
type Places [tablesOfPlaces * sectionsPerTable][]byte

// PlacesSchema writes what tells the Places of one build from those of another.
func PlacesSchema(w io.Writer) {
	cache.Layout(w, reflect.TypeFor[entry]())
	fmt.Fprint(w, cache.FieldSep, namehash.Of(0, builtins.Path))
}

func (x *Index) tables() [tablesOfPlaces]*chains {
	d := &x.decls
	return [...]*chains{&x.paths, &d.classes.chains, &d.aliases.chains, &d.functions.chains, &d.constants.chains}
}

// Places gives those of the index, which are as long as it does not change. Where files were taken out it makes them anew.
func (x *Index) Places() Places {
	x.declarations()
	tables := x.tables()
	if len(x.unused) > 0 || slices.ContainsFunc(tables[:], (*chains).hasFree) {
		tables = x.again().tables()
	}
	var places Places
	for i, table := range tables {
		places[sectionsPerTable*i], places[sectionsPerTable*i+1] = memory.BorrowBytes(table.heads), memory.BorrowBytes(table.entries)
	}
	return places
}

// again makes an index of the same files without the room that others left.
func (x *Index) again() *Index {
	made := newIndex(nil, x.version, x.builtins)
	made.Reserve(x.Len())
	for path, table := range x.Files() {
		made.Set(path, table)
	}
	made.declarations()
	return made
}

// Restore gives an empty index so many files, which it finds by the Places of the one that had them. It reads these where they are,
// and copies each part of them only when that changes, so that they may be read-only and have to stay as they are.
func (x *Index) Restore(files iter.Seq2[string, *symbols.Table], count int, places Places) {
	x.files = slices.Grow(x.files, count)
	for path, table := range files {
		x.files = append(x.files, indexed{path, table})
	}
	for i, table := range x.tables() {
		*table = chains{heads: memory.BorrowSlice[entryRef](places[sectionsPerTable*i]), entries: memory.BorrowSlice[entry](places[sectionsPerTable*i+1]), lent: true}
	}
	x.declared.Do(func() { x.files[builtinsFile].table = x.builtins() })
}
