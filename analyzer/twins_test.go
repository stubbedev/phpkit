package analyzer_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	twinsProject        = "twins"
	twinsTrait          = "serves.php"
	twinsKnown          = "Twins\\Sixth"
	standInProject      = "standins"
	standInTrait        = "behaves.php"
	standInReaches      = "reaches.php"
	standInKnown        = "StandIns\\Lima"
	twinsMagic          = "magicLabel"
	twinsHinted         = "hinted"
	lineTwinNode        = "%d %s ~ %s %t %t %v %s %v %v"
	lineTwinIssue       = "%v %s %s"
	errTwinsDiffer      = "%s: sharing gives\n%s\nand analysing each twin\n%s"
	errUnaskedByStandIn = "%s: sharing does not note the ask %d"
	errNoneShared       = "sharing made %d types and analysing each twin %d"
)

// knowing answers for one class what it answers for no other.
type knowing struct{ class string }

func (k knowing) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if x.Name != twinsMagic {
		return analyzer.ResolvedMethod{}, false
	}
	gives := dst.String(0)
	if x.Class.Name() == k.class {
		gives = dst.Int()
	}
	return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.AnyCallable, Signature: true, Return: gives})}, true
}

func (k knowing) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	return dst.String(0), x.Name == twinsHinted && x.Class.Name() != k.class
}

func (k knowing) extensions() [2]analyzer.Extensions {
	return [...]analyzer.Extensions{{}, {Methods: []analyzer.MethodsExtension{k}, Properties: []analyzer.PropertiesExtension{k}}}
}

func twinsConfig(extend analyzer.Extensions) analyzer.Config {
	cfg := analyzer.Configure(analyzer.MaxLevel)
	cfg.EnablePsalmRules()
	cfg.EnableStrictRules()
	cfg.EnableProofRules()
	cfg.Extenders = []analyzer.Extender{func(*codex.Codebase) analyzer.Extensions { return extend }}
	return cfg
}

func twinIssueLines(r analyzer.Result) []string {
	var lines []string
	for _, i := range r.Issues() {
		lines = append(lines, fmt.Sprintf(lineTwinIssue, i.Span, i.Code, i.Message()))
	}
	return lines
}

func twinLines(r analyzer.Result, tree *ast.File) []string {
	var lines []string
	for id := range tree.NumNodes() {
		n := ast.NodeID(id)
		vars, _ := r.Variables(n)
		paths, _ := r.Paths(n)
		lines = append(lines, fmt.Sprintf(lineTwinNode, id, r.TypeOf(n), r.NativeTypeOf(n), r.Enforced(n), r.OffsetExists(n), r.Uses(n), fmt.Sprint(r.Throws(n)), vars, paths))
	}
	return append(lines, twinIssueLines(r)...)
}

func TestTwinsShareWhatEachIsGiven(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, twinsProject))
	at := slices.IndexFunc(files, func(f codextest.File) bool { return codextest.Base(f) == twinsTrait })
	for _, extend := range (knowing{twinsKnown}).extensions() {
		cfg := twinsConfig(extend)
		cfg.Load = codextest.Loader(t, files)
		sharing, each := analyzer.New(cb, cfg), analyzer.New(cb, cfg)
		each.AnalyseEachTwin()
		got := twinLines(sharing.Inspect(files[at].Input(), types.NewArena()), files[at].Tree)
		want := twinLines(each.Inspect(files[at].Input(), types.NewArena()), files[at].Tree)
		for i := range want {
			if got[i] != want[i] {
				t.Errorf(errTwinsDiffer, twinsTrait, got[i], want[i])
			}
		}
		if sharing.TypesMade() >= each.TypesMade() {
			t.Errorf(errNoneShared, sharing.TypesMade(), each.TypesMade())
		}
	}
}

// standIns analyses the trait of a project with stand-ins and for each user.
func standIns(t *testing.T, project, trait string, extend analyzer.Extensions) (sharing, each *analyzer.Analyzer, got, want *codex.Asks) {
	t.Helper()
	cb, files := codextest.Load(t, filepath.Join(testdata, project))
	f := files[slices.IndexFunc(files, func(f codextest.File) bool { return codextest.Base(f) == trait })]
	cfg := twinsConfig(extend)
	cfg.Load, cfg.Asked = codextest.Loader(t, files), func(analyzer.Asked) {}
	sharing, each = analyzer.New(cb, cfg), analyzer.New(cb, cfg)
	each.AnalyseEachTwin()
	got, want = codex.NewAsks(), codex.NewAsks()
	shared, whole := f.Input(), f.Input()
	shared.Asks, whole.Asks = analyzer.FileAsks{got, got}, analyzer.FileAsks{want, want}
	given, wanted := twinIssueLines(sharing.File(shared)), twinIssueLines(each.File(whole))
	if !slices.Equal(given, wanted) {
		t.Errorf(errTwinsDiffer, trait, strings.Join(given, token.TextNewline), strings.Join(wanted, token.TextNewline))
	}
	return sharing, each, got, want
}

func TestStandInsGiveWhatEachUserIsGiven(t *testing.T) {
	for _, in := range [...]struct{ project, trait, known string }{{twinsProject, twinsTrait, twinsKnown}, {standInProject, standInTrait, standInKnown}} {
		for _, extend := range (knowing{in.known}).extensions() {
			sharing, each, _, _ := standIns(t, in.project, in.trait, extend)
			if sharing.TypesMade() >= each.TypesMade() {
				t.Errorf(errNoneShared, sharing.TypesMade(), each.TypesMade())
			}
		}
	}
}

// TestStandInsRestOnWhatEachUserIsAsked has the file of a trait analysed again when what a user is
// asked is another, also where others stood in for it.
func TestStandInsRestOnWhatEachUserIsAsked(t *testing.T) {
	for _, trait := range [...]string{standInTrait, standInReaches} {
		_, _, got, want := standIns(t, standInProject, trait, analyzer.Extensions{})
		for _, asked := range want.Own() {
			if _, told := slices.BinarySearch(got.Own(), asked); !told {
				t.Errorf(errUnaskedByStandIn, trait, asked)
			}
		}
	}
}
