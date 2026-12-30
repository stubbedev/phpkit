package hints_test

import (
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hints"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir  = "testdata/project"
	hintedFile  = "src/hinted.php"
	shownGolden = "testdata/shown.txt"
	opens       = "[["
	named       = ": "
	closes      = "]]"
	errKind     = "a hint is of kind %v, want %v"
	errNone     = "there is no hint of kind %v"
	errPart     = "a part without code has %v"
)

func TestOf(t *testing.T) {
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.MaxLevel))
	if err != nil {
		t.Fatal(err)
	}
	seen, err := s.InspectUses(filepath.Join(dir, hintedFile))
	if err != nil {
		t.Fatal(err)
	}
	whole := ast.Span{End: uint32(len(seen.Src))}
	s.Read(func(in session.Declarations) {
		var shown ast.TextEdits
		for _, h := range hints.Of(in, seen, whole, hints.Every) {
			shown = append(shown, ast.TextEdit{Span: ast.Span{Start: h.At, End: h.At}, Text: opens + h.Kind.String() + named + h.Text + closes})
		}
		out, err := shown.Apply(seen.Src)
		if err != nil {
			t.Fatal(err)
		}
		golden.Check(t, shownGolden, out)
		for _, kind := range []hints.Kind{hints.ParameterName, hints.ParameterType, hints.ReturnType, hints.VariableType} {
			only := hints.Of(in, seen, whole, kind)
			if len(only) == 0 {
				t.Errorf(errNone, kind)
			}
			for _, h := range only {
				if h.Kind != kind || (h.Of != session.Symbol{}) != (kind == hints.ParameterName) {
					t.Errorf(errKind, h, kind)
				}
			}
		}
		if none := hints.Of(in, seen, ast.Span{End: 1}, hints.Every); len(none) > 0 {
			t.Errorf(errPart, none)
		}
	})
}
