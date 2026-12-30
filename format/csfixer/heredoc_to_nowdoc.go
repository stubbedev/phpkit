package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const heredocLabelEnds = token.TextSpaces + doubleQuoteText

type heredocToNowdoc struct{ onKind }

func (heredocToNowdoc) fix(f *file) {
	for i := range f.Len() {
		start := f.At(i)
		if !start.Is(token.StartHeredoc) || strings.Contains(start.Text, singleQuoteText) {
			continue
		}
		body := f.At(i + 1)
		if body.Is(token.EndHeredoc) {
			f.SetText(i, nowdocStart(start.Text))
			continue
		}
		if !body.Is(token.EncapsedAndWhitespace) || !f.At(i+2).Is(token.EndHeredoc) ||
			escapesMore(body.Text, token.TextVariablePrefix) {
			continue
		}
		f.SetText(i, nowdocStart(start.Text))
		text := strings.ReplaceAll(body.Text, escapedBackslash, token.TextNamespaceSeparator)
		f.SetText(i+1, strings.ReplaceAll(text, escapedDollar, token.TextVariablePrefix))
	}
}

func nowdocStart(heredoc string) string {
	operator, rest, _ := strings.Cut(heredoc, token.TextHeredocStart)
	label := strings.TrimLeft(rest, token.TextBlanks)
	blanks := rest[:len(rest)-len(label)]
	label = strings.TrimPrefix(label, doubleQuoteText)
	size := strings.IndexAny(label, heredocLabelEnds)
	after := strings.TrimPrefix(label[size:], doubleQuoteText)
	return operator + token.TextHeredocStart + blanks + singleQuoteText + label[:size] + singleQuoteText + after
}
