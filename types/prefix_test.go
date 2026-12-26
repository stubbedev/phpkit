package types_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	prefixCases    = "prefixes.txt"
	prefixedCases  = "prefixed.txt"
	prefixUnion    = "union"
	prefixMeet     = "intersect"
	prefixSubtract = "subtract"
	prefixConcat   = "concat"
	operandBreak   = " "

	concatRuns         = 100
	errPrefix          = "%s: got prefix %q, want %q"
	errPrefixOperation = "unknown operation %q"
	errPrefixShown     = "%s with prefix %q is not %s in print, equality or containment"
	errPrefixNested    = "%s: %s nests a string that keeps its prefix"
	errConcatAllocs    = "concatenating two known literals allocates %v times, want only the joined text"
	errPrefixGrows     = "a union of literals beyond its limit has prefix %q, want %q"
)

func prefixed(tb testing.TB, a *types.Arena, src, prefix string) types.Type {
	tb.Helper()
	return a.Prefixed(mustConvert(tb, a, src), prefix)
}

func TestPrefixOperations(t *testing.T) {
	a := types.NewArena()
	checker := types.NewChecker(loadHierarchy(t))
	operations := map[string]func(x, y types.Type) types.Type{
		prefixUnion:    func(x, y types.Type) types.Type { return a.Union(x, y) },
		prefixMeet:     func(x, y types.Type) types.Type { return checker.Intersect(a, x, y) },
		prefixSubtract: func(x, y types.Type) types.Type { return checker.Subtract(a, x, y, nil) },
		prefixConcat:   a.Concat,
	}
	for _, c := range casefile.Fixed(t, prefixCases, 7) {
		operation, ok := operations[c[0]]
		if !ok {
			t.Fatalf(errPrefixOperation, c[0])
		}
		name := strings.Join(c[:5], operandBreak)
		got := operation(prefixed(t, a, c[1], c[2]), prefixed(t, a, c[3], c[4]))
		if want := mustConvert(t, a, c[5]); !types.Equal(got, want) {
			t.Errorf(errGot, name, got, want)
		}
		if prefix, _ := got.Prefix(); prefix != c[6] {
			t.Errorf(errPrefix, name, prefix, c[6])
		}
		if plain := operation(mustConvert(t, a, c[1]), mustConvert(t, a, c[3])); !types.Equal(got, plain) || got.String() != plain.String() {
			t.Errorf(errGot, name, got, plain)
		}
	}
}

func TestPrefixIsNoPartOfTheType(t *testing.T) {
	a, other, unpacked := types.NewArena(), types.NewArena(), types.NewArena()
	checker := types.NewChecker(loadHierarchy(t))
	identity := func(types.Type) (types.Type, bool) { return types.Type{}, false }
	for _, c := range casefile.Fixed(t, prefixedCases, 3) {
		plain, held := mustConvert(t, a, c[0]), prefixed(t, a, c[0], c[1])
		if !types.Equal(plain, held) || types.Compare(plain, held) != 0 || held.String() != plain.String() || held.Describe() != plain.Describe() ||
			!checker.Contains(plain, held) || !checker.Contains(held, plain) || a.WithoutPrefix(held) != plain {
			t.Errorf(errPrefixShown, c[0], c[1], plain)
		}
		imported := other.Import(held)
		if imported != other.Import(held) {
			t.Errorf(errImported, c[0], imported)
		}
		words, lists, text := other.Sections()
		unpacked.Unpack(other.Packed(), append(append([]byte(nil), words...), lists...), text)
		for _, got := range [...]types.Type{held, imported, unpacked.Type(imported.ID()), a.Map(held, identity), other.Map(held, identity), a.Normalize(held)} {
			if prefix, _ := got.Prefix(); prefix != c[2] {
				t.Errorf(errPrefix, c[0], prefix, c[2])
			}
		}
		for _, nested := range [...]struct{ held, plain types.Type }{
			{a.List(held, types.MaybeEmpty), a.List(plain, types.MaybeEmpty)},
			{a.Array(held, held, types.MaybeEmpty), a.Array(plain, plain, types.MaybeEmpty)},
			{a.Named(selfClass, types.Exact, held), a.Named(selfClass, types.Exact, plain)},
			{a.Intersection(held, held), a.Intersection(plain, plain)},
			{a.Template(selfClass, templateOwner, held), a.Template(selfClass, templateOwner, plain)},
		} {
			if nested.held != nested.plain {
				t.Errorf(errPrefixNested, c[0], nested.held)
			}
		}
	}
}

func TestPrefixOfCappedLiterals(t *testing.T) {
	a := types.NewArena()
	joined := types.Type{}
	for i := range int64(types.ScalarsLimit) {
		joined = a.Union(joined, a.Concat(a.StringLit(selfClass), a.IntLit(i)))
	}
	if prefix, _ := joined.Prefix(); joined.Kind() != types.KindString || prefix != selfClass {
		t.Errorf(errPrefixGrows, prefix, selfClass)
	}
}

func TestConcatAllocatesOnlyTheJoinedText(t *testing.T) {
	a := types.NewArena()
	left, right := a.StringLit(selfClass), a.StringLit(prefixConcat)
	if got := testing.AllocsPerRun(concatRuns, func() { a.Concat(left, right) }); got > 1 {
		t.Errorf(errConcatAllocs, got)
	}
}
