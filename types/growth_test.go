package types_test

import (
	"iter"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	paddingCases  = 70
	manyShapes    = 2048
	fewerShapes   = 512
	classes       = 128
	linearGrowth  = 3
	deepLevels    = 20
	deeperLevels  = 800
	shapeLevels   = 8
	nestedGrowth  = 8
	errGrown      = "adding a class to a union of %d compared %d classes, to one of %d compared %d"
	errManyShapes = "%s joined with %s: got %s beside many atoms, want %s"
	manyClasses   = 512
	numberedApart = 8
	shorterItems  = 8
	longerItems   = 200

	randomUnions = 1000
	fewestShapes = 20
	mostShapes   = 64
	mostItems    = 4
	mostValues   = 40
	kindsDrawn   = 14

	namedAtoms       = "classes"
	classStringAtoms = "class strings"

	intersectionAtoms = "intersections"
	disjointUnions    = "telling apart"
	disjointShapes    = "telling apart arrays of"
	subtractedUnions  = "subtracting"
	containedClasses  = "looking for"
	unknownClass      = "unknown"
	thirdAtoms        = 4

	errClasses     = "joining %d %s asked %d times, joining %d asked %d times"
	errManyClasses = "%s, %s and %s joined: got %s beside many atoms, want %s"
	errAgreeing    = "joining %d shapes that agree in one item goes through %d others, joining %d through %d"
	errGrowth      = "joining %d shapes compared %d classes, joining %d compared %d"
	errRandom      = "union %d: got %s beside many atoms, want %s"
	errCompared    = "%s %d classes asked %d times, %d asked %d times"
	errHeld        = "joining %s to a union that has it gives %s and compares %d classes"
	errDisjoint    = "%s beside many classes is disjoint from %s: got %t, want %t"
	errSubtracted  = "%s subtracted from %s beside many classes: got %s, want %s"
	errContained   = "%s is contained in a set of %s: got %t, want %t"
	errDeep        = "joining arrays of %d levels relates %d pairs and passes %d parts, of %d levels %d and %d"
	errAgain       = "joining the same %d shapes again relates %d pairs and passes %d parts"
	errOpen        = "joining a shape of %d levels relates %d pairs, one of %d relates %d"
	errLonger      = "joining a shape of %d items with one of %d relates %d pairs, one of %d with one of %d relates %d"
	errNumbered    = "joining %d shapes whose keys were numbered %d apart passes %d parts, joining %d passes %d"
	errWidening    = "widening %d shapes compared %d classes, widening %d compared %d"
)

type countingHierarchy struct {
	hierarchy
	compared int
}

func (h *countingHierarchy) Extends(class, ancestor string) bool {
	h.compared++
	return class == ancestor
}

func comparedJoining(shapes int) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	joined := make([]types.Type, shapes)
	for i := range joined {
		x, y := i/classes, i%classes
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(a.IntLit(0), a.Named(strconv.Itoa(x), types.Exact), false),
			a.ShapeItem(a.IntLit(1), a.Named(strconv.Itoa(y), types.Exact), false),
			a.ShapeItem(a.IntLit(2), a.Named(strconv.Itoa((x+y)%classes), types.Exact), false),
		}})
	}
	a.Union(joined...)
	return h.compared
}

func TestJoiningShapesGrowsLinearly(t *testing.T) {
	once, twice := comparedJoining(manyShapes), comparedJoining(2*manyShapes)
	if twice > linearGrowth*once {
		t.Errorf(errGrowth, manyShapes, once, 2*manyShapes, twice)
	}
}

// passedJoiningNumbered joins shapes that differ in both of their items, of which so many
// types were made between the two keys.
func passedJoiningNumbered(shapes, apart int) int {
	a := types.NewArena()
	id := a.StringLit(selfClass)
	for i := range apart {
		a.IntLit(int64(i))
	}
	of := a.StringLit(unknownClass)
	joined := make([]types.Type, shapes)
	for i := range joined {
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(id, a.IntLit(int64(i)), false),
			a.ShapeItem(of, a.Named(strconv.Itoa(i), types.Exact), false),
		}})
	}
	before := a.PartsPassed()
	a.Union(joined...)
	return a.PartsPassed() - before
}

