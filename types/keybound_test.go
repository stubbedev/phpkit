package types_test

import (
	"testing"

	"github.com/stubbedev/phpkit/types"
)

const (
	shortMaxKey = 99
	longMaxKey  = 199
	errKeyBound = "KeyBound(%s) = %s, want %s"
)

func TestListKeyBound(t *testing.T) {
	ar := types.NewArena()
	key := func(maxKey int64) types.Type {
		return ar.IntRange(types.Range{Max: maxKey, HasMin: true, HasMax: true})
	}
	unbounded := ar.List(ar.Int(), types.NonEmptySize)
	short := ar.BoundedList(key(shortMaxKey), ar.Int(), types.NonEmptySize)
	long := ar.BoundedList(key(longMaxKey), ar.Int(), types.NonEmptySize)
	checker := types.NewChecker(loadHierarchy(t))
	for _, c := range []struct {
		container, input types.Type
		want             bool
	}{
		{short, unbounded, false},
		{unbounded, short, true},
		{long, short, true},
		{short, long, false},
	} {
		if got := checker.Contains(c.container, c.input); got != c.want {
			t.Errorf(errContains, c.container, c.input, got, c.want)
		}
	}
	for _, c := range []struct {
		union, want types.Type
	}{
		{ar.Union(short, long), key(longMaxKey)},
		{ar.Union(short, unbounded), types.Type{}},
		{ar.Unbounded(short), types.Type{}},
		{ar.BoundedList(ar.IntRange(types.Range{HasMin: true}), ar.Int(), types.NonEmptySize), types.Type{}},
	} {
		if got := c.union.KeyBound(); !types.Equal(got, c.want) {
			t.Errorf(errKeyBound, c.union, got, c.want)
		}
	}
}
