package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocIndent struct{ onKind }

var indentedAlready = tokens.SetOf(token.OpenTag, token.Semicolon, token.Comma, token.LeftBrace, token.LeftParen)

func (phpdocIndent) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		doc := f.At(i)
		if !doc.Is(token.DocComment) {
			continue
		}
		next := f.Next(i)
		if next == tokens.None || f.At(next).Is(token.RightBrace) {
			continue
		}
		before := f.At(i - 1)
		if before.In(indentedAlready) || before.IsWhitespaceOf(token.TextBlanks) && !f.At(i-2).Is(token.OpenTag) {
			continue
		}
		indent := token.TextNone
		if space := f.At(next - 1); space.IsWhitespace() {
			indent = space.Text[strings.LastIndexAny(space.Text, token.TextCRLF)+1:]
			if len(indent) == len(space.Text) {
				indent = token.TextNone
			}
		}
		f.SetText(i, indentDoc(doc.Text, indent))
		if before.IsWhitespace() {
			f.Set(i-1, tokens.Space(strings.TrimRight(before.Text, token.TextBlanks)+indent))
		} else if indent != token.TextNone {
			f.Insert(i, tokens.Space(indent))
		}
	}
}

func indentDoc(doc, indent string) string {
	var out strings.Builder
	for line := range strings.Lines(doc) {
		if at := docs.SkipBlanks(line, 0); at < len(line) && line[at] == token.CharAsterisk {
			out.WriteString(indent)
			out.WriteString(docLineStart)
			line = line[at+1:]
		}
		out.WriteString(line)
	}
	return strings.TrimLeft(out.String(), tokens.Blanks)
}