// TestKeysNumberedCloselyAreToldApart has two keys whose numbers differ by little: a hash that
// takes one for the other finds each shape held to be one that another may join with.
func TestKeysNumberedCloselyAreToldApart(t *testing.T) {
	for apart := range numberedApart {
		once, twice := passedJoiningNumbered(classes, apart), passedJoiningNumbered(2*classes, apart)
		if twice > linearGrowth*once {
			t.Errorf(errNumbered, classes, apart, once, 2*classes, twice)
		}
	}
}

// passedJoiningAgreeing joins shapes that each have an item of their own and one that all have.
func passedJoiningAgreeing(shapes int) int {
	a := types.NewArena()
	shared := a.ShapeItem(a.StringLit(selfClass), a.True(), false)
	joined := make([]types.Type, shapes)
	for i := range joined {
		own := a.ShapeItem(a.StringLit(unknownClass+strconv.Itoa(i)), a.IntLit(int64(i)), false)
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{own, shared}})
	}
	before := a.PartsPassed()
	a.Union(joined...)
	return a.PartsPassed() - before
}

func TestShapesThatAgreeInOneItemAreToldApart(t *testing.T) {
	once, twice := passedJoiningAgreeing(fewerShapes), passedJoiningAgreeing(2*fewerShapes)
	if twice > linearGrowth*max(once, fewerShapes) {
		t.Errorf(errAgreeing, fewerShapes, once, 2*fewerShapes, twice)
	}
}

func pairsJoiningLonger(items int) int {
	a := types.NewArena()
	var spec types.ShapeSpec
	for i := range items {
		spec.Items = append(spec.Items, a.ShapeItem(a.StringLit(strconv.Itoa(i)), a.Int(), false))
	}
	shorter := a.Shape(types.ShapeSpec{Items: spec.Items[:items/2]})
	a.Union(shorter, a.Shape(spec))
	return a.PairsRelated()
}

func TestShapesOfOtherLengthsAreToldApartAtOnce(t *testing.T) {
	few, many := pairsJoiningLonger(shorterItems), pairsJoiningLonger(longerItems)
	if few == 0 || many != few {
		t.Errorf(errLonger, shorterItems/2, shorterItems, few, longerItems/2, longerItems, many)
	}
}

func inItself(_ *types.Arena, class types.Type) types.Type { return class }

func inShape(a *types.Arena, class types.Type) types.Type {
	return a.Shape(types.ShapeSpec{Items: []types.Type{a.ShapeItem(a.IntLit(0), class, false)}})
}

func comparedJoiningOwn(shapes int, held func(*types.Arena, types.Type) types.Type) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	joined := make([]types.Type, shapes)
	for i := range joined {
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(a.IntLit(0), held(a, a.Named(strconv.Itoa(i), types.Exact)), false),
			a.ShapeItem(a.IntLit(1), a.IntLit(int64(i)), false),
		}})
	}
	a.Union(joined...)
	return h.compared
}

func TestJoiningShapesWithAnItemOfTheirOwnGrowsLinearly(t *testing.T) {
	for _, held := range []func(*types.Arena, types.Type) types.Type{inItself, inShape} {
		once, twice := comparedJoiningOwn(manyClasses, held), comparedJoiningOwn(2*manyClasses, held)
		if twice > linearGrowth*once {
			t.Errorf(errGrowth, manyClasses, once, 2*manyClasses, twice)
		}
	}
}

type drawing struct {
	*rand.Rand
	a      *types.Arena
	values int
}

func (d drawing) value(nested bool) types.Type {
	text := strconv.Itoa(d.IntN(d.values))
	switch d.IntN(kindsDrawn) {
	case 0:
		return d.a.IntLit(int64(d.IntN(d.values)))
	case 1:
		return d.a.True()
	case 2:
		return d.a.False()
	case 3:
		return d.a.Named(text, types.Exact)
	case 4:
		return d.a.String(0)
	case 5:
		return d.a.Callable(types.CallableSpec{Signature: true, Return: d.a.IntLit(int64(d.IntN(d.values)))})
	case 6:
		return d.a.Callable(types.CallableSpec{})
	case 7:
		if !nested {
			return d.a.Shape(types.ShapeSpec{Items: []types.Type{d.a.ShapeItem(d.a.IntLit(0), d.value(true), false)}, List: true})
		}
	}
	return d.a.StringLit(text)
}

