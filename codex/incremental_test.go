package codex_test

import (
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	lineTold          = "%s %t %t %t"
	lineBelow         = "%s in %s"
	lineSigned        = "%s %d %s %s"
	incrementalDir    = "testdata/incremental"
	incrementalSteps  = "incremental/steps.txt"
	incrementalAsked  = "incremental/builtins.txt"
	incrementalGolden = "testdata/incremental.txt"
	opSet             = "set"
	opRemove          = "remove"
	lineStep          = "%s %s: %s"
	lineMissing       = "missing %s"
	errStep           = "step %q: unknown operation"
	lineAnswer        = "%d %t"
	errUnconcerned    = "after %s %s, question %d about %s is answered with %q, not %q, and that is not told"
	errOverridden     = "after %s %s, what has the place of %v is %q, not %q, and that is not told"
	errAnswerDiffers  = "after %s %s, question %d about %s is answered with %q, and by a fresh codebase with %q"
	errSumsDiffer     = "%s %s: the declarations add up to %v, want %v"
	errStateDiffers   = "after %s %s, %s differs from a fresh codebase:\n%s"
)

type workspace struct {
	index *project.Index
	cb    *codex.Codebase
}

func newWorkspace() workspace {
	index := project.New(nil, token.Latest)
	return workspace{index, codex.New(index, token.Latest)}
}

func (w workspace) set(tb testing.TB, path, src string, declared map[string]bool) []string {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	resolved := names.Resolve(tree, src)
	table := symbols.BuildHeads(tree, src, resolved)
	for c := range table.Classes() {
		declared[c.Name()] = true
	}
	for a := range table.Aliases() {
		declared[a.Name()] = true
	}
	w.index.Set(path, table)
	return w.cb.Set(path, codex.Scan(path, tree, src, resolved, table))
}

func (w workspace) remove(path string) []string {
	w.index.Remove(path)
	return w.cb.Remove(path)
}

