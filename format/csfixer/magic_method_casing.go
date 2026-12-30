package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type magicMethodCasing struct{}

var magicMethodUses = tokens.ObjectOperators.With(token.Function, token.DoubleColon)

func (magicMethodCasing) candidate(l *tokens.List) bool {
	return l.Found(token.Identifier) && l.FoundAny(magicMethodUses)
}

var magicMethods = func() map[string]string {
	all := map[string]string{}
	for _, name := range [...]string{
		token.TextCall, token.TextCallStatic, token.TextCloneMethod, token.TextConstructor, token.TextDebugInfo,
		token.TextDestructor, token.TextGet, token.TextInvoke, token.TextIssetMethod, token.TextSerializeMethod,
		token.TextSet, token.TextSetState, token.TextSleep, token.TextToString, token.TextUnserializeMethod,
		token.TextUnsetMethod, token.TextWakeup,
	} {
		all[token.ToLowerASCII(name)] = name
	}
	return all
}()

func (magicMethodCasing) fix(f *file) {
	depth := 0
	for i := 1; i < f.Len()-2; i++ {
		switch t := f.At(i); {
		case depth == 0 && t.IsClassy():
			depth = 1
			i = f.NextOf(i, leftBrace)
		case depth > 0 && t.Is(token.LeftBrace):
			depth++
		case depth > 0 && t.Is(token.RightBrace):
			depth--
		case t.Is(token.Identifier) && strings.HasPrefix(t.Text, token.TextMagicPrefix):
			name, ok := magicMethods[token.ToLowerASCII(t.Text)]
			if ok && name != t.Text && f.namesMagicMethod(i, name, depth > 0) {
				f.SetText(i, name)
			}
		}
	}
}

func (f *file) namesMagicMethod(i int, name string, inClass bool) bool {
	if !f.At(f.Next(i)).Is(token.LeftParen) {
		return false
	}
	switch before := f.At(f.Prev(i)); {
	case before.Is(token.Function):
		return inClass
	case before.Is(token.DoubleColon):
		return name == token.TextCallStatic || name == token.TextSetState
	default:
		return before.IsObjectOperator()
	}
}
