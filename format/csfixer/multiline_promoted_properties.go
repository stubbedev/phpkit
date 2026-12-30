package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type multilinePromotedProperties struct {
	onAny
	keepBlankLines bool
	least          int
}

func newMultilinePromotedProperties(o *options) fixer {
	return multilinePromotedProperties{
		onAny:          onAny(tokens.Promotions),
		keepBlankLines: o.flag(optionKeepBlankLines, false),
		least:          o.number(optionMinimumNumberOfParameters, 1),
	}
}

var keepsLines = tokens.Comments.With(token.Attribute)

func (r multilinePromotedProperties) fix(f *file) {
	for _, e := range f.Elements() {
		if e.Kind != tokens.ElementMethod {
			continue
		}
		open := f.NextOf(e.Index, leftParen)
		end := f.BlockEnd(open)
		variables := 0
		promoted, fixed := false, false
		for i := open + 1; i < end; i++ {
			t := f.At(i)
			if t.Is(token.Variable) {
				variables++
			}
			promoted = promoted || t.In(tokens.Promotions)
			fixed = fixed || t.In(keepsLines)
		}
		switch {
		case !promoted:
		case variables >= r.least:
			r.breakParameters(f, open, end)
		case !fixed:
			f.joinParameters(open, end)
		}
	}
}

func (f *file) joinParameters(open, end int) {
	for i := end - 1; i > open; i-- {
		if !f.At(i).IsWhitespace() || !f.At(i).HasNewline() {
			continue
		}
		if i == open+1 || i == end-1 {
			f.Clear(i)
		} else {
			f.Set(i, tokens.Space(oneSpace))
		}
	}
}

func (r multilinePromotedProperties) breakParameters(f *file, open, end int) {
	line := f.Newline + f.DetectIndent(open)
	f.EnsureSpaceAt(end-1, 1, line)
	i := f.Prev(end)
	if !f.At(i).Is(token.Comma) {
		i = end
	}
	for i > open {
		i = f.Prev(i)
		switch t := f.At(i); {
		case t.ClosesBlock():
			i = f.BlockStart(i)
		case t.Is(token.LeftParen), t.Is(token.Comma):
			if space := f.At(i + 1); !r.keepBlankLines || !space.IsWhitespace() || !space.HasNewline() {
				f.EnsureSpaceAt(i+1, 0, line+f.Indent)
			}
		}
	}
}