// questions are what a codebase can be asked about a class by its name.
var questions = [...]func(cb *codex.Codebase, name string) string{
	func(cb *codex.Codebase, name string) string {
		return strings.Join(workspace{cb: cb}.describe(name), token.TextNewline)
	},
	func(cb *codex.Codebase, name string) string {
		heirs, known := cb.Heirs(name)
		return fmt.Sprintf(lineAnswer, heirs, known)
	},
	func(cb *codex.Codebase, name string) string {
		subtypes, _ := cb.Subtypes(name)
		names := make([]string, len(subtypes))
		for i, k := range subtypes {
			names[i] = k.Name()
		}
		slices.Sort(names)
		return strings.Join(names, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		var names []string
		for _, user := range cb.TraitUsers(name) {
			names = append(names, user.Class.Name())
		}
		slices.Sort(names)
		return strings.Join(names, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		below, _ := cb.Below(name)
		names := make([]string, len(below))
		for i, k := range below {
			names[i] = fmt.Sprintf(lineBelow, k.Name(), k.File().Path())
		}
		return strings.Join(names, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		k, ok := cb.Class(name)
		if !ok {
			return token.TextNone
		}
		var having []string
		for look := range k.Members() {
			if look.Member().Kind() != symbols.Method {
				continue
			}
			classes, _ := cb.Having(look.Name())
			for _, k := range classes {
				having = append(having, fmt.Sprintf(lineBelow, k.Name(), look.Name()))
			}
		}
		slices.Sort(having)
		return strings.Join(having, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		k, ok := cb.Class(name)
		return strconv.FormatBool(ok && cb.Builtin(k.Decl().File()) && cb.Extended(name))
	},
	func(cb *codex.Codebase, name string) string { return strconv.FormatBool(cb.SubclassAccesses(name)) },
	func(cb *codex.Codebase, name string) string {
		k, ok := cb.Class(name)
		if !ok {
			return token.TextNone
		}
		var told []string
		for look := range k.Members() {
			told = append(told, fmt.Sprintf(lineTold, look.Name(), cb.MayBeUnset(name, look.Name()), cb.TakesReferences(look.Name()), cb.MovedCodeReaches(name, look.Name())))
		}
		slices.Sort(told)
		return strings.Join(told, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		asks := cb.Kept()
		cb.Keep(nil)
		held := objectsOf(cb, name)
		cb.Keep(asks)
		cb.NoteObjects(name)
		return strings.Join(held, listSep)
	},
	func(cb *codex.Codebase, name string) string {
		return signatures(cb, name, func(k codex.Class) iter.Seq[codex.Lookup] { return k.MethodsStarting(token.TextMagicPrefix) })
	},
	func(cb *codex.Codebase, name string) string {
		return signatures(cb, name, func(k codex.Class) iter.Seq[codex.Lookup] {
			return k.MethodsStarting(token.TextGet[len(token.TextMagicPrefix):])
		})
	},
	func(cb *codex.Codebase, name string) string {
		return signatures(cb, name, codex.Class.MarkedMethods)
	},
	func(cb *codex.Codebase, name string) string { return strconv.FormatBool(cb.OnlyClass(name)) },
	func(cb *codex.Codebase, name string) string { return strconv.FormatBool(cb.Final(name)) },
}

// signatures gives how some methods of a class are declared.
func signatures(cb *codex.Codebase, name string, methods func(codex.Class) iter.Seq[codex.Lookup]) string {
	k, ok := cb.Class(name)
	if !ok {
		return token.TextNone
	}
	arena := types.NewArena()
	var told []string
	for look := range methods(k) {
		told = append(told, fmt.Sprintf(lineSigned, look.Name(), look.Visibility(), look.Type(arena), look.Declaring().Name()))
		for a := range look.Member().Attributes() {
			told = append(told, a.Name())
		}
	}
	return strings.Join(told, listSep)
}

// objectsOf gives what tells which objects one of the class may hold, without the constants that types name: what each class
// on it holds, and not which these are where they hold nothing else.
func objectsOf(cb *codex.Codebase, name string) []string {
	k, ok := cb.Class(name)
	if !ok {
		return nil
	}
	arena := types.NewArena()
	told := map[string]struct{}{}
	subtypes, all := cb.Subtypes(name)
	on := map[string]struct{}{k.Name(): {}}
	for _, sub := range subtypes {
		on[sub.Name()] = struct{}{}
	}
	tell := func(k codex.Class) {
		for look := range k.Members() {
			if m := look.Member(); m.Kind() == symbols.Property && (!m.DocType().IsNil() || !m.Native().ScalarOrNull()) {
				told[fmt.Sprintf(lineBelow, look.Name(), look.Type(arena))] = struct{}{}
			}
		}
		for ancestor := range k.Ancestors() {
			if _, known := on[ancestor.Name()]; !known {
				told[ancestor.Name()] = struct{}{}
			}
		}
		_, reads := k.Method(token.TextGet)
		told[fmt.Sprint(k.Decl().Kind(), reads)] = struct{}{}
		if _, destructed := k.Method(token.TextDestructor); destructed {
			told[k.Name()] = struct{}{}
		}
	}
	tell(k)
	for _, sub := range subtypes {
		tell(sub)
	}
	return append(slices.Sorted(maps.Keys(told)), fmt.Sprint(k.Decl().Kind(), cb.Final(name), all))
}

// overriding are the members that take the place of one of a class, and having the classes with a method of its name.
type overriding struct {
	class string
	kind  symbols.MemberKind
	name  string
}

func (w workspace) overrides(asked overriding) (overrides, having string) {
	where := func(class codex.ClassLike) string { return fmt.Sprintf(lineBelow, class.Name(), class.File().Path()) }
	var texts []string
	looks, _ := w.cb.Overrides(asked.class, asked.kind, asked.name)
	for _, look := range looks {
		texts = append(texts, where(look.Declaring()))
	}
	overrides = strings.Join(texts, listSep)
	if asked.kind != symbols.Method {
		return overrides, token.TextNone
	}
	classes, _ := w.cb.Having(asked.name)
	texts = texts[:0]
	for _, k := range classes {
		if look, ok := k.Method(asked.name); ok {
			texts = append(texts, where(k.Decl()), where(look.Declaring()))
		}
	}
	return overrides, strings.Join(texts, listSep)
}

// overridden gives all that the classes of these names may be asked for by overriding.
func (w workspace) overridden(names []string) map[overriding][2]string {
	all := map[overriding][2]string{}
	var members []codex.Lookup
	for _, name := range names {
		if k, ok := w.cb.Class(name); ok {
			members = slices.AppendSeq(members, k.Members())
		}
	}
	for _, name := range names {
		for _, look := range members {
			asked := overriding{name, look.Member().Kind(), look.Name()}
			if _, known := all[asked]; !known {
				overrides, having := w.overrides(asked)
				all[asked] = [...]string{overrides, having}
			}
		}
	}
	return all
}

type answer struct {
	question int
	name     string
	gives    string
	asks     *codex.Asks
}

func (w workspace) answers(names []string) []answer {
	var given []answer
	for _, name := range names {
		for q, question := range questions {
			asks := codex.NewAsks()
			given = append(given, answer{q, name, question(w.cb.View(asks), name), asks})
		}
	}
	return given
}

func (w workspace) describe(name string) []string {
	k, ok := w.cb.Class(name)
	if !ok {
		return []string{fmt.Sprintf(lineMissing, name)}
	}
	return describeClass(k)
}

func (w workspace) files(paths []string) []*codex.File {
	files := make([]*codex.File, len(paths))
	for i, path := range paths {
		files[i] = w.cb.FileVersion(path).Scan
	}
	return files
}

func TestIncrementalInvalidation(t *testing.T) {
	dir, err := filepath.Abs(incrementalDir)
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	incremental, sources, declared := newWorkspace(), map[string]string{}, map[string]bool{}
	builtins := casefile.Strings(t, incrementalAsked)
	var lines []string
	for _, step := range casefile.Read(t, incrementalSteps) {
		op, path := step[0], filepath.Join(dir, step[1])
		for name := range declared {
			incremental.cb.Class(name)
		}
		var changed []string
		given, was := incremental.answers(slices.Concat(builtins, slices.Sorted(maps.Keys(declared)))), incremental.cb.FileVersion(path)
		overridden := incremental.overridden(slices.Sorted(maps.Keys(declared)))
		later := newWorkspace()
		for _, p := range slices.Sorted(maps.Keys(sources)) {
			later.set(t, p, sources[p], declared)
		}
		held := slices.Sorted(maps.Keys(sources))
		later.cb.GoOn(later.files(held), incremental.cb.Answers(incremental.files(held)))
		before := later.cb.FileVersion(path)
		switch op {
		case opSet:
			sources[path] = read(step[2])
			changed = incremental.set(t, path, sources[path], declared)
			later.set(t, path, sources[path], declared)
		case opRemove:
			delete(sources, path)
			changed = incremental.remove(path)
			later.remove(path)
		default:
			t.Fatalf(errStep, step)
		}
		told := incremental.cb.Changed(path, was, incremental.cb.FileVersion(path))
		toldLater := later.cb.Changed(path, before, later.cb.FileVersion(path))
		for _, a := range given {
			now := questions[a.question](incremental.cb, a.name)
			if now != a.gives && (!told.Concerns(a.asks) || !toldLater.Concerns(codex.KeptAsks(a.asks.Own(), a.asks.Shared()...))) {
				t.Errorf(errUnconcerned, op, step[1], a.question, a.name, now, a.gives)
			}
		}
		for asked, gave := range overridden {
			overrides, having := incremental.overrides(asked)
			if overrides != gave[0] && !told.Overriding(asked.class, asked.kind, asked.name) {
				t.Errorf(errOverridden, op, step[1], asked, overrides, gave[0])
			}
			if having != gave[1] && !told.Having(asked.name) {
				t.Errorf(errOverridden, op, step[1], asked, having, gave[1])
			}
		}
		slices.Sort(changed)
		lines = append(lines, fmt.Sprintf(lineStep, op, step[1], strings.Join(changed, listSep)))
		fresh := newWorkspace()
		for _, p := range slices.Sorted(maps.Keys(sources)) {
			fresh.set(t, p, sources[p], declared)
		}
		held = slices.Sorted(maps.Keys(sources))
		if got, want := later.cb.Answers(later.files(held)).SumsUp, fresh.cb.Answers(fresh.files(held)).SumsUp; !reflect.DeepEqual(got, want) {
			t.Errorf(errSumsDiffer, op, step[1], got, want)
		}
		for _, name := range append(slices.Sorted(maps.Keys(declared)), builtins...) {
			if got, want := incremental.describe(name), fresh.describe(name); !slices.Equal(got, want) {
				t.Errorf(errStateDiffers, op, step[1], name, golden.Diff(strings.Join(got, token.TextNewline), strings.Join(want, token.TextNewline)))
			}
			for q, question := range questions {
				if got, want := question(incremental.cb, name), question(fresh.cb, name); got != want {
					t.Errorf(errAnswerDiffers, op, step[1], q, name, got, want)
				}
			}
		}
	}
	golden.Check(t, incrementalGolden, strings.Join(lines, token.TextNewline)+token.TextNewline)
}
