package types_test

import (
	"errors"
	"iter"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/types"
)

const (
	docCases        = "doc.txt"
	lateCases       = "late.txt"
	unreadableCases = "unreadable.txt"
	widenCases      = "widen.txt"
	flattenedCases  = "flattened.txt"
	describeCases   = "describe.txt"
	callableCases   = "callable_templates.txt"
	errorCases      = "errors.txt"
	containsCases   = "contains.txt"
	hierarchyFile   = "hierarchy.txt"
	interfacesFile  = "interfaces.txt"
	enumCasesFile   = "cases.txt"
	sealedFile      = "sealed.txt"
	covariantFile   = "covariant.txt"
	callableNames   = "callablenames.txt"
	unionCases      = "union.txt"
	intersectCases  = "intersect.txt"
	subtractCases   = "subtract.txt"
	subtractedMixed = "subtractedmixed.txt"
	boundedMixed    = "boundedmixed.txt"
	generalizeCases = "generalize.txt"
	evaluateCases   = "evaluate.txt"
	constantCases   = "constants.txt"
	castKeyCases    = "castkey.txt"
	importedCases   = "imported.txt"
	returnStart     = "/** @return "
	returnEnd       = " */"
	selfClass       = `App\Model`
	parentClass     = `App\Base`
	templateNames   = "T U"
	templateOwner   = "test"
	substituteCases = "substitute.txt"
	truthCases      = "truthiness.txt"
	boundTemplate   = "T"
	yes             = "yes"
	no              = "no"
	truthy          = "truthy"
	falsy           = "falsy"
	flattenedDepth  = 2
	maybe           = "maybe"

	errConvert     = "%s: %v"
	errGot         = "%s: got %s, want %s"
	errConstants   = "%s has the constants %q, all of them: %s, want %q, %s"
	errWantError   = "%s: got error %v, want one starting %q"
	errRoundTrip   = "%s: printed as %s, which converts to %s"
	errBuiltTwice  = "%s: built twice as %d and %d"
	errAdopted     = "building the adopted types again grew the arena from %d to %d bytes"
	errKeptApart   = "%s: kept as %s, with %d others, %d bytes to spare"
	errKeptNothing = "nothing was kept as %s"
	errImported    = "%s: imported as %s"
	errOrder       = "%s: imported as %s, its atoms joined give %s"
	errWantAnswer  = "%s: want %q, not yes or no"
	errContains    = "%s contains %s: got %v, want %v"
	errAbsorbs     = "%s absorbs %s: got %v, want %v"
	errSubstituted = "%s with T as %s: got %s, want %s"
	errIntersect   = "%s and %s: got %s, want %s"
	errSubtract    = "%s without %s: got %s, want %s"
	errJoined      = "%s joined with %s: got %s, want %s"
	errAccepts     = "%s accepts %s: got %v, want %v"
	errTemplate    = "%s: first parameter is kind %d %s owned by %q bound by %s, want a template owned by %q bound by %s"
)

type scope struct{ a *types.Arena }

func (scope) Class(name string, _ uint32) string {
	return lexer.TrimLeadingSeparator(name)
}
func (scope) Self() string { return selfClass }
func (scope) Parent(a *types.Arena) (types.Type, bool) {
	return a.Named(parentClass, types.Exact), true
}
func (scope) Alias(string) (types.Type, bool)        { return types.Type{}, false }
func (scope) Imported(string, uint32) (string, bool) { return selfClass, false }

func (s scope) Template(name string) (types.Type, bool) {
	if !slices.Contains(strings.Fields(templateNames), name) {
		return types.Type{}, false
	}
	return s.a.Template(name, templateOwner, types.Type{}), true
}

func convert(a *types.Arena, src string) (types.Type, error) {
	comment := returnStart + src + returnEnd
	var d phpdoc.Doc
	d.Parse(comment, ast.Span{End: uint32(len(comment))})
	if len(d.Errors) > 0 {
		return types.Type{}, errors.New(d.Errors[0].Message)
	}
	return a.FromDoc(d.Tags[0].Type, scope{a})
}

func mustConvert(tb testing.TB, a *types.Arena, src string) types.Type {
	tb.Helper()
	t, err := convert(a, src)
	if err != nil {
		tb.Fatalf(errConvert, src, err)
	}
	return t
}

