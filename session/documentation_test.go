package session_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
)

const (
	documentedProject = "testdata/documented"
	documentedGolden  = "testdata/documented.txt"
	lineDocumented    = "%s %s: %q\n"
	lineDocumentedTag = "\t@%s %s: %q\n"
)

func TestDocumentation(t *testing.T) {
	_, s := openAt(t, documentedProject, analyzer.Configure(analyzer.DefaultLevel))
	var asked []session.Symbol
	s.Read(func(in session.Declarations) {
		files := slices.SortedFunc(in.Files(), func(a, b *codex.File) int { return strings.Compare(a.Path(), b.Path()) })
		for _, f := range files {
			if f.Path() == builtins.Path {
				continue
			}
			for class := range f.Classes() {
				asked = append(asked, session.Symbol{Kind: session.SymbolClass, Name: class.Name()})
				for m := range class.Members(codex.Unnoted{}) {
					asked = append(asked, session.Symbol{Kind: memberKinds[m.Kind()], Class: class.Name(), Name: m.Name()})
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
	var out strings.Builder
	for _, of := range asked {
		said, err := s.Documentation(of)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineDocumented, of.Kind, analyzer.Callee{Class: of.Class, Name: of.Name}, said.Text)
		for _, tag := range said.Tags {
			fmt.Fprintf(&out, lineDocumentedTag, tag.Name, tag.About, tag.Text)
		}
	}
	golden.Check(t, documentedGolden, out.String())
}
