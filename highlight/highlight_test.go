package highlight_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/highlight"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	projectDir   = "testdata/project"
	shownFile    = "src/shown.php"
	namesGolden  = "testdata/names.txt"
	allGolden    = "testdata/all.txt"
	lineToken    = "%d %q %s %s\n"
	errOverlap   = "%v is in or before %v"
	errPart      = "a part has %v, want %v"
	partStart    = 200
	partEnd      = 700
	spaceTrimmed = " \n"
)

func TestTokens(t *testing.T) {
	dir, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.MaxLevel))
	if err != nil {
		t.Fatal(err)
	}
	seen, err := s.InspectUses(filepath.Join(dir, shownFile))
	if err != nil {
		t.Fatal(err)
	}
	lines := ast.NewLines(seen.Src)
	s.Read(func(in session.Declarations) {
		whole := ast.Span{End: uint32(len(seen.Src))}
		for file, all := range map[string][]highlight.Token{namesGolden: highlight.Names(in, seen, whole), allGolden: highlight.All(in, seen, whole)} {
			var out strings.Builder
			for i, one := range all {
				if i > 0 && one.Span.Start < all[i-1].Span.End {
					t.Errorf(errOverlap, one, all[i-1])
				}
				line, _ := lines.Position(one.Span.Start)
				out.WriteString(strings.TrimRight(fmt.Sprintf(lineToken, line+1, one.Span.Text(seen.Src), one.Kind, one.Modifiers), spaceTrimmed) + token.TextNewline)
			}
			golden.Check(t, file, out.String())
		}
		part := ast.Span{Start: partStart, End: partEnd}
		want := slices.DeleteFunc(highlight.All(in, seen, whole), func(one highlight.Token) bool {
			return one.Span.End <= part.Start || one.Span.Start >= part.End
		})
		if got := highlight.All(in, seen, part); !slices.Equal(got, want) {
			t.Errorf(errPart, got, want)
		}
	})
}