func readableCases(t *testing.T) [][]string {
	return slices.Concat(casefile.Fixed(t, docCases, 2), casefile.Fixed(t, lateCases, 2), casefile.Fixed(t, unreadableCases, 2))
}

func TestWiden(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, widenCases, 2) {
		if got := a.Widen(mustConvert(t, a, c[0])).String(); got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}

func TestFlattened(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, flattenedCases, 3) {
		from := mustConvert(t, a, c[0])
		if got := strconv.Itoa(types.ArrayDepth(from)); got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
		if got := a.Flattened(from, flattenedDepth).String(); got != c[2] {
			t.Errorf(errGot, c[0], got, c[2])
		}
	}
}

func TestFromDoc(t *testing.T) {
	a := types.NewArena()
	for _, c := range readableCases(t) {
		if got := mustConvert(t, a, c[0]).String(); got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}

func TestDescribe(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, describeCases, 3) {
		got := mustConvert(t, a, c[0])
		if got.String() != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
		if got.Describe() != c[2] {
			t.Errorf(errGot, c[0], got.Describe(), c[2])
		}
	}
}

func TestFromDocErrors(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, errorCases, 2) {
		_, err := convert(a, c[0])
		if err == nil || !strings.HasPrefix(err.Error(), c[1]) {
			t.Errorf(errWantError, c[0], err, c[1])
		}
	}
}

func TestCallableTemplates(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, callableCases, 4) {
		src, printed, owner, bound := c[0], c[1], c[2], c[3]
		got := mustConvert(t, a, src)
		if got.String() != printed {
			t.Errorf(errGot, src, got, printed)
		}
		first := got.At(0).ParamType()
		if first.Kind() != types.KindTemplate || first.Owner() != owner || first.Bound().String() != bound {
			t.Errorf(errTemplate, src, first.Kind(), first, first.Owner(), first.Bound(), owner, bound)
		}
	}
}

func TestPrintedTypesConvertToThemselves(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, docCases, 2) {
		first := mustConvert(t, a, c[0])
		if again := mustConvert(t, a, first.String()); !types.Equal(first, again) {
			t.Errorf(errRoundTrip, c[0], first, again)
		}
	}
}

func TestHashConsing(t *testing.T) {
	a := types.NewArena()
	for _, c := range readableCases(t) {
		first, second := mustConvert(t, a, c[0]), mustConvert(t, a, c[0])
		if first.ID() != second.ID() {
			t.Errorf(errBuiltTwice, c[0], first.ID(), second.ID())
		}
	}
}

func TestImport(t *testing.T) {
	from, to := types.NewArena(), types.NewArena()
	for _, c := range readableCases(t) {
		original := mustConvert(t, from, c[0])
		if copied := to.Import(original); copied.Arena() != to || !types.Equal(original, copied) || copied.String() != c[1] {
			t.Errorf(errImported, c[0], copied)
		}
	}
}

func TestAdopt(t *testing.T) {
	from, to := types.NewArena(), types.NewArena()
	cases := readableCases(t)
	ids := make([]types.ID, len(cases))
	for i, c := range cases {
		ids[i] = mustConvert(t, from, c[0]).ID()
	}
	to.Adopt(from)
	from.Reset()
	size := to.Size()
	for i, c := range cases {
		if got := to.Type(ids[i]); got.String() != c[1] {
			t.Errorf(errImported, c[0], got)
		}
		if again := mustConvert(t, to, c[0]); again.ID() != ids[i] {
			t.Errorf(errBuiltTwice, c[0], ids[i], again.ID())
		}
	}
	if to.Size() != size {
		t.Errorf(errAdopted, size, to.Size())
	}
}

type hierarchy struct {
	parents    map[string][]string
	interfaces map[string]bool
	cases      map[string][]string
	permitted  map[string][]string
	covariant  map[string][]string
	callables  map[string]types.Truth
	declared   map[string]string
}

