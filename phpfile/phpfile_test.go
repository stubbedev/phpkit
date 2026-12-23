package phpfile_test

import (
	"os"
	"testing"

	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/token"
)

const (
	testdataDir = "testdata"
	configFile  = "config.php"

	msgItems = "%d items read, want some"
	msgItem  = "item %d of a parsed file is %q, %v; of an opened one %q, %v"
)

func TestNewReadsWhatOpenDoes(t *testing.T) {
	fsys := os.DirFS(testdataDir)
	opened, err := phpfile.Open(fsys, configFile)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	tree, err := parser.Parse(opened.Src, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	parsed := phpfile.New(configFile, opened.Src, tree, names.Resolve(tree, opened.Src))
	want, got := texts(t, opened), texts(t, parsed)
	if len(want) == 0 || len(got) != len(want) {
		t.Fatalf(msgItems, len(got))
	}
	for i := range want {
		if got[i] != want[i] || !got[i].known {
			t.Errorf(msgItem, i, got[i].text, got[i].known, want[i].text, want[i].known)
		}
	}
}

type item struct {
	text  string
	known bool
}

func texts(t *testing.T, f *phpfile.File) []item {
	t.Helper()
	array, err := f.Returned()
	if err != nil {
		t.Fatal(err)
	}
	var out []item
	for _, entry := range array.Items().All() {
		text, known := f.Text(entry.Value())
		out = append(out, item{text, known})
	}
	return out
}
