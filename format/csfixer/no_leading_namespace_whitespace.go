package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noLeadingNamespaceWhitespace struct{ onKind }

func (noLeadingNamespaceWhitespace) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).Is(token.Namespace) {
			continue
		}
		before := f.At(i - 1)
		if !before.IsWhitespace() {
			if !endsBlank(before.Text) {
				f.Insert(i, tokens.Space(f.Newline))
			}
			continue
		}
		switch line := strings.LastIndexByte(before.Text, token.CharNewline); {
		case line >= 0:
			f.Set(i-1, tokens.Space(before.Text[:line+1]))
		case endsBlank(f.At(i - 2).Text):
			f.Clear(i - 1)
		default:
			f.Set(i-1, tokens.Space(oneSpace))
		}
	}
}

func endsBlank(s string) bool {
	return s != token.TextNone && strings.IndexByte(tokens.Blanks, s[len(s)-1]) >= 0
}
