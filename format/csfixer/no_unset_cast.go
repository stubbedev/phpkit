package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnsetCast struct{ onKind }

func (noUnsetCast) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if f.At(i).Is(token.UnsetCast) {
			f.unsetCastToNull(i)
		}
	}
}

func (f *file) unsetCastToNull(cast int) {
	assignment, variable := f.Prev(cast), f.Next(cast)
	if !f.At(assignment).Is(token.Equals) || !f.At(variable).Is(token.Variable) || !f.At(f.Next(variable)).In(statementEnds) {
		return
	}
	spaced := f.At(assignment + 1).IsWhitespace()
	f.ClearMerging(cast)
	f.ClearMerging(variable)
	if !spaced {
		f.Insert(assignment+1, tokens.Space(oneSpace))
	}
	f.Insert(assignment+2, tokens.Name(token.TextNull))
}
