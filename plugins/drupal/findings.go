package drupal

import (
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

const (
	nameEntities = name + " entities"
	nameHooks    = name + " hooks"
)

// entityTypes are those that one file declares.
type entityTypes []entityType

// hookMethods are those of one file.
type hookMethods []HookMethod

// sum is the phpfile.Sum of the file.
func (found *entityTypes) sum() uint64 { return coding.Sum(found.code, (&entityTypes{}).code) }

func (found *entityTypes) code(c *codec.Codec) {
	codec.List(c, (*[]entityType)(found), func(c *codec.Codec, e *entityType) {
		c.Text(&e.id)
		c.Text(&e.class)
		for h := range e.handlers {
			c.Text(&e.handlers[h])
		}
		codec.Number(c, &e.kind)
	})
}

// sum is the phpfile.Sum of the file.
func (found *hookMethods) sum() uint64 { return coding.Sum(found.code, (&hookMethods{}).code) }

func (found *hookMethods) code(c *codec.Codec) {
	codec.List(c, (*[]HookMethod)(found), func(c *codec.Codec, m *HookMethod) {
		c.Text(&m.Class)
		c.Text(&m.Method)
	})
}
