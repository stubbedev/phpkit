package format_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format"
	"github.com/stubbedev/phpkit/token"
)

const (
	editsCases = "testdata/edits.json"
	testFile   = "Test.php"
	errMade    = "%s: the edits make\n%q\nand not\n%q"
	errEdits   = "%s: %v and not %v"
	errBroken  = "%s: %v"
	errMoved   = "%s: the lines are now %v and not %v"
)

type edit struct {
	Start, End uint32
	Text       string
}

func editsOf(all ast.TextEdits) []edit {
	edits := make([]edit, len(all))
	for i, e := range all {
		edits[i] = edit{Start: e.Span.Start, End: e.Span.End, Text: e.Text}
	}
	return edits
}

type editsCase struct {
	Name, Before, After string
	Edits               []edit
	Moved               []uint32
	Range               *edit
	InRange             []edit
	Broken              bool
}

func readCases(t *testing.T) []editsCase {
	t.Helper()
	data, err := os.ReadFile(editsCases)
	if err != nil {
		t.Fatal(err)
	}
	var cases []editsCase
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestEdits(t *testing.T) {
	for _, c := range readCases(t) {
		edits := format.Edits(c.Before, c.After)
		expectEdits(t, c.Name, edits, c.Edits)
		if made, err := edits.Apply(c.Before); err != nil || made != c.After {
			t.Errorf(errMade, c.Name, made, c.After)
		}
	}
}

func TestMoved(t *testing.T) {
	for _, c := range readCases(t) {
		if got := format.Moved(c.Before, c.After); !slices.Equal(got, c.Moved) {
			t.Errorf(errMoved, c.Name, got, c.Moved)
		}
	}
}

func TestEditsIn(t *testing.T) {
	for _, c := range readCases(t) {
		if c.Range == nil {
			continue
		}
		span := ast.Span{Start: c.Range.Start, End: c.Range.End}
		edits, err := format.EditsIn(testFile, c.Before, c.After, span, token.Latest)
		if errors.Is(err, format.ErrBroken) != c.Broken || err != nil && !c.Broken {
			t.Errorf(errBroken, c.Name, err)
		}
		expectEdits(t, c.Name, edits, c.InRange)
	}
}

func expectEdits(t *testing.T, name string, got ast.TextEdits, want []edit) {
	t.Helper()
	g, err := json.Marshal(editsOf(got))
	if err != nil {
		t.Fatal(err)
	}
	if want == nil {
		want = []edit{}
	}
	w, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(g, w) {
		t.Errorf(errEdits, name, string(g), string(w))
	}
}
