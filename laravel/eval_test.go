package laravel_test

import (
	"io/fs"
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/token"
)

const (
	evalCases    = "eval.txt"
	evalEnvCases = "eval_env.txt"
	evalRoot     = "/srv/app"
	evalFile     = evalRoot + "/config/evaluated.php"
	evalPrefix   = token.TextOpenTag + " "
	returnPrefix = "\nreturn "
	returnSuffix = ";"
	errEval      = "%s | %s\n got %s\nwant %s"
)

func TestEnvironmentEvaluatesConfigAsLaravelDoes(t *testing.T) {
	vars := map[string]string{}
	for _, c := range casefile.Fixed(t, evalEnvCases, 2) {
		vars[c[0]] = c[1]
	}
	env := laravel.Environment{
		Root: evalRoot,
		Env: func(name string) (string, bool) {
			v, ok := vars[name]
			return v, ok
		},
		Host: consteval.Host{
			Realpath: func(string) (string, error) { return token.TextNone, fs.ErrNotExist },
			Hostname: func() (string, error) { return token.TextNone, fs.ErrNotExist },
		},
		Version: token.Latest,
	}
	opts := env.Options(evalFile)
	for _, c := range casefile.Fixed(t, evalCases, 3) {
		prelude, expr, want := c[0], c[1], c[2]
		src := evalPrefix + prelude + returnPrefix + expr + returnSuffix
		if got := constevaltest.Interpret(t, src, opts); got != want {
			t.Errorf(errEval, prelude, expr, got, want)
		}
	}
}
