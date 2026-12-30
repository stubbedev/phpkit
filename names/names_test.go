package names_test

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/caseversion"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	resolveCases    = "resolve.txt"
	classAtCases    = "class_at.txt"
	importedCases   = "imported.txt"
	notImported     = "-"
	errImported     = "Imported(%s, %d) = %s, %t, want %s"
	allocRuns       = 100
	errClassAllocs  = "Class(%s, %d) allocates %v times, want at most %d"
	namespaceCases  = "namespace_at.txt"
	keyCases        = "keys.txt"
	errInspectAlloc = "Inspect allocates %v times, want none"
	errKey          = "%s %q: key %q, want %q"
	errSameName     = "SameName(%s, %q, %q) = %t, want %t"
	resolveTag      = "resolve"
	wantTag         = "want"
	symbolClass     = "class"
	symbolFunction  = "function"
	symbolConstant  = "constant"
	roleReference   = ""
	roleDeclaration = " declared"
	roleImport      = " imported"
	fallbackNote    = " or global "
	describeFormat  = "%s -> %s %s%s"
	wantSeparator   = "\n\t"
	whitespace      = " \t\n"
	expectedNames   = 4
	classSource     = "<?php\nnamespace A;\n/** early */\nfunction g() {}\n/** first */\nuse B\\C;\nuse D\\E as F;\n/** after */\nclass G {}\nnamespace H { /** braced */ }\n"
	namespaceSource = "<?php\nnamespace A\\B;\n$x;\nnamespace C { $y; }\nnamespace { $z; }\n"
	lookupSource    = `<?php namespace N; use A\B; new B; f(); C;`
	errResolve      = "%s:\ngot\n\t%s\nwant\n\t%s"
	errResolveLine  = "%s: unknown line %q"
	errClassAt      = "%s at %d: %s, want %s"
	errNamespaceAt  = "namespace at %s: %q, want %q"
	errNameCount    = "got %d names, want %d"
	errLookup       = "Lookup(%d) = %v, %t, want %v"
	errProgramName  = "the program resolved to a name"
	errMalformed    = "%s: %s %q resolved to %q"
)

var symbolNames = [...]string{names.Class: symbolClass, names.Function: symbolFunction, names.Constant: symbolConstant}

var roleNames = [...]string{names.Reference: roleReference, names.Declaration: roleDeclaration, names.Import: roleImport}

func parsed(t *testing.T, src string, version token.Version) *ast.File {
	t.Helper()
	tree, err := parser.Parse(src, version)
	return treetest.Keep(t, tree, err)
}

func describe(tree *ast.File, src string, table *names.Table) []string {
	type line struct {
		at   uint32
		text string
	}
	var lines []line
	for id, r := range table.All() {
		span := tree.Node(id).Span()
		text := fmt.Sprintf(describeFormat, span.Text(src), r.Name, symbolNames[r.Symbol], roleNames[r.Role])
		if r.Fallback {
			text += fallbackNote + r.Global()
		}
		lines = append(lines, line{span.Start, text})
	}
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(a.at, b.at) })
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.text
	}
	return out
}

type resolveCase struct {
	name    string
	version token.Version
	src     string
	want    []string
}

func resolveCasesFrom(tb testing.TB) []resolveCase {
	tb.Helper()
	var cases []resolveCase
	for _, line := range casefile.Read(tb, resolveCases) {
		switch {
		case line[0] == resolveTag && len(line) == 4:
			cases = append(cases, resolveCase{name: line[1], version: caseversion.Read(tb, line[2]), src: line[3]})
		case line[0] == wantTag && len(line) == 2 && len(cases) > 0:
			last := &cases[len(cases)-1]
			last.want = append(last.want, line[1])
		default:
			tb.Fatalf(errResolveLine, resolveCases, line)
		}
	}
	return cases
}

func TestResolve(t *testing.T) {
	for _, c := range resolveCasesFrom(t) {
		tree := parsed(t, c.src, c.version)
		check := func(table *names.Table) {
			if got := describe(tree, c.src, table); !slices.Equal(got, c.want) {
				t.Errorf(errResolve, c.name, strings.Join(got, wantSeparator), strings.Join(c.want, wantSeparator))
			}
		}
		check(names.Resolve(tree, c.src))
		names.Inspect(tree, c.src, check)
	}
}

