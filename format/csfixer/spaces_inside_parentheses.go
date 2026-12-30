package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type spacesInsideParentheses struct {
	onAny
	single bool
}

func newSpacesInsideParentheses(o *options) fixer {
	return spacesInsideParentheses{onAny(openParens), o.choice(optionSpace, valueNone, valueNone, valueSingle) == valueSingle}
}

func (r spacesInsideParentheses) fix(f *file) {
	for i := 0; i < f.Len(); i++ { //nolint:intrange // the rule puts tokens in
		if !f.At(i).In(openParens) {
			continue
		}
		if r.single {
			f.singleSpaceInside(i)
		} else {
			f.noSpaceInside(i)
		}
	}
}

func (f *file) noSpaceInside(open int) {
	if f.At(f.Prev(open)).Is(token.Array) {
		return
	}
	end := f.BlockEnd(open)
	if !f.At(f.NextNonSpace(open)).IsComment() {
		f.clearSpaceInLine(open + 1)
	}
	if !f.At(f.Prev(end)).Is(token.Comma) {
		f.clearSpaceInLine(end - 1)
	}
}

func (f *file) clearSpaceInLine(i int) {
	if t := f.At(i); t.IsWhitespace() && !t.HasNewline() {
		f.Clear(i)
	}
}

func (f *file) singleSpaceInside(open int) {
	end := f.BlockEnd(open)
	if end == open+2 && f.At(open+1).Text == oneSpace {
		f.Clear(open + 1)
		return
	}
	if f.Next(open) == end {
		return
	}
	if use := f.NextNonSpace(end); f.At(use).Is(tokens.UseLambda) {
		imports := f.NextOf(use, leftParen)
		f.singleSpaceAtEdges(imports, f.BlockEnd(imports))
	}
	f.singleSpaceAtEdges(open, end)
}

func (f *file) singleSpaceAtEdges(open, end int) {
	f.singleSpaceBeside(end-1, end, f.PrevNonSpace(end-1))
	f.singleSpaceBeside(open+1, open+1, f.NextNonSpace(open+1))
}

// singleSpaceBeside makes the token at a place one space when it is white space in a line without a
// comment beside it, and puts one in where there is none.
func (f *file) singleSpaceBeside(i, insert, beside int) {
	t := f.At(i)
	switch {
	case !t.IsWhitespace():
		f.Insert(insert, tokens.Space(oneSpace))
	case !t.HasNewline() && !f.At(beside).IsComment():
		f.Set(i, tokens.Space(oneSpace))
	}
}
