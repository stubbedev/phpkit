package yaml_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/token"
)

const (
	testdata     = "testdata"
	inputPattern = "*.yaml"
	goldenSuffix = ".txt"
	indentUnit   = "  "
	errKeyAt     = "key %q at %d is written %q"
	lineNode     = "%s%q %d %q"
)

func dump(b *strings.Builder, n yaml.Node, key string, depth int) {
	fmt.Fprintf(b, lineNode, strings.Repeat(indentUnit, depth), key, n.Kind, n.Text)
	b.WriteString(token.TextNewline)
	for _, it := range n.Items {
		dump(b, it.Value, it.Key, depth+1)
	}
}

func checkKeys(t *testing.T, src string, n yaml.Node) {
	t.Helper()
	for _, it := range n.Items {
		if written := src[it.At:it.End]; it.End != 0 && strings.Trim(written, token.TextQuotes) != it.Key {
			t.Errorf(errKeyAt, it.Key, it.At, written)
		}
		checkKeys(t, src, it.Value)
	}
}

func TestParse(t *testing.T) {
	inputs, err := filepath.Glob(filepath.Join(testdata, inputPattern))
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range inputs {
		src, err := os.ReadFile(in)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		yaml.Read(string(src), func(doc yaml.Node) {
			dump(&b, doc, token.TextNone, 0)
			checkKeys(t, string(src), doc)
		})
		golden.Check(t, strings.TrimSuffix(in, filepath.Ext(in))+goldenSuffix, b.String())
	}
}

func BenchmarkParse(b *testing.B) {
	inputs, err := filepath.Glob(filepath.Join(testdata, inputPattern))
	if err != nil {
		b.Fatal(err)
	}
	srcs := make([]string, len(inputs))
	for i, in := range inputs {
		src, err := os.ReadFile(in)
		if err != nil {
			b.Fatal(err)
		}
		srcs[i] = string(src)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, src := range srcs {
			yaml.Read(src, func(yaml.Node) {})
		}
	}
}
