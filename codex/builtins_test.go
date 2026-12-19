package codex_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/caseversion"
	"github.com/stubbedev/php-parser-go/internal/golden"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	builtinCases    = "builtins.txt"
	builtinsGolden  = "testdata/builtins.golden"
	builtinClass    = "class"
	builtinFunction = "function"
	errNoFunction   = "function %s is not in the codebase"
	errBuiltinKind  = "unknown builtin kind %q"
)

func TestBuiltins(t *testing.T) {
	codebases := map[token.Version]*codex.Codebase{}
	var d description
	for _, c := range casefile.Fixed(t, builtinCases, 3) {
		v := caseversion.Read(t, c[0])
		cb, ok := codebases[v]
		if !ok {
			cb = codex.New(project.New(nil, v), v)
			codebases[v] = cb
		}
		switch kind, name := c[1], c[2]; kind {
		case builtinClass:
			k, ok := cb.Class(name)
			if !ok {
				t.Fatalf(errNoClass, name)
			}
			d.class(k.Decl())
		case builtinFunction:
			fn, ok := cb.Function(name)
			if !ok {
				t.Fatalf(errNoFunction, name)
			}
			d.member(token.TextNone, lineFunction, fn)
		default:
			t.Fatalf(errBuiltinKind, kind)
		}
	}
	golden.Check(t, builtinsGolden, strings.Join(d, token.TextNewline)+token.TextNewline)
}
