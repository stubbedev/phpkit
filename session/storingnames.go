package session

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/naming"
)

type (
	// storedNames is what the code of a file says of names, with how many storedSaid that is and how many files it rests on.
	// Borrows is 1 where it asked for what another file may declare.
	storedNames struct{ path, said, beside, borrows uint32 }

	// storedSaid is what a file says of the names of a kind, with how many of each that is.
	storedSaid struct {
		names, open, includes uint32
		kind                  naming.Kind
		_                     [3]byte
	}

	storedName struct{ text, start, end uint32 }
)

// namesWork are the names that the code of the files gives.
type namesWork struct {
	files  []storedNames
	said   []storedSaid
	names  []storedName
	open   []storedPair
	above  []storedPair
	beside []uint32
}

// add takes what the code of a file says.
func (w *namesWork) add(path uint32, of fileNames, numbers *numbered[string]) {
	w.files = append(w.files, storedNames{path, uint32(len(of.sources)), uint32(len(of.beside)), word(of.borrows)})
	w.beside = append(w.beside, numbers.numbers(of.beside)...)
	for _, said := range of.sources {
		w.said = append(w.said, storedSaid{names: uint32(len(said.names)), open: uint32(len(said.extent.Open)), includes: uint32(len(said.extent.Includes)), kind: said.kind})
		for _, name := range said.names {
			w.names = append(w.names, storedName{numbers.number(name.Text), name.Span.Start, name.Span.End})
		}
		for _, open := range said.extent.Open {
			w.open = append(w.open, storedPair{numbers.number(open.Begins), numbers.number(open.Ends)})
		}
		for _, one := range said.extent.Includes {
			w.above = append(w.above, storedPair{numbers.number(one.Path), numbers.number(one.Prefix)})
		}
	}
}

func (w *namesWork) store(s *storing) {
	store(s, w.files)
	store(s, w.said)
	store(s, w.names)
	store(s, w.open)
	store(s, w.above)
	store(s, w.beside)
}

// codeNames gives the session what was known of the names.
func (r *reopening) codeNames(n *frameworkNames) {
	w := namesWork{restore[storedNames](r.more), restore[storedSaid](r.more), restore[storedName](r.more), restore[storedPair](r.more), restore[storedPair](r.more), restore[uint32](r.more)}
	for _, file := range w.files {
		path := r.names[file.path]
		of := fileNames{sources: make([]sourceNames, file.said), borrows: file.borrows != 0, beside: r.texts(cut(&w.beside, file.beside))}
		for i, said := range cut(&w.said, file.said) {
			of.sources[i] = sourceNames{kind: said.kind, path: path, names: make([]Name, 0, said.names)}
			for _, name := range cut(&w.names, said.names) {
				of.sources[i].add(r.names[name.text], ast.Span{Start: name.start, End: name.end})
			}
			extent := &of.sources[i].extent
			for _, open := range cut(&w.open, said.open) {
				extent.Open = append(extent.Open, naming.Pattern{Begins: r.names[open.of], Ends: r.names[open.with]})
			}
			for _, one := range cut(&w.above, said.includes) {
				extent.Includes = append(extent.Includes, naming.Inclusion{Path: r.names[one.of], Prefix: r.names[one.with]})
			}
		}
		n.code[hostfs.Key(path)] = of
	}
}
