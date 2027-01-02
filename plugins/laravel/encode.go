package laravel

import (
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
)

const (
	modelFacts     = name + ".model"
	attributeFacts = name + ".attributes"
)

// sum is the phpfile.Sum of the file, but for what App.told has one of.
func (found *findings) sum() uint64 {
	rest := *found
	rest.models, rest.attributes = nil, nil
	if len(rest.macros) == 0 {
		rest.arena = nil
	}
	return coding.Sum(rest.code, (&findings{}).code)
}

// told gives the plugins.Facts.Told of the application.
func (app *App) told() map[codex.Fact]uint64 {
	told := map[codex.Fact]uint64{}
	app.models.SumsInto(told, func(m discovery.Model) uint64 {
		return coding.Sum(func(c *codec.Codec) { codeModel(c, &m) }, func(*codec.Codec) {})
	})
	app.attributes.SumsInto(told, func(have []attribute) uint64 {
		return coding.Sum(func(c *codec.Codec) {
			for _, one := range have {
				c.Flag(&one.read.stored)
				coding.Tell(c, one.method, one.read.typ.String())
			}
		}, func(*codec.Codec) {})
	})
	return told
}

func (found *findings) code(c *codec.Codec) {
	c.Flag(&found.migrates)
	c.Flag(&found.ownQuery)
	c.Flag(&found.namesFactories)
	c.Flag(&found.changesRows)
	found.arena = coding.Arena(c, found.arena)
	codec.List(c, &found.macros, func(c *codec.Codec, m *macro) {
		c.Text(&m.class)
		c.Text(&m.name)
		coding.Type(c, found.arena, &m.signature)
	})
	codec.List(c, &found.additions, func(c *codec.Codec, a *addition) {
		c.Text(&a.class)
		c.Text(&a.maker)
		c.Text(&a.name)
		c.Flag(&a.relates)
	})
	codec.List(c, &found.bindings, func(c *codec.Codec, b *foundBinding) {
		c.Text(&b.abstract)
		c.Text(&b.bound.concrete)
		for _, flag := range [...]*bool{&b.bound.named, &b.bound.settled, &b.bound.shared, &b.bound.sometimes, &b.extends, &b.replaces} {
			c.Flag(flag)
		}
	})
	codec.Texts(c, &found.constructed)
	codec.Texts(c, &found.dates)
	codec.List(c, &found.contextuals, func(c *codec.Codec, b *ContextualBinding) {
		c.Text(&b.When)
		c.Text(&b.Needs)
		c.Text(&b.Give)
	})
	codec.List(c, &found.accessors, func(c *codec.Codec, a *foundAccessor) {
		c.Text(&a.facade)
		c.Text(&a.accessor)
	})
	codec.List(c, &found.models, func(c *codec.Codec, m *foundModel) {
		c.Text(&m.class)
		codeModel(c, &m.model)
	})
	codec.List(c, &found.attributes, func(c *codec.Codec, a *foundAttribute) {
		c.Text(&a.class)
		codec.List(c, &a.have, func(c *codec.Codec, one *attribute) {
			c.Text(&one.method)
			c.Flag(&one.read.stored)
			coding.Type(c, found.arena, &one.read.typ)
		})
	})
	codec.Texts(c, &found.directives.Calls)
	codec.Texts(c, &found.directives.Conditions)
	codec.List(c, &found.registrations, func(c *codec.Codec, r *registration) {
		codec.Number(c, &r.kind)
		c.Text(&r.name)
		c.Text(&r.of)
	})
	codec.List(c, &found.providers, func(c *codec.Codec, p *provider) {
		c.Text(&p.class)
		c.Text(&p.parent)
	})
}

func codeModel(c *codec.Codec, m *discovery.Model) {
	for _, text := range [...]*string{&m.Table, &m.PrimaryKey, &m.KeyType, &m.CreatedAt, &m.UpdatedAt, &m.DeletedAt} {
		c.Text(text)
	}
	c.Flag(&m.Incrementing)
	c.Flag(&m.Timestamps)
	codec.Texts(c, &m.Fillable)
	codec.Texts(c, &m.Guarded)
	codec.Table(c, &m.Casts)
	codec.List(c, &m.UnreadCasts, codeUnread)
	for _, table := range [...]*discovery.CastTable{&m.MethodCasts, &m.FirstReturnedCasts} {
		codec.Table(c, &table.Casts)
		codec.List(c, &table.Unread, codeUnread)
		c.Flag(&table.Partial)
	}
	codec.List(c, &m.Relations, func(c *codec.Codec, r *discovery.Relation) {
		c.Text(&r.Method)
		codec.Number(c, &r.Kind)
		c.Text(&r.Related)
	})
	codec.Number(c, &m.Read)
	codec.Number(c, &m.Unread)
}

// codeUnread leaves out which node the cast is, as any change of the file before it makes that another one.
func codeUnread(c *codec.Codec, u *discovery.UnreadCast) {
	c.Text(&u.Attribute)
	c.Text(&u.Caster.Class)
	c.Text(&u.Caster.Method)
	c.Text(&u.Caster.Cast)
}
