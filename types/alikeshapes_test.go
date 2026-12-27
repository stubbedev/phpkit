package types_test

import (
	"math/rand/v2"
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	alikeUnions   = 100
	fewestAlike   = 70
	mostAlike     = 270
	mostRouted    = 32
	mostHandled   = 5
	alikeSought   = 200
	errAlikeHolds = "union %d of %d arrays: holds %s is %t, want %t"
)

func (d drawing) number(below int) types.Type { return d.a.IntLit(int64(d.IntN(below))) }

func (d drawing) list(values ...types.Type) types.Type {
	items := make([]types.Type, len(values))
	for i, value := range values {
		items[i] = d.a.ShapeItem(d.a.IntLit(int64(i)), value, false)
	}
	return d.a.Shape(types.ShapeSpec{Items: items, List: true})
}

// route draws an array like the ones Symfony compiles routes to.
func (d drawing) route(handled int) types.Type {
	return d.list(d.list(d.number(d.values), d.number(d.values)), d.a.Null(), d.list(d.number(handled)), d.number(handled))
}

func (d drawing) nestedPair(handled int) types.Type {
	return d.list(d.list(d.number(handled), d.number(d.values)), d.list(d.number(d.values), d.number(handled)))
}

func TestArraysAlikeInAllButOneItemJoinExactly(t *testing.T) {
	c := types.NewChecker(loadHierarchy(t))
	draws := []func(drawing, int) types.Type{
		drawing.route, drawing.nestedPair,
		func(d drawing, handled int) types.Type { return d.list(d.route(handled)) },
		func(d drawing, handled int) types.Type { return d.list(d.nestedPair(handled)) },
	}
	for seed := range uint64(alikeUnions) {
		r := rand.New(rand.NewPCG(seed, seed))
		d := drawing{Rand: r, a: types.NewArena(), values: 2 + r.IntN(mostRouted-2)}
		draw, handled := draws[r.IntN(len(draws))], 1+r.IntN(mostHandled-1)
		joined := make([]types.Type, fewestAlike+r.IntN(mostAlike-fewestAlike))
		sought, holds := make([]types.Type, 0, len(joined)+alikeSought), map[string]bool{}
		for i := range joined {
			joined[i] = draw(d, handled)
			holds[joined[i].String()] = true
			sought = append(sought, joined[i])
		}
		for range alikeSought {
			sought = append(sought, draw(d, handled))
		}
		union := d.a.Union(joined...)
		for _, shape := range sought {
			if got, want := c.Contains(union, shape), holds[shape.String()]; got != want {
				t.Errorf(errAlikeHolds, seed, len(joined), shape, got, want)
			}
		}
	}
}
