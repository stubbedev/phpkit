package cakephp

import (
	"cmp"

	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

// findings are what one file tells of the tables, those of the application and those of the database.
type findings struct {
	tables  []foundTable
	columns []foundColumn
}

type foundTable struct {
	class string
	table
}

type foundColumn struct {
	table, name string
	column      column
}

// table gives that of a class, whose findings follow each other.
func (found *findings) table(class string) *table {
	if n := len(found.tables); n == 0 || found.tables[n-1].class != class {
		found.tables = append(found.tables, foundTable{class: class})
	}
	return &found.tables[len(found.tables)-1].table
}

// take adds what a file tells. Later columns win.
func (app *App) take(_ string, found *findings) phpfile.Sum {
	for _, one := range found.tables {
		t := app.table(one.class)
		t.associations = append(t.associations, one.associations...)
		t.behaviors = append(t.behaviors, one.behaviors...)
		t.entity = cmp.Or(one.entity, t.entity)
		t.name = cmp.Or(one.name, t.name)
	}
	for _, one := range found.columns {
		app.schema(one.table)[one.name] = one.column
	}
	return found.sum
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	codec.List(c, &found.tables, func(c *codec.Codec, one *foundTable) {
		c.Text(&one.class)
		c.Text(&one.name)
		c.Text(&one.entity)
		codec.Texts(c, &one.behaviors)
		codec.List(c, &one.associations, func(c *codec.Codec, a *association) {
			codec.Number(c, &a.kind)
			c.Text(&a.alias)
			c.Text(&a.target)
			c.Text(&a.property)
		})
	})
	codec.List(c, &found.columns, func(c *codec.Codec, one *foundColumn) {
		c.Text(&one.table)
		c.Text(&one.name)
		codec.Number(c, &one.column.typ)
		c.Flag(&one.column.nullable)
	})
}
