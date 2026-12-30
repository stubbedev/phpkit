package laravel_test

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
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	namedApp     = "testdata/named"
	namedGolden  = "testdata/named.txt"
	routesFile   = "routes/web.php"
	oldRoute     = "'about'"
	newRoute     = "'imprint'"
	errNotGiven  = "%+v is given, and NamesGivenAt gives %+v, %v"
	phpExtension = ".php"
	vendorDir    = "framework"
	errNoName    = "no route %s in %+v"
	lineName     = "%s %q: %s %q\n"
	lineNameUse  = "\tused %s:%d %q\n"
	errNoNameAt  = "%s %q is used at %d of %s, and NameAt gives %+v, %v"
)

func openNamed(t *testing.T) (dir string, s *session.Session) {
	t.Helper()
	dir, err := filepath.Abs(namedApp)
	if err != nil {
		t.Fatal(err)
	}
	s, err = session.Open(project.Root{Host: composertest.Host(t, hostfs.OS()), Dir: dir, Version: token.Latest}, analyzer.Configure(analyzer.DefaultLevel), laravel.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	return dir, s
}

func TestNames(t *testing.T) {
	dir, s := openNamed(t)
	slashed := func(path string) string {
		return filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator)))
	}
	var out strings.Builder
	for kind := naming.Config; kind <= naming.Environment; kind++ {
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
			if strings.HasSuffix(name.Path, phpExtension) && src != token.TextNone && !strings.Contains(name.Path, vendorDir) {
				if given, err := s.NamesGivenAt(name.Path, name.Span.Start); err != nil || !slices.Contains(given, name) {
					t.Errorf(errNotGiven, name, given, err)
				}
			}
			fmt.Fprintf(&out, lineName, kind, name.Text, slashed(name.Path), src)
			if i+1 < len(names) && names[i+1].Text == name.Text {
				continue
			}
			uses, err := s.NameUses(t.Context(), kind, name.Text)
			if err != nil {
				t.Fatal(err)
			}
			for _, use := range uses {
				read, err := s.Source(use.Path)
				if err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(&out, lineNameUse, slashed(use.Path), 1+strings.Count(read[:use.Span.Start], token.TextNewline), use.Span.Text(read))
				at := use.Span.Start + 1
				if found, ok, err := s.NameAt(use.Path, at); err != nil || !ok || found != (session.NameUse{Kind: kind, Text: name.Text, Written: name.Text[:1], Span: use.Span}) {
					t.Errorf(errNoNameAt, kind, name.Text, at, use.Path, found, ok)
				}
			}
		}
	}
	golden.Check(t, namedGolden, out.String())
}

func TestNamesFollowTheFiles(t *testing.T) {
	dir, s := openNamed(t)
	path := filepath.Join(dir, filepath.FromSlash(routesFile))
	src, err := s.Source(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{oldRoute, newRoute} {
		if _, err := s.Set(path, strings.Replace(src, oldRoute, name, 1)); err != nil {
			t.Fatal(err)
		}
		found, err := s.Names(naming.Route)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(found, func(n session.Name) bool { return n.Text == strings.Trim(name, token.TextQuotes) }) {
			t.Errorf(errNoName, name, found)
		}
	}
}
