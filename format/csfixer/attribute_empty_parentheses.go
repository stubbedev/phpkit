package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type attributeEmptyParentheses struct {
	onKind
	parentheses bool
}

var (
	attributes         = tokens.SetOf(token.Attribute)
	attributeEnds      = tokens.SetOf(token.Comma, tokens.AttributeClose)
	attributeNameStops = attributeEnds.With(token.LeftParen)
)

func newAttributeEmptyParentheses(o *options) fixer {
	return attributeEmptyParentheses{onKind(token.Attribute), o.flag(optionUseParentheses, false)}
}

func (r attributeEmptyParentheses) fix(f *file) {
	for i := f.NextOf(0, attributes); i != tokens.None; i = f.NextOf(i, attributes) {
		for !f.At(i).Is(tokens.AttributeClose) {
			if stop := f.NextOf(i, attributeNameStops); r.parentheses {
				f.addParentheses(stop)
			} else {
				f.removeParentheses(stop)
			}
			i = f.NextOf(i, attributeNameStops)
			if f.At(i).Is(token.LeftParen) {
				i = f.NextOf(f.BlockEnd(i), attributeEnds)
			}
			if f.At(i).Is(token.Comma) {
				i = f.Next(i)
			}
		}
	}
}
