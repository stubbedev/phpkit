package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type nullableTypeDeclarationForDefaultNullValue struct{ nullable bool }

func newNullableTypeDeclarationForDefaultNullValue(o *options) fixer {
	return nullableTypeDeclarationForDefaultNullValue{o.flag(optionUseNullableTypeDeclaration, true)}
}

var promotionModifiers = tokens.Promotions.Or(tokens.SetScopes).With(token.Readonly)

func (nullableTypeDeclarationForDefaultNullValue) candidate(l *tokens.List) bool {
	return l.Found(token.Variable) && l.FoundAny(tokens.Functions)
}

func (r nullableTypeDeclarationForDefaultNullValue) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(tokens.Functions) {
			continue
		}
		for _, p := range slices.Backward(f.Parameters(i)) {
			if p.Type == nil || !token.EqualFoldASCII(p.Default, token.TextNull) ||
				token.EqualFoldASCII(p.Type.Name, token.TextMixed) || token.EqualFoldASCII(p.Type.Name, token.TextNull) ||
				p.Type.Nullable == r.nullable {
				continue
			}
			if r.nullable {
				f.addNull(p.Type)
			} else if !f.At(f.Prev(p.Type.Start)).In(promotionModifiers) {
				f.removeNull(p.Type)
			}
		}
	}
}

func isCompositeType(name string) bool {
	return strings.ContainsRune(name, token.CharVerticalBar) || isIntersection(name)
}

func isIntersection(name string) bool {
	return strings.ContainsRune(name, token.CharAmpersand)
}

func (f *file) addNull(t *tokens.Type) {
	if !isCompositeType(t.Name) {
		f.Insert(t.Start, tokens.Of(token.Question).WithKind(tokens.NullableType))
		return
	}
	null := []tokens.Token{tokens.Of(token.BitwiseOr).WithKind(tokens.TypeAlternation), tokens.Name(token.TextNull)}
	if !strings.ContainsRune(t.Name, token.CharVerticalBar) {
		f.Insert(t.End+1, append([]tokens.Token{tokens.Of(token.RightParen).WithKind(tokens.TypeParenClose)}, null...)...)
		f.Insert(t.Start, tokens.Of(token.LeftParen).WithKind(tokens.TypeParenOpen))
		return
	}
	f.Insert(t.End+1, null...)
}

func (f *file) removeNull(t *tokens.Type) {
	if !isCompositeType(t.Name) {
		f.dropBefore(t.Start)
		return
	}
	null := t.Start
	for !f.At(null).IsWord(token.Identifier, token.TextNull) {
		null++
	}
	if null == t.Start {
		f.dropBefore(null)
		if next := f.Next(null); f.At(next).Is(tokens.TypeAlternation) {
			f.dropBefore(next)
		}
	} else {
		f.dropAfter(null)
		if prev := f.Prev(null); f.At(prev).Is(tokens.TypeAlternation) {
			f.dropAfter(prev)
		}
	}
	if isIntersection(t.Name) && strings.Count(t.Name, string(rune(token.CharVerticalBar))) == 1 {
		f.dropBefore(f.NextOf(t.Start-1, tokens.SetOf(tokens.TypeParenOpen)))
		f.dropAfter(f.PrevOf(t.End+1, tokens.SetOf(tokens.TypeParenClose)))
	}
}

// dropBefore clears a token and the white space after it.
func (f *file) dropBefore(i int) {
	f.RemoveSpaceAfter(i, tokens.Blanks)
	f.ClearMerging(i)
}

// dropAfter clears a token and the white space before it.
func (f *file) dropAfter(i int) {
	f.RemoveSpaceBefore(i, tokens.Blanks)
	f.ClearMerging(i)
}
