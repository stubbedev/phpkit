package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitDataProviderStatic struct {
	onAll
	force bool
}

func newPhpUnitDataProviderStatic(o *options) fixer {
	return phpUnitDataProviderStatic{onAll: phpUnitCandidate, force: o.flag(optionForce, false)}
}

func (r phpUnitDataProviderStatic) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		var inserts []tokens.Slice
		for _, p := range f.dataProviders(open, end) {
			if body := f.NextOf(p.name, leftBrace); !r.force && body != tokens.None && f.usesThis(body, f.BlockEnd(body)) {
				continue
			}
			function := f.PrevOf(p.name, tokens.SetOf(token.Function))
			if f.MethodModifiers(function).Static == tokens.None {
				static := []tokens.Token{tokens.Of(token.Static), tokens.Space(oneSpace)}
				inserts = append(inserts, tokens.Slice{Index: function, Tokens: static})
			}
		}
		f.InsertAll(inserts)
	})
}

func (f *file) usesThis(start, end int) bool {
	for i := start; i <= end; i++ {
		if f.At(i) == phpUnitThisVariable {
			return true
		}
	}
	return false
}
