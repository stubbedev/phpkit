package session_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	symbolsGolden  = "testdata/symbols.txt"
	lineSymbol     = "%s %s in %s: %s\n"
	linePromised   = "  promised by %s\n"
	lineImplements = "  implemented by %s %s\n"
	lineAround     = "  around it is %s %s\n"
	errNoMember    = "%v is no member: %v"
)

func calledAs(of session.Symbol) analyzer.Callee {
	return analyzer.Callee{Class: of.Class, Name: of.Name}
}

func TestSymbols(t *testing.T) {
	var all strings.Builder
	for _, dir := range []string{graphProject, referencesProject} {
		var out strings.Builder
		root, s := openAt(t, dir, analyzer.Configure(analyzer.DefaultLevel))
		for _, of := range declaredSymbols(t, s) {
			at, ok := s.Whole(of)
			if !ok {
				t.Errorf(errNotDeclared, of)
				continue
			}
			seen, err := s.Inspect(at.Path)
			if err != nil {
				t.Fatal(err)
			}
			line, _, _ := strings.Cut(at.Span.Text(seen.Src), token.TextNewline)
			fmt.Fprintf(&out, lineSymbol, of.Kind, calledAs(of), filepath.Base(at.Path), line)
			if around, ok := session.SymbolAround(seen.Scan, at.Span.End-1); ok && around != of {
				fmt.Fprintf(&out, lineAround, around.Kind, calledAs(around))
			}
			s.Read(func(in session.Declarations) {
				if promised := of.Promised(in); promised != of {
					fmt.Fprintf(&out, linePromised, calledAs(promised))
				}
				for _, by := range of.Implementations(in) {
					fmt.Fprintf(&out, lineImplements, by.Kind, calledAs(by))
				}
				if of.Kind != session.SymbolMethod && of.Kind != session.SymbolFunction {
					return
				}
				if m, ok := session.SymbolCalled(calledAs(of)).Member(in); !ok || m.Name() != of.Name {
					t.Errorf(errNoMember, of, m)
				}
			})
		}
		all.WriteString(fromRoot(out.String(), root, s))
	}
	golden.Check(t, symbolsGolden, all.String())
}
