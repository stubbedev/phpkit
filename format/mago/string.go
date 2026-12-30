package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) lowercased(word string) string { return token.ToLowerASCII(word) }

func (p *printer) uppercased(word string) string { return token.ToUpperASCII(word) }

// literal prints a string, a number, true, false or null.
func (p *printer) literal(n tree.ID) layout.Doc {
	return p.print(tree.Literal, n, func() layout.Doc {
		text := p.source(n)
		switch p.Kind(n) {
		case tree.LiteralString:
			text = quoted(text, p.set.SingleQuote)
		case tree.LiteralTrue, tree.LiteralFalse, tree.LiteralNull:
			if p.set.UppercaseLiteralKeyword {
				text = p.uppercased(text)
			} else {
				text = p.lowercased(text)
			}
		}
		return p.Text(text)
	})
}

// quoted gives a string in the quotes that are preferred, unless that changes what it means or needs
// more escapes.
func quoted(text string, prefersSingle bool) string {
	start := strings.IndexAny(text, token.TextQuotes)
	quote, raw := text[start], text[start+1:len(text)-1]
	wanted := preferredQuote(raw, quote, prefersSingle)
	if wanted == quote {
		return text
	}
	var b strings.Builder
	b.Grow(len(text) + 1)
	b.WriteString(text[:start])
	b.WriteByte(wanted)
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == wanted {
			b.WriteByte(token.CharBackslash)
		} else if c == token.CharBackslash && i+1 < len(raw) {
			i++
			if raw[i] != quote {
				b.WriteByte(c)
			}
			c = raw[i]
		}
		b.WriteByte(c)
	}
	b.WriteByte(wanted)
	return b.String()
}

func preferredQuote(raw string, quote byte, prefersSingle bool) byte {
	preferred, other := byte(token.CharDoubleQuote), byte(token.CharSingleQuote)
	if prefersSingle {
		preferred, other = other, preferred
	}
	surplus := 0
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == token.CharDollar && quote == token.CharSingleQuote:
			return quote
		case c == preferred:
			surplus++
		case c == other:
			surplus--
		case c == token.CharBackslash && i+1 < len(raw):
			i++
			if raw[i] != quote {
				return quote
			}
		}
	}
	if surplus > 0 {
		return other
	}
	return preferred
}
