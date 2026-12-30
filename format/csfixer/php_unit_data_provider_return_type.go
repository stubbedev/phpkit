package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitDataProviderReturnType struct{ onAll }

func (phpUnitDataProviderReturnType) fix(f *file) {
	iterable := tokens.Name(token.TextIterable)
	f.eachTestCase(func(open, end int) {
		for _, p := range slices.Backward(f.dataProviders(open, end)) {
			declared := f.ReturnType(p.name)
			if declared == nil {
				closing := f.BlockEnd(f.NextOf(p.name, leftParen))
				f.Insert(closing+1, tokens.Of(token.Colon).WithKind(tokens.TypeColon), tokens.Space(oneSpace), iterable)
				continue
			}
			if declared.Name != token.TextIterable && f.Text(declared.Start, declared.End) == declared.Name {
				f.Override(declared.Start, declared.End, []tokens.Token{iterable})
			}
		}
	})
}
