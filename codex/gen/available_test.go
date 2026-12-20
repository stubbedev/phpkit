package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
)

const (
	availableInput  = "testdata/available.php"
	availableGolden = "testdata/available.txt"
)

func TestReadStubsHonoursRemoved(t *testing.T) {
	src, err := os.ReadFile(availableInput)
	if err != nil {
		t.Fatal(err)
	}
	decls, err := readStubs(availableInput, string(src), target)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range decls {
		b.WriteString(d.key + token.TextNewline)
		if d.class == nil {
			continue
		}
		for _, m := range d.class.methods {
			b.WriteString(d.key + token.TextDoubleColon + m.name + token.TextNewline)
		}
	}
	golden.Check(t, availableGolden, b.String())
}
