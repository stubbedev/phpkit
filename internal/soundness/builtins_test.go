package soundness

import (
	"fmt"
	"hash/fnv"
	"iter"
	"math/rand/v2"
	"os"
	"slices"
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
	builtinsGolden       = "testdata/unsoundbuiltins.txt"
	builtinsName         = "builtins"
	builtinFile          = "%s.php"
	missedBuiltinsGolden = "testdata/missedbuiltins.txt"
	missedMethodsGolden  = "testdata/missedmethods.txt"
	objectsPath          = "testdata/objects.txt"
	methodsGolden        = "testdata/unsoundmethods.txt"
	methodsName          = "methods"
	errUnknownClass      = "class %s is unknown"

	sourceOpen     = "<?php\n"
	paramTag       = "/** @param %s %s */\n"
	generalCaller  = "function general%d_%s(%s): array\n{\n    return [\\%s(%s), %[3]s];\n}\n"
	literalCaller  = "function literal%d_%s(): array\n{\n%s    return [\\%s(%s), %[5]s];\n}\n"
	assignedLine   = "    %s = %s;\n"
	methodCaller   = "function method%d_%s(): array\n{\n    $o = %s;\n%s    return [$o->%s(%s), %[6]s];\n}\n"
	labelSeparator = "_"
	literalsPerFn  = 24
	callsPerObject = 6
	generalsPerFn  = 3
	argumentPrefix = "$a%d"
)

func TestBuiltinTypesHoldAtRunTime(t *testing.T) {
	php := phpref.ImagePHP(t)
	unsafe := skippedBuiltins(t)
	b := codextest.NewBuilder(t, nil, php.Version)
	m := &membership{t: t, cb: b.Codebase}
	g := newSampler(t, b.Codebase, m)
	var files []codextest.File
	for fn := range builtinDeclarations(t, b.Codebase).Functions() {
		if !slices.Contains(unsafe, fn.Name()) {
			files = append(files, b.Add(fmt.Sprintf(builtinFile, label(fn)), g.callers(fn)))
		}
	}
	p := newProgram(t, php, builtinsName, b.Codebase, files)
	golden.Check(t, builtinsGolden, p.unsoundOnce())
	golden.Check(t, missedBuiltinsGolden, p.missedOnce())
}

func TestBuiltinMethodTypesHoldAtRunTime(t *testing.T) {
	php := phpref.ImagePHP(t)
	objects, err := os.ReadFile(objectsPath)
	if err != nil {
		t.Fatal(err)
	}
	b := codextest.NewBuilder(t, nil, php.Version)
	g := newSampler(t, b.Codebase, &membership{t: t, cb: b.Codebase})
	sources := map[string]*strings.Builder{}
	var names []string
	for line := range strings.Lines(string(objects)) {
		class, object, _ := strings.Cut(strings.TrimSuffix(line, token.TextNewline), fieldEnd)
		k, ok := b.Codebase.Class(class)
		if !ok {
			t.Fatalf(errUnknownClass, class)
		}
		if sources[class] == nil {
			sources[class] = &strings.Builder{}
			sources[class].WriteString(sourceOpen)
			names = append(names, class)
		}
		g.reseed(line)
		g.builtinMethodCalls(sources[class], k, object)
	}
	var files []codextest.File
	for _, class := range names {
		files = append(files, b.Add(fmt.Sprintf(builtinFile, class), sources[class].String()))
	}
	p := newProgram(t, php, methodsName, b.Codebase, files)
	golden.Check(t, methodsGolden, p.unsoundOnce())
	golden.Check(t, missedMethodsGolden, p.missedOnce())
}

func (g *sampler) builtinMethodCalls(b *strings.Builder, k codex.Class, object string) {
	for l := range k.Members() {
		m := l.Member()
		if m.Kind() != symbols.Method || l.Visibility() != symbols.Public || strings.HasPrefix(l.Name(), token.TextMagicPrefix) {
			continue
		}
		for range callsPerObject {
			var assigned strings.Builder
			names, ok := g.assigned(&assigned, g.arity(l.Params(), func(_ codex.Param, i int) types.Type { return l.ParamType(g.arena, i) }))
			if !ok {
				break
			}
			fmt.Fprintf(b, methodCaller, b.Len(), l.Name(), object, assigned.String(), l.Name(), strings.Join(names, itemSeparator))
		}
	}
}

func (g *sampler) callers(fn codex.Member) string {
	g.reseed(fn.Name())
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

type paramTyping func(p codex.Param, i int) types.Type

func (g *sampler) declared(p codex.Param, _ int) types.Type { return g.arena.Import(p.Type()) }

func (g *sampler) arity(declared iter.Seq[codex.Param], typed paramTyping) []types.Type {
	var params []types.Type
	for p := range declared {
		if p.Flags()&(symbols.Optional|symbols.Variadic) != 0 && g.rng.IntN(2) == 0 {
			break
		}
		params = append(params, g.cb.Expand(g.arena, typed(p, len(params))))
	}
	return params
}

// reseed makes the samples of what name declares independent of the others.
func (g *sampler) reseed(name string) {
	h := fnv.New64a()
	h.Write([]byte(name))
	g.rng = rand.New(rand.NewPCG(seedHigh, h.Sum64()))
}

func label(fn codex.Member) string {
	return strings.ReplaceAll(fn.Name(), token.TextNamespaceSeparator, labelSeparator)
}

func (g *sampler) literalCall(b *strings.Builder, fn codex.Member, at int) {
	var assigned strings.Builder
	names, ok := g.assigned(&assigned, g.arity(fn.Params(), g.declared))
	if ok {
		fmt.Fprintf(b, literalCaller, at, label(fn), assigned.String(), fn.Name(), strings.Join(names, itemSeparator))
	}
}

func (g *sampler) assigned(b *strings.Builder, params []types.Type) ([]string, bool) {
	names := make([]string, len(params))
	for i, p := range params {
		s := g.samples(p, 0)
		if len(s) == 0 {
			return nil, false
		}
		names[i] = fmt.Sprintf(argumentPrefix, i)
		fmt.Fprintf(b, assignedLine, names[i], g.one(s))
	}
	return names, true
}

func (g *sampler) generalCall(b *strings.Builder, fn codex.Member, at int) {
	params := g.arity(fn.Params(), g.declared)
	if len(params) == 0 {
		return
	}
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = fmt.Sprintf(argumentPrefix, i)
		fmt.Fprintf(b, paramTag, g.generalized(p), names[i])
	}
	joined := strings.Join(names, itemSeparator)
	fmt.Fprintf(b, generalCaller, at, label(fn), joined, fn.Name(), joined)
}

func (g *sampler) generalized(t types.Type) types.Type { return g.arena.GeneralizeSpecific(t) }
