package session_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	membersApart  = 12
	errDeclared   = "%v is declared at %s as %q: %v"
	errFoundAt    = "found %v at the start of the name in %s, want %v: %v"
	noDeclaration = "php://builtins/classes/None.php"
)

var memberKinds = map[symbols.MemberKind]session.SymbolKind{
	symbols.Method: session.SymbolMethod, symbols.Property: session.SymbolProperty, symbols.Constant: session.SymbolClassConstant, symbols.Case: session.SymbolClassConstant,
}

func TestWhatPHPDeclaresHasAPlace(t *testing.T) {
	_, s := openAt(t, referencesProject, analyzer.Configure(analyzer.DefaultLevel))
	var asked []session.Symbol
	members := 0
	s.Read(func(in session.Declarations) {
		for f := range in.Files() {
			if f.Path() != builtins.Path {
				continue
			}
			for class := range f.Classes() {
				asked = append(asked, session.Symbol{Kind: session.SymbolClass, Name: class.Name()})
				for m := range class.Members(codex.Unnoted{}) {
					if members++; members%membersApart == 0 {
						asked = append(asked, session.Symbol{Kind: memberKinds[m.Kind()], Class: class.Name(), Name: m.Name()})
					}
				}
			}
			for fn := range f.Functions() {
				asked = append(asked, session.Symbol{Kind: session.SymbolFunction, Name: fn.Name()})
			}
			for c := range f.Constants() {
				asked = append(asked, session.Symbol{Kind: session.SymbolConstant, Name: c.Name()})
			}
		}
	})
	if len(asked) == 0 {
		t.Fatal(builtins.Path)
	}
	texts := map[string]string{}
	for _, of := range asked {
		at, ok := s.Declaration(of)
		src, known := texts[at.Path]
		var err error
		if !known {
			src, err = s.Source(at.Path)
			texts[at.Path] = src
			found, askErr := s.SymbolsAt(at.Path, at.Span.Start)
			if askErr != nil || !slices.Contains(found, of) {
				t.Errorf(errFoundAt, found, at.Path, of, askErr)
			}
		}
		if !ok || err != nil || !token.EqualFoldASCII(at.Span.Text(src), lexer.LastSegment(of.Name)) {
			t.Fatalf(errDeclared, of, at.Path, at.Span.Text(src), err)
		}
	}
}

// texted is what tells the texts of files.
type texted interface {
	Source(path string) (string, error)
	Lines(path string) (ast.Lines, error)
}

// checkLines tells where the lines of a text are not those that it is told to have.
func checkLines(t *testing.T, of texted, path string) {
	t.Helper()
	lines, failed := of.Lines(path)
	src, err := of.Source(path)
	if want := ast.NewLines(src); failed != nil || err != nil || !slices.Equal(lines, want) {
		t.Errorf(errContext, lines, want)
	}
}

func TestSource(t *testing.T) {
	s := open(t, analyzer.Configure(analyzer.DefaultLevel))
	path := s.Files()[0]
	seen, err := s.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if src, err := s.Source(path); src != seen.Src || err != nil {
		t.Errorf(errContext, src, seen.Src)
	}
	checkLines(t, s, path)
	if src, tree, err := s.Tree(path); src != seen.Src || tree != seen.Tree || err != nil {
		t.Errorf(errContext, src, seen.Src)
	}
	_, _, err = s.Tree(noDeclaration)
	_, errSource := s.Source(noDeclaration)
	_, errLines := s.Lines(noDeclaration)
	if !errors.Is(err, session.ErrNotAnalysed) || !errors.Is(errSource, session.ErrNotAnalysed) || !errors.Is(errLines, session.ErrNotAnalysed) {
		t.Errorf(errNotAnalysed, noDeclaration, errors.Join(err, errSource, errLines))
	}
}
