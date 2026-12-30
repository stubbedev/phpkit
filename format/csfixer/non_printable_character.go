package csfixer

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	zeroWidthSpace     = "\u200b"
	figureSpace        = "\u2007"
	narrowNoBreakSpace = "\u202f"
	wordJoiner         = "\u2060"
	noBreakSpace       = "\u00a0"
	invisibles         = zeroWidthSpace + figureSpace + narrowNoBreakSpace + wordJoiner + noBreakSpace
	unicodeEscape      = "\\u{%x}"
)

var (
	withoutInvisibles = strings.NewReplacer(zeroWidthSpace, token.TextNone, figureSpace, oneSpace,
		narrowNoBreakSpace, oneSpace, wordJoiner, token.TextNone, noBreakSpace, oneSpace)
	withEscapedInvisibles = func() *strings.Replacer {
		var pairs []string
		for _, r := range invisibles {
			pairs = append(pairs, string(r), fmt.Sprintf(unicodeEscape, r))
		}
		return strings.NewReplacer(pairs...)
	}()
	variableNames    = tokens.SetOf(token.StringVarname, token.Variable)
	invisibleHolders = textContents.Or(tokens.Comments).Or(variableNames)
)

type nonPrintableCharacter struct {
	onAny
	escape bool
}

func newNonPrintableCharacter(o *options) fixer {
	return nonPrintableCharacter{onAny(invisibleHolders), o.flag(optionUseEscapeSequencesInStrings, true)}
}

func (r nonPrintableCharacter) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.In(invisibleHolders) {
			continue
		}
		visible := withoutInvisibles.Replace(t.Text)
		switch {
		case visible == t.Text:
		case r.escape && t.In(stringContents):
			f.escapeInvisibles(i)
		case t.In(variableNames) && strings.Contains(visible, oneSpace):
		case t.IsComment() && strings.HasPrefix(visible, token.TextBlockCommentStart) &&
			strings.Index(visible, token.TextBlockCommentEnd) != len(visible)-len(token.TextBlockCommentEnd):
		default:
			f.SetText(i, visible)
		}
	}
}

// escapeInvisibles writes the characters as escapes, for which the string has to be one that has them.
func (f *file) escapeInvisibles(i int) {
	text, before := f.At(i).Text, f.At(i-1)
	switch {
	case before.Is(token.StartHeredoc):
		if strings.Contains(before.Text, singleQuoteText) {
			f.SetText(i-1, strings.ReplaceAll(before.Text, singleQuoteText, token.TextNone))
			text = interpreted(text)
		}
	case strings.HasPrefix(text, singleQuoteText):
		text = interpreted(strings.ReplaceAll(text, escapedSingleQuote, singleQuoteText))
		text = doubleQuoted(strings.ReplaceAll(text, doubleQuoteText, escapedDoubleQuote))
	}
	f.SetText(i, withEscapedInvisibles.Replace(text))
}

// interpreted gives a text that PHP takes literally as it is written where PHP interprets it.
func interpreted(text string) string {
	out := rewrite{src: text}
	kept := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case token.CharBackslash:
			out.put(text[kept:i])
			out.put(escapedBackslash)
			if strings.HasPrefix(text[i:], escapedBackslash) {
				i++
			}
			kept = i + 1
		case token.CharDollar:
			out.put(text[kept:i])
			out.put(escapedDollar)
			kept = i + 1
		}
	}
	out.put(text[kept:])
	return out.text()
}

// doubleQuoted puts double quotes in place of single ones around a text, if it has both.
func doubleQuoted(text string) string {
	content, newline := text, token.TextNone
	if !strings.HasSuffix(content, singleQuoteText) {
		if before, ok := strings.CutSuffix(content, token.TextNewline); ok {
			content, newline = before, token.TextNewline
		}
	}
	if len(content) < len(emptyLiteral) || !strings.HasSuffix(content, singleQuoteText) {
		return text
	}
	return doubleQuoteText + content[1:len(content)-1] + doubleQuoteText + newline
}
