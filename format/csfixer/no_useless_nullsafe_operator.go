package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const variableThis = token.TextVariablePrefix + token.TextThis

type noUselessNullsafeOperator struct{ onAll }

func (noUselessNullsafeOperator) fix(f *file) {
	if f.Version < token.PHP80 {
		return
	}
	for i := range f.Len() {
		if f.At(i).Is(token.NullsafeObjectOperator) && f.At(f.Prev(i)).IsWord(token.Variable, variableThis) {
			f.Set(i, tokens.Of(token.ObjectOperator))
		}
	}
}
