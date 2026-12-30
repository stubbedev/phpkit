package csfixer

import (
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

var docTypeGroups = map[string][]string{
	valueAlias: {valueBoolean, valueDouble, valueInteger},
	valueMeta: {
		phpdoc.TextThis, token.TextFalse, token.TextMixed, token.TextParent, valueResource, valueScalar,
		token.TextSelf, token.TextStatic, token.TextTrue, token.TextVoid,
	},
	valueSimple: {
		token.TextArray, token.TextBool, token.TextCallable, token.TextFloat, token.TextInt,
		token.TextIterable, token.TextNull, token.TextObject, token.TextString,
	},
}

type phpdocTypes struct {
	onKind
	types map[string]bool
}

func newPhpdocTypes(o *options) fixer {
	r := phpdocTypes{onKind: onDoc, types: map[string]bool{}}
	groups := slices.Sorted(maps.Keys(docTypeGroups))
	var all []string
	for _, group := range groups {
		all = append(all, docTypeGroups[group]...)
	}
	for _, group := range o.texts(optionGroups, groups, groups) {
		for _, name := range docTypeGroups[group] {
			r.types[name] = true
		}
	}
	for _, name := range o.texts(optionExclude, nil, all) {
		delete(r.types, name)
	}
	return r
}

func (r phpdocTypes) fix(f *file) {
	f.replaceDocTypes(func(name string) string {
		if lower := token.ToLowerASCII(name); r.types[lower] {
			return lower
		}
		return name
	})
}
