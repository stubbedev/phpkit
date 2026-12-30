package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type explicitIndirectVariable struct{ onKind }

func (explicitIndirectVariable) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		name := f.At(i)
		if !name.Is(token.Variable) {
			continue
		}
		open, end := tokens.DynamicVarOpen, tokens.DynamicVarClose
		switch before := f.At(f.Prev(i)); {
		case before.Is(token.Dollar):
		case before.IsObjectOperator():
			open, end = tokens.DynamicPropOpen, tokens.DynamicPropClose
		default:
			continue
		}
		f.Override(i, i, []tokens.Token{tokens.Of(token.LeftBrace).WithKind(open), name, tokens.Of(token.RightBrace).WithKind(end)})
	}
}
