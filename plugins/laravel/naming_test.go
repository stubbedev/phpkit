package laravel_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	findingApp     = "testdata/finding"
	findingGolden  = "testdata/finding.txt"
	namedApp       = "testdata/named"
	namedGolden    = "testdata/named.txt"
	routesFile     = "routes/web.php"
	oldRoute       = "'about'"
	newRoute       = "'imprint'"
	composedApp    = "testdata/routed"
	composedNames  = "testdata/routed.txt"
	composedIssues = "testdata/routed_findings.txt"
	errNoName      = "no route %s in %+v"
)

func TestNames(t *testing.T) { namingtest.Check(t, namedApp, namedGolden, laravel.Plugin()) }

func TestNamesFollowTheFiles(t *testing.T) {
	dir, s := namingtest.Open(t, namedApp, laravel.Plugin())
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

// TestMissingViews has what is reported where the views are in other places than those of Laravel.
func TestMissingViews(t *testing.T) {
	namingtest.CheckIssues(t, findingApp, token.TextSourceExtension, findingGolden, laravel.Plugin())
}

// TestComposedNames has names that more than one file makes, those of constants and of packages.
func TestComposedNames(t *testing.T) {
	namingtest.Check(t, composedApp, composedNames, laravel.Plugin())
}

func TestUnknownNames(t *testing.T) {
	namingtest.CheckIssues(t, composedApp, token.TextSourceExtension, composedIssues, laravel.Plugin())
}