func loadHierarchy(tb testing.TB) *hierarchy {
	tb.Helper()
	h := &hierarchy{parents: map[string][]string{}, interfaces: map[string]bool{}, cases: map[string][]string{}, permitted: map[string][]string{}, covariant: map[string][]string{}, callables: map[string]types.Truth{}, declared: map[string]string{}}
	for _, c := range casefile.Fixed(tb, hierarchyFile, 2) {
		key := strings.ToLower(c[0])
		h.parents[key] = append(h.parents[key], c[1])
		h.declared[key] = c[0]
	}
	for _, name := range casefile.Strings(tb, interfacesFile) {
		h.interfaces[strings.ToLower(name)] = true
	}
	for _, c := range casefile.Fixed(tb, enumCasesFile, 2) {
		key := strings.ToLower(c[0])
		h.cases[key] = append(h.cases[key], c[1])
	}
	for _, c := range casefile.Fixed(tb, sealedFile, 2) {
		key := strings.ToLower(c[0])
		h.permitted[key] = append(h.permitted[key], c[1])
	}
	for _, c := range casefile.Fixed(tb, covariantFile, 2) {
		key := strings.ToLower(c[0])
		h.covariant[key] = append(h.covariant[key], c[1])
	}
	for _, c := range casefile.Fixed(tb, callableNames, 2) {
		h.callables[c[0]] = types.Truth(slices.Index(truthNames[:], c[1]))
	}
	return h
}

func (h hierarchy) Extends(class, ancestor string) bool {
	if strings.EqualFold(class, ancestor) {
		return true
	}
	for _, parent := range h.parents[strings.ToLower(class)] {
		if strings.EqualFold(parent, ancestor) {
			return true
		}
	}
	return false
}

func (h hierarchy) Ancestors(class string) iter.Seq[string] {
	return slices.Values(h.parents[strings.ToLower(class)])
}

func (h hierarchy) Filter(class string) types.ClassFilter {
	if h.interfaces[strings.ToLower(class)] {
		return types.InterfaceOnly
	}
	return types.ClassOnly
}

func (hierarchy) Final(string) bool     { return false }
func (hierarchy) Invokable(string) bool { return false }

// NamesClass is certain of all names but those of a class in another case.
func (h hierarchy) NamesClass(text string) types.Truth {
	if declared, ok := h.declared[strings.ToLower(text)]; ok && declared != text {
		return types.MaybeTruthy
	}
	return types.AlwaysTruthy
}

func (h hierarchy) NamesCallable(name string) types.Truth { return h.callables[name] }

func (hierarchy) Invoked(*types.Arena, types.Type) (types.Type, bool) {
	return types.Type{}, false
}

func (h hierarchy) Variance(class string, i int) types.Variance {
	if slices.Contains(h.covariant[strings.ToLower(class)], strconv.Itoa(i)) {
		return types.Covariant
	}
	return types.Invariant
}

func (hierarchy) Property(*types.Arena, string, string) (types.Type, bool) {
	return types.Type{}, false
}

func (h hierarchy) Lift(dst *types.Arena, named types.Type, ancestor string) (types.Type, bool) {
	if !h.Extends(named.Class(), ancestor) {
		return types.Type{}, false
	}
	args := make([]types.Type, named.Len())
	for i := range args {
		args[i] = named.At(i)
	}
	return dst.Named(ancestor, types.Exact, args...), true
}

func (h hierarchy) Cases(dst *types.Arena, enum string) (types.Type, bool) {
	names, ok := h.cases[strings.ToLower(enum)]
	if !ok {
		return types.Type{}, false
	}
	cases := make([]types.Type, len(names))
	for i, name := range names {
		cases[i] = dst.EnumCase(enum, name)
	}
	return dst.Union(cases...), true
}

func (h hierarchy) Permitted(dst *types.Arena, sealed string) (types.Type, bool) {
	names, ok := h.permitted[strings.ToLower(sealed)]
	if !ok {
		return types.Type{}, false
	}
	permitted := make([]types.Type, len(names))
	for i, name := range names {
		permitted[i] = dst.Named(name, types.Exact)
	}
	return dst.Union(permitted...), true
}

func (h hierarchy) convert(tb testing.TB, a *types.Arena, src string) types.Type {
	tb.Helper()
	return a.Map(mustConvert(tb, a, src), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindClassConst {
			return types.Type{}, false
		}
		if _, ok := h.cases[strings.ToLower(atom.Class())]; !ok {
			return types.Type{}, false
		}
		return a.EnumCase(atom.Class(), atom.Name()), true
	})
}

