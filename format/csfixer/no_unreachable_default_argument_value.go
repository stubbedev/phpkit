package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnreachableDefaultArgumentValue struct{ onAny }

func (noUnreachableDefaultArgumentValue) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).In(tokens.Functions) {
			f.removeUnreachableDefaults(i)
		}
	}
}

func (f *file) removeUnreachableDefaults(function int) {
	required := false
	for _, p := range slices.Backward(f.Parameters(function)) {
		switch {
		case f.At(f.Prev(p.Index)).Is(token.Ellipsis):
		case p.Default == token.TextNone:
			required = true
		case !required:
		case token.EqualFoldASCII(p.Default, token.TextNull) && p.Type != nil && !p.Type.Nullable:
		default:
			f.removeDefault(p.Index)
		}
	}
}

func (f *file) removeDefault(name int) {
	end := f.defaultEnd(name)
	for i := f.Next(name); i != tokens.None && i <= end; i = f.Next(i) {
		space := f.PrevNonEmpty(i)
		if f.At(space).IsWhitespace() && !f.At(f.PrevNonSpace(space)).IsComment() {
			f.ClearMerging(space)
		}
		f.ClearMerging(i)
	}
}

var defaultEnds = tokens.SetOf(token.Comma, tokens.HookOpen)

func (f *file) defaultEnd(name int) int {
	i := f.Next(name)
	for i != tokens.None && !f.At(i).In(defaultEnds) {
		if f.At(i).OpensBlock() {
			i = f.BlockEnd(i)
		}
		i = f.Next(i)
	}
	return f.Prev(i)
}
