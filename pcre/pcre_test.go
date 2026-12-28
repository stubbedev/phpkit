package pcre_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/pcre"
)

const (
	patternsFile   = "testdata/patterns.txt"
	patternsGolden = "testdata/patterns.golden"
	checksFile     = "testdata/checks.txt"
	checksGolden   = "testdata/checks.golden"
	runawaysFile   = "testdata/exponential.txt"
	runawaysGolden = "testdata/exponential.golden"
	lineRunaway    = "  exponential: %q . str_repeat(%q, %d) . %q\n"
	lineNoRunaway  = "  no such input found\n"
	giveUpScript   = "testdata/giveup.php"
	errAskingPHP   = "matching the inputs with %v: %v"
	errMatched     = "PHP does not give up:\n%s"
	linePattern    = "%s\n"
	lineValid      = "  valid\n"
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
	forEachPattern(t, patternsFile, patternsGolden, func(b *strings.Builder, pattern string) {
		p, err := pcre.Parse(pattern)
		if err != nil {
			fmt.Fprintf(b, lineError, err)
			return
		}
		fmt.Fprintf(b, lineSubject, describe([]pcre.Text{p.Subject}))
		for i, g := range p.Groups {
			fmt.Fprintf(b, lineGroup, g.Index, g.Name, p.Optional(i), describe(g.Texts))
		}
	})
}

func TestCheck(t *testing.T) {
	forEachPattern(t, checksFile, checksGolden, func(b *strings.Builder, pattern string) {
		if err := pcre.Check(pattern); err != nil {
			fmt.Fprintf(b, lineError, err)
			return
		}
		b.WriteString(lineValid)
	})
}

func TestExponential(t *testing.T) {
	forEachPattern(t, runawaysFile, runawaysGolden, func(b *strings.Builder, pattern string) {
		r, ok := pcre.Exponential(pattern)
		if !ok {
			b.WriteString(lineNoRunaway)
			return
		}
		fmt.Fprintf(b, lineRunaway, r.Start, r.Repeated, r.Times, r.End)
	})
}

// TestPHPGivesUp matches each input that Exponential builds.
func TestPHPGivesUp(t *testing.T) {
	php := phpref.ImagePHP(t)
	type match struct {
		Pattern, Input string
		JIT            bool
	}
	var matches []match
	eachLine(t, runawaysFile, func(pattern string) {
		if r, ok := pcre.Exponential(pattern); ok {
			matches = append(matches, match{pattern, r.Input(), true}, match{pattern, r.Input(), false})
		}
	})
	asked, err := json.Marshal(matches)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(php.Command[0], append(slices.Clone(php.Command[1:]), giveUpScript)...)
	cmd.Stdin = bytes.NewReader(asked)
	matched, err := cmd.Output()
	if err != nil {
		t.Fatalf(errAskingPHP, php.Command, err)
	}
	if len(matched) > 0 {
		t.Errorf(errMatched, matched)
	}
}

func forEachPattern(t *testing.T, input, want string, write func(b *strings.Builder, pattern string)) {
	t.Helper()
	var b strings.Builder
	eachLine(t, input, func(pattern string) {
		fmt.Fprintf(&b, linePattern, pattern)
		write(&b, pattern)
	})
	golden.Check(t, want, b.String())
}

func eachLine(t *testing.T, input string, use func(pattern string)) {
	t.Helper()
	f, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		use(lines.Text())
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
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
