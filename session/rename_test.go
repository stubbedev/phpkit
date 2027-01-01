package session_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	renamedTo      = "RenamedInATest"
	renamesProject = "testdata/renames"
	renamesAsked   = "testdata/renames/asked.txt"
	renamesGolden  = "testdata/renames.txt"
	errRenamed     = "renaming %v: %v"
	errRenamedBack = "%v renamed there and back in %s is\n%s"
	errRenamedElse = "with %v renamed the project has\n%s\nnot\n%s"
	wordSeparator  = " "
	lineRenamed    = "%s as %s: %v"
	lineUnsure     = "\t%s:%d %s %s"
	lineMoved      = "\tmoves %s to %s"
	lineEdited     = "\t%s:%d writes over %s"
	lineIssueAt    = "%s:%d %s"
)

// variableSymbols gives the variables of a project.
func variableSymbols(t *testing.T, s *session.Session) (found []session.Symbol) {
	t.Helper()
	known := map[session.Symbol]bool{}
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			if n.Kind() != ast.KindVariable {
				return true
			}
			at, err := s.SymbolsAt(path, n.Span().End-1)
			if err != nil {
				t.Fatal(err)
			}
			for _, of := range at {
				if of.Kind == session.SymbolVariable && !known[of] {
					known[of] = true
					found = append(found, of)
				}
			}
			return true
		})
	}
	return found
}

// textsOf gives the sources of a project by their path.
func textsOf(t *testing.T, s *session.Session) map[string]string {
	t.Helper()
	texts := map[string]string{}
	for _, path := range s.Files() {
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		texts[path] = seen.Src
	}
	return texts
}

// rulesFound gives the place and rule of all issues.
func rulesFound(t *testing.T, s *session.Session) string {
	t.Helper()
	var all []string
	if err := session.Check(t.Context(), s, func(path, src string, issues []analyzer.Issue) (lines []string) {
		at := ast.NewLines(src)
		for _, issue := range issues {
			line, _ := at.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssueAt, filepath.Base(path), line, issue.Code))
		}
		return lines
	}, func(_ string, lines []string) { all = append(all, lines...) }); err != nil {
		t.Fatal(err)
	}
	slices.Sort(all)
	return strings.Join(all, token.TextNewline)
}

// withTexts gives files other sources and returns those of all files.
func withTexts(t *testing.T, s *session.Session, texts, set map[string]string) map[string]string {
	t.Helper()
	var sources []plugins.Source
	for _, path := range slices.Sorted(maps.Keys(set)) {
		sources = append(sources, plugins.Source{Path: path, Src: set[path]})
	}
	if _, err := s.Update(sources, nil); err != nil {
		t.Fatal(err)
	}
	after := maps.Clone(texts)
	maps.Copy(after, set)
	return after
}

func changedTexts(t *testing.T, texts map[string]string, edits map[string]ast.TextEdits) map[string]string {
	t.Helper()
	set := map[string]string{}
	for path, all := range edits {
		src, err := all.Apply(texts[path])
		if err != nil {
			t.Fatal(err)
		}
		set[path] = src
	}
	return set
}

// movedTo gives the offset that a name has once the edits are made.
func movedTo(at session.Location, edits map[string]ast.TextEdits) uint32 {
	offset := at.Span.Start
	for _, edit := range edits[at.Path] {
		if edit.Span.Start < at.Span.Start {
			offset += uint32(len(edit.Text)) - (edit.Span.End - edit.Span.Start)
		}
	}
	return offset
}

// TestRenamedThereAndBack gives everything a project declares another name and then its own: the
// analysis finds the same in between, and the sources are what they were at the end.
func TestRenamedThereAndBack(t *testing.T) {
	t.Parallel()
	for _, project := range [...]string{referencesProject, variablesProject, graphProject, effectsProject, throwsProject, untyped, getters} {
		t.Run(filepath.Base(project), func(t *testing.T) {
			t.Parallel()
			_, s := openAt(t, project, analyzer.Configure(analyzer.DefaultLevel))
			texts, found := textsOf(t, s), rulesFound(t, s)
			for _, of := range append(declaredSymbols(t, s), variableSymbols(t, s)...) {
				there, err := s.Rename(t.Context(), session.SearchEvery, renamedTo, of)
				if errors.Is(err, session.ErrNotOurs) || errors.Is(err, session.ErrNoName) && strings.HasPrefix(of.Name, token.TextMagicPrefix) {
					continue
				}
				if err != nil {
					t.Errorf(errRenamed, of, err)
					continue
				}
				declared, ok := s.Declaration(of)
				if !ok {
					continue
				}
				after := withTexts(t, s, texts, changedTexts(t, texts, there.Edits))
				if between := rulesFound(t, s); len(there.Unsure) == 0 && between != found {
					t.Errorf(errRenamedElse, of, between, found)
				}
				again, err := s.SymbolsAt(declared.Path, movedTo(declared, there.Edits))
				if err != nil {
					t.Fatal(err)
				}
				back, err := s.Rename(t.Context(), session.SearchEvery, lexer.LastSegment(of.Name), again...)
				if len(there.Unsure) > 0 && errors.Is(err, session.ErrNameTaken) {
					withTexts(t, s, texts, texts)
					continue
				}
				if err != nil {
					t.Errorf(errRenamed, of, err)
				}
				for path, src := range withTexts(t, s, after, changedTexts(t, after, back.Edits)) {
					if !strings.EqualFold(src, texts[path]) {
						t.Errorf(errRenamedBack, of, path, src)
					}
				}
				withTexts(t, s, texts, texts)
			}
		})
	}
}

// TestRename names some symbols anew: each line of asked.txt has a file, the text that ends with
// the symbol and the new name.
func TestRename(t *testing.T) {
	root, s := openAt(t, renamesProject, analyzer.Configure(analyzer.DefaultLevel))
	texts := textsOf(t, s)
	data, err := os.ReadFile(renamesAsked)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	place := func(path string, at uint32) (string, int) {
		line, _ := ast.NewLines(texts[path]).Position(at)
		return codextest.Rel(t, root.Dir, path), line + 1
	}
	for asked := range strings.Lines(string(data)) {
		words := strings.Fields(asked)
		path := filepath.Join(root.Dir, filepath.FromSlash(words[0]))
		text, to := strings.Join(words[1:len(words)-1], wordSeparator), words[len(words)-1]
		at := strings.Index(texts[path], text)
		if at < 0 {
			t.Fatal(asked)
		}
		of, err := s.SymbolsAt(path, uint32(at+len(text)-1))
		if err != nil {
			t.Fatal(err)
		}
		done, err := s.Rename(t.Context(), session.SearchEvery, to, of...)
		lines = append(lines, fmt.Sprintf(lineRenamed, text, to, err))
		for _, path := range slices.Sorted(maps.Keys(done.Edits)) {
			for _, edit := range done.Edits[path] {
				name, line := place(path, edit.Span.Start)
				lines = append(lines, fmt.Sprintf(lineEdited, name, line, edit.Span.Text(texts[path])))
			}
		}
		for from, to := range done.Moves {
			lines = append(lines, fmt.Sprintf(lineMoved, codextest.Rel(t, root.Dir, from), codextest.Rel(t, root.Dir, to)))
		}
		for _, r := range done.Unsure {
			name, line := place(r.Path, r.Span.Start)
			lines = append(lines, fmt.Sprintf(lineUnsure, name, line, r.Kind, r.Span.Text(texts[r.Path])))
		}
	}
	golden.Check(t, renamesGolden, fromRoot(strings.Join(lines, token.TextNewline), root, s))
}
