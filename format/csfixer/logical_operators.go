package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type logicalOperators struct{ onAny }

func (logicalOperators) fix(f *file) {
	for i := range f.Len() {
		switch f.At(i).Kind {
		case token.And:
			f.Set(i, tokens.Of(token.BooleanAnd))
		case token.Or:
			f.Set(i, tokens.Of(token.BooleanOr))
		}
	}
}
