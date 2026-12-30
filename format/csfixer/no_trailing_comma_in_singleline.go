package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noTrailingCommaInSingleline struct {
	inArguments, inArray, inDestructuring, inImport bool
}

var trailingCommaElements = []string{valueArguments, valueArray, valueArrayDestructuring, valueGroupImport}

func newNoTrailingCommaInSingleline(o *options) fixer {
	in := o.texts(optionElements, trailingCommaElements, trailingCommaElements)
	return noTrailingCommaInSingleline{
		inArguments:     slices.Contains(in, valueArguments),
		inArray:         slices.Contains(in, valueArray),
		inDestructuring: slices.Contains(in, valueArrayDestructuring),
		inImport:        slices.Contains(in, valueGroupImport),
	}
}

var (
	listEnds = tokens.SetOf(token.RightParen, tokens.ArrayBracketClose, tokens.DestructuringClose, tokens.GroupImportClose)
	callees  = calledBlocks.With(token.Unset, token.Isset, token.Variable, token.Class)
)

func (noTrailingCommaInSingleline) candidate(l *tokens.List) bool {
	return l.Found(token.Comma) && l.FoundAny(listEnds)
}

func (r noTrailingCommaInSingleline) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		comma := f.Prev(i)
		if !f.At(i).In(listEnds) || !f.At(comma).Is(token.Comma) {
			continue
		}
		open := f.BlockStart(i)
		if f.HasNewline(open, i) || !r.applies(f, open) {
			continue
		}
		for f.At(comma).Is(token.Comma) {
			f.ClearMerging(comma)
			comma = f.Prev(comma)
		}
		f.RemoveSpaceAfter(comma, tokens.Blanks)
	}
}

func (r noTrailingCommaInSingleline) applies(f *file, open int) bool {
	switch f.At(open).Kind {
	case tokens.ArrayBracketOpen:
		return r.inArray
	case tokens.DestructuringOpen:
		return r.inDestructuring
	case tokens.GroupImportOpen:
		return r.inImport
	}
	before := f.Prev(open)
	switch t := f.At(before); {
	case t.Is(token.Array):
		return r.inArray
	case t.Is(token.List):
		return r.inDestructuring
	case t.Is(token.Identifier):
		return r.inArguments && !f.InAttribute(before)
	default:
		return r.inArguments && t.In(callees)
	}
}
