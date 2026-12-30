package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const optionIsNotTrimmed = "%s has %q, which is not trimmed"

type nativeConstantInvocation struct {
	onKind
	builtIn, namespaced, strict bool
	include, exclude            []string
}

var foldedConstants = []string{token.TextNull, token.TextFalse, token.TextTrue}

func newNativeConstantInvocation(o *options) fixer {
	return nativeConstantInvocation{
		onKind:     onKind(token.Identifier),
		builtIn:    o.flag(optionFixBuiltIn, true),
		include:    o.trimmedTexts(optionInclude, nil),
		exclude:    o.trimmedTexts(optionExclude, foldedConstants),
		namespaced: o.choice(optionScope, valueAll, valueNamespaced) == valueNamespaced,
		strict:     o.flag(optionStrict, true),
	}
}

func (o *options) trimmedTexts(name string, otherwise []string) []string {
	texts := o.texts(name, otherwise, nil)
	for _, t := range texts {
		if strings.Trim(t, tokens.Blanks) != t {
			o.refuse(optionIsNotTrimmed, name, t)
		}
	}
	return texts
}

func (r nativeConstantInvocation) fix(f *file) {
	imported := map[string]bool{}
	for _, use := range f.SingleImports() {
		if use.Kind == tokens.ImportConst {
			imported[use.Short] = true
		}
	}
	if !r.namespaced {
		r.fixRange(f, 0, f.Len()-1, imported)
		return
	}
	for _, n := range slices.Backward(f.Namespaces()) {
		if !n.IsGlobal() {
			r.fixRange(f, n.End, n.ScopeEnd, imported)
		}
	}
}

func (r nativeConstantInvocation) fixRange(f *file, start, end int, imported map[string]bool) {
	for i := end; i > start; i-- {
		if !f.At(i).Is(token.Identifier) || !f.IsConstant(i) {
			continue
		}
		name, before := f.At(i).Text, f.Prev(i)
		qualified := f.At(before).Is(token.NamespaceSeparator)
		if r.isNative(name, f.Version) {
			if !qualified && !imported[name] {
				f.Insert(i, tokens.Of(token.NamespaceSeparator))
			}
			continue
		}
		if r.strict && qualified && !f.At(f.Prev(before)).In(namePrefixes) {
			f.ClearMerging(before)
		}
	}
}

var namePrefixes = tokens.SetOf(token.Identifier, tokens.NamespaceOperator)

func (r nativeConstantInvocation) isNative(name string, v token.Version) bool {
	if lower := token.ToLowerASCII(name); slices.Contains(foldedConstants, lower) {
		same := func(other string) bool { return token.EqualFoldASCII(other, lower) }
		return (r.builtIn || slices.ContainsFunc(r.include, same)) && !slices.ContainsFunc(r.exclude, same)
	}
	return (slices.Contains(r.include, name) || r.builtIn && nativeNamesOf(v).constants[name]) && !slices.Contains(r.exclude, name)
}
