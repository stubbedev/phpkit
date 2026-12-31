package twig_test

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/callingtest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	app           = "testdata/app"
	namesGolden   = "testdata/names.txt"
	issuesGolden  = "testdata/issues.txt"
	askedInput    = "testdata/asked.txt"
	askedGolden   = "testdata/answers.txt"
	askedFile     = "templates/shop/show.html.twig"
	renamedGolden = "testdata/renamed.txt"
	callsGolden   = "testdata/calls.txt"
	askedMark     = "<|>"
	renamedText   = "order.number"
	renamedAt     = "number"
	renamedTo     = "code"
	lineAsked     = "%s"
	lineOffered   = "\t%s %s%s, written %q, called %t: %s\n"
	lineRenamed   = "%s: %s\n"
	mostOffered   = 12

	namedInput    = "testdata/named.txt"
	namedGolden   = "testdata/meant.txt"
	namedFile     = "templates/named/page.html.twig"
	lineNamed     = "\t%s %q, written %q\n"
	lineMeant     = "\tis at %s %q\n"
	lineCandidate = "\t\t%s\n"
	renamesInput  = "testdata/renames.txt"
	renamesGolden = "testdata/renames.golden.txt"
	renamesSplit  = " -> "
	spaced        = " "
	lineRefused   = "\t%v\n"
)

func TestCalls(t *testing.T) { callingtest.Check(t, app, callsGolden, twig.Plugin()) }

func TestNames(t *testing.T) { namingtest.Check(t, app, namesGolden, twig.Plugin()) }

// TestIssues has what is reported of each template of an application.
func TestIssues(t *testing.T) {
	namingtest.CheckIssues(t, app, syntax.Extension, issuesGolden, twig.Plugin())
}

// TestCompletions has what each line of a file completes where its mark is, and at most the first ones.
func TestCompletions(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	path := filepath.Join(dir, filepath.FromSlash(askedFile))
	asked, err := os.ReadFile(askedInput)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for line := range strings.Lines(string(asked)) {
		before, after, _ := strings.Cut(line, askedMark)
		if _, err := s.Set(path, before+after); err != nil {
			t.Fatal(err)
		}
		typed := len(before)
		for typed > 0 && lexer.IsLabelChar(before[typed-1]) {
			typed--
		}
		found, err := s.CompletionsAt(path, uint32(len(before)), before[typed:])
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineAsked, line)
		for _, c := range found[:min(len(found), mostOffered)] {
			class := c.Symbol.Class
			if class != token.TextNone {
				class += token.TextDoubleColon
			}
			fmt.Fprintf(&out, lineOffered, c.Symbol.Kind, class, c.Symbol.Name, c.Text, c.Call, c.Type)
		}
	}
	golden.Check(t, askedGolden, out.String())
}

// TestNamed has what each line of a file names where its mark is, where that is given, and what else could
// stand there.
func TestNamed(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	path := filepath.Join(dir, filepath.FromSlash(namedFile))
	asked, err := os.ReadFile(namedInput)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for line := range strings.Lines(string(asked)) {
		before, after, _ := strings.Cut(line, askedMark)
		if _, err := s.Set(path, before+after); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineAsked, line)
		use, ok, err := s.NameAt(path, uint32(len(before)))
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			continue
		}
		fmt.Fprintf(&out, lineNamed, use.Kind, use.Text, use.Written)
		all, err := s.NamesFor(path, use)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range all {
			if name.Text == use.Text {
				src, err := s.Source(name.Path)
				if err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(&out, lineMeant, below(dir, name.Path), name.Span.Text(src))
			}
		}
		for _, name := range all {
			fmt.Fprintf(&out, lineCandidate, name.Text)
		}
	}
	golden.Check(t, namedGolden, out.String())
}

func below(dir, path string) string {
	return filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator)))
}

// TestRenaming renames a method where a template reads it without its prefix.
func TestRenaming(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	golden.Check(t, renamedGolden, renamed(t, dir, s, askedFile, renamedText, len(renamedText)-len(renamedAt), renamedTo))
}

// TestRenamingNames renames what the marks in the lines of a file stand at, each a part of a template.
func TestRenamingNames(t *testing.T) {
	dir, s := namingtest.Open(t, app, twig.Plugin())
	asked, err := os.ReadFile(renamesInput)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for line := range strings.Lines(string(asked)) {
		where, to, _ := strings.Cut(strings.TrimSpace(line), renamesSplit)
		file, text, _ := strings.Cut(where, spaced)
		before, after, _ := strings.Cut(text, askedMark)
		fmt.Fprintf(&out, lineAsked, line)
		out.WriteString(renamed(t, dir, s, file, before+after, len(before), to))
	}
	golden.Check(t, renamesGolden, out.String())
}

// renamed gives the lines that change if the name in a text of a file gets another one.
func renamed(t *testing.T, dir string, s *session.Session, file, text string, at int, to string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(file))
	src, err := s.Source(path)
	if err != nil {
		t.Fatal(err)
	}
	renaming, err := s.RenameAt(context.Background(), session.SearchNaming, path, uint32(strings.Index(src, text)+at), to)
	if err != nil {
		return filepath.ToSlash(strings.ReplaceAll(fmt.Sprintf(lineRefused, err), dir+string(filepath.Separator), token.TextNone))
	}
	var out strings.Builder
	for _, path := range slices.Sorted(maps.Keys(renaming.Edits)) {
		was, err := s.Source(path)
		if err != nil {
			t.Fatal(err)
		}
		is, err := renaming.Edits[path].Apply(was)
		if err != nil {
			t.Fatal(err)
		}
		before := slices.Collect(strings.Lines(was))
		for i, line := range slices.Collect(strings.Lines(is)) {
			if line != before[i] {
				fmt.Fprintf(&out, lineRenamed, below(dir, path), strings.TrimSpace(line))
			}
		}
	}
	return out.String()
}
