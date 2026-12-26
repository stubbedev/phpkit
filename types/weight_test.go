package types_test

import (
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	weighedItems = 1 << 14
	errWeighed   = "item %d of %d is %s, want %s"
)

func TestLiteralsOfALargeShapeStay(t *testing.T) {
	a := types.NewArena()
	items := make([]types.Type, weighedItems)
	for i := range items {
		items[i] = a.ShapeItem(a.IntLit(int64(-i)), a.IntLit(int64(i)), false)
	}
	shape := a.Shape(types.ShapeSpec{Items: items})
	for i, want := range items {
		if got := shape.At(i); got != want {
			t.Fatalf(errWeighed, i, shape.Len(), got, want)
		}
	}
}
