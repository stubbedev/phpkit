package codextest

import (
	"cmp"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	agreeingRules = "agreeing"
	provingRules  = "proving"
	errCrash      = "%s crashes the analyzer: %v\n%s"

	handedObject   = "$that"
	handedCall     = "%s(%s, "
	handedFunction = "\n%s\nfunction %s(%s %s, %s\n"
)

// crashConfigurations take the ways through the analyzer that differ: the rules
// that keep to PHPStan and Psalm, and those that believe only what is proven.
var crashConfigurations = map[string]func(*analyzer.Config){
	agreeingRules: func(cfg *analyzer.Config) {
		cfg.Features |= analyzer.BleedingEdge | analyzer.FeatureInferUndeclared
		cfg.EnableStrictRules()
		cfg.EnablePsalmRules()
	},
	provingRules: func(cfg *analyzer.Config) {
		cfg.EnableProofRules()
		cfg.Features |= analyzer.FeatureInferUndeclared
	},
}

// CrashNothing inspects files, which takes the ways of an analysis and those of what is
// recorded of it, and fails for each that the analyzer does not come back from. It gives those
// with a loop that did not settle.
func CrashNothing(t *testing.T, cb *codex.Codebase, files []File, configure func() analyzer.Config) (unsettled []string) {
	t.Helper()
	for name, enable := range crashConfigurations {
		t.Run(name, func(t *testing.T) {
			cfg := configure()
			enable(&cfg)
			a, arena := analyzer.New(cb, cfg), types.NewArena()
			for _, f := range files {
				arena.Reset()
				earlier := a.Unsettled()
				if !comesBack(t, f, func() { a.Inspect(f.Input(), arena) }) {
					a, arena = analyzer.New(cb, cfg), types.NewArena()
					continue
				}
				if a.Unsettled() > earlier {
					unsettled = append(unsettled, f.Path)
				}
			}
			for _, f := range files {
				comesBack(t, f, func() { a.Collected(f.Scan) })
			}
		})
	}
	return unsettled
}

func comesBack(t *testing.T, f File, run func()) (whole bool) {
	t.Helper()
	defer func() {
		if cause := recover(); cause != nil {
			t.Errorf(errCrash, f.Path, cause, debug.Stack())
		}
	}()
	run()
	return true
}

// Handed gives a source with each method once more, as a function that is handed the object:
// for what bodies do that are in no class, which code with classes has few of. A source with
// an error in its syntax stays as it is.
func Handed(tb testing.TB, src string, version token.Version) string {
	tb.Helper()
	tree, err := parser.Parse(src, version)
	if err != nil {
		return src
	}
	defer closeTree(tb, tree)
	var classes []symbols.ClassDecl
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if c, ok := symbols.ClassDeclOf(n); ok {
			classes = append(classes, c)
		}
		return true
	})
	slices.SortFunc(classes, func(x, y symbols.ClassDecl) int { return cmp.Compare(x.Span.End, y.Span.End) })
	var b strings.Builder
	from := uint32(0)
	for _, c := range classes {
		b.WriteString(src[from:c.Span.End])
		b.WriteString(handedMethods(src, c))
		from = c.Span.End
	}
	b.WriteString(src[from:])
	return b.String()
}

func handedMethods(src string, c symbols.ClassDecl) string {
	this := token.TextVariablePrefix + token.TextThis
	var methods []ast.Method
	var calls []string
	for _, m := range c.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		methods = append(methods, method)
		name := method.Name().Span().Text(src)
		for _, object := range [...]string{this + token.TextObjectOperator, token.TextSelf + token.TextDoubleColon, token.TextStatic + token.TextDoubleColon, token.TextParent + token.TextDoubleColon} {
			calls = append(calls, object+name+token.TextLeftParen, fmt.Sprintf(handedCall, name, handedObject))
		}
	}
	object := c.Name.Span().Text(src)
	if c.Kind == symbols.Trait {
		object = token.TextObject
	}
	var b strings.Builder
	for _, m := range methods {
		name := m.Name().Span()
		_, rest, _ := strings.Cut(src[name.End:m.Span().End], token.TextLeftParen)
		fmt.Fprintf(&b, handedFunction, m.Doc().Text(src), name.Text(src), object, handedObject, rest)
	}
	return strings.NewReplacer(append(calls, this, handedObject)...).Replace(b.String())
}
