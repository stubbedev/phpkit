package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleLineAfterImports struct{ onKind }

func (singleLineAfterImports) fix(f *file) {
	added := 0
	for _, use := range f.UseStatements() {
		before := f.Len()
		f.endImportLine(use + added)
		added += f.Len() - before
	}
}

func (f *file) endImportLine(use int) {
	indent := f.importIndent(use)
	end := f.NextOf(use, statementEnds)
	at := end
	if f.At(end).Is(token.CloseTag) {
		if f.At(at - 1).IsWhitespace() {
			at--
		}
		f.Insert(at, tokens.Of(token.Semicolon))
	}
	at++
	if end == f.Len()-1 {
		f.Insert(at, tokens.Space(f.Newline+f.Newline+indent))
		return
	}
	if f.At(at).IsWhitespaceOf(token.TextBlanks) && f.At(at+1).IsComment() {
		at++
	}
	if f.At(at).IsComment() {
		at++
	}
	lines := f.Newline
	if !f.At(f.Next(end)).Is(token.Use) {
		lines += f.Newline
	}
	space := f.At(at)
	if !space.IsWhitespace() {
		f.Insert(at, tokens.Space(lines+indent))
		return
	}
	breaks := strings.Count(space.Text, token.TextNewline)
	if breaks == 2 || breaks > 0 && f.At(f.Next(at)).Is(token.Use) {
		return
	}
	f.Set(at, tokens.Space(lines+indent+strings.TrimLeft(space.Text, tokens.Blanks)))
}

func (f *file) importIndent(use int) string {
	space := f.At(use - 1)
	if !space.IsWhitespace() {
		return token.TextNone
	}
	if space.IsWhitespaceOf(token.TextBlanks) && f.At(use-2).Is(token.Comment) {
		return space.Text
	}
	line := strings.LastIndexAny(space.Text, token.TextCRLF)
	if line < 0 {
		return token.TextNone
	}
	return space.Text[line+1:]
}
