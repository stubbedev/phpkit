package soundness

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	builtinsPath   = "testdata/builtins.txt"
	builtinsGolden = "testdata/unsoundbuiltins.txt"
	builtinsName   = "builtins"
	builtinFile    = "%s.php"

	sourceOpen     = "<?php\n"
	paramTag       = "/** @param %s %s */\n"
	generalCaller  = "function general%d_%s(%s): array\n{\n    return [\\%s(%s), %[3]s];\n}\n"
	literalCaller  = "function literal%d_%s(): array\n{\n%s    return [\\%s(%s), %[5]s];\n}\n"
	assignedLine   = "    %s = %s;\n"
	literalsPerFn  = 24
	generalsPerFn  = 3
	argumentPrefix = "$a%d"
)

func TestBuiltinTypesHoldAtRunTime(t *testing.T) {
	php := phpref.LocalPHP(t, token.PHP85)
	names, err := os.ReadFile(builtinsPath)
	if err != nil {
		t.Fatal(err)
	}
	b := codextest.NewBuilder(t, nil, php.Version)
	m := &membership{t: t, cb: b.Codebase}
	g := newSampler(t, b.Codebase, m)
	var files []codextest.File
	for name := range strings.Lines(string(names)) {
		name = strings.TrimSuffix(name, token.TextNewline)
		fn, ok := b.Codebase.Function(name)
		if !ok {
			continue
		}
		files = append(files, b.Add(fmt.Sprintf(builtinFile, name), g.callers(fn)))
	}
	golden.Check(t, builtinsGolden, newProgram(t, php, builtinsName, b.Codebase, files).unsound())
}

func (g *sampler) callers(fn codex.Member) string {
	var b strings.Builder
	b.WriteString(sourceOpen)
	for i := range literalsPerFn {
		g.literalCall(&b, fn, i)
	}
	for i := range generalsPerFn {
		g.generalCall(&b, fn, i)
	}
	return b.String()
}

func (g *sampler) arity(fn codex.Member) []types.Type {
	var params []types.Type
	for p := range fn.Params() {
		if p.Flags()&(symbols.Optional|symbols.Variadic) != 0 && g.rng.IntN(2) == 0 {
			break
		}
		params = append(params, g.cb.Expand(g.arena, g.arena.Import(p.Type())))
	}
	return params
}

func (g *sampler) literalCall(b *strings.Builder, fn codex.Member, at int) {
	var assigned strings.Builder
	params := g.arity(fn)
	names := make([]string, len(params))
	for i, p := range params {
		s := g.samples(p, 0)
		if len(s) == 0 {
			return
		}
		names[i] = fmt.Sprintf(argumentPrefix, i)
		fmt.Fprintf(&assigned, assignedLine, names[i], g.one(s))
	}
	fmt.Fprintf(b, literalCaller, at, fn.Name(), assigned.String(), fn.Name(), strings.Join(names, itemSeparator))
}

func (g *sampler) generalCall(b *strings.Builder, fn codex.Member, at int) {
	params := g.arity(fn)
	if len(params) == 0 {
		return
	}
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = fmt.Sprintf(argumentPrefix, i)
		fmt.Fprintf(b, paramTag, g.generalized(p), names[i])
	}
	joined := strings.Join(names, itemSeparator)
	fmt.Fprintf(b, generalCaller, at, fn.Name(), joined, fn.Name(), joined)
}

func (g *sampler) generalized(t types.Type) types.Type { return g.arena.GeneralizeSpecific(t) }
