package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitSetUpTearDownVisibility struct{ onAll }

const (
	phpUnitSetUp    = "setUp"
	phpUnitTearDown = "tearDown"
)

func (phpUnitSetUpTearDownVisibility) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		var inserts []tokens.Slice
		protected := tokens.Of(token.Protected)
		for i, seen := open+1, 0; i < end && seen < 2; i++ {
			if f.At(i).Is(token.LeftBrace) {
				i = f.BlockEnd(i)
				continue
			}
			if !f.At(i).Is(token.Function) || !isSetUpOrTearDown(f.At(f.Next(i)).Text) {
				continue
			}
			seen++
			switch visibility := f.MethodModifiers(i).Visibility; {
			case visibility == tokens.None:
				inserts = append(inserts, tokens.Slice{Index: i, Tokens: []tokens.Token{protected, tokens.Space(oneSpace)}})
			case f.At(visibility).Is(token.Public):
				f.Set(visibility, protected)
			}
		}
		f.InsertAll(inserts)
	})
}

func isSetUpOrTearDown(method string) bool {
	return token.EqualFoldASCII(method, phpUnitSetUp) || token.EqualFoldASCII(method, phpUnitTearDown)
}
