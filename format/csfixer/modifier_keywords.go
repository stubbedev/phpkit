package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type modifierKeywords struct {
	onAny
	constants, methods, properties bool
}

func newModifierKeywords(o *options) fixer {
	all := []string{valueConst, valueMethod, valueProperty}
	elements := o.texts(optionElements, all, all)
	return modifierKeywords{
		onAny:      onAny(tokens.Classy),
		constants:  slices.Contains(elements, valueConst),
		methods:    slices.Contains(elements, valueMethod),
		properties: slices.Contains(elements, valueProperty),
	}
}

func (r modifierKeywords) wants(kind tokens.ElementKind) bool {
	switch kind {
	case tokens.ElementConst:
		return r.constants
	case tokens.ElementMethod:
		return r.methods
	case tokens.ElementProperty, tokens.ElementPromoted:
		return r.properties
	default:
		return false
	}
}

func (r modifierKeywords) fix(f *file) {
	for _, e := range slices.Backward(f.Elements()) {
		if r.wants(e.Kind) {
			f.orderModifiers(e)
		}
	}
}

// elementHead is the places of what is before the name of an element, or None.
type elementHead struct {
	finality, visibility, setVisibility, static, readonly, typeStart int
	before                                                           int
}

func (f *file) elementHead(e tokens.Element) elementHead {
	h := elementHead{
		finality: tokens.None, visibility: tokens.None, setVisibility: tokens.None, static: tokens.None,
		readonly: tokens.None, typeStart: tokens.None,
	}
	typed := e.Kind == tokens.ElementProperty || e.Kind == tokens.ElementPromoted
	for i := f.Prev(e.Index); ; i = f.Prev(i) {
		switch t := f.At(i); {
		case t.IsAmpersand():
		case t.Is(token.Abstract), t.Is(token.Final):
			h.finality = i
		case t.Is(token.Static):
			h.static = i
		case t.Is(token.Readonly):
			h.readonly = i
		case t.In(tokens.SetScopes):
			h.setVisibility = i
		case typed && t.In(memberTypeParts):
			h.typeStart = i
		case t.In(memberModifiers), t.In(tokens.Promotions):
			h.visibility = i
		default:
			h.before = i
			return h
		}
	}
}

func (f *file) orderModifiers(e tokens.Element) {
	h := f.elementHead(e)
	if e.Kind == tokens.ElementProperty && f.At(h.before).Is(token.Comma) {
		return
	}
	at := e.Index
	if h.typeStart != tokens.None {
		at = h.typeStart
	}
	last := h.static
	if last == tokens.None {
		last = h.readonly
	}
	at = f.placeModifier(last, at)
	at = f.placeModifier(h.setVisibility, at)
	switch {
	case h.visibility == tokens.None:
		public := tokens.Of(token.Public)
		if e.Kind == tokens.ElementPromoted {
			public = public.WithKind(tokens.PromotedPublic)
		}
		f.Insert(at, public, tokens.Space(oneSpace))
	case f.At(h.visibility).Is(token.Var):
		f.Set(h.visibility, tokens.Of(token.Public))
	}
	at = f.placeModifier(h.visibility, at)
	f.placeModifier(h.finality, at)
}

// placeModifier puts the modifier from one place right before another, unless there is none, and gives
// where it is then.
func (f *file) placeModifier(from, to int) int {
	if from == tokens.None {
		return to
	}
	if f.At(from+1).Text == oneSpace && (from+2 == to || from+3 == to && f.At(from+2).IsAmpersand()) {
		return from
	}
	f.Insert(to, f.At(from), tokens.Space(oneSpace))
	f.Clear(from)
	if f.At(from + 1).IsWhitespace() {
		f.Clear(from + 1)
	}
	return to
}
