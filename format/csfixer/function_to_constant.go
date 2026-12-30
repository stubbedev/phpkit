package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	constantSAPI       = "PHP_SAPI"
	constantPHPVersion = "PHP_VERSION"
	constantPi         = "M_PI"
	thisVariable       = token.TextVariablePrefix + token.TextThis
)

type functionToConstant struct {
	onKind
	functions []string
}

var (
	lateClass         = []tokens.Token{tokens.Of(token.Static), tokens.Of(token.DoubleColon), classConstant}
	functionConstants = map[string][]tokens.Token{
		valueGetCalledClass: lateClass,
		valueGetClass:       {tokens.Name(token.TextSelf), tokens.Of(token.DoubleColon), classConstant},
		valueGetClassThis:   lateClass,
		valuePhpSapiName:    {tokens.Name(constantSAPI)},
		valuePhpversion:     {tokens.Name(constantPHPVersion)},
		valuePi:             {tokens.Name(constantPi)},
	}
)

func newFunctionToConstant(o *options) fixer {
	every := []string{valueGetCalledClass, valueGetClass, valueGetClassThis, valuePhpSapiName, valuePhpversion, valuePi}
	return functionToConstant{onKind(token.Identifier), o.texts(optionFunctions, every, every)}
}

func (r functionToConstant) fix(f *file) {
	for i := f.Len() - 4; i > 0; i-- {
		if !f.At(i).Is(token.Identifier) {
			continue
		}
		function := token.ToLowerASCII(f.At(i).Text)
		constant, ok := functionConstants[function]
		if !ok || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		if f.At(f.Next(open)).Is(token.RightParen) {
			if slices.Contains(r.functions, function) {
				f.callToTokens(i, constant)
			}
		} else if function == valueGetClass && slices.Contains(r.functions, valueGetClassThis) && f.hasOnlyThis(open) {
			f.callToTokens(i, functionConstants[valueGetClassThis])
		}
	}
}

// hasOnlyThis tells whether the only argument of a call is $this.
func (f *file) hasOnlyThis(open int) bool {
	at, end := f.Next(open), f.BlockEnd(open)
	for f.At(at).Is(token.LeftParen) {
		at = f.Next(at)
	}
	if !f.At(at).IsWord(token.Variable, thisVariable) {
		return false
	}
	at = f.Next(at)
	for at < end && f.At(at).Is(token.RightParen) {
		at = f.Next(at)
	}
	return at == end
}

func (f *file) callToTokens(name int, with []tokens.Token) {
	f.clearParentheses(f.Next(name))
	if len(with) > 1 {
		f.clearQualifier(name)
	}
	f.Clear(name)
	f.Insert(name, with...)
}
