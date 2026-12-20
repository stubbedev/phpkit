package codex_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	supplyTemplate = "testdata/supply/factory.php"
	supplyGolden   = "testdata/supply.txt"
	supplyFactory  = `Zoo\DogFactory`
	supplySuffix   = "Factory"
	supplyPath     = "generated/%s.php"
	supplySteps    = "supply/steps.txt"
	lineStart      = "at the start:"
	lineSupplied   = "after %s %s:"
)

func TestSuppliedClasses(t *testing.T) {
	template, err := os.ReadFile(supplyTemplate)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorkspace()
	w.cb.SupplyClasses(func(name string) (string, string, bool) {
		base, ok := strings.CutSuffix(name, supplySuffix)
		if !ok {
			return token.TextNone, token.TextNone, false
		}
		if _, ok := w.index.Class(base); !ok {
			return token.TextNone, token.TextNone, false
		}
		short := name[strings.LastIndexByte(name, token.CharBackslash)+1:]
		return fmt.Sprintf(supplyPath, short), fmt.Sprintf(string(template), short, base), true
	})
	lines := append([]string{lineStart}, w.describeFile(supplyFactory)...)
	declared := map[string]bool{}
	for _, step := range casefile.Read(t, supplySteps) {
		op, file := step[0], step[1]
		path := filepath.Join(incrementalDir, file)
		switch op {
		case opSet:
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			w.set(t, path, string(src), declared)
		case opRemove:
			w.remove(path)
		}
		lines = append(lines, fmt.Sprintf(lineSupplied, op, file))
		lines = append(lines, w.describeFile(supplyFactory)...)
	}
	golden.Check(t, supplyGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}

func (w workspace) describeFile(name string) []string {
	k, ok := w.cb.Class(name)
	if !ok {
		return []string{fmt.Sprintf(lineMissing, name)}
	}
	var lines []string
	for c := range k.Decl().File().Classes() {
		lines = append(lines, w.describe(c.Name())...)
	}
	return lines
}
