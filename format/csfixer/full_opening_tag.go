package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type fullOpeningTag struct{ always }

// fix works on the source, as the tags that it looks for are text outside of PHP to the lexer. What
// turns out to be no tag once they are written in full gets back what it was.
func (fullOpeningTag) fix(f *file) {
	source := f.Source()
	full := withFullTags(source)
	if full == source {
		return
	}
	made := tokens.Lex(full, f.Version)
	for i := range made.Len() {
		t := made.At(i)
		size := 0
		if t.Is(token.OpenTag) {
			size = len(t.Text) - len(token.TextOpenTag) + writtenTagSize(source)
		} else {
			t.Text, size = asWritten(t.Text, source)
			made.Set(i, t)
		}
		source = source[size:]
	}
	f.Override(0, f.Len()-1, made.Copy(0, made.Len()-1))
}

// withFullTags writes every <? and <?PHP in full that has white space or nothing after it.
func withFullTags(source string) string {
	var out strings.Builder
	for {
		start := strings.Index(source, token.TextShortOpenTag)
		if start < 0 {
			break
		}
		end := start + writtenTagSize(source[start:])
		out.WriteString(source[:start])
		if rest := source[end:]; rest == token.TextNone || strings.IndexByte(token.TextSpaces, rest[0]) >= 0 {
			out.WriteString(token.TextOpenTag)
		} else {
			out.WriteString(source[start:end])
		}
		source = source[end:]
	}
	if out.Len() == 0 {
		return source
	}
	out.WriteString(source)
	return out.String()
}

// writtenTagSize gives how long the tag is that a text starts with.
func writtenTagSize(source string) int {
	if len(source) >= len(token.TextOpenTag) && token.EqualFoldASCII(source[:len(token.TextOpenTag)], token.TextOpenTag) {
		return len(token.TextOpenTag)
	}
	return len(token.TextShortOpenTag)
}

// asWritten gives the text of a token with its tags as they are in the source that starts with it, and
// how long that is.
func asWritten(text, source string) (string, int) {
	size := 0
	for {
		before, rest, found := strings.Cut(text, token.TextOpenTag)
		size += len(before)
		if !found {
			return source[:size], size
		}
		size += writtenTagSize(source[size:])
		text = rest
	}
}
