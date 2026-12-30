package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type noWhitespaceInBlankLine struct{ always }

func (noWhitespaceInBlankLine) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if f.At(i).IsWhitespace() {
			f.trimBlankLines(i)
		}
	}
}

func (f *file) trimBlankLines(i int) {
	space, tag := f.At(i).Text, f.At(i-1)
	if strings.Count(space, token.TextNewline) <= 1 && f.Has(i+1) && !tag.Is(token.OpenTag) {
		return
	}
	lines := strings.Split(strings.ReplaceAll(space, token.TextCRLF, token.TextNewline), token.TextNewline)
	start, end := 1, len(lines)
	if f.Has(i + 1) {
		end--
	}
	if tag.Is(token.OpenTag) && strings.HasSuffix(tag.Text, token.TextNewline) {
		start = 0
	}
	for n := start; n < end; n++ {
		if strings.Trim(lines[n], token.TextBlanks) == token.TextNone {
			lines[n] = token.TextNone
		}
	}
	f.EnsureSpaceAt(i, 0, strings.Join(lines, f.Newline))
}
