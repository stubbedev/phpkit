package laravel

import (
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
)

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	c.Flag(&found.migrates)
	c.Flag(&found.ownQuery)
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
	})
	codec.List(c, &found.bindings, func(c *codec.Codec, b *foundBinding) {
		c.Text(&b.abstract)
		c.Text(&b.bound.concrete)
		for _, flag := range [...]*bool{&b.bound.named, &b.bound.settled, &b.bound.shared, &b.bound.sometimes, &b.extends, &b.replaces} {
			c.Flag(flag)
		}
	})
	codec.Texts(c, &found.constructed)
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
		c.Text(&a.member.Class)
		c.Text(&a.member.Name)
		c.Flag(&a.read.stored)
		coding.Type(c, found.arena, &a.read.typ)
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
