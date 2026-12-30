package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnneededBraces struct {
	onAny
	namespaces bool
}

var (
	statementBraceEnds = tokens.SetOf(token.RightBrace, tokens.GroupImportClose)
	groupImportEdges   = tokens.SetOf(token.Comma, tokens.GroupImportClose)
	beforeLooseBrace   = tokens.SetOf(token.LeftBrace, token.RightBrace, token.OpenTag, token.Colon, token.Semicolon)
)

func newNoUnneededBraces(o *options) fixer {
	return noUnneededBraces{onAny: onAny(statementBraceEnds), namespaces: o.flag(optionNamespaces, false)}
}

func (r noUnneededBraces) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if f.isUnneededBrace(i) {
			f.ClearMerging(f.BlockEnd(i))
			f.ClearMerging(i)
		}
	}
	if r.namespaces && f.Count(token.Namespace) == 1 {
		f.unbraceNamespace()
	}
}

func (f *file) isUnneededBrace(i int) bool {
	switch f.At(i).Kind {
	case tokens.GroupImportOpen:
		return !f.IsBlockMultiLine(i) && f.At(f.NextOf(i, groupImportEdges)).Is(tokens.GroupImportClose)
	case token.LeftBrace:
		return f.At(f.Prev(i)).In(beforeLooseBrace)
	default:
		return false
	}
}

func (f *file) unbraceNamespace() {
	name := f.Next(f.NextOf(0, tokens.SetOf(token.Namespace)))
	open := name
	for f.At(open).Is(token.Identifier) || f.At(open).Is(token.NamespaceSeparator) {
		open = f.Next(open)
	}
	if open == name || !f.At(open).Is(token.LeftBrace) {
		return
	}
	end := f.BlockEnd(open)
	if after := f.Next(end); after != tokens.None && (!f.At(after).Is(token.CloseTag) || f.Next(after) != tokens.None) {
		return
	}
	f.ClearMerging(end)
	f.Set(open, tokens.Of(token.Semicolon))
	if f.At(open-1).IsWhitespaceOf(token.TextBlanks) && !f.At(open-2).IsComment() {
		f.ClearMerging(open - 1)
	}
}
