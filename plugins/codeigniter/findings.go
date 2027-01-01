package codeigniter

import (
	"cmp"

	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

// findings are what one file tells of the application.
type findings struct {
	namespace string
	models    []string
	tables    []foundTable
}

type foundTable struct {
	name   string
	fields []field
}

// take adds what a file tells. The last namespace wins.
func (app *App) take(_ string, found *findings) phpfile.Sum {
	app.namespace = cmp.Or(found.namespace, app.namespace)
	app.models = append(app.models, found.models...)
	for _, t := range found.tables {
		app.schemas[t.name] = append(app.schemas[t.name], t.fields...)
	}
	return found.sum
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	c.Text(&found.namespace)
	codec.Texts(c, &found.models)
	codec.List(c, &found.tables, func(c *codec.Codec, t *foundTable) {
		c.Text(&t.name)
		codec.List(c, &t.fields, func(c *codec.Codec, f *field) {
			c.Text(&f.name)
			codec.Number(c, &f.typ)
			c.Flag(&f.nullable)
		})
	})
}
