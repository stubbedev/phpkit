package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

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
	return withHeredocLabel(heredoc, singleQuoteText+heredocLabel(heredoc)+singleQuoteText)
}

func heredocLabel(start string) string {
	at, end := heredocLabelPlace(start)
	return strings.Trim(start[at:end], token.TextQuotes)
}

// withHeredocLabel gives the start of a heredoc with another label, of which the quotes are part.
func withHeredocLabel(start, label string) string {
	at, end := heredocLabelPlace(start)
	return start[:at] + label + start[end:]
}

func heredocLabelPlace(start string) (at, end int) {
	at = strings.Index(start, token.TextHeredocStart) + len(token.TextHeredocStart)
	at += blanksSize(start[at:])
	return at, at + strings.IndexAny(start[at:], token.TextSpaces)
}
