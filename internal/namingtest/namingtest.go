// Package namingtest checks the names that a plugin finds in a project.
package namingtest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/composertest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	errNotGiven = "%+v is given, and NamesGivenAt gives %+v, %v"
	lineName    = "%s %q: %s %q\n"
	lineNameUse = "\tused %s:%d %q\n"
	withinMark  = " in "
	lineFile    = "%s\n"
	lineProblem = "\t%d: syntax: %s\n"
	lineIssue   = "\t%d: %s %q\n"
	errNoNameAt = "%s %q is used at %d of %s, and NameAt gives %+v, %v"
)

// Open opens a project with some plugins.
func Open(t *testing.T, app string, with ...plugins.Plugin) (dir string, s *session.Session) {
	t.Helper()
	return OpenAs(t, app, analyzer.Configure(analyzer.DefaultLevel), with...)
}

// OpenAs opens a project with a configuration of the analyzer.
func OpenAs(t *testing.T, app string, cfg analyzer.Config, with ...plugins.Plugin) (dir string, s *session.Session) {
	t.Helper()
	dir, err := filepath.Abs(app)
	if err != nil {
		t.Fatal(err)
	}
	s, err = session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, cfg, with...)
	if err != nil {
		t.Fatal(err)
	}
	return dir, s
}

// Check compares the names of a project and their uses with a golden file, and asks for each at
// its place.
func Check(t *testing.T, app, goldenFile string, with ...plugins.Plugin) {
	t.Helper()
	dir, s := Open(t, app, with...)
	analysed := s.Files()
	slashed := func(path string) string {
		return filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator)))
	}
	var out strings.Builder
	for kind := range naming.NumKinds {
		names, err := s.Names(kind)
		if err != nil {
			t.Fatal(err)
		}
		for i, name := range names {
			src := token.TextNone
			if name.Span != (ast.Span{}) {
				read, err := hostfs.ReadString(hostfs.OS(), name.Path)
				if err != nil {
					t.Fatal(err)
				}
				src = name.Span.Text(read)
			}
			if src != token.TextNone && slices.Contains(analysed, name.Path) {
				if given, err := s.NamesGivenAt(name.Path, name.Span.Start); err != nil || !slices.Contains(given, name) {
					t.Errorf(errNotGiven, name, given, err)
				}
			}
			text := name.Text
			if name.Within != token.TextNone && name.Within != name.Path {
				text += withinMark + slashed(name.Within)
			}
			fmt.Fprintf(&out, lineName, kind, text, slashed(name.Path), src)
			if i+1 < len(names) && names[i+1].NameKey == name.NameKey {
				continue
			}
			uses, err := s.NameUses(t.Context(), name.NameKey)
			if err != nil {
				t.Fatal(err)
			}
			for _, use := range uses {
				read, err := s.Source(use.Path)
				if err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(&out, lineNameUse, slashed(use.Path), 1+strings.Count(read[:use.Span.Start], token.TextNewline), use.Span.Text(read))
				at, text := use.Span.Start+1, use.Span.Text(read)
				found, ok, err := s.NameAt(use.Path, at)
				want := session.NameUse{NameKey: name.NameKey, Above: found.Above, Written: text[:1], Span: use.Span}
				if err != nil || !ok || found != want || !strings.HasPrefix(name.Text, found.Above) {
					t.Errorf(errNoNameAt, kind, name.Text, at, use.Path, found, ok)
				}
			}
		}
	}
	golden.Check(t, goldenFile, out.String())
}

// CheckIssues compares what is reported of the files of a project that have an extension with a golden file.
func CheckIssues(t *testing.T, app, extension, goldenFile string, with ...plugins.Plugin) {
	t.Helper()
	dir, s := Open(t, app, with...)
	var out strings.Builder
	for _, path := range s.Files() {
		if !strings.HasSuffix(path, extension) {
			continue
		}
		seen, err := s.Inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, lineFile, filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator))))
		line := func(at uint32) int { return 1 + strings.Count(seen.Src[:at], token.TextNewline) }
		for _, e := range seen.Tree.Errors {
			fmt.Fprintf(&out, lineProblem, line(e.Start), e.Message)
		}
		for _, issue := range seen.Issues() {
			fmt.Fprintf(&out, lineIssue, line(issue.Span.Start), issue.Message(), issue.Span.Text(seen.Src))
		}
	}
	golden.Check(t, goldenFile, out.String())
}