func TestInspectDoesNotAllocate(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	tree, err := parser.Parse(classSource, token.Latest)
	tree = treetest.Keep(t, tree, err)
	if got := testing.AllocsPerRun(allocRuns, func() { names.Inspect(tree, classSource, func(*names.Table) {}) }); got != 0 {
		t.Errorf(errInspectAlloc, got)
	}
}

func resolvedClasses(t *testing.T) *names.Table {
	t.Helper()
	tree, err := parser.Parse(classSource, token.Latest)
	return names.Resolve(treetest.Keep(t, tree, err), classSource)
}

func TestClassResolvesWhereItIsWritten(t *testing.T) {
	table := resolvedClasses(t)
	for _, c := range casefile.Fixed(t, classAtCases, 4) {
		name, at, want, allocs := c[0], uint32(strings.Index(classSource, c[1])), c[2], casefile.Int(t, c[3])
		if got := table.Class(name, at); got != want {
			t.Errorf(errClassAt, name, at, got, want)
		}
		if got := testing.AllocsPerRun(allocRuns, func() { table.Class(name, at) }); got > float64(allocs) {
			t.Errorf(errClassAllocs, name, at, got, allocs)
		}
	}
}

func TestImported(t *testing.T) {
	table := resolvedClasses(t)
	for _, c := range casefile.Fixed(t, importedCases, 3) {
		name, at, want := c[0], uint32(strings.Index(classSource, c[1])), c[2]
		if got, ok := table.Imported(names.Class, name, at); ok != (want != notImported) || ok && got != want {
			t.Errorf(errImported, name, at, got, ok, want)
		}
	}
}

func TestKeys(t *testing.T) {
	symbols := map[string]names.Symbol{}
	for sym, name := range symbolNames {
		symbols[name] = names.Symbol(sym)
	}
	for _, c := range casefile.Fixed(t, keyCases, 5) {
		sym, x, y, key, same := symbols[c[0]], c[1], c[2], c[3], c[4] == strconv.FormatBool(true)
		if got := names.Key(sym, x); got != key {
			t.Errorf(errKey, c[0], x, got, key)
		}
		if got := names.SameName(sym, x, y); got != same {
			t.Errorf(errSameName, c[0], x, y, got, same)
		}
		if got := string(names.AppendKey(nil, sym, y)) == key; got != same {
			t.Errorf(errSameName, c[0], x, y, got, same)
		}
	}
}

func TestNamespaceAt(t *testing.T) {
	tree, err := parser.Parse(namespaceSource, token.Latest)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, namespaceSource)
	for _, c := range casefile.Fixed(t, namespaceCases, 2) {
		at, want := c[0], c[1]
		if got := table.Namespace(uint32(strings.Index(namespaceSource, at))); got != want {
			t.Errorf(errNamespaceAt, at, got, want)
		}
	}
}

func TestLookupFindsEveryEntry(t *testing.T) {
	tree, err := parser.Parse(lookupSource, token.Latest)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, lookupSource)
	if table.Len() != expectedNames {
		t.Fatalf(errNameCount, table.Len(), expectedNames)
	}
	for id, want := range table.All() {
		if got, ok := table.Lookup(id); !ok || got != want {
			t.Errorf(errLookup, id, got, ok, want)
		}
	}
	if _, ok := table.Lookup(tree.Program().ID()); ok {
		t.Error(errProgramName)
	}
}

func TestResolvedNamesAreWellFormedOnTheCorpus(t *testing.T) {
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for id, r := range names.Resolve(tree, src).All() {
			if r.Name == token.TextNone || strings.HasPrefix(r.Name, token.TextNamespaceSeparator) || strings.ContainsAny(r.Name, whitespace) {
				t.Errorf(errMalformed, path, tree.Node(id).Kind(), tree.Node(id).Span().Text(src), r.Name)
			}
		}
	}
}

func BenchmarkResolve(b *testing.B) {
	type parsed struct {
		tree *ast.File
		src  string
	}
	var all []parsed
	size := 0
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree, err := parser.Parse(src, token.Latest)
		all = append(all, parsed{treetest.Keep(b, tree, err), src})
		size += len(src)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range all {
			names.Resolve(p.tree, p.src)
		}
	}
}
