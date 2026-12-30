package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type singleQuote struct {
	onKind
	withSingleQuotes bool
}

const doubleQuotedEscapes = doubleQuoteText + token.TextVariablePrefix

func newSingleQuote(o *options) fixer {
	return singleQuote{onKind(token.ConstantString), o.flag(optionStringsContainingSingleQuoteChars, false)}
}

func (r singleQuote) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.ConstantString) {
			continue
		}
		prefix, content := token.TextNone, t.Text
		if hasBinaryPrefix(content) {
			prefix, content = content[:1], content[1:]
		}
		if content[0] != token.CharDoubleQuote || !r.withSingleQuotes && strings.Contains(content, singleQuoteText) ||
			escapesMore(content, doubleQuotedEscapes) {
			continue
		}
		content = strings.ReplaceAll(content[1:len(content)-1], escapedDoubleQuote, doubleQuoteText)
		content = strings.ReplaceAll(content, escapedDollar, token.TextVariablePrefix)
		content = strings.ReplaceAll(content, singleQuoteText, escapedSingleQuote)
		f.SetText(i, prefix+singleQuoteText+content+singleQuoteText)
	}
}