func (d drawing) shape(items, step int) types.Type {
	var spec types.ShapeSpec
	for i := range items {
		if i == 0 || d.IntN(mostItems) > 0 {
			spec.Items = append(spec.Items, d.a.ShapeItem(d.a.IntLit(int64(i*step)), d.value(false), d.IntN(mostValues) == 0))
		}
	}
	return d.a.Shape(spec)
}

func TestRandomShapesJoinAlikeBesideManyAtoms(t *testing.T) {
	for seed := range uint64(2 * randomUnions) {
		a := types.NewArena()
		a.KeepSignatures(seed%2 == 1)
		r := rand.New(rand.NewPCG(seed, seed))
		d := drawing{Rand: r, a: a, values: 1 + r.IntN(mostValues)}
		items, step := 1+r.IntN(mostItems), 1+r.IntN(2)
		shapes := make([]types.Type, fewestShapes+r.IntN(mostShapes-fewestShapes))
		for i := range shapes {
			shapes[i] = d.shape(items, step)
		}
		beside := slices.Clone(shapes)
		for i := range paddingCases {
			beside = append(beside, a.EnumCase(selfClass, strconv.Itoa(i)))
		}
		want := a.Union(shapes...)
		var kept []types.Type
		for atom := range a.Union(beside...).Atoms() {
			if atom.Kind() != types.KindEnumCase {
				kept = append(kept, atom)
			}
		}
		if !slices.EqualFunc(kept, slices.Collect(want.Atoms()), types.Equal) {
			t.Errorf(errRandom, seed, kept, want)
		}
	}
}

func comparedWidening(shapes int) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	joined := make([]types.Type, shapes)
	for i := range joined {
		class := a.Named(strconv.Itoa(i), types.Exact)
		joined[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(a.IntLit(0), class, false), a.ShapeItem(a.StringLit(selfClass, strconv.Itoa(i)), class, false),
			a.ShapeItem(a.StringLit(parentClass, strconv.Itoa(i)), class, false),
		}})
	}
	a.Widen(joined...)
	return h.compared
}

func TestWideningShapesGrowsLinearly(t *testing.T) {
	once, twice := comparedWidening(classes), comparedWidening(2*classes)
	if twice > linearGrowth*once {
		t.Errorf(errWidening, classes, once, 2*classes, twice)
	}
}

func comparedAdding(held int) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	named := make([]types.Type, held)
	for i := range named {
		named[i] = a.Named(strconv.Itoa(i), types.Exact)
	}
	union := a.Union(named...)
	h.compared = 0
	a.Union(a.Named(selfClass, types.Exact), union)
	return h.compared
}

func TestAddingToAUnionGrowsLinearly(t *testing.T) {
	once, twice := comparedAdding(classes), comparedAdding(2*classes)
	if twice > linearGrowth*once {
		t.Errorf(errGrown, classes, once, 2*classes, twice)
	}
}

func (h *countingHierarchy) Final(string) bool { return true }

func comparedClasses(n int, atom func(a *types.Arena, class string, i int) types.Type) int {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	joined := make([]types.Type, n)
	for i := range joined {
		joined[i] = atom(a, strconv.Itoa(i), i)
	}
	a.Union(joined...)
	return h.compared
}

func TestJoiningWhatAUnionHasComparesNothing(t *testing.T) {
	h := &countingHierarchy{}
	a := types.NewArena()
	a.NormalizeAgainst(h)
	union, part := numbered(a, 0, manyClasses), numbered(a, 1, manyClasses/2)
	h.compared = 0
	for _, held := range []types.Type{part, part.Atom(0)} {
		if joined := a.Union(union, held); joined != union || h.compared != 0 {
			t.Errorf(errHeld, held, joined, h.compared)
		}
	}
}

// TestJoiningTheSameShapesAgainRelatesNothing joins the items of a long list, as each look at any
// one of them does.
func TestJoiningTheSameShapesAgainRelatesNothing(t *testing.T) {
	a := types.NewArena()
	items := make([]types.Type, manyClasses)
	for i := range items {
		items[i] = a.Shape(types.ShapeSpec{Items: []types.Type{
			a.ShapeItem(a.StringLit(selfClass), a.IntLit(int64(i%shorterItems)), false),
			a.ShapeItem(a.StringLit(unknownClass), a.StringLit(strconv.Itoa(i)), false),
		}})
	}
	once := a.Union(items...)
	pairs, parts := a.PairsRelated(), a.PartsPassed()
	again := a.Union(items...)
	pairs, parts = a.PairsRelated()-pairs, a.PartsPassed()-parts
	if again != once || pairs+parts != 0 {
		t.Errorf(errAgain, manyClasses, pairs, parts)
	}
}

