package doctrine

import (
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

// sum is the phpfile.Sum of a file that has these entities.
func (m *App) sum() uint64 { return coding.Sum(m.code, (&App{}).code) }

func (m *App) code(c *codec.Codec) {
	codec.List(c, &m.entities, func(c *codec.Codec, e *entity) {
		c.Text(&e.class)
		c.Text(&e.repository)
		codec.Number(c, &e.manager)
		c.Flag(&e.superclass)
		codec.List(c, &e.fields, func(c *codec.Codec, f *field) {
			c.Text(&f.name)
			c.Text(&f.typ.class)
			c.Text(&f.typ.name)
			c.Text(&f.enum)
			c.Text(&f.target)
			codec.Number(c, &f.link)
			c.Flag(&f.nullable)
		})
	})
}
