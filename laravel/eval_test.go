package laravel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	evalCases           = "eval.txt"
	evalEnvCases        = "eval_env.txt"
	evalRoot            = "/srv/app"
	evalFile            = evalRoot + "/config/evaluated.php"
	evalPrefix          = token.TextOpenTag + " "
	returnPrefix        = "\nreturn "
	returnSuffix        = ";"
	errEval             = "%s | %s\n got %s\nwant %s"
	benchConfig         = "testdata/bench_config.php"
	errNoReturn         = "%s returned nothing"
	frameworkConfigGlob = "laravel/framework/config/*" + token.TextSourceExtension
	errNoConfig         = "no config files match %s"
)

func evalEnvironment(tb testing.TB) laravel.Environment {
	vars := map[string]string{}
	for _, c := range casefile.Fixed(tb, evalEnvCases, 2) {
		vars[c[0]] = c[1]
	}
	return laravel.Environment{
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
}

func TestEnvironmentEvaluatesConfigAsLaravelDoes(t *testing.T) {
	opts := evalEnvironment(t).Options(evalFile)
	for _, c := range casefile.Fixed(t, evalCases, 3) {
		prelude, expr, want := c[0], c[1], c[2]
		src := evalPrefix + prelude + returnPrefix + expr + returnSuffix
		if got := constevaltest.Interpret(t, src, opts); got != want {
			t.Errorf(errEval, prelude, expr, got, want)
		}
	}
}

func BenchmarkConfigEvaluation(b *testing.B) {
	src, err := os.ReadFile(benchConfig)
	if err != nil {
		b.Fatal(err)
	}
	text := string(src)
	tree, err := parser.Parse(text, token.Latest)
	tree = treetest.Keep(b, tree, err)
	program := consteval.Prepare(tree, text, names.Resolve(tree, text))
	opts := evalEnvironment(b).Options(evalFile)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := program.Run(opts); !ok {
			b.Fatalf(errNoReturn, benchConfig)
		}
	}
}

type benchProgram struct {
	path    string
	program *consteval.Program
}

func BenchmarkFrameworkConfig(b *testing.B) {
	phpref.SkipWithoutCorpus(b)
	pattern := filepath.Join(phpref.VendorDir(), frameworkConfigGlob)
	paths, err := filepath.Glob(pattern)
	if err != nil {
		b.Fatal(err)
	}
	if len(paths) == 0 {
		b.Fatalf(errNoConfig, pattern)
	}
	programs := make([]benchProgram, len(paths))
	for i, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		text := string(src)
		tree, err := parser.Parse(text, token.Latest)
		tree = treetest.Keep(b, tree, err)
		programs[i] = benchProgram{path, consteval.Prepare(tree, text, names.Resolve(tree, text))}
	}
	opts := evalEnvironment(b).Options(evalFile)
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range programs {
			opts.File = consteval.StringValue(p.path)
			if _, ok := p.program.Run(opts); !ok {
				b.Fatalf(errNoReturn, p.path)
			}
		}
	}
}
