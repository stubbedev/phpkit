package yaml_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/internal/yaml"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	testdata     = "testdata"
	inputPattern = "*.yaml"
	goldenSuffix = ".txt"
	indentUnit   = "  "
	lineNode     = "%s%q %d %q"
)

func dump(b *strings.Builder, n yaml.Node, key string, depth int) {
	fmt.Fprintf(b, lineNode, strings.Repeat(indentUnit, depth), key, n.Kind, n.Text)
	b.WriteString(token.TextNewline)
	for _, it := range n.Items {
		dump(b, it.Value, it.Key, depth+1)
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
		yaml.Read(string(src), func(doc yaml.Node) { dump(&b, doc, token.TextNone, 0) })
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
