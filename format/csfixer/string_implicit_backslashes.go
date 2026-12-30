package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// backslashes is what is done with those that stand for themselves.
type backslashes uint8

const (
	backslashesKept backslashes = iota
	backslashesEscaped
	backslashesUnescaped
)

type stringImplicitBackslashes struct {
	onAny
	single, double, heredoc backslashes
}

func newStringImplicitBackslashes(o *options) fixer {
	strategy := func(option, otherwise string) backslashes {
		switch o.choice(option, otherwise, valueEscape, valueUnescape, valueIgnore) {
		case valueEscape:
			return backslashesEscaped
		case valueUnescape:
			return backslashesUnescaped
		default:
			return backslashesKept
		}
	}
	return stringImplicitBackslashes{
		onAny:   onAny(stringContents),
		single:  strategy(optionSingleQuoted, valueUnescape),
		double:  strategy(optionDoubleQuoted, valueEscape),
		heredoc: strategy(optionHeredoc, valueEscape),
	}
}

func newEscapeImplicitBackslashes(o *options) fixer {
	strategy := func(option string, otherwise bool) backslashes {
		if o.flag(option, otherwise) {
			return backslashesEscaped
		}
		return backslashesKept
	}
	return stringImplicitBackslashes{
		onAny:   onAny(stringContents),
		single:  strategy(optionSingleQuoted, false),
		double:  strategy(optionDoubleQuoted, true),
		heredoc: strategy(optionHeredocSyntax, true),
	}
}

func (r stringImplicitBackslashes) fix(f *file) {
	inDoubleQuotes := false
	for i := range f.Len() {
		t := f.At(i)
		if t.Is(token.DoubleQuote) {
			inDoubleQuotes = !inDoubleQuotes
			continue
		}
		if !t.In(stringContents) || strings.IndexByte(t.Text, token.CharBackslash) < 0 {
			continue
		}
		with, escapes := r.heredoc, isHeredocEscape
		switch {
		case t.Is(token.ConstantString) && isSingleQuoted(t.Text):
			with, escapes = r.single, isSingleQuotedEscape
		case t.Is(token.ConstantString) || inDoubleQuotes:
			with, escapes = r.double, isDoubleQuotedEscape
		}
		if t.Is(token.EncapsedAndWhitespace) && f.followsNowdocStart(i) {
			continue
		}
		f.SetText(i, with.apply(t.Text, escapes))
	}
}

func isSingleQuoted(literal string) bool {
	if hasBinaryPrefix(literal) {
		literal = literal[1:]
	}
	return literal[0] == token.CharSingleQuote
}

func (f *file) followsNowdocStart(i int) bool {
	return strings.HasSuffix(strings.TrimRight(f.At(i-1).Text, tokens.Blanks), singleQuoteText)
}

// apply changes each run of backslashes that ends in one which the character after it gives no meaning.
func (b backslashes) apply(text string, escapes func(rest string) bool) string {
	if b == backslashesKept {
		return text
	}
	out := rewrite{src: text}
	for {
		start := strings.IndexByte(text, token.CharBackslash)
		if start < 0 {
			break
		}
		rest := strings.TrimLeft(text[start:], token.TextNamespaceSeparator)
		end := len(text) - len(rest)
		isEscaped := (end-start)%2 == 0
		switch {
		case escapes(rest):
			out.put(text[:end])
		case b == backslashesEscaped && !isEscaped:
			out.put(text[:end])
			out.put(token.TextNamespaceSeparator)
		case b == backslashesUnescaped && isEscaped:
			out.put(text[:end-1])
		default:
			out.put(text[:end])
		}
		text = rest
	}
	out.put(text)
	return out.text()
}

const (
	heredocEscapes      = "efnrtv01234567" + token.TextVariablePrefix
	unicodeEscapeStart  = "u{"
	hexEscapeCharacters = "0123456789abcdefABCDEF"
)

func isSingleQuotedEscape(rest string) bool {
	return strings.HasPrefix(rest, singleQuoteText)
}

func isDoubleQuotedEscape(rest string) bool {
	return strings.HasPrefix(rest, doubleQuoteText) || isHeredocEscape(rest)
}

func isHeredocEscape(rest string) bool {
	return atLastLine(rest) || strings.IndexByte(heredocEscapes, rest[0]) >= 0 || strings.HasPrefix(rest, unicodeEscapeStart) ||
		len(rest) > 1 && rest[0] == token.CharLowerX && strings.IndexByte(hexEscapeCharacters, rest[1]) >= 0
}
