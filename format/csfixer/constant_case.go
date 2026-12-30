package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type constantCase struct {
	onKind
	upper bool
}

func newConstantCase(o *options) fixer {
	return constantCase{onKind: onKind(token.Identifier), upper: o.choice(optionCase, valueLower, valueLower, valueUpper) == valueUpper}
}

var (
	notConstantCaseBefore = tokens.ObjectOperators.With(token.DoubleColon, token.Extends, token.Implements,
		token.InstanceOf, token.Namespace, token.New, token.NamespaceSeparator)
	notConstantCaseAfter = tokens.SetOf(token.DoubleColon, token.NamespaceSeparator, token.Equals)
)

func (r constantCase) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.Identifier) || !token.IsSpecialConstant(t.Text) {
			continue
		}
		before, after := f.At(f.Prev(i)), f.At(f.Next(i))
		if before.In(notConstantCaseBefore) || after.In(notConstantCaseAfter) || before.Is(token.Case) && after.Is(token.Semicolon) {
			continue
		}
		if r.upper {
			f.SetText(i, token.ToUpperASCII(t.Text))
		} else {
			f.SetText(i, token.ToLowerASCII(t.Text))
		}
	}
}
