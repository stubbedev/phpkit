package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnneededFinalMethod struct {
	privateMethods bool
}

func newNoUnneededFinalMethod(o *options) fixer {
	return noUnneededFinalMethod{privateMethods: o.flag(optionPrivateMethods, true)}
}

func (noUnneededFinalMethod) candidate(l *tokens.List) bool {
	return l.FoundAll(token.Final, token.Function) && l.FoundAny(closableClasses)
}

func (r noUnneededFinalMethod) fix(f *file) {
	for _, e := range f.Elements() {
		if e.Kind != tokens.ElementMethod {
			continue
		}
		m := f.MethodModifiers(e.Index)
		if m.Final == tokens.None || !r.isUnneeded(f, e, m) {
			continue
		}
		f.Clear(m.Final)
		if f.At(m.Final + 1).IsWhitespace() {
			f.Clear(m.Final + 1)
		}
	}
}

func (r noUnneededFinalMethod) isUnneeded(f *file, method tokens.Element, m tokens.Modifiers) bool {
	if f.At(method.Class).Is(token.Enum) || f.ClassModifiers(method.Class).Final != tokens.None {
		return true
	}
	return r.privateMethods && f.At(m.Visibility).Is(token.Private) &&
		!token.EqualFoldASCII(f.At(f.Next(method.Index)).Text, token.TextConstructor)
}
