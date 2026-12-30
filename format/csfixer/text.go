package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	oneSpace  = " "
	lineEnds  = "\n\v\f\r"
	codeStart = token.TextOpenTag + oneSpace
)

// replaceNewlines puts another text in place of each end of a line.
func replaceNewlines(text, with string) string {
	return joinedLines(text, with, token.TextNone)
}

// unindented takes the ends of lines out of a text and the blanks at the start of the next one.
func unindented(text string) string {
	return joinedLines(text, token.TextNone, token.TextBlanks)
}

func joinedLines(text, with, trimmed string) string {
	at := strings.IndexAny(text, lineEnds)
	if at < 0 {
		return text
	}
	var b strings.Builder
	for ; at >= 0; at = strings.IndexAny(text, lineEnds) {
		b.WriteString(text[:at])
		b.WriteString(with)
		text = strings.TrimLeft(text[at+tokens.NewlineSize(text[at:]):], trimmed)
	}
	b.WriteString(text)
	return b.String()
}
