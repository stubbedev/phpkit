package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type switchCaseSemicolonToColon struct{ onKind }

func (switchCaseSemicolonToColon) fix(f *file) {
	for _, c := range f.Controls(switchOnly) {
		if c.Default != nil {
			f.colonForSemicolon(c.Default.Open)
		}
		for _, k := range c.Cases {
			f.colonForSemicolon(k.Open)
		}
	}
}

func (f *file) colonForSemicolon(i int) {
	if f.At(i).Is(token.Semicolon) {
		f.Set(i, tokens.Of(token.Colon))
	}
}
