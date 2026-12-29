package consteval_test

import (
	"fmt"
	"io/fs"
	"testing"

	"github.com/stubbedev/phpkit/ast"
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
	urlCases     = "url.txt"
	errURL       = "%s on PHP %s\n got %s\nwant %s"
	memberCases  = "member.txt"
	memberFormat = "%d|%s|%s|%v"
	memberNone   = "unknown"
	keepsCases   = "keeps.txt"
	boundName    = "bound"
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
		Functions: consteval.Builtins(testHost(), token.Latest),
		Constant:  func(r names.Resolved) (consteval.Value, bool) { return builtins.Constant(token.Latest, r.Effective()) },
		IndexRule: rule,
	}
}

func TestParseURLFollowsPHP(t *testing.T) {
	versions := []token.Version{token.PHP74, token.Latest}
	for _, c := range casefile.Fixed(t, urlCases, len(versions)+1) {
		src := sourcePrefix + returnPrefix + c[0] + returnSuffix
		for i, v := range versions {
			opts := runOptions(consteval.IndexRuleFor(v))
			opts.Functions = consteval.Builtins(testHost(), v)
			if got, want := constevaltest.Interpret(t, src, opts), c[i+1]; got != want {
				t.Errorf(errURL, c[0], v, got, want)
			}
		}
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

// The member is asked for by its kind, class, name and arguments, and none by the name of unknown.
func TestMembers(t *testing.T) {
	opts := runOptions(consteval.IndexRuleFor(token.Latest))
	opts.Member = func(m consteval.Member) (consteval.Value, bool) {
		return consteval.StringValue(fmt.Sprintf(memberFormat, m.Kind, m.Class, m.Name, m.Args)), m.Name != memberNone
	}
	for _, c := range casefile.Fixed(t, memberCases, 2) {
		if got := constevaltest.Interpret(t, sourcePrefix+returnPrefix+c[0]+returnSuffix, opts); got != c[1] {
			t.Errorf(errRun, memberCases, c[0], got, c[1])
		}
	}
}

func TestBind(t *testing.T) {
	src := sourcePrefix + string(rune(token.CharDollar)) + boundName + returnSuffix
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	in := consteval.New(src, names.Resolve(tree, src), runOptions(consteval.IndexRuleUnknown))
	in.Bind(boundName, consteval.StringValue(hostName))
	forked := in.Fork()
	forked.Bind(boundName, consteval.StringValue(linkPath))
	stmt, _ := ast.As[ast.ExprStmt](tree.Program().Stmts().At(0))
	if got, _ := in.Eval(stmt.Expr()).Text(); got != hostName {
		t.Errorf(errRun, boundName, src, got, hostName)
	}
	if got, _ := forked.Eval(stmt.Expr()).Text(); got != linkPath {
		t.Errorf(errRun, boundName, src, got, linkPath)
	}
}

func TestKeeps(t *testing.T) {
	for _, c := range casefile.Fixed(t, keepsCases, 3) {
		src := sourcePrefix + c[0]
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		stmts := tree.Program().Stmts()
		last, _ := ast.As[ast.ExprStmt](stmts.At(stmts.Len() - 1))
		opts := runOptions(consteval.IndexRuleUnknown)
		for i, want := range c[1:] {
			if i > 0 {
				opts.Keeps = func(_ ast.Node, arg int) bool { return arg == 0 }
			}
			in := consteval.New(src, names.Resolve(tree, src), opts)
			for _, s := range stmts.All() {
				in.Exec(s)
			}
			if got := in.Eval(last.Expr()).String(); got != want {
				t.Errorf(errRun, c[0], src, got, want)
			}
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
			if got, want := v.String(), c[i+1]; got != want {
				t.Errorf(errIndex, c[0], rule, got, want)
			}
		}
	}
}
