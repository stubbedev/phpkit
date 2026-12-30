package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionIsNull = "is_null"
	textQuestion   = string(rune(token.CharQuestion))
	textEquals     = string(rune(token.CharEquals))
)

type isNull struct{ onKind }

var equalities = identities.With(token.IsEqual, token.IsNotEqual)

func (isNull) fix(f *file) {
	at := 0
	for {
		name, open, end, found := f.FindCall(functionIsNull, at, f.Len()-1)
		if !found {
			return
		}
		at = open
		first := f.Next(open)
		if t := f.At(first); t.Is(token.RightParen) || t.Is(token.Ellipsis) {
			continue
		}
		if colon := f.Next(first); f.At(colon).Is(tokens.NamedArgumentColon) {
			if f.At(first).Text != token.TextHookValue {
				continue
			}
			f.ClearMerging(colon)
			f.ClearMerging(first)
			f.RemoveSpaceAfter(open, tokens.Blanks)
		}
		f.callToNullCheck(name, open, end)
		at = name
	}
}

func (f *file) callToNullCheck(name, open, end int) {
	identity := token.IsIdentical
	before := f.Prev(name)
	if f.At(before).Is(token.NamespaceSeparator) {
		f.RemoveSpaceAfter(before, tokens.Blanks)
		f.Clear(before)
		before = f.Prev(before)
	}
	if f.At(before).Is(token.Bang) {
		identity = token.IsNotIdentical
		f.RemoveSpaceAfter(before, tokens.Blanks)
		f.Clear(before)
	}
	left := f.At(f.Prev(name))
	wrapped := left.In(tokens.Casts) || left.In(equalities) || f.At(f.Next(end)).In(equalities)
	loose := f.bindsLooserThanIdentity(open, end)
	if comma := f.Prev(end); f.At(comma).Is(token.Comma) {
		f.ClearMerging(comma)
	}
	if !loose {
		f.RemoveSpaceBefore(end, tokens.Blanks)
		f.Clear(end)
		f.RemoveSpaceBefore(open, tokens.Blanks)
		f.RemoveSpaceAfter(open, tokens.Blanks)
		f.Clear(open)
	}
	check := []tokens.Token{tokens.Name(token.TextNull), tokens.Space(oneSpace), tokens.Of(identity), tokens.Space(oneSpace)}
	if wrapped {
		f.Insert(end+1, tokens.Of(token.RightParen))
		check = append([]tokens.Token{tokens.Of(token.LeftParen)}, check...)
	}
	f.Override(name, name, check)
}

// bindsLooserThanIdentity goes by the text of all tokens, as the tool does, so that it also finds a = in a
// string.
func (f *file) bindsLooserThanIdentity(open, end int) bool {
	for i := open; i <= end; i++ {
		switch f.At(i).Text {
		case textQuestion, textEquals, token.TextCoalesce:
			return true
		}
	}
	return false
}