func TestContains(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	checker := types.NewChecker(h)
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		container, input := mustConvert(t, a, c[0]), mustConvert(t, a, c[1])
		want := c[2] == yes
		if c[2] != yes && c[2] != no {
			t.Fatalf(errWantAnswer, c[0], c[2])
		}
		if got := checker.Contains(container, input); got != want {
			t.Errorf(errContains, container, input, got, want)
		}
	}
}

func TestAbsorbs(t *testing.T) {
	a := types.NewArena()
	checker := types.NewChecker(loadHierarchy(t))
	var all []types.Type
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		all = append(all, mustConvert(t, a, c[0]), mustConvert(t, a, c[1]))
	}
	for _, x := range all {
		for _, y := range all {
			want := checker.Contains(x, y) && types.Equal(a.Union(x, y), x)
			if got := checker.Absorbs(a, x, y); got != want {
				t.Errorf(errAbsorbs, x, y, got, want)
			}
		}
	}
}

func TestIntersect(t *testing.T) {
	h := loadHierarchy(t)
	a, dst := types.NewArena(), types.NewArena()
	checker := types.NewChecker(h)
	for _, c := range casefile.Fixed(t, intersectCases, 3) {
		x, y, want := h.convert(t, a, c[0]), h.convert(t, a, c[1]), h.convert(t, a, c[2])
		for _, into := range [...]*types.Arena{dst, a} {
			if got := checker.Intersect(into, x, y); !types.Equal(got, want) {
				t.Errorf(errIntersect, x, y, got, want)
			}
			if got := checker.Intersect(into, y, x); !checker.Contains(got, want) || !checker.Contains(want, got) {
				t.Errorf(errIntersect, y, x, got, want)
			}
		}
	}
}

func TestSubtract(t *testing.T) {
	h := loadHierarchy(t)
	a, dst := types.NewArena(), types.NewArena()
	checker := types.NewChecker(h)
	for _, c := range casefile.Fixed(t, subtractCases, 3) {
		from, remove, want := h.convert(t, a, c[0]), h.convert(t, a, c[1]), h.convert(t, a, c[2])
		for _, into := range [...]*types.Arena{dst, a} {
			if got := checker.Subtract(into, from, remove, h); !types.Equal(got, want) {
				t.Errorf(errSubtract, from, remove, got, want)
			}
		}
	}
}

func TestSubtractedMixed(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	checker := types.NewChecker(h)
	for _, c := range casefile.Fixed(t, subtractedMixed, 5) {
		m := checker.Subtract(a, a.Mixed(types.MixedAny), h.convert(t, a, c[0]), h)
		other := h.convert(t, a, c[1])
		if got := a.Union(m, other).String(); got != c[2] {
			t.Errorf(errJoined, m, other, got, c[2])
		}
		if got := checker.Accepts(m, other); got != (c[3] == yes) {
			t.Errorf(errAccepts, m, other, got, c[3] == yes)
		}
		if got := checker.Contains(m, other); got != (c[4] == yes) {
			t.Errorf(errContains, m, other, got, c[4] == yes)
		}
	}
}

func TestBoundedMixed(t *testing.T) {
	h := loadHierarchy(t)
	checker, a := types.NewChecker(h), types.NewArena()
	for _, c := range casefile.Fixed(t, boundedMixed, 6) {
		m := checker.Subtract(a, a.Mixed(types.MixedAny), h.convert(t, a, c[0]), h)
		container := h.convert(t, a, c[1])
		if got := checker.Contains(container, m); got != (c[2] == yes) {
			t.Errorf(errContains, container, m, got, c[2] == yes)
		}
		if got := checker.AcceptsStrictMixed(container, m, types.EveryStrictMixed); got != (c[2] == yes) {
			t.Errorf(errAccepts, container, m, got, c[2] == yes)
		}
		truthy, falsy := checker.Intersect(a, m, a.Mixed(types.MixedTruthy)), checker.Intersect(a, m, a.Mixed(types.MixedFalsy))
		for i, got := range [...]types.Type{truthy, falsy, a.Union(truthy, falsy)} {
			if got.String() != c[3+i] {
				t.Errorf(errGot, m, got, c[3+i])
			}
		}
	}
}

