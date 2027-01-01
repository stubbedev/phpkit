package symfony

import (
	"slices"

	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// findings are all that one file tells of the application. The types are of its arena.
type findings struct {
	arena    *types.Arena
	commands []command
	forms    []Form
	handlers []Handler
	built    []builtService
}

// take adds what a file tells to what the ones before it do.
func (app *App) take(_ string, found *findings) phpfile.Sum {
	for _, one := range found.commands {
		one.definition.inputs = slices.Clone(one.definition.inputs)
		for i := range one.definition.inputs {
			in := &one.definition.inputs[i]
			in.value = app.arena.Import(in.value)
		}
		app.commands = append(app.commands, one)
	}
	for _, form := range found.forms {
		app.forms[token.ToLowerASCII(form.Class)] = form
	}
	app.handlers = append(app.handlers, found.handlers...)
	for _, one := range found.built {
		if one.computed {
			app.built = append(app.built, one)
		} else {
			app.names(one.ids.Begins, one.class)
		}
	}
	return found.sum
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	found.arena = coding.Arena(c, found.arena)
	codec.List(c, &found.commands, func(c *codec.Codec, one *command) {
		c.Text(&one.class)
		c.Flag(&one.attributed)
		c.Flag(&one.definition.complete)
		codec.List(c, &one.definition.inputs, func(c *codec.Codec, in *input) {
			codec.Number(c, &in.kind)
			c.Text(&in.name)
			c.Flag(&in.mode.given)
			codec.Number(c, &in.mode.bits)
			codec.Texts(c, &in.mode.flags)
			coding.Type(c, found.arena, &in.value)
		})
	})
	codec.List(c, &found.forms, func(c *codec.Codec, form *Form) {
		c.Text(&form.Class)
		c.Text(&form.Data)
	})
	codec.List(c, &found.handlers, func(c *codec.Codec, h *Handler) {
		c.Text(&h.Class)
		c.Text(&h.Method)
		c.Text(&h.Message)
	})
	codec.List(c, &found.built, func(c *codec.Codec, one *builtService) {
		c.Text(&one.ids.Begins)
		c.Text(&one.ids.Ends)
		c.Flag(&one.computed)
		c.Text(&one.class)
	})
}
