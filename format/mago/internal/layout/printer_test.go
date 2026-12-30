package layout

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	printerCases = "testdata/printer.json"
	errPrinted   = "%v is printed as %q and not %q"
	errDocument  = "no document is called %v"
	defaultWidth = 120
	defaultTab   = 4

	docSequence = "sequence"
	docGroup    = "group"
	docIndent   = "indent"
	docAlign    = "align"
	docSuffix   = "suffix"
	docLine     = "line"
	docHard     = "hard"
	docTrim     = "trim"
)

// TestPrint has the documents of the tests of mago's printer.
func TestPrint(t *testing.T) {
	data, err := os.ReadFile(printerCases)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Width, Tab int
		Doc        any
		Want       string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	b, p := NewBuilder(), &Printer{}
	for _, c := range cases {
		b.Reset()
		set := Settings{PrintWidth: defaultWidth, TabWidth: defaultTab, Newline: token.TextNewline}
		if c.Width > 0 {
			set.PrintWidth = c.Width
		}
		if c.Tab > 0 {
			set.TabWidth = c.Tab
		}
		if got := p.Print(b, document(t, b, c.Doc), set); got != c.Want {
			t.Errorf(errPrinted, c.Doc, got, c.Want)
		}
	}
}

func document(t *testing.T, b *Builder, of any) Doc {
	t.Helper()
	if text, ok := of.(string); ok {
		return b.Text(text)
	}
	list := of.([]any)
	docs := make([]Doc, 0, len(list))
	for _, d := range list[1:] {
		docs = append(docs, document(t, b, d))
	}
	switch list[0] {
	case docSequence:
		return b.Sequence(docs...)
	case docGroup:
		return b.Group(docs...)
	case docIndent:
		return b.Indent(docs...)
	case docAlign:
		return b.Align(list[1].(string), docs[1:]...)
	case docSuffix:
		return b.LineSuffix(docs...)
	case docLine:
		return Line
	case docHard:
		return HardLine
	case docTrim:
		return TrimWhitespace
	default:
		t.Fatalf(errDocument, list[0])
		return Empty
	}
}
