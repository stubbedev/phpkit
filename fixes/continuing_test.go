package fixes_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
)

const (
	continuingCases  = "continuing.txt"
	continuingGolden = "testdata/continued.txt"
	writtenFile      = "src/Written.php"
	cursorMarker     = "|"
	typedCases       = "typed_names.txt"
	errTypedName     = "%s goes on with %q, want %q"
	lineContinued    = "%s\n"
	lineText         = "%q\n"
)

func TestContinuing(t *testing.T) {
	root, s := opened(t)
	path := filepath.Join(root, writtenFile)
	var out strings.Builder
	for _, marked := range casefile.Strings(t, continuingCases) {
		before, after, _ := strings.Cut(marked, cursorMarker)
		if _, err := s.Set(path, before+after); err != nil {
			t.Fatal(err)
		}
		seen, _ := issuesOf(t, s, path)
		fmt.Fprintf(&out, lineContinued, marked)
		for _, text := range fixes.Continuing(s, path, seen, uint32(len(before))) {
			fmt.Fprintf(&out, lineText, text)
		}
	}
	golden.Check(t, continuingGolden, out.String())
}

func TestContinuedNames(t *testing.T) {
	root, s := opened(t)
	path := filepath.Join(root, writtenFile)
	for _, c := range casefile.Fixed(t, typedCases, 3) {
		before, after, _ := strings.Cut(c[0], cursorMarker)
		if _, err := s.Set(path, before+after); err != nil {
			t.Fatal(err)
		}
		seen, _ := issuesOf(t, s, path)
		typing := cursor.TypingAt(before+after, uint32(len(before)))
		s.Read(func(in session.Declarations) {
			got, _ := fixes.NewImporter(seen, typing.Span.Start).Continued(in, names.Class, c[1], typing.Span.Text(before+after))
			if got != c[2] {
				t.Errorf(errTypedName, c[0], got, c[2])
			}
		})
	}
}
