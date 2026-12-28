package analyzer_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	twinsProject   = "twins"
	twinsTrait     = "serves.php"
	twinsKnown     = "Twins\\Sixth"
	twinsMagic     = "magicLabel"
	twinsHinted    = "hinted"
	lineTwinNode   = "%d %s ~ %s %t %t %t %v %s %v %v"
	lineTwinIssue  = "%v %s %s"
	errTwinsDiffer = "%s: sharing gives\n%s\nand analysing each twin\n%s"
	errNoneShared  = "sharing made %d types and analysing each twin %d"
)

// knowing answers for one class what it answers for no other.
type knowing struct{}

func (knowing) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Name != twinsMagic {
		return analyzer.ResolvedMethod{}, false
	}
	gives := dst.String(0)
	if x.Class.Name() == twinsKnown {
		gives = dst.Int()
	}
	return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.AnyCallable, Signature: true, Return: gives})}, true
}

func (knowing) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	return dst.String(0), x.Name == twinsHinted && x.Class.Name() != twinsKnown
}

func twinLines(r analyzer.Result, tree *ast.File) []string {
	var lines []string
	for id := range tree.NumNodes() {
		n := ast.NodeID(id)
		vars, _ := r.Variables(n)
		paths, _ := r.Paths(n)
		lines = append(lines, fmt.Sprintf(lineTwinNode, id, r.TypeOf(n), r.NativeTypeOf(n), r.Enforced(n), r.OffsetExists(n), r.Refused(n), r.Uses(n), fmt.Sprint(r.Throws(n)), vars, paths))
	}
	for _, i := range r.Issues() {
		lines = append(lines, fmt.Sprintf(lineTwinIssue, i.Span, i.Code, i.Message()))
	}
	return lines
}

func TestTwinsShareWhatEachIsGiven(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, twinsProject))
	at := slices.IndexFunc(files, func(f codextest.File) bool { return codextest.Base(f) == twinsTrait })
	for _, extend := range [...]analyzer.Extensions{{}, {Methods: []analyzer.MethodsExtension{knowing{}}, Properties: []analyzer.PropertiesExtension{knowing{}}}} {
		cfg := analyzer.Configure(analyzer.MaxLevel)
		cfg.EnablePsalmRules()
		cfg.EnableStrictRules()
		cfg.EnableProofRules()
		cfg.Load = codextest.Loader(t, files)
		cfg.Extenders = []analyzer.Extender{func() analyzer.Extensions { return extend }}
		sharing, each := analyzer.New(cb, cfg), analyzer.New(cb, cfg)
		each.AnalyseEachTwin()
		got := twinLines(sharing.Inspect(files[at].Input(), types.NewArena()), files[at].Tree)
		want := twinLines(each.Inspect(files[at].Input(), types.NewArena()), files[at].Tree)
		for i := range want {
			if got[i] != want[i] {
				t.Errorf(errTwinsDiffer, twinsTrait, got[i], want[i])
			}
		}
		if g, w := collectedLines(t, sharing, files), collectedLines(t, each, files); g != w {
			t.Errorf(errTwinsDiffer, twinsTrait, g, w)
		}
		if sharing.TypesMade() >= each.TypesMade() {
			t.Errorf(errNoneShared, sharing.TypesMade(), each.TypesMade())
		}
	}
}

func collectedLines(tb testing.TB, a *analyzer.Analyzer, files []codextest.File) string {
	tb.Helper()
	var lines []string
	for _, f := range files {
		lines = appendIssues(tb, lines, f, a.Collected(f.Scan))
	}
	return strings.Join(lines, token.TextNewline)
}
