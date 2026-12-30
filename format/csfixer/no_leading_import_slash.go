package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noLeadingImportSlash struct{ onKind }

func (noLeadingImportSlash) fix(f *file) {
	for _, use := range f.UseStatements() {
		slash := f.Next(use)
		if f.At(slash).In(importKeywords) {
			slash = f.Next(slash)
		}
		if !f.At(slash).Is(token.NamespaceSeparator) {
			continue
		}
		if before := f.PrevNonSpace(slash); before < slash-1 || f.At(before).IsComment() {
			f.Clear(slash)
		} else {
			f.Set(slash, tokens.Space(oneSpace))
		}
	}
}
