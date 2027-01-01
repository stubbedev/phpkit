package codex_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	constantCases = "constants.txt"
	errConstant   = "Constant(%s) found %s, want %s"
	noConstant    = "-"
	projectDir    = "testdata/project"
	projectGolden = "testdata/project.txt"
	lineCodeClass = "class %s"
	lineAncestor  = "%sancestor %s<%s>"
	lineLookup    = "%s%s %s %s declared-in=%s type=%s params=(%s)"
	paramShown    = "$%s: %s"
)

func codebase(tb testing.TB, dir string) (*codex.Codebase, []string) {
	tb.Helper()
	cb, files := codextest.Load(tb, dir)
	var classes []string
	for _, f := range files {
		for c := range f.Scan.Classes() {
			classes = append(classes, c.Name())
		}
	}
	return cb, classes
}

func TestConstants(t *testing.T) {
	cb, _ := codebase(t, expandDir)
	for _, c := range casefile.Fixed(t, constantCases, 2) {
		got := noConstant
		if k, ok := cb.Constant(c[0]); ok {
			got = k.Name()
		}
		if got != c[1] {
			t.Errorf(errConstant, c[0], got, c[1])
		}
	}
}

func describeClass(k codex.Class) []string {
	a := types.NewArena()
	lines := []string{fmt.Sprintf(lineCodeClass, k.Name())}
	for anc := range k.Ancestors() {
		args, _ := k.ArgsOf(anc.Name())
		shown := make([]string, len(args))
		for i, arg := range args {
			shown[i] = show(arg)
		}
		lines = append(lines, fmt.Sprintf(lineAncestor, indent, anc.Name(), strings.Join(shown, listSep)))
	}
	for l := range k.Members() {
		var params []string
		i := 0
		for p := range l.Params() {
			params = append(params, fmt.Sprintf(paramShown, p.Name(), show(l.ParamType(a, i))))
			i++
		}
		lines = append(lines, fmt.Sprintf(lineLookup, indent, l.Member().Kind(), l.Name(), l.Visibility(), l.Declaring().Name(),
			show(l.Type(a)), strings.Join(params, listSep)))
	}
	return lines
}

func TestCodebase(t *testing.T) {
	cb, classes := codebase(t, projectDir)
	var lines []string
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			t.Fatalf(errNoClass, name)
		}
		lines = append(lines, describeClass(k)...)
	}
	golden.Check(t, projectGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}

const errNoClass = "class %s is not in the codebase"

const (
	anonymousSource = "testdata/scan/anonymous.php"
	anonymousGolden = "testdata/anonymous.txt"
	anonymousCased  = "anonymouscased.txt"
	casedBase       = "Base"
	errCased        = "%s: %v"
	aroundSource    = "testdata/around/around.php"
	aroundGolden    = "testdata/around.txt"
	lineAround      = "%-50s class=%t member=%t %s"
	lineAnonymous   = "  anonymous path=%s number=%d ok=%t"
	errAnonymous    = "AnonymousClassName(%s, %d) = %s, want %s"
)

func TestAround(t *testing.T) {
	src, err := os.ReadFile(aroundSource)
	if err != nil {
		t.Fatal(err)
	}
	f := codextest.NewBuilder(t, nil, token.Latest).Add(aroundSource, string(src))
	var lines []string
	offset := uint32(0)
	for line := range strings.Lines(string(src)) {
		if text := strings.TrimSpace(line); text != token.TextNone {
			class, member := f.Scan.Around(offset + uint32(strings.Index(line, text)))
			lines = append(lines, fmt.Sprintf(lineAround, text, class != (codex.ClassLike{}), member != (codex.Member{}), nameAround(class, member)))
		}
		offset += uint32(len(line))
	}
	golden.Check(t, aroundGolden, strings.Join(lines, token.TextNewline))
}

func nameAround(class codex.ClassLike, member codex.Member) string {
	var names []string
	if class != (codex.ClassLike{}) {
		names = append(names, class.Name())
	}
	if member != (codex.Member{}) {
		names = append(names, member.Name())
	}
	return strings.Join(names, token.TextDoubleColon)
}

