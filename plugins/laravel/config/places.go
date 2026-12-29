package config

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// origin is an expression that gave a key its value.
type origin struct {
	key   []string
	value consteval.Value
	at    Place
}

// Places gives the expressions that give a key its value or a part of it, in the order in which
// they do. One whose value the key does not have is left out.
func (c *Config) Places(key string) []Place {
	path := split(key)
	has, _ := c.get(path)
	var out []Place
	for _, o := range c.origins {
		at, ok := o.at, len(o.key) >= len(path) && slices.Equal(o.key[:len(path)], path)
		at.whole = len(o.key) == len(path)
		if len(o.key) < len(path) && slices.Equal(o.key, path[:len(o.key)]) {
			at, ok = c.within(o, path[len(o.key):], has)
		}
		if ok && !slices.Contains(out, at) {
			out = append(out, at)
		}
	}
	return out
}

// within follows a path into an expression as far as it is written as an array, where that may
// have the value that a key has.
func (c *Config) within(o origin, path []string, has consteval.Value) (Place, bool) {
	v := o.value
	for _, key := range path {
		var found bool
		if v, found = item(v, key); !found && v.Kind() != consteval.Unknown {
			return Place{}, false
		}
	}
	if v.Known() && has.Known() && v.Kind() != consteval.Array && !same(v, has) {
		return Place{}, false
	}
	s, err := c.code.read(o.at.Path)
	if err != nil {
		return Place{}, false
	}
	whole := true
	n := s.Tree.Node(o.at.node)
	for _, key := range path {
		array, _ := ast.As[ast.Array](n)
		x, ok := s.Item(array, key)
		if whole = ok; !whole {
			break
		}
		n = x.Node()
	}
	at := placeOf(s, n)
	at.whole = whole
	return at, true
}

// Type gives the type of a key that is there: of its value where that is known, and otherwise
// of the expressions that may give it. It is nil when nothing tells it.
func (c *Config) Type(key string) types.Type {
	if c.MayChange(key) == ChangedAtBoot {
		return types.Type{}
	}
	if e := c.Get(key); e.Value.Known() {
		return c.typeOf(e.Value)
	}
	var of []types.Type
	for _, at := range c.Places(key) {
		if !at.whole {
			return types.Type{}
		}
		s, err := c.code.read(at.Path)
		if err != nil {
			return types.Type{}
		}
		t := c.code.inspected(s, token.TextNone).TypeOf(at.node)
		if t.IsNil() {
			return types.Type{}
		}
		of = append(of, t)
	}
	if len(of) == 0 {
		return types.Type{}
	}
	return c.arena.Union(of...)
}

func (c *Config) typeOf(v consteval.Value) types.Type {
	if v.Kind() != consteval.Array {
		t, _ := c.arena.ScalarLiteral(v)
		return t
	}
	items := make([]types.Type, 0, v.Items().Len())
	for _, item := range v.Items().All() {
		key, _ := c.arena.ScalarLiteral(item.Key)
		items = append(items, c.arena.ShapeItem(key, c.typeOf(item.Value), false))
	}
	return c.arena.Shape(types.ShapeSpec{Items: items})
}
