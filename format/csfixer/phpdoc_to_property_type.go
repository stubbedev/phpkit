package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocToPropertyType struct {
	onKind
	phpdocToType
}

func newPhpdocToPropertyType(o *options) fixer {
	return phpdocToPropertyType{onDoc, newPhpdocToType(o, codePropertyType, valueResource, token.TextNull)}
}

var (
	beforeUntyped    = tokens.SetOf(token.Private, token.Protected, token.Public, token.Static, token.Var)
	notPropertyTypes = []string{token.TextCallable, token.TextNever, token.TextVoid}
)

func (r phpdocToPropertyType) fix(f *file) {
	var added []tokens.Slice
	var own []string
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.Is(token.DocComment):
			own = append(own, ownTypes(t.Text)...)
		case t.In(classOrTrait):
			added = r.appendTypes(f, added, i, own)
		}
	}
	f.InsertAll(added)
}

// appendTypes adds the types for the properties of the class at a place.
func (r phpdocToPropertyType) appendTypes(f *file, added []tokens.Slice, class int, own []string) []tokens.Slice {
	open := f.NextOf(class, leftBrace)
	end := f.BlockEnd(open)
	for i := open; i < end; i++ {
		if f.At(i).Is(token.Function) {
			i = f.NextOf(i, bodyOrEnd)
			if f.At(i).Is(token.LeftBrace) {
				i = f.BlockEnd(i)
			}
			continue
		}
		if !f.At(i).Is(token.DocComment) {
			continue
		}
		properties := f.untypedProperties(i)
		if len(properties) == 0 {
			continue
		}
		t, ok := r.propertyType(f, i, properties)
		if !ok || slices.Contains(notPropertyTypes, t.name) || slices.Contains(own, t.name) || !r.fits(f, t) {
			continue
		}
		added = append(added, tokens.Slice{
			Index:  properties[0],
			Tokens: append(f.tokensOfType(t), tokens.Space(oneSpace)),
		})
		i = properties[len(properties)-1] + 1
	}
	return added
}

// untypedProperties gives the places of the variables that a docblock is about, when they are those of
// properties without a type.
func (f *file) untypedProperties(doc int) []int {
	i := f.Next(doc)
	for f.At(i).In(beforeUntyped) {
		i = f.Next(i)
	}
	if !f.At(i).Is(token.Variable) {
		return nil
	}
	var properties []int
	for ; i != tokens.None && !f.At(i).Is(token.Semicolon); i = f.Next(i) {
		if f.At(i).Is(token.Variable) {
			properties = append(properties, i)
		}
	}
	return properties
}

// propertyType gives the type that a docblock has for all of the properties.
func (r phpdocToPropertyType) propertyType(f *file, doc int, properties []int) (declaredType, bool) {
	types := map[string]declaredType{}
	for _, a := range f.tagsAt(doc, docs.TagVar) {
		name := a.Variable()
		if name == token.TextNone && len(properties) == 1 {
			name = f.At(properties[0]).Text
		}
		if !slices.ContainsFunc(properties, func(p int) bool { return f.At(p).Text == name }) {
			continue
		}
		t, ok := r.typeOf(f, a, doc)
		if !ok {
			continue
		}
		if was, known := types[name]; known && was != t {
			return declaredType{}, false
		}
		types[name] = t
	}
	first, ok := types[f.At(properties[0]).Text]
	if !ok || len(types) != len(properties) {
		return declaredType{}, false
	}
	for _, t := range types {
		if t != first {
			return declaredType{}, false
		}
	}
	return first, true
}
