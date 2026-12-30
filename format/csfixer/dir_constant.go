package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type dirConstant struct{ onAll }

func (dirConstant) fix(f *file) {
	at := 0
	for {
		name, open, end, found := f.FindCall(token.TextDirname, at, f.Len()-1)
		if !found {
			return
		}
		at = open
		last, comma := f.Prev(end), tokens.None
		if f.At(last).Is(token.Comma) {
			last, comma = f.Prev(last), last
		}
		first := f.Next(open)
		if !f.At(last).Is(token.FileConst) || !f.At(first).Is(token.FileConst) {
			continue
		}
		if qualifier := f.Prev(name); f.At(qualifier).Is(token.NamespaceSeparator) {
			f.RemoveSpaceAfter(qualifier, tokens.Blanks)
			f.Clear(qualifier)
		}
		if comma != tokens.None {
			if !f.At(f.NextNonSpace(comma)).IsComment() {
				f.RemoveSpaceAfter(comma, tokens.Blanks)
			}
			f.ClearMerging(comma)
		}
		if !f.At(f.NextNonSpace(end)).IsComment() {
			f.RemoveSpaceBefore(end, tokens.Blanks)
		}
		f.ClearMerging(end)
		if !f.At(f.NextNonSpace(open)).IsComment() {
			f.RemoveSpaceBefore(open, tokens.Blanks)
		}
		f.RemoveSpaceAfter(open, tokens.Blanks)
		f.ClearMerging(open)
		f.Set(first, tokens.Token{Kind: token.DirConst, Text: token.ToUpperASCII(token.TextDirConst)})
		f.ClearMerging(name)
	}
}
