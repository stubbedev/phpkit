package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUselessPrintf struct{ onKind }

func (noUselessPrintf) fix(f *file) {
	calls := f.unwrapOnlyArguments(functionPrintf)
	f.InsertAll(tokensAt(calls, tokens.Of(token.Print), tokens.Space(oneSpace)))
}
