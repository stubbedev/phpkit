package consteval_test

import (
	"io/fs"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	runCases     = "run.txt"
	runFile      = "/srv/app/config/app.php"
	linkPath     = "/srv/link"
	linkTarget   = "/srv/target"
	hostName     = "host"
	returnPrefix = "\nreturn "
	returnSuffix = ";"
	errRun       = "%s | %s\n got %s\nwant %s"
	indexCases   = "next_index.txt"
	errIndex     = "%s under index rule %d\n got %s\nwant %s"
)

func testHost() consteval.Host {
	return consteval.Host{
		Realpath: func(path string) (string, error) {
			if path == linkPath {
				return linkTarget, nil
			}
			return token.TextNone, fs.ErrNotExist
		},
		Hostname: func() (string, error) { return hostName, nil },
	}
}

func runOptions(rule consteval.IndexRule) consteval.Options {
	return consteval.Options{
		File:      consteval.StringValue(runFile),
		Functions: consteval.Builtins(testHost()),
		Constant:  func(r names.Resolved) (consteval.Value, bool) { return builtins.Constant(token.Latest, r.Effective()) },
		IndexRule: rule,
	}
}

func TestRun(t *testing.T) {
	opts := runOptions(consteval.IndexRuleFor(token.Latest))
	for _, c := range casefile.Fixed(t, runCases, 3) {
		prelude, expr, want := c[0], c[1], c[2]
		src := sourcePrefix + prelude
		if expr != token.TextNone {
			src += returnPrefix + expr + returnSuffix
		}
		if got := constevaltest.Interpret(t, src, opts); got != want {
			t.Errorf(errRun, prelude, expr, got, want)
		}
	}
}

func TestRunPushesAfterNegativeKeysByIndexRule(t *testing.T) {
	rules := []consteval.IndexRule{consteval.IndexRuleUnknown, consteval.IndexRuleFor(token.PHP74), consteval.IndexRuleFor(token.PHP83)}
	for _, c := range casefile.Fixed(t, indexCases, len(rules)+1) {
		src := sourcePrefix + returnPrefix + c[0] + returnSuffix
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		program := consteval.Prepare(tree, src, names.Resolve(tree, src))
		for i, rule := range rules {
			v, _ := program.Run(runOptions(rule))
			if got, want := constevaltest.Show(v), c[i+1]; got != want {
				t.Errorf(errIndex, c[0], rule, got, want)
			}
		}
	}
}
