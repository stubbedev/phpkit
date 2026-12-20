package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	throwsInput   = "testdata/throws.php"
	throwsPresent = "throws_present.txt"
	throwsGolden  = "testdata/throws.txt"
)

func TestReadStormThrows(t *testing.T) {
	src, err := os.ReadFile(throwsInput)
	if err != nil {
		t.Fatal(err)
	}
	decls, err := readStubs(throwsInput, string(src), target)
	if err != nil {
		t.Fatal(err)
	}
	m := stormMap{functions: map[string]string{}}
	for _, d := range decls {
		m.functions[d.key] = throwsInput
	}
	present := newPresence()
	for _, name := range casefile.Strings(t, throwsPresent) {
		present.functions[name] = true
	}
	throws, err := readStormThrows(genfile.Files{throwsInput: src}, m, present)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for v := token.PHP74; v <= target; v++ {
		for _, key := range slices.Sorted(maps.Keys(throws[v])) {
			for _, tag := range throws[v][key] {
				b.WriteString(v.String() + space + key + space + tag.String() + token.TextNewline)
			}
		}
	}
	golden.Check(t, throwsGolden, b.String())
}
