package yii

import (
	"strings"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/codec"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/internal/coding"
)

// findings are what one file tells of its classes. Includes tells that they need what is in the files that it includes, without
// which they are not whole.
type findings struct {
	behaviors []foundClass
	queries   []foundClass
	relations []foundRelation
	includes  bool
}

type foundClass struct{ of, class string }

type foundRelation struct {
	of string
	relation
}

// scan takes what is found in every source in order. A file whose findings need others is always read.
func (app *App) scan(r *reader, sources []string) {
	reading := coding.Reading[findings]{By: name, Find: find, Code: (*findings).code, Reads: Reads}
	reading.Take = func(path string, found *findings) phpfile.Sum {
		if found.includes {
			src := r.open(path)
			if src == nil {
				return nil
			}
			found = r.find(src.f)
		}
		app.add(found)
		return found.sum
	}
	if err := reading.Over(hostfs.NewReader(r.fsys), sources); err != nil {
		r.fail(err)
	}
}

// add takes in what a file tells. Later declarations win.
func (app *App) add(found *findings) {
	for _, b := range found.behaviors {
		app.behaviors[b.of] = appendNew(app.behaviors[b.of], b.class)
	}
	for _, q := range found.queries {
		app.finders[q.of], app.queries[q.class] = q.class, q.of
	}
	for _, rel := range found.relations {
		app.relations[extension.Member{Class: rel.of, Name: strings.ToLower(rel.getter)}] = rel.relation
	}
}

// sum is the phpfile.Sum of the file.
func (found *findings) sum() uint64 { return coding.Sum(found.code, (&findings{}).code) }

func (found *findings) code(c *codec.Codec) {
	codec.List(c, &found.behaviors, codeClass)
	codec.List(c, &found.queries, codeClass)
	codec.List(c, &found.relations, func(c *codec.Codec, rel *foundRelation) {
		c.Text(&rel.of)
		c.Text(&rel.getter)
		c.Text(&rel.model)
		c.Flag(&rel.many)
	})
	c.Flag(&found.includes)
}

func codeClass(c *codec.Codec, one *foundClass) {
	c.Text(&one.of)
	c.Text(&one.class)
}
