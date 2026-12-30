package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	escapedBackslash   = token.TextNamespaceSeparator + token.TextNamespaceSeparator
	escapedDollar      = token.TextNamespaceSeparator + token.TextVariablePrefix
	lineBreakChars     = "\n\r"
	singleQuoteText    = string(rune(token.CharSingleQuote))
	doubleQuoteText    = string(rune(token.CharDoubleQuote))
	escapedSingleQuote = token.TextNamespaceSeparator + singleQuoteText
	escapedDoubleQuote = token.TextNamespaceSeparator + doubleQuoteText
)

// escapesMore tells whether a text has a backslash that is neither escaped nor before another one or
// one of the characters given.
func escapesMore(text, than string) bool {
	for i := strings.IndexByte(text, token.CharBackslash); i >= 0 && i < len(text); i++ {
		if text[i] != token.CharBackslash {
			continue
		}
		i++
		if i == len(text) || text[i] != token.CharBackslash && strings.IndexByte(than, text[i]) < 0 {
			return true
		}
	}
	return false
}

// putOneSpace makes the white space at a place one blank, unless it goes over a line or there is a
// comment at another place. Where there is none it puts it in.
func (f *file) putOneSpace(at, insert, comment int) {
	space := f.At(at)
	if !space.IsWhitespace() {
		f.Insert(insert, tokens.Space(oneSpace))
		return
	}
	if !space.HasNewline() && !f.At(comment).IsComment() {
		f.Set(at, tokens.Space(oneSpace))
	}
}
