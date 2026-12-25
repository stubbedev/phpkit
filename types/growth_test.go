package types_test

import (
	"strconv"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	paddingCases  = 70
	manyShapes    = 2048
	classes       = 128
	linearGrowth  = 3
	errGrown      = "adding a class to a union of %d compared %d classes, to one of %d compared %d"
	errManyShapes = "%s joined with %s: got %s beside many atoms, want %s"
	manyClasses   = 512

	namedAtoms       = "classes"
	classStringAtoms = "class strings"

	errClasses     = "joining %d %s asked %d times, joining %d asked %d times"
	errManyClasses = "%s, %s and %s joined: got %s beside many atoms, want %s"
	errGrowth      = "joining %d shapes compared %d classes, joining %d compared %d"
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

func TestJoiningClassesGrowsLinearly(t *testing.T) {
	atoms := map[string]func(a *types.Arena, class string, i int) types.Type{
		namedAtoms: func(a *types.Arena, class string, _ int) types.Type { return a.Named(class, types.Static) },
		classStringAtoms: func(a *types.Arena, class string, _ int) types.Type {
			return a.ClassString(types.AnyClass, a.Named(class, types.Static))
		},
	}
	for name, atom := range atoms {
		once, twice := comparedClasses(manyClasses, atom), comparedClasses(2*manyClasses, atom)
		if twice > linearGrowth*once {
			t.Errorf(errClasses, manyClasses, name, once, 2*manyClasses, twice)
		}
	}
}

func TestClassesJoinAlikeBesideManyAtoms(t *testing.T) {
	a := types.NewArena()
	a.NormalizeAgainst(loadHierarchy(t))
	padding := make([]types.Type, paddingCases)
	for i := range padding {
		padding[i] = a.EnumCase(selfClass, strconv.Itoa(i))
	}
	var atoms []types.Type
	for _, c := range casefile.Fixed(t, hierarchyFile, 2) {
		for _, class := range c {
			named := a.Named(class, types.Exact)
			atoms = append(atoms, named, a.Named(class, types.Static), a.ClassString(types.AnyClass, named), a.ClassStringLit(class))
		}
	}
	for _, x := range atoms {
		for _, y := range atoms {
			for _, z := range atoms[:len(atoms)/4] {
				want := a.Union(a.Union(a.Union(x, y), z), a.Union(padding...))
				if got := a.Union(append(padding[:paddingCases:paddingCases], x, y, z)...); !types.Equal(got, want) {
					t.Fatalf(errManyClasses, x, y, z, got, want)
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
