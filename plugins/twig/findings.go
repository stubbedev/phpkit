package twig

import (
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// findings are all that one file tells of what an application adds to Twig. The types are of its arena.
type findings struct {
	arena     *types.Arena
	callables []registered
	// blocks are the functions that give a block.
	blocks    []string
	operators []syntax.Operator
	tags      []string
	// like are the tags that do what one of Twig does.
	like       []syntax.Tag
	globals    []global
	components []component
	roots      []root
	unsure     []string
	elsewhere  bool
	// extending are the classes with what they extend, if anything, which are of interest where they may be bundles. Who looks
	// whether one is tells so, and repeated are those that another file declares too, which this one then goes before.
	extending, repeated []extendingClass
}

// take adds what a file tells to what the ones before it do.
func (app *App) take(path string, found *findings) phpfile.Sum {
	for _, one := range found.callables {
		one.returns = app.arena.Import(one.returns)
		app.callables = append(app.callables, one)
	}
	app.additions.Blocks = append(app.additions.Blocks, found.blocks...)
	app.additions.Operators = append(app.additions.Operators, found.operators...)
	app.additions.Tags = append(app.additions.Tags, found.like...)
	app.tags = append(app.tags, found.tags...)
	for _, one := range found.globals {
		app.addGlobal(one.name, app.arena.Import(one.of))
	}
	app.components.classes = append(app.components.classes, found.components...)
	for _, one := range found.roots {
		app.root(one.dir, one.namespace)
	}
	for _, namespace := range found.unsure {
		app.unread(namespace)
	}
	app.elsewhere = app.elsewhere || found.elsewhere
	for _, one := range found.extending {
		one.file = path
		if _, again := app.bundles[one.class]; again {
			if one.parent == token.TextNone {
				continue
			}
			found.repeated = append(found.repeated, one)
		}
		app.bundles[one.class] = one.extending
	}
	return found.sum
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

// stored writes and reads all of it.
func (found *findings) stored(c *codec.Codec) {
	found.code(c)
	codec.List(c, &found.extending, func(c *codec.Codec, one *extendingClass) { one.code(c) })
}

// code is stored, but for what others tell of.
func (found *findings) code(c *codec.Codec) {
	found.arena = coding.Arena(c, found.arena)
	codec.List(c, &found.callables, func(c *codec.Codec, one *registered) {
		codec.Number(c, &one.use)
		c.Text(&one.name)
		c.Text(&one.callee.Class)
		c.Text(&one.callee.Name)
		for i := range one.needs {
			c.Flag(&one.needs[i])
		}
		coding.Type(c, found.arena, &one.returns)
	})
	codec.Texts(c, &found.blocks)
	codec.List(c, &found.operators, func(c *codec.Codec, one *syntax.Operator) {
		c.Text(&one.Text)
		c.Text(&one.Class)
		codec.Number(c, &one.Precedence)
		c.Flag(&one.Right)
	})
	codec.Texts(c, &found.tags)
	codec.List(c, &found.like, func(c *codec.Codec, one *syntax.Tag) {
		c.Text(&one.Name)
		c.Text(&one.End)
		codec.Number(c, &one.Like)
	})
	codec.List(c, &found.globals, func(c *codec.Codec, one *global) {
		c.Text(&one.name)
		coding.Type(c, found.arena, &one.of)
	})
	codec.List(c, &found.components, func(c *codec.Codec, one *component) {
		c.Text(&one.class)
		c.Text(&one.name)
		codec.Texts(c, &one.templates)
		c.Text(&one.attributes)
		c.Flag(&one.hides)
		c.Flag(&one.elsewhere)
	})
	codec.List(c, &found.roots, func(c *codec.Codec, one *root) {
		c.Text(&one.dir)
		c.Text(&one.namespace)
	})
	codec.Texts(c, &found.unsure)
	c.Flag(&found.elsewhere)
	codec.List(c, &found.repeated, func(c *codec.Codec, one *extendingClass) { one.code(c) })
}

// sum is the phpfile.Sum of the class for who looks whether it is a bundle.
func (e extendingClass) sum() uint64 { return coding.Sum(e.code, func(*codec.Codec) {}) }

func (e *extendingClass) code(c *codec.Codec) {
	c.Text(&e.class)
	c.Text(&e.parent)
	c.Flag(&e.abstract)
}