func TestUnionAgainstHierarchy(t *testing.T) {
	h := loadHierarchy(t)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	for _, c := range casefile.Fixed(t, unionCases, 2) {
		if got := h.convert(t, a, c[0]).String(); got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}

func TestGeneralize(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, generalizeCases, 3) {
		from := mustConvert(t, a, c[0])
		if got, want := a.Generalize(from), mustConvert(t, a, c[1]); !types.Equal(got, want) {
			t.Errorf(errGot, c[0], got, want)
		}
		if got, want := a.GeneralizeLessSpecific(from), mustConvert(t, a, c[2]); !types.Equal(got, want) {
			t.Errorf(errGot, c[0], got, want)
		}
	}
}

func TestConstants(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Read(t, constantCases) {
		held := mustConvert(t, a, c[0])
		var constants []string
		for value := range held.Constants() {
			constants = append(constants, value.String())
		}
		if got := strconv.FormatBool(held.Constant()); got != c[1] || !slices.Equal(constants, c[2:]) {
			t.Errorf(errConstants, c[0], constants, got, c[2:], c[1])
		}
	}
}

func TestEvaluate(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, evaluateCases, 2) {
		if got, want := a.Evaluate(mustConvert(t, a, c[0])), mustConvert(t, a, c[1]); !types.Equal(got, want) {
			t.Errorf(errGot, c[0], got, want)
		}
	}
}

func TestCastKey(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, castKeyCases, 2) {
		if got, want := a.CastKey(mustConvert(t, a, c[0])), mustConvert(t, a, c[1]); !types.Equal(got, want) {
			t.Errorf(errGot, c[0], got, want)
		}
	}
}

func TestMapBindsTemplates(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, substituteCases, 3) {
		bound := mustConvert(t, a, c[1])
		bind := func(atom types.Type) (types.Type, bool) {
			return bound, atom.Kind() == types.KindTemplate && atom.Name() == boundTemplate
		}
		if got := a.Map(mustConvert(t, a, c[0]), bind).String(); got != c[2] {
			t.Errorf(errSubstituted, c[0], c[1], got, c[2])
		}
	}
}

var truthNames = [...]string{types.MaybeTruthy: maybe, types.AlwaysTruthy: truthy, types.AlwaysFalsy: falsy}

func TestTruthiness(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Fixed(t, truthCases, 2) {
		if got := truthNames[types.Truthiness(mustConvert(t, a, c[0]))]; got != c[1] {
			t.Errorf(errGot, c[0], got, c[1])
		}
	}
}

func TestImportedUnionsAreInOrder(t *testing.T) {
	apart, joined := types.NewArena(), types.NewArena()
	apart.KeepArraysApart(true)
	for _, src := range casefile.Strings(t, importedCases) {
		got := joined.Import(mustConvert(t, apart, src))
		if want := joined.Union(slices.Collect(got.Atoms())...); !types.Equal(got, want) {
			t.Errorf(errOrder, src, got, want)
		}
	}
}

func TestKeptApartIsTheSameInAnArenaOfItsOwn(t *testing.T) {
	a := types.NewArena()
	var nothing types.Type
	from, kept := []types.Type{}, []types.Type{}
	for _, c := range casefile.Fixed(t, docCases, 2) {
		from = append(from, mustConvert(t, a, c[0]))
	}
	kept = append(kept, from...)
	held := []*types.Type{&nothing}
	for i := range kept {
		held = append(held, &kept[i])
	}
	types.KeepApart(held...)
	if !nothing.IsNil() {
		t.Errorf(errKeptNothing, nothing)
	}
	for i, want := range from {
		alone := want
		types.KeepApart(&alone)
		for got, among := range map[types.Type]int{kept[i]: len(kept) - 1, alone: 0} {
			if in := got.Holder(); in == a || in != kept[0].Holder() && among > 0 || in.Spare() > 0 || !types.Equal(got, want) || got.String() != want.String() {
				t.Errorf(errKeptApart, want, got, among, in.Spare())
			}
		}
	}
}