func TestJoiningClassesGrowsLinearly(t *testing.T) {
	atoms := map[string]func(a *types.Arena, class string, i int) types.Type{
		namedAtoms: func(a *types.Arena, class string, _ int) types.Type { return a.Named(class, types.Static) },
		classStringAtoms: func(a *types.Arena, class string, _ int) types.Type {
			return a.ClassString(types.AnyClass, a.Named(class, types.Static))
		},
		intersectionAtoms: func(a *types.Arena, class string, _ int) types.Type {
			return a.Intersection(a.Named(class, types.Exact), a.Named(parentClass, types.Exact))
		},
	}
	for name, atom := range atoms {
		once, twice := comparedClasses(manyClasses, atom), comparedClasses(2*manyClasses, atom)
		if twice > linearGrowth*once {
			t.Errorf(errClasses, manyClasses, name, once, 2*manyClasses, twice)
		}
	}
}

// walkedHierarchy counts looking up the ancestors of a class as well.
type walkedHierarchy struct{ countingHierarchy }

func (h *walkedHierarchy) Ancestors(class string) iter.Seq[string] {
	h.compared++
	return h.countingHierarchy.Ancestors(class)
}

func numbered(a *types.Arena, from, to int) types.Type {
	classes := make([]types.Type, 0, to-from)
	for i := from; i < to; i++ {
		classes = append(classes, a.Named(strconv.Itoa(i), types.Exact))
	}
	return a.Union(classes...)
}

func comparedWith(n int, compare func(c *types.Checker, a *types.Arena, x, y types.Type)) int {
	h := &walkedHierarchy{}
	a := types.NewArena()
	x, y := numbered(a, 0, n), numbered(a, n, 2*n)
	compare(types.NewChecker(h), a, x, y)
	return h.compared
}

func TestComparingUnionsOfClassesGrowsLinearly(t *testing.T) {
	for name, compare := range map[string]func(c *types.Checker, a *types.Arena, x, y types.Type){
		disjointUnions:   func(c *types.Checker, _ *types.Arena, x, y types.Type) { c.Disjoint(x, y) },
		disjointShapes:   func(c *types.Checker, a *types.Arena, x, y types.Type) { c.Disjoint(inShape(a, x), inShape(a, y)) },
		subtractedUnions: func(c *types.Checker, a *types.Arena, x, y types.Type) { c.Subtract(a, x, y, nil) },
		containedClasses: func(c *types.Checker, _ *types.Arena, x, y types.Type) {
			var held types.ClassSet
			for class := range x.Atoms() {
				held.Add(class)
			}
			for class := range y.Atoms() {
				c.ContainedIn(&held, class)
			}
		},
	} {
		once, twice := comparedWith(classes, compare), comparedWith(2*classes, compare)
		if once == 0 || twice > linearGrowth*once {
			t.Errorf(errCompared, name, classes, once, 2*classes, twice)
		}
	}
}

func disjointByPairs(c *types.Checker, x, y types.Type) bool {
	for mine := range x.Atoms() {
		for theirs := range y.Atoms() {
			if !c.Disjoint(mine, theirs) {
				return false
			}
		}
	}
	return true
}

func comparedAtoms(t *testing.T, a *types.Arena) []types.Type {
	atoms := []types.Type{
		a.Null(), a.Object(), a.Callable(types.CallableSpec{Form: types.Closure}), a.EnumCase(selfClass, selfClass),
		a.Named(token.TextTraversable, types.Exact), a.Iterable(a.Int(), a.Int()), a.Iterable(types.Type{}, types.Type{}),
	}
	for _, name := range casefile.Strings(t, interfacesFile) {
		atoms = append(atoms, a.Named(name, types.Exact))
	}
	for _, c := range casefile.Fixed(t, enumCasesFile, 2) {
		atoms = append(atoms, a.Named(c[0], types.Exact), a.EnumCase(c[0], c[1]))
	}
	unknown := a.Named(unknownClass, types.Exact)
	for _, row := range slices.Concat(casefile.Fixed(t, hierarchyFile, 2), casefile.Fixed(t, sealedFile, 2)) {
		for _, class := range row {
			named := a.Named(class, types.Exact)
			atoms = append(atoms, named, a.Named(class, types.Static), a.Intersection(unknown, named), a.EnumCase(class, selfClass))
		}
	}
	slices.SortFunc(atoms, types.Compare)
	return slices.Compact(atoms)
}

