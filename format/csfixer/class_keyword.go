package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type classKeyword struct{ onKind }

func (classKeyword) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.ConstantString) {
			continue
		}
		text := f.At(i).Text
		name := strings.TrimLeft(text[1:len(text)-1], token.TextNamespaceSeparator)
		name = strings.ReplaceAll(name, escapedBackslash, token.TextNamespaceSeparator)
		if f.classExists(name) {
			f.Clear(i)
			f.Insert(i, append(tokens.NameTokens(token.TextNamespaceSeparator+name), tokens.Of(token.DoubleColon), classConstant)...)
		}
	}
}

func (f *file) classExists(name string) bool {
	return nativeNamesOf(f.Version).declared[name] || f.ClassExists != nil && f.ClassExists(name)
}
