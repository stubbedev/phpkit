package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type protectedToPrivate struct{}

var (
	protectedKinds = tokens.SetOf(token.Protected, tokens.PromotedProtected, token.ProtectedSet)
	narrowedParts  = memberModifiers.Or(memberTypeParts).Without(token.Var, token.PublicSet, tokens.TypeParenOpen,
		tokens.TypeParenClose)
)

func (protectedToPrivate) candidate(l *tokens.List) bool {
	return l.FoundAny(protectedKinds) && (l.FoundAll(token.Class, token.Final) || l.Found(token.Enum))
}

func (protectedToPrivate) fix(f *file) {
	closed := map[int]bool{}
	for _, e := range f.Elements() {
		is, known := closed[e.Class]
		if !known {
			is = f.isClosedClass(e.Class)
			closed[e.Class] = is
		}
		if is && e.Kind != tokens.ElementTrait && e.Kind != tokens.ElementCase {
			f.makePrivate(e)
		}
	}
}

func (f *file) makePrivate(e tokens.Element) {
	last := e.Index
	for {
		last = f.Prev(last)
		t := f.At(last)
		if t.Is(token.Final) && e.Kind == tokens.ElementConst {
			return
		}
		if !t.In(narrowedParts) {
			break
		}
	}
	for i := e.Index - 1; i >= last; i-- {
		switch f.At(i).Kind {
		case token.Protected:
			f.Set(i, tokens.Of(token.Private))
		case tokens.PromotedProtected:
			f.Set(i, tokens.Token{Kind: tokens.PromotedPrivate, Text: token.TextPrivate})
		case token.ProtectedSet:
			f.Set(i, tokens.Of(token.PrivateSet))
		}
	}
}

// isClosedClass tells whether no other class shares the protected members of the one at a place.
func (f *file) isClosedClass(i int) bool {
	if f.At(i).Is(token.Enum) {
		return true
	}
	if !f.At(i).Is(token.Class) || f.IsAnonymousClass(i) || f.ClassModifiers(i).Final == tokens.None {
		return false
	}
	name := f.Next(i)
	if f.At(f.Next(name)).Is(token.Extends) {
		return false
	}
	open := f.NextOf(name, leftBrace)
	use := f.NextOf(open, tokens.SetOf(tokens.UseTrait))
	return use == tokens.None || use > f.BlockEnd(open)
}
