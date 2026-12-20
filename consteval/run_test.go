package consteval_test

import (
	"io/fs"
	"testing"

	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/names"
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

func TestRun(t *testing.T) {
	opts := consteval.Options{
		File:      consteval.StringValue(runFile),
		Functions: consteval.Builtins(testHost()),
		Constant:  func(r names.Resolved) (consteval.Value, bool) { return builtins.Constant(token.Latest, r.Effective()) },
	}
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
