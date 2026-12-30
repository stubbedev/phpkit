package codecoverage_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins/phpunit/codecoverage"
	"github.com/stubbedev/phpkit/token"
)

const (
	sources      = "testdata/*.php"
	goldenSuffix = ".txt"
	releaseLine  = "release %s: %d lines, %d with comments\n"
	releaseOld   = "12"
	releaseNew   = "14"
	executable   = "  executable"
	inGroup      = " %d:%d"
	operators    = "  operators"
	dead         = "  dead"
	uncoverable  = "  uncoverable"
	ignored      = "  ignored"
	deprecated   = "  deprecated"
	oneLine      = " %d"
	errNoSources = "no sources match %s"
)

var releases = map[codecoverage.Release]string{codecoverage.Release12: releaseOld, codecoverage.Release14: releaseNew}

func rendered(b *strings.Builder, release codecoverage.Release, is codecoverage.File) {
	fmt.Fprintf(b, releaseLine, releases[release], is.Lines, is.Comments)
	b.WriteString(executable)
	for _, line := range is.Executable {
		fmt.Fprintf(b, inGroup, line.Number, line.Group)
	}
	b.WriteString(token.TextNewline)
	for _, list := range []struct {
		name  string
		lines []uint32
	}{{operators, is.Operators}, {dead, is.Dead}, {uncoverable, is.Uncoverable}, {ignored, is.Ignored}, {deprecated, is.Deprecated}} {
		b.WriteString(list.name)
		for _, line := range list.lines {
			fmt.Fprintf(b, oneLine, line)
		}
		b.WriteString(token.TextNewline)
	}
}

func TestReadSaysWhatPHPCodeCoverageSays(t *testing.T) {
	paths, err := filepath.Glob(sources)
	if err != nil || len(paths) == 0 {
		t.Fatalf(errNoSources, sources)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			tree, err := parser.Parse(string(src), token.PHP85)
			treetest.Keep(t, tree, err)
			var b strings.Builder
			for _, release := range []codecoverage.Release{codecoverage.Release14, codecoverage.Release12} {
				rendered(&b, release, codecoverage.Read(tree, string(src), release))
			}
			golden.Check(t, strings.TrimSuffix(path, filepath.Ext(path))+goldenSuffix, b.String())
		})
	}
}
