package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type multilineStringToHeredoc struct{ onAny }

func (multilineStringToHeredoc) fix(f *file) {
	open := tokens.None
	for i := 0; i < f.Len(); i++ { //nolint:intrange // the rule puts tokens in
		switch {
		case open == tokens.None && f.At(i).Is(token.ConstantString):
			f.constantToHeredoc(i)
		case open == tokens.None && f.At(i).Is(token.DoubleQuote):
			open = i
		case f.isPlainQuote(i):
			f.stringToHeredoc(open, i)
			open = tokens.None
		}
	}
}

func (f *file) constantToHeredoc(i int) {
	content := f.At(i).Text
	if hasBinaryPrefix(content) {
		content = content[1:]
	}
	escapes, quote := doubleQuoteText, token.TextNone
	if content[0] == token.CharSingleQuote {
		escapes, quote = singleQuoteText+token.TextNamespaceSeparator, singleQuoteText
	}
	content = withoutEscapesOf(content[1:len(content)-1], escapes)
	if !strings.ContainsAny(content, lineBreakChars) {
		return
	}
	marker := freeHeredocMarker(defaultHeredocMarker, content)
	f.Override(i, i, []tokens.Token{
		startHeredoc(quote + marker + quote),
		{Kind: token.EncapsedAndWhitespace, Text: content + token.TextNewline},
		{Kind: token.EndHeredoc, Text: marker},
	})
}

func (f *file) stringToHeredoc(open, end int) {
	content := f.Text(open+1, end-1)
	if !strings.ContainsAny(content, lineBreakChars) {
		return
	}
	marker := freeHeredocMarker(defaultHeredocMarker, content)
	for i := open + 1; i < end; i++ {
		if t := f.At(i); t.Is(token.EncapsedAndWhitespace) {
			f.SetText(i, withoutEscapesOf(t.Text, doubleQuoteText))
		}
	}
	f.Set(open, startHeredoc(marker))
	f.Set(end, tokens.Token{Kind: token.EndHeredoc, Text: marker})
	if last := f.At(end - 1); last.Is(token.EncapsedAndWhitespace) {
		f.SetText(end-1, last.Text+token.TextNewline)
	} else {
		f.Insert(end, tokens.Token{Kind: token.EncapsedAndWhitespace, Text: token.TextNewline})
	}
}

func startHeredoc(label string) tokens.Token {
	return tokens.Token{Kind: token.StartHeredoc, Text: token.TextHeredocStart + label + token.TextNewline}
}

// withoutEscapesOf takes away the backslashes that escape one of the characters given. One that is
// itself escaped escapes nothing.
func withoutEscapesOf(text, characters string) string {
	out := rewrite{src: text}
	kept := 0
	for i := 0; i < len(text)-1; i++ {
		if text[i] != token.CharBackslash {
			continue
		}
		if strings.IndexByte(characters, text[i+1]) >= 0 {
			out.put(text[kept:i])
			kept = i + 1
			i++
		} else if text[i+1] == token.CharBackslash {
			i++
		}
	}
	out.put(text[kept:])
	return out.text()
}
