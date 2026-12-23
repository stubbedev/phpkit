package codex_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func BenchmarkScanBuiltins(b *testing.B) {
	src := builtins.Source(token.Latest)
	tree, err := parser.Parse(src, builtins.Syntax)
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()
	resolved := names.Resolve(tree, src)
	table := symbols.Build(tree, src, resolved)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		codex.Scan(builtins.Path, tree, src, resolved, table)
	}
}

func BenchmarkScanCorpus(b *testing.B) {
	paths := phpref.Corpus(b)
	sources := phpref.ReadAll(b, paths)
	b.ReportAllocs()
	for b.Loop() {
		for _, path := range paths {
			src := sources[path]
			if err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
				names.Inspect(tree, src, func(resolved *names.Table) {
					codex.Scan(path, tree, src, resolved, symbols.Build(tree, src, resolved))
				})
			}); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkSymbolsBuiltins(b *testing.B) {
	src := builtins.Source(token.Latest)
	tree, err := parser.Parse(src, builtins.Syntax)
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()
	resolved := names.Resolve(tree, src)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		symbols.Build(tree, src, resolved)
	}
}

const retainedMetric = "retained-B"

func populateAll(b *testing.B, index *project.Index, files []codextest.File, paths, classes []string, ask func(codex.Class)) *codex.Codebase {
	b.Helper()
	cb := codex.New(index, token.Latest)
	for i, f := range files {
		cb.Set(paths[i], f.Scan)
	}
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			b.Fatalf(errNoClass, name)
		}
		ask(k)
	}
	return cb
}

var kept any

func retained(use func() any) uint64 {
	var before, after runtime.MemStats
	kept = nil
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&before)
	kept = use()
	runtime.GC()
	runtime.ReadMemStats(&after)
	return after.HeapAlloc - before.HeapAlloc
}

func askNothing(codex.Class) {}

func askMembers(k codex.Class) {
	for range k.Members() {
		return
	}
}

func BenchmarkPopulate(b *testing.B) { benchmarkPopulate(b, askNothing) }

func BenchmarkPopulateMembers(b *testing.B) { benchmarkPopulate(b, askMembers) }

func benchmarkPopulate(b *testing.B, ask func(codex.Class)) {
	_, files := codextest.Load(b, projectDir)
	index := project.New(nil, token.Latest)
	paths := make([]string, len(files))
	classes := builtinClasses()
	for i, f := range files {
		abs, err := filepath.Abs(f.Path)
		if err != nil {
			b.Fatal(err)
		}
		paths[i] = abs
		index.Set(abs, symbols.Build(f.Tree, f.Src, f.Names))
		for c := range f.Scan.Classes() {
			classes = append(classes, c.Name())
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		populateAll(b, index, files, paths, classes, ask)
	}
	b.ReportMetric(float64(retained(func() any { return populateAll(b, index, files, paths, classes, ask) })), retainedMetric)
}

func BenchmarkLookupType(b *testing.B) {
	cb, files := codextest.Load(b, projectDir)
	classes := builtinClasses()
	for _, f := range files {
		for c := range f.Scan.Classes() {
			classes = append(classes, c.Name())
		}
	}
	var lookups []codex.Lookup
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			b.Fatalf(errNoClass, name)
		}
		for l := range k.Members() {
			lookups = append(lookups, l)
		}
	}
	a := types.NewArena()
	b.ReportAllocs()
	for b.Loop() {
		for _, l := range lookups {
			l.Type(a)
		}
		a.Reset()
	}
}
