package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnneededImportAlias struct{ onAll }

var (
	importListParts  = nameKinds.With(token.As, token.Comma)
	importListStarts = tokens.SetOf(token.Use, tokens.GroupImportOpen)
)

func (noUnneededImportAlias) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.As) {
			continue
		}
		alias, name := f.Next(i), f.Prev(i)
		if !f.At(alias).Is(token.Identifier) || f.At(name) != f.At(alias) {
			continue
		}
		start := f.Prev(name)
		for f.At(start).In(importListParts) {
			start = f.Prev(start)
		}
		if f.At(start).In(importKeywords) {
			start = f.Prev(start)
		}
		if !f.At(start).In(importListStarts) {
			continue
		}
		f.ClearMerging(alias)
		f.ClearMerging(i)
	}
}
