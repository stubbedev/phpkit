package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// newImports is whole names of a kind to import.
type newImports struct {
	kind  tokens.ImportKind
	names []string
}

const emptyCode = token.TextOpenTag + token.TextNewline + token.TextCloseTag

// insertImports puts use statements in before a place.
func (f *file) insertImports(all []newImports, at int) {
	if before := f.Prev(at); f.At(before).Is(token.OpenTagWithEcho) {
		code := tokens.Lex(emptyCode, f.Version)
		f.Insert(before, code.Copy(0, code.Len()-1)...)
		at = before + 1
	}
	if space := f.At(at); !space.IsWhitespace() || !space.HasNewline() {
		f.Insert(at, tokens.Space(f.Newline))
	}
	for _, group := range all {
		slices.Sort(group.names)
		var statements []tokens.Token
		for _, name := range group.names {
			statements = append(statements, tokens.Space(f.Newline), tokens.Of(token.Use), tokens.Space(oneSpace))
			switch group.kind {
			case tokens.ImportConst:
				statements = append(statements, tokens.Token{Kind: tokens.ConstImport, Text: token.TextConst}, tokens.Space(oneSpace))
			case tokens.ImportFunction:
				statements = append(statements, tokens.Token{Kind: tokens.FunctionImport, Text: token.TextFunction}, tokens.Space(oneSpace))
			}
			statements = append(statements, tokens.NameTokens(name)...)
			statements = append(statements, tokens.Of(token.Semicolon))
		}
		f.Insert(at, statements...)
	}
}
