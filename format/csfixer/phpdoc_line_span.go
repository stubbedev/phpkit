package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocLineSpan struct {
	onKind
	class, function, other string
	elements               map[tokens.ElementKind]string
}

func newPhpdocLineSpan(o *options) fixer {
	property := o.lineSpan(optionProperty, valueMulti)
	return phpdocLineSpan{
		onKind:   onDoc,
		class:    o.lineSpan(optionClass, valueMulti),
		function: o.lineSpan(optionFunction, valueMulti),
		other:    o.lineSpan(optionOther, token.TextNone),
		elements: map[tokens.ElementKind]string{
			tokens.ElementProperty: property,
			tokens.ElementPromoted: property,
			tokens.ElementMethod:   o.lineSpan(optionMethod, valueMulti),
			tokens.ElementConst:    o.lineSpan(optionConst, valueMulti),
			tokens.ElementTrait:    o.lineSpan(optionTraitImport, token.TextNone),
			tokens.ElementCase:     o.lineSpan(optionCase, valueMulti),
		},
	}
}

// lineSpan gives how docblocks are to be written, or nothing when they stay as they are.
func (o *options) lineSpan(name, otherwise string) string {
	if v, ok := o.value(name); ok && v == nil {
		return token.TextNone
	}
	return o.choice(name, otherwise, valueSingle, valueMulti)
}

var elementParts = nameKinds.Or(tokens.Promotions).Or(tokens.SetScopes).Or(typeOperators).With(token.Public, token.Protected,
	token.Private, token.Final, token.Abstract, token.Comment, token.Var, token.Static, tokens.ArrayTypeHint,
	tokens.NullableType, token.Attribute, token.Readonly)

func (r phpdocLineSpan) fix(f *file) {
	handled := map[int]bool{}
	span := func(doc int, as string) {
		if f.At(doc).Is(token.DocComment) {
			handled[doc] = true
			f.spanDoc(doc, as)
		}
	}
	for _, e := range f.Elements() {
		span(f.elementDoc(e.Index), r.elements[e.Kind])
	}
	for i := f.Len() - 1; i > 0; i-- {
		switch t := f.At(i); {
		case handled[i]:
		case f.isNamedFunction(i):
			if doc := f.elementDoc(i); !handled[doc] {
				span(doc, r.function)
			}
		case t.Is(token.DocComment):
			f.spanDoc(i, r.other)
		case t.IsClassy():
			span(f.elementDoc(i), r.class)
		}
	}
}

// elementDoc gives the place of what is before all that belongs to the declaration at a place, where its
// docblock is if it has one.
func (f *file) elementDoc(i int) int {
	for {
		i = f.PrevNonSpace(i)
		if f.At(i).Is(tokens.AttributeClose) {
			i = f.BlockStart(i)
		}
		if !f.At(i).In(elementParts) {
			return i
		}
	}
}

func (f *file) spanDoc(i int, as string) {
	b := docs.Parse(f.At(i).Text)
	switch as {
	case valueMulti:
		b.MakeMultiLine(f.DetectIndent(i), f.Newline)
	case valueSingle:
		b.MakeSingleLine()
	}
	f.SetText(i, b.String())
}
