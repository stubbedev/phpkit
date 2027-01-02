package laravel_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/branches/ruledout"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/namingtest"
	"github.com/stubbedev/phpkit/plugins/laravel"
)

const (
	holdingsApp    = "testdata/holdings"
	replacedApp    = "testdata/holdings_replaced"
	forwardedApp   = "testdata/forwarded"
	unforwardedApp = "testdata/forwarded_replaced"
	groupedApp     = "testdata/grouped"
	changedApp     = "testdata/grouped_changed"
	heardApp       = "testdata/grouped_heard"
	rowsApp        = "testdata/rows"
	relatedApp     = "testdata/rows_related"
	holdingsFile   = "app/Digest.php"
	casesSuffix    = ".cases"
	foreachValue   = " as $%s)"
	foreachKeyword = "foreach ("
	neverProven    = "-"
	errEntered     = "the loop over $%s always runs: %s, want %s"
	errNoLoop      = "there is no loop over $%s"
)

func TestALoopOverACollectionWithItemsRuns(t *testing.T) {
	for _, app := range []string{holdingsApp, replacedApp, forwardedApp, unforwardedApp, groupedApp, changedApp, heardApp, rowsApp, relatedApp} {
		t.Run(filepath.Base(app), func(t *testing.T) { checkEntered(t, app) })
	}
}

func checkEntered(t *testing.T, app string) {
	t.Helper()
	dir, s := namingtest.Open(t, app, laravel.Plugin())
	seen, err := s.InspectProving(filepath.Join(dir, filepath.FromSlash(holdingsFile)))
	if err != nil {
		t.Fatal(err)
	}
	found := branches.Find(seen.Tree, seen.Src)
	entered := map[int]string{}
	for _, one := range ruledout.Find(found, seen.Tree, seen.Result) {
		if o := found.Outcomes[one.Outcome]; o.Kind == branches.LoopZero {
			entered[int(o.Span.Start)] = one.Grounds.String()
		}
	}
	for _, c := range casefile.Fixed(t, filepath.Base(app)+casesSuffix, 2) {
		end := strings.Index(seen.Src, fmt.Sprintf(foreachValue, c[0]))
		if end < 0 {
			t.Errorf(errNoLoop, c[0])
			continue
		}
		got, ok := entered[strings.LastIndex(seen.Src[:end], foreachKeyword)]
		if !ok {
			got = neverProven
		}
		if got != c[1] {
			t.Errorf(errEntered, c[0], got, c[1])
		}
	}
}
