package nette

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	htmlGetter    = "get"
	htmlSetter    = "set"
	htmlAdder     = "add"
	htmlPrefixLen = 3
	eventPrefix   = "on"
	getterPrefix  = "get"
	isserPrefix   = "is"
	magicArgument = "args"
)

var universalCrates = [...]string{classDefaultTemplate, classRow, classActiveRow, classSessionSection, classSimpleIdentity, classHtml}

func (r resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	switch {
	case x.Class.Extends(classHtml):
		t, ok := htmlMethod(dst, x)
		return analyzer.ResolvedMethod{Callable: t}, ok
	case smart(x.Class) && strings.HasPrefix(x.Name, eventPrefix):
		if _, ok := x.Class.Property(x.Name); ok {
			return analyzer.ResolvedMethod{Callable: extension.Variadic(dst, magicArgument, dst.Void())}, true
		}
	}
	return analyzer.ResolvedMethod{}, false
}

func htmlMethod(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if len(x.Name) <= htmlPrefixLen {
		return types.Type{}, false
	}
	switch x.Name[:htmlPrefixLen] {
	case htmlGetter:
		return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Mixed(types.MixedAny)}), true
	case htmlSetter, htmlAdder:
		self := x.Receiver
		if self.Kind() != types.KindNamed {
			self = dst.Named(x.Class.Name(), types.Exact)
		}
		return extension.Variadic(dst, magicArgument, dst.Import(self)), true
	}
	return types.Type{}, false
}

func smart(k codex.Class) bool { return k.Extends(classSmartObject) || k.Extends(classLegacyObject) }

func (r resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	for _, crate := range universalCrates {
		if x.Class.Extends(crate) {
			return dst.Mixed(types.MixedAny), true
		}
	}
	if !smart(x.Class) {
		return types.Type{}, false
	}
	for _, prefix := range [...]string{getterPrefix, isserPrefix} {
		if look, ok := x.Class.Method(prefix + x.Name); ok {
			return look.Type(dst), true
		}
	}
	return types.Type{}, false
}