// besideClasses is a type with many classes beside it that nothing extends, and
// what comparing it with the other type of many classes gives without it.
type besideClasses struct {
	types.Type
	atom  types.Type
	apart bool
	left  types.Type
	held  types.ClassSet
}

func TestUnionsCompareAlikeBesideManyClasses(t *testing.T) {
	h := loadHierarchy(t)
	c := types.NewChecker(h)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	atoms := comparedAtoms(t, a)
	mine, others := numbered(a, 0, paddingCases), numbered(a, paddingCases, 2*paddingCases)
	removed := make([]besideClasses, len(atoms))
	for i, y := range atoms {
		r := besideClasses{Type: a.Union(others, y), atom: y, apart: disjointByPairs(c, mine, y)}
		left := make([]types.Type, 0, paddingCases)
		for class := range mine.Atoms() {
			left = append(left, c.Subtract(a, class, r.Type, h))
		}
		r.left = a.Union(left...)
		for class := range r.Atoms() {
			if class.Kind() == types.KindNamed {
				r.held.Add(class)
			}
		}
		removed[i] = r
	}
	for _, x := range atoms {
		many, apart, contained := a.Union(mine, x), disjointByPairs(c, x, others), c.Contains(others, x)
		for i := range removed {
			r := &removed[i]
			disjoint := apart && r.apart && c.Disjoint(x, r.atom)
			if got := c.Disjoint(many, r.Type); got != disjoint {
				t.Errorf(errDisjoint, x, r.atom, got, disjoint)
			}
			want := c.Subtract(a, c.Subtract(a, x, others, h), r.atom, h)
			if many != x {
				want = a.Union(r.left, c.Subtract(a, x, r.Type, h))
			}
			if got := c.Subtract(a, many, r.Type, h); !types.Equal(got, want) {
				t.Errorf(errSubtracted, r.atom, x, got, want)
			}
			held := contained || r.atom.Kind() == types.KindNamed && c.Contains(r.atom, x)
			if got := c.ContainedIn(&r.held, x); got != held {
				t.Errorf(errContained, x, r.Type, got, held)
			}
		}
	}
}

// TestTypesAreDisjointFromTheUnionJoinedLast compares with a union whose classes the arena
// still holds.
func TestTypesAreDisjointFromTheUnionJoinedLast(t *testing.T) {
	h := loadHierarchy(t)
	c := types.NewChecker(h)
	a := types.NewArena()
	a.NormalizeAgainst(h)
	atoms, others := comparedAtoms(t, a), numbered(a, 0, paddingCases)
	for _, y := range atoms {
		joined := a.Union(others, y)
		for _, x := range atoms {
			want := disjointByPairs(c, x, others) && c.Disjoint(x, y)
			if got := c.Disjoint(x, joined); got != want {
				t.Errorf(errDisjoint, x, y, got, want)
			}
		}
	}
}

func TestClassesJoinAlikeBesideManyAtoms(t *testing.T) {
	a := types.NewArena()
	a.NormalizeAgainst(loadHierarchy(t))
	enumCases, unrelated := make([]types.Type, paddingCases), make([]types.Type, paddingCases)
	for i := range paddingCases {
		enumCases[i], unrelated[i] = a.EnumCase(selfClass, strconv.Itoa(i)), a.Named(strconv.Itoa(i), types.Exact)
	}
	unknown := a.Named(unknownClass, types.Exact)
	var atoms []types.Type
	add := func(joined ...types.Type) {
		for _, atom := range joined {
			if !slices.Contains(atoms, atom) {
				atoms = append(atoms, atom)
			}
		}
	}
	for _, c := range casefile.Fixed(t, hierarchyFile, 2) {
		for _, class := range c {
			named := a.Named(class, types.Exact)
			add(named, a.Named(class, types.Static), a.ClassString(types.AnyClass, named), a.ClassStringLit(class),
				a.Intersection(unknown, named), a.Intersection(named, a.Named(parentClass, types.Exact)))
		}
		add(a.Intersection(a.Named(c[0], types.Exact), a.Named(c[1], types.Exact)))
	}
	for _, padding := range [...][]types.Type{enumCases, unrelated} {
		joined := a.Union(padding...)
		for _, x := range atoms {
			for _, y := range atoms {
				both := a.Union(x, y)
				for _, z := range atoms[:thirdAtoms] {
					want := a.Union(a.Union(both, z), joined)
					if got := a.Union(append(padding[:paddingCases:paddingCases], x, y, z)...); !types.Equal(got, want) {
						t.Fatalf(errManyClasses, x, y, z, got, want)
					}
				}
			}
		}
	}
}

