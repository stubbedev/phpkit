package pcre_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/pcre"
)

const (
	patternsFile   = "testdata/patterns.txt"
	patternsGolden = "testdata/patterns.golden"
	linePattern    = "%s\n"
	lineError      = "  error: %v\n"
	lineSubject    = "  subject: %s\n"
	lineGroup      = "  %d %q optional=%t: %s\n"
	textSeparator  = " | "
	flagNonEmpty   = "non-empty"
	flagNonFalsy   = "non-falsy"
	flagNumeric    = "numeric"
	flagNull       = "null"
	flagNone       = "string"
	flagJoin       = ","
	quoted         = "%q"
)

func TestParse(t *testing.T) {
	f, err := os.Open(patternsFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b strings.Builder
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		pattern := lines.Text()
		fmt.Fprintf(&b, linePattern, pattern)
		p, err := pcre.Parse(pattern)
		if err != nil {
			fmt.Fprintf(&b, lineError, err)
			continue
		}
		fmt.Fprintf(&b, lineSubject, describe([]pcre.Text{p.Subject}))
		for i, g := range p.Groups {
			fmt.Fprintf(&b, lineGroup, g.Index, g.Name, p.Optional(i), describe(g.Texts))
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	golden.Check(t, patternsGolden, b.String())
}

func describe(texts []pcre.Text) string {
	parts := make([]string, 0, len(texts))
	for _, text := range texts {
		switch {
		case text.Null:
			parts = append(parts, flagNull)
		case text.Constant:
			for _, l := range text.Literals {
				parts = append(parts, fmt.Sprintf(quoted, l))
			}
		default:
			var flags []string
			if text.NonEmpty {
				flags = append(flags, flagNonEmpty)
			}
			if text.NonFalsy {
				flags = append(flags, flagNonFalsy)
			}
			if text.Numeric {
				flags = append(flags, flagNumeric)
			}
			if len(flags) == 0 {
				flags = append(flags, flagNone)
			}
			parts = append(parts, strings.Join(flags, flagJoin))
		}
	}
	return strings.Join(parts, textSeparator)
}
