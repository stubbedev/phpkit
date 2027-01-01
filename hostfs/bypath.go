package hostfs

import (
	"iter"
	"strings"
)

// ByPath has a value for each path. It keeps a copy of a path from when that comes first, as the one it is told of may only be valid
// during the call. A map alone does not do: it takes the key of each assignment in place of the one before.
type ByPath[V any] struct {
	places map[string]uint32
	paths  []string
	values []V
}

// Grow makes room for so many paths more.
func (b *ByPath[V]) Grow(paths int) {
	if b.places == nil {
		b.places = make(map[string]uint32, paths)
	}
	b.paths, b.values = append(make([]string, 0, len(b.paths)+paths), b.paths...), append(make([]V, 0, len(b.values)+paths), b.values...)
}

// Of gives the value of a path to be written to until the next one is asked for, and whether the path was there before.
func (b *ByPath[V]) Of(path string) (value *V, known bool) {
	at, known := b.places[path]
	if !known {
		var none V
		at, path = uint32(len(b.paths)), strings.Clone(path)
		if b.places == nil {
			b.places = map[string]uint32{}
		}
		b.paths, b.values, b.places[path] = append(b.paths, path), append(b.values, none), at
	}
	return &b.values[at], known
}

// Place gives where a path comes among All.
func (b *ByPath[V]) Place(path string) (at int, known bool) {
	place, known := b.places[path]
	return int(place), known
}

func (b *ByPath[V]) Len() int { return len(b.paths) }

// At gives what comes at a place.
func (b *ByPath[V]) At(place int) (path string, value V) { return b.paths[place], b.values[place] }

// All gives the paths in the order in which they came.
func (b *ByPath[V]) All() iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		for at, path := range b.paths {
			if !yield(path, b.values[at]) {
				return
			}
		}
	}
}
