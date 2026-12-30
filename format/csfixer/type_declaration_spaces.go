package csfixer

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type typeDeclarationSpaces struct {
	onAny
	functions, properties, constants bool
}

func newTypeDeclarationSpaces(o *options) fixer {
	elements := o.texts(optionElements, []string{valueFunction, valueProperty}, []string{valueFunction, valueProperty, valueConstant})
	return typeDeclarationSpaces{
		onAny:      onAny(tokens.Classy.Or(tokens.Functions)),
		functions:  slices.Contains(elements, valueFunction),
		properties: slices.Contains(elements, valueProperty),
		constants:  slices.Contains(elements, valueConstant),
	}
}

var typedModifiers = tokens.SetScopes.With(token.Private, token.Protected, token.Public, token.Static, token.Var, token.Final, token.Readonly)

func (r typeDeclarationSpaces) fix(f *file) {
	var ends []int
	if r.properties || r.constants {
		for _, e := range f.Elements() {
			switch {
			case r.properties && e.Kind == tokens.ElementProperty:
				ends = f.appendPropertyType(ends, e.Index)
			case r.constants && e.Kind == tokens.ElementConst:
				ends = f.appendConstantType(ends, e.Index)
			}
		}
	}
	if r.functions {
		for i := range f.Len() {
			if !f.At(i).In(tokens.Functions) {
				continue
			}
			for _, p := range f.Parameters(i) {
				if p.Type != nil {
					ends = append(ends, p.Type.End)
				}
			}
		}
	}
	slices.SortFunc(ends, func(a, b int) int { return cmp.Compare(b, a) })
	for _, end := range ends {
		f.EnsureSpaceAt(end+1, 0, oneSpace)
	}
}

func (f *file) appendPropertyType(ends []int, property int) []int {
	modifier := f.PrevOf(property, typedModifiers)
	if end := f.Prev(property); modifier != tokens.None && end != modifier {
		return append(ends, end)
	}
	return ends
}

func (f *file) appendConstantType(ends []int, constant int) []int {
	name := f.Prev(f.NextOf(constant, tokens.SetOf(token.Equals)))
	if !f.At(name).Is(token.Identifier) {
		return ends
	}
	if end := f.Prev(name); !f.At(end).Is(token.Const) {
		return append(ends, end)
	}
	return ends
}