// The files differ in the case of their names alone, and so do the names of the classes in them.
// Where the file system ignores that, the second takes the place of the first.
func TestAnonymousClassesOfPathsThatDifferInCase(t *testing.T) {
	b := codextest.NewBuilder(t, nil, token.Latest)
	held := map[string][]string{}
	for _, c := range casefile.Fixed(t, anonymousCased, 2) {
		var names []string
		for class := range b.Add(c[0], c[1]).Scan.Classes() {
			if class.Name() != casedBase {
				names = append(names, class.Name())
			}
		}
		held[hostfs.Key(c[0])] = names
	}
	names := slices.Concat(slices.Collect(maps.Values(held))...)
	for _, name := range names {
		lower := strings.ToLower(name)
		if _, ok := b.Codebase.Class(lower); ok != slices.Contains(names, lower) {
			t.Errorf(errCased, lower, ok)
		}
		if k, ok := b.Codebase.Class(name); !ok || k.Name() != name {
			t.Errorf(errCased, name, ok)
		}
	}
	if below, _ := b.Codebase.Subtypes(casedBase); len(below) != len(names) {
		t.Errorf(errCased, casedBase, below)
	}
	if count, _ := b.Codebase.Heirs(casedBase); count != len(names) {
		t.Errorf(errCased, casedBase, count)
	}
}

func TestAnonymousClasses(t *testing.T) {
	src, err := os.ReadFile(anonymousSource)
	if err != nil {
		t.Fatal(err)
	}
	b := codextest.NewBuilder(t, nil, token.Latest)
	f := b.Add(anonymousSource, string(src))
	var lines []string
	for c := range f.Scan.Classes() {
		k, ok := b.Codebase.Class(c.Name())
		if !ok {
			t.Fatalf(errNoClass, c.Name())
		}
		lines = append(lines, describeClass(k)...)
		path, number, anonymous := codex.ParseAnonymousClassName(c.Name())
		lines = append(lines, fmt.Sprintf(lineAnonymous, path, number, anonymous))
		if built := codex.AnonymousClassName(path, number); anonymous && built != c.Name() {
			t.Errorf(errAnonymous, path, number, built, c.Name())
		}
	}
	golden.Check(t, anonymousGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}

const (
	lookupGoroutines = 8
	errConcurrent    = "goroutine %d: %s differs from a sequential lookup:\n%s"
)

func builtinClasses() []string {
	var classes []string
	for c := range codex.Builtins(token.Latest).Classes() {
		classes = append(classes, c.Name())
	}
	return classes
}

func TestConcurrentLookups(t *testing.T) {
	cb, classes := codebase(t, projectDir)
	classes = append(classes, builtinClasses()...)
	sequential, _ := codebase(t, projectDir)
	want := make([][]string, len(classes))
	for i, name := range classes {
		k, ok := sequential.Class(name)
		if !ok {
			t.Fatalf(errNoClass, name)
		}
		want[i] = describeClass(k)
	}
	var wg sync.WaitGroup
	for g := range lookupGoroutines {
		wg.Go(func() {
			for n := range classes {
				i := (n + g*len(classes)/lookupGoroutines) % len(classes)
				k, ok := cb.Class(classes[i])
				if !ok {
					t.Errorf(errNoClass, classes[i])
					return
				}
				if got := describeClass(k); !slices.Equal(got, want[i]) {
					t.Errorf(errConcurrent, g, classes[i], golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want[i], token.TextNewline)))
				}
			}
		})
	}
	wg.Wait()
}

const (
	traitUsersDir    = "testdata/traitusers"
	traitUsersGolden = "testdata/traitusers.txt"
	traitUsersTrait  = `Users\Inner`
	traitUsersOnly   = "a.php"
	lineTraitUsers   = "%s:"
	lineTraitUser    = "  %s %s"
	stepTraitAll     = "everywhere"
	stepTraitWithin  = "within " + traitUsersOnly
)

func TestTraitUsers(t *testing.T) {
	cb, _ := codextest.Load(t, traitUsersDir)
	var lines []string
	describe := func(step string, users []codex.TraitUser) {
		lines = append(lines, fmt.Sprintf(lineTraitUsers, step))
		for _, u := range users {
			lines = append(lines, fmt.Sprintf(lineTraitUser, filepath.Base(u.Path), u.Class.Name()))
		}
	}
	describe(stepTraitAll, cb.TraitUsers(traitUsersTrait))
	describe(stepTraitWithin, cb.TraitUsersWithin(traitUsersTrait, func(path string) bool { return filepath.Base(path) == traitUsersOnly }))
	golden.Check(t, traitUsersGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}