func TestShapesJoinAlikeBesideManyAtoms(t *testing.T) {
	a := types.NewArena()
	padding := make([]types.Type, paddingCases)
	for i := range padding {
		padding[i] = a.EnumCase(selfClass, strconv.Itoa(i))
	}
	var shapes []types.Type
	for _, c := range casefile.Fixed(t, containsCases, 3) {
		for _, src := range c[:2] {
			if shape := mustConvert(t, a, src); shape.Kind() == types.KindShape {
				shapes = append(shapes, shape)
			}
		}
	}
	for _, x := range shapes {
		for _, y := range shapes {
			want := a.Union(a.Union(x, y), a.Union(padding...))
			if got := a.Union(append(padding[:paddingCases:paddingCases], x, y)...); !types.Equal(got, want) {
				t.Errorf(errManyShapes, x, y, got, want)
			}
		}
	}
}

// deepList gives lists in lists around a value, down to a depth.
func deepList(a *types.Arena, value types.Type, size types.Size, depth int) types.Type {
	for range depth {
		value = a.List(value, size)
	}
	return value
}

// workJoiningDeep counts what joining two arrays of so many levels looks at, and
// then what they hold at each level with what the levels around it gave.
func workJoiningDeep(levels int) (pairs, parts int) {
	a := types.NewArena()
	before, after := deepList(a, a.Shape(types.ShapeSpec{}), types.MaybeEmpty, levels), deepList(a, a.Null(), types.NonEmptySize, levels)
	after = a.Widen(before, after)
	defer a.Relate().Done()
	for range levels {
		after = a.Widen(before, after)
		before, after = before.Value(), after.Value()
	}
	return a.PairsRelated(), a.PartsPassed()
}

func TestJoiningDeepArraysGrowsLinearly(t *testing.T) {
	for _, levels := range [...]int{deepLevels, deeperLevels} {
		pairs, parts := workJoiningDeep(levels)
		morePairs, moreParts := workJoiningDeep(2 * levels)
		if morePairs > linearGrowth*pairs || moreParts > linearGrowth*parts {
			t.Errorf(errDeep, levels, pairs, parts, 2*levels, morePairs, moreParts)
		}
	}
}

// pairsJoiningOpen counts what joining an array of value with a shape of so many levels looks at,
// in which the items beside one that is such an array are the next level.
func pairsJoiningOpen(value func(*types.Arena) types.Type, levels int) int {
	a := types.NewArena()
	array := a.Array(a.ArrayKey(), value(a), types.MaybeEmpty)
	item := []types.Type{a.ShapeItem(a.StringLit(selfClass), a.Union(array, a.Null()), false)}
	shape := a.Shape(types.ShapeSpec{Items: item})
	for range levels {
		shape = a.Shape(types.ShapeSpec{Items: item, Unsealed: true, RestKey: a.ArrayKey(), RestValue: shape})
	}
	a.Union(shape, array)
	return a.PairsRelated()
}

func TestJoiningDeepShapesDoublesWithNoLevel(t *testing.T) {
	for _, c := range [...]struct {
		value  func(*types.Arena) types.Type
		growth int
	}{
		{value: func(a *types.Arena) types.Type { return a.Mixed(types.MixedAny) }, growth: linearGrowth},
		{value: (*types.Arena).Null, growth: nestedGrowth},
	} {
		pairs, more := pairsJoiningOpen(c.value, shapeLevels), pairsJoiningOpen(c.value, 2*shapeLevels)
		if more > c.growth*pairs {
			t.Errorf(errOpen, shapeLevels, pairs, 2*shapeLevels, more)
		}
	}
}
