package session

import (
	"slices"
	"strings"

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
	// SearchNaming looks into the files that write the name of the symbol or that of the class that
	// has it. Whatever names the symbol is there. What uses it without its name, as a call by one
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
	return slices.ContainsFunc(w.exact, func(name string) bool { return strings.Contains(src, name) }) ||
		slices.ContainsFunc(w.folded, func(name string) bool { return token.ContainsFold(src, name) }) ||
		w.quoted && lexer.EscapesNumbers(src)
}

func (w *nameWritten) inTemplate(src string, language analyzer.TemplateExtension) bool {
	if w.in(src) {
		return true
	}
	for _, reading := range language.Readings() {
		for _, name := range w.shortened {
			if short, ok := reading.Short(name); ok && token.ContainsFold(src, short) {
				return true
			}
		}
	}
	return false
}

// naming gives the files to look into for what was asked. A class or a constant is used by its name
// only, so that nothing is missed by leaving out the other files.
func (s *Session) naming(in Search, search *referenceSearch, asked []Symbol) []string {
	paths := s.Files()
	s.gate.read()
	defer s.gate.leave()
	if slices.ContainsFunc(search.of, func(of Symbol) bool { return of.Kind != SymbolClass && of.Kind != SymbolConstant }) &&
		(in == SearchEvery || search.implicit) {
		return paths
	}
	var written nameWritten
	for _, of := range search.of {
		written.add(of.Kind, of.Name)
		if of.Kind == SymbolMethod && token.EqualFoldASCII(of.Name, token.TextConstructor) {
			for class := range search.families {
				written.folded = append(written.folded, lexer.LastSegment(class))
			}
		}
	}
	for _, of := range asked {
		if of.Class != token.TextNone {
			written.folded = append(written.folded, lexer.LastSegment(of.Class))
		}
	}
	for _, named := range search.parameters {
		written.exact = append(written.exact, named...)
	}
	for _, named := range search.related {
		written.exact = append(written.exact, named...)
	}
	languages := s.pool.languages()
	wanted := make([]bool, len(paths))
	parallel.For(len(paths), searchGrain, func(int) func(int) {
		return func(i int) {
			f, err := s.file(paths[i])
			if err != nil {
				return
			}
			if language := analyzer.TemplateLanguageOf(languages, paths[i]); language != nil {
				wanted[i] = written.inTemplate(f.body.text(), language)
			} else {
				wanted[i] = written.in(f.body.text())
			}
		}
	})
	kept := paths[:0]
	for i, path := range paths {
		if wanted[i] {
			kept = append(kept, path)
		}
	}
	return kept
}
