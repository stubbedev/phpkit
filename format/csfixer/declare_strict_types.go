package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const directiveStrictTypes = "strict_types"

type declareStrictTypes struct {
	onlyPHP
	strategy string
}

func newDeclareStrictTypes(o *options) fixer {
	strategy := o.choice(optionStrategy, valueEnforce, valueRemove, valueAddWhenMissing, valueEnforce)
	if o.flag(optionPreserveExistingDeclaration, false) {
		if strategy != valueEnforce {
			o.refuse(optionIs, optionPreserveExistingDeclaration, true)
		}
		strategy = valueAddWhenMissing
	}
	return declareStrictTypes{strategy: strategy}
}

// strictDeclare is a declare with strict_types: its places, and those of the name and value.
type strictDeclare struct {
	keyword, open, end int
	name, value        int
}

func (r declareStrictTypes) fix(f *file) {
	d, found := f.strictDeclare()
	switch {
	case r.strategy == valueRemove:
		if found {
			f.removeStrictTypes(d)
		}
	case !found:
		f.insertStrictTypes(f.openTag())
	default:
		f.SetText(d.name, token.ToLowerASCII(f.At(d.name).Text))
		if r.strategy == valueEnforce {
			f.SetText(d.value, textOne)
		}
	}
}

func (f *file) strictDeclare() (strictDeclare, bool) {
	for i := range f.Len() {
		if !f.At(i).Is(token.Declare) {
			continue
		}
		open := f.Next(i)
		end := f.BlockEnd(open)
		at := f.FindSequence(open, end, tokens.Match{Kind: token.Identifier, Text: directiveStrictTypes},
			tokens.Match{Kind: token.Equals}, tokens.Match{Kind: token.IntegerLiteral})
		if at != nil {
			return strictDeclare{keyword: i, open: open, end: end, name: at[0], value: at[2]}, true
		}
	}
	return strictDeclare{}, false
}

func (f *file) removeStrictTypes(d strictDeclare) {
	if !f.declaresMore(d) {
		f.clearBackwards(d.keyword, f.Next(d.end))
		return
	}
	f.clearBackwards(d.name, d.value)
	comma := f.Prev(d.name)
	after := d.value
	if !f.At(comma).Is(token.Comma) {
		comma = f.Next(d.value)
		after = comma
	}
	if f.At(comma).Is(token.Comma) {
		f.ClearMerging(comma)
		f.RemoveSpaceBefore(f.Next(after), token.TextBlanks)
	}
}

func (f *file) declaresMore(d strictDeclare) bool {
	for i := f.Next(d.open); i < d.end; i = f.Next(i) {
		if i != d.name && f.At(i).Is(token.Identifier) {
			return true
		}
	}
	return false
}

func (f *file) clearBackwards(start, end int) {
	for i := end; i >= start; i-- {
		if !f.At(i).IsEmpty() {
			f.ClearMerging(i)
		}
	}
}

func (f *file) insertStrictTypes(tag int) {
	declare := []tokens.Token{
		tokens.Of(token.Declare), tokens.Of(token.LeftParen), tokens.Name(directiveStrictTypes), tokens.Of(token.Equals),
		{Kind: token.IntegerLiteral, Text: textOne},
		tokens.Of(token.RightParen), tokens.Of(token.Semicolon),
	}
	f.Insert(tag+1, declare...)
	if text := f.At(tag).Text; !strings.Contains(text, oneSpace) || strings.Contains(text, token.TextNewline) {
		f.SetText(tag, strings.Trim(text, tokens.Blanks)+oneSpace)
	}
	next := tag + len(declare) + 1
	switch {
	case next == f.Len():
	case f.At(next).IsWhitespace():
		f.SetText(next, f.Newline+strings.TrimLeft(f.At(next).Text, token.TextBlanks))
	default:
		f.Insert(next, tokens.Space(f.Newline))
	}
}
