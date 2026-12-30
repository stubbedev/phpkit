package csfixer

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	casesDir            = "testdata/cases"
	ownCases            = "testdata/own/*.jsonl"
	casesExtension      = ".jsonl"
	caseFile            = "Test.php"
	largestCase         = 1 << 20
	errCase             = "%s:%d: %v"
	errMade             = "%s:%d: with %s\n%s\nbecomes\n%q\nand not\n%q"
	errNoCases          = "%s has no cases"
	cleanNamespaceCases = "testdata/clean_namespace.jsonl"
	autoloadingCases    = "testdata/psr_autoloading.jsonl"
	autoloadedFiles     = "testdata/autoloading"
	classOfTool         = `PhpCsFixer\FixerDefinition\CodeSample`
	errAgain            = "%s:%d: with %s\n%q\nis changed to\n%q"
)

// fixerCase is one that PHP CS Fixer tests its own rule with, as its tests give it.
type fixerCase struct {
	Config   json.RawMessage
	Expected string
	Input    string
	File     string
	Indent   string
	Newline  string
}

// TestCasesOfTool runs the rules where the only class that is declared is the one that the cases name.
func TestCasesOfTool(t *testing.T) {
	style := DefaultStyle()
	style.ClassExists = func(name string) bool { return name == classOfTool }
	for name := range byName {
		if name == ruleCleanNamespace || name == rulePsrAutoloading {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkCases(t, filepath.Join(casesDir, name+casesExtension), name, style)
		})
	}
}

// TestCleanNamespace has the cases of the only rule that PHP CS Fixer applies to nothing but what a PHP
// before 8.0 reads.
func TestCleanNamespace(t *testing.T) {
	style := DefaultStyle()
	style.Version = token.PHP74
	checkCases(t, cleanNamespaceCases, ruleCleanNamespace, style)
}

// TestPsrAutoloading has the cases of the only rule that goes by where a file is on disk.
func TestPsrAutoloading(t *testing.T) {
	cases, err := filepath.Abs(autoloadingCases)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(autoloadedFiles)
	checkCases(t, cases, rulePsrAutoloading, DefaultStyle())
}

// TestOwnCases has what the cases of the tool leave out, and where the rules differ from it on purpose:
// it would change what the code does.
func TestOwnCases(t *testing.T) {
	paths, err := filepath.Glob(ownCases)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		checkCases(t, path, strings.TrimSuffix(filepath.Base(path), casesExtension), DefaultStyle())
	}
}

func checkCases(t *testing.T, path, name string, style Style) {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, largestCase)
	n := 0
	for lines.Scan() {
		n++
		var c fixerCase
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatalf(errCase, path, n, err)
		}
		checkCase(t, path, n, name, style, c)
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Errorf(errNoCases, path)
	}
}

func checkCase(t *testing.T, path string, n int, name string, style Style, c fixerCase) {
	if c.Newline != token.TextNone {
		style.Indent, style.Newline = c.Indent, c.Newline
	}
	formatter, err := New(style, []Rule{{Name: name, Options: c.Config}})
	if err != nil {
		t.Errorf(errCase, path, n, err)
		return
	}
	if c.File == token.TextNone {
		c.File = caseFile
	}
	if c.Input != token.TextNone {
		if got := apply(t, formatter, c.File, c.Input); got != c.Expected {
			t.Errorf(errMade, path, n, c.Config, c.Input, got, c.Expected)
		}
	}
	if got := apply(t, formatter, c.File, c.Expected); got != c.Expected {
		t.Errorf(errAgain, path, n, c.Config, c.Expected, got)
	}
}

// apply runs the only rule of a formatter without a check of the syntax, as the cases have code of
// versions of PHP that no longer parses.
func apply(t *testing.T, f *Formatter, path, src string) string {
	t.Helper()
	of := &file{List: tokens.Lex(src, f.style.Version), Style: f.style, path: path}
	if r := f.fixes[0]; of.Len() > 0 && r.candidate(of.List) {
		if err := attempt(r, of); err != nil {
			t.Error(strings.Join([]string{src, err.Error()}, token.TextNewline))
		}
	}
	return of.Source()
}
