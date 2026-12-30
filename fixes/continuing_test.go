package fixes_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
)

const (
	continuingCases  = "continuing.txt"
	continuingGolden = "testdata/continued.txt"
	writtenFile      = "src/Written.php"
	cursorMarker     = "|"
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
