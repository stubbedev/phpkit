package session_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	doingProject = "testdata/doing"
	doingGolden  = "testdata/doing.txt"
	doingCases   = "src/cases.php"
	doingHead    = "%s:"
	doingLine    = "  %s\n    %s"
	doingReads   = "reads $%s"
	doingWrites  = "writes $%s"
	doingThrows  = "throws %s"
	doingEffect  = "%s %v"
	doingRaises  = "may raise"
	doingLeaves  = "leaves"
	doingNothing = "nothing"
	errNothing   = "%s: %v %v, and not as %v"
	doingSwaps   = "can change places with the next"
)

// did tells what a Doing says, in a line.
func did(d session.Doing) []string {
	var said []string
	all := func(format string, names []string) {
		for _, name := range names {
			said = append(said, fmt.Sprintf(format, name))
		}
	}
	if d.Nothing() {
		said = append(said, doingNothing)
	}
	all(doingReads, d.Reads)
	all(doingWrites, d.Writes)
	for _, e := range d.Effects {
		said = append(said, fmt.Sprintf(doingEffect, e.Kind, analyzer.Callee{Class: e.Use.Class, Name: filepath.Base(e.Use.Name)}))
	}
	all(doingThrows, d.Throws)
	if d.Raises {
		said = append(said, doingRaises)
	}
	if d.Leaves {
		said = append(said, doingLeaves)
	}
	return said
}

func TestDoings(t *testing.T) {
	root, s := openAt(t, doingProject, analyzer.Configure(analyzer.DefaultLevel))
	path := filepath.Join(root.Dir, filepath.FromSlash(doingCases))
	seen, err := s.InspectUses(path)
	if err != nil {
		t.Fatal(err)
	}
	doings := s.Doings(path, seen)
	doing := func(n ast.Node) session.Doing {
		d, err := doings.Of(t.Context(), n)
		if err != nil {
			t.Fatal(err)
		}
		if nothing, err := doings.Nothing(t.Context(), n); err != nil || nothing != d.Nothing() {
			t.Errorf(errNothing, n.Span().Text(seen.Src), nothing, err, d)
		}
		return d
	}
	var lines []string
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		fn, ok := ast.As[ast.FunctionDecl](n)
		if !ok {
			return true
		}
		lines = append(lines, fmt.Sprintf(doingHead, fn.Name().Span().Text(seen.Src)))
		stmts := fn.Body().Stmts()
		for i, stmt := range stmts.All() {
			of := stmt.Node()
			value := of
			if e, ok := ast.As[ast.ExprStmt](stmt); ok {
				if as, ok := ast.As[ast.Assign](e.Expr()); ok && !as.ByRef() {
					value = as.Value().Node()
				}
			}
			said := did(doing(of))
			if value != of && doing(value).Nothing() {
				said = append(said, fmt.Sprintf(doingEffect, doingNothing, value.Span().Text(seen.Src)))
			}
			if i+1 < stmts.Len() && doing(of).Swaps(doing(stmts.At(i+1).Node())) {
				said = append(said, doingSwaps)
			}
			lines = append(lines, fmt.Sprintf(doingLine, strings.Join(strings.Fields(of.Span().Text(seen.Src)), token.TextSpace), strings.Join(said, effectSeparator)))
		}
		return false
	})
	golden.Check(t, doingGolden, strings.Join(lines, token.TextNewline))
}
