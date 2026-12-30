package neon_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/neon"
)

const (
	source  = "testdata/all.neon"
	entries = "testdata/all.txt"
	line    = "%d in %d: key %q value %q item %t quoted %t\n"
)

func TestParse(t *testing.T) {
	src, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for i, e := range neon.Parse(string(src)) {
		fmt.Fprintf(&b, line, i, e.Parent, e.Key, e.Value, e.Item, e.Quoted)
	}
	golden.Check(t, entries, b.String())
}
