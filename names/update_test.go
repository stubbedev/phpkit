package names_test

import (
	"maps"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/edittest"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	updateCases  = "updates.txt"
	backSuffix   = " and back"
	errUpdate    = "%s: %v"
	errUpdatedAs = "%s: updated names differ from resolving\n%s"
)

func checkUpdate(t *testing.T, name string, d *parser.Document, prev *names.Table, src string) *names.Table {
	t.Helper()
	tree, err := d.Update(src)
	if err != nil {
		t.Fatalf(errUpdate, name, err)
	}
	got := names.Update(prev, tree, src, d.Reused())
	want := names.Resolve(tree, src)
	if g, w := maps.Collect(got.All()), maps.Collect(want.All()); !maps.Equal(g, w) {
		t.Errorf(errUpdatedAs, name, src)
	}
	return got
}

func newDocument(t *testing.T, src string, version token.Version) *parser.Document {
	t.Helper()
	d, err := parser.NewDocument(src, version, lexer.ModeFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

func TestUpdateMatchesResolve(t *testing.T) {
	for _, c := range casefile.Fixed(t, updateCases, 3) {
		name, before, after := c[0], c[1], c[2]
		d := newDocument(t, before, token.Latest)
		prev := names.Resolve(d.File(), before)
		prev = checkUpdate(t, name, d, prev, after)
		checkUpdate(t, name+backSuffix, d, prev, before)
	}
}

func TestUpdateMatchesResolveOnEditedCorpus(t *testing.T) {
	edittest.Corpus(t, func(path string, versions []string) {
		d := newDocument(t, versions[0], token.PHP74)
		table := names.Resolve(d.File(), versions[0])
		for _, src := range versions[1:] {
			table = checkUpdate(t, path, d, table, src)
		}
	})
}
