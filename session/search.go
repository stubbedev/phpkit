package session

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Search tells which files are looked into for the uses of a symbol.
type Search uint8

// searchGrain is how many files are read at once for a name.
const searchGrain = 32

const (
	// SearchNaming looks into the files that write the name of the symbol. Whatever names it is there. What uses it without its name, as a call by one
	// that is computed, is missed in the other files. A method that PHP calls by itself is searched
	// for as SearchEvery does, but a constructor by the names of the classes that it makes.
	SearchNaming Search = iota
	// SearchEvery looks into all files, which takes as long as to analyse the project.
	SearchEvery
)

// nameWritten is what a file has to write to be of interest.
type nameWritten struct {
	exact, folded []string
	// shortened are the methods that a template may write without a prefix.
	shortened []string
	// quoted tells that a string with the name counts, which may write it with escapes.
	quoted bool
}

func (w *nameWritten) add(kind SymbolKind, name string) {
	to := &w.folded
	switch kind {
	case SymbolProperty, SymbolClassConstant, SymbolConstant, SymbolVariable:
		to = &w.exact
	case SymbolMethod:
		w.shortened = append(w.shortened, name)
	case SymbolClass:
		w.quoted = true
	}
	if name = lexer.LastSegment(name); !slices.Contains(*to, name) {
		*to = append(*to, name)
	}
}

func (w *nameWritten) in(src string) bool {
	return slices.ContainsFunc(w.exact, func(name string) bool { return lexer.WritesName(src, name) }) ||
		slices.ContainsFunc(w.folded, func(name string) bool { return lexer.WritesNameFold(src, name) }) ||
		w.quoted && lexer.EscapesNumbers(src)
}

func (w *nameWritten) inTemplate(src string, language analyzer.TemplateExtension) bool {
	if w.in(src) {
		return true
	}
	for _, reading := range language.Readings() {
		for _, name := range w.shortened {
			if short, ok := reading.Short(name); ok && lexer.WritesNameFold(src, short) {
				return true
			}
		}
	}
	return false
}

// written gives what a file has to write for the search to look into it.
func (r *referenceSearch) written() (written nameWritten) {
	for _, of := range r.of {
		written.add(of.Kind, of.Name)
		if of.Kind == SymbolMethod && token.EqualFoldASCII(of.Name, token.TextConstructor) {
			for class := range r.families {
				written.folded = append(written.folded, lexer.LastSegment(class))
			}
		}
	}
	for _, named := range r.parameters {
		written.exact = append(written.exact, named...)
	}
	for _, named := range r.related {
		written.exact = append(written.exact, named...)
	}
	return written
}

// looksEverywhere tells of a search for which a file has to be looked into whatever it writes. A class or a constant is
// used by its name only, so that nothing is missed by leaving out the other files.
func (r *referenceSearch) looksEverywhere(in Search) bool {
	if _, only := r.onlyIn(); only {
		return false
	}
	return (in == SearchEvery || r.implicit) &&
		slices.ContainsFunc(r.of, func(of Symbol) bool { return of.Kind != SymbolClass && of.Kind != SymbolConstant })
}

// naming gives the files to look into for some of the searches of an index.
func (s *Session) naming(index *referenceIndex, asked []int) []lookedInto {
	paths := s.Files()
	s.gate.read()
	defer s.gate.leave()
	languages := s.pool.languages()
	named := namesWritten{by: map[string][]int{}}
	all := false
	for _, search := range asked {
		if index.everywhere[search] {
			all = true
		} else {
			named.add(search, index.searches[search].written(), languages)
		}
	}
	by := make([][]int, len(paths))
	if len(named.searches) > 0 {
		s.eachText(paths, func(i int, f *file, text string) {
			by[i] = named.in(text, analyzer.TemplateLanguageOf(languages, f.path))
		})
	}
	var into []lookedInto
	for i, path := range paths {
		if all || len(by[i]) > 0 {
			into = append(into, lookedInto{path, by[i]})
		}
	}
	return into
}

// eachText lends the texts of the files at paths, several at once, each until look returns. The session is locked for reading.
func (s *Session) eachText(paths []string, look func(i int, f *file, text string)) {
	parallel.For(len(paths), searchGrain, func(int) func(int) {
		var room []byte
		return func(i int) {
			if f, err := s.file(paths[i]); err == nil {
				look(i, f, f.body.into(&room))
			}
		}
	})
}

// mentioning gives those of all files whose text is wanted, as having does.
func (s *Session) mentioning(wanted func(f *file, text string) bool) []string {
	s.gate.read()
	defer s.gate.leave()
	return s.having(s.sorted(), wanted)
}

// having gives the files whose text is wanted, in the order of the paths, as eachText lends it.
func (s *Session) having(paths []string, wanted func(f *file, text string) bool) (kept []string) {
	is := make([]bool, len(paths))
	s.eachText(paths, func(i int, f *file, text string) { is[i] = wanted(f, text) })
	for i, path := range paths {
		if is[i] {
			kept = append(kept, path)
		}
	}
	return kept
}
