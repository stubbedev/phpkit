package codecoverage

import (
	"iter"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	binaryText = "{binary data}"
	lineBreaks = "\n\v\f\r\u0085\u2028\u2029"
)

const (
	nameLeftParen    = "T_OPEN_BRACKET"
	nameRightParen   = "T_CLOSE_BRACKET"
	nameLeftBracket  = "T_OPEN_SQUARE"
	nameRightBracket = "T_CLOSE_SQUARE"
	nameLeftBrace    = "T_OPEN_CURLY"
	nameRightBrace   = "T_CLOSE_CURLY"
	nameSemicolon    = "T_SEMICOLON"
	nameDot          = "T_DOT"
	nameComma        = "T_COMMA"
	nameEquals       = "T_EQUAL"
	nameLessThan     = "T_LT"
	nameGreaterThan  = "T_GT"
	namePlus         = "T_PLUS"
	nameMinus        = "T_MINUS"
	nameAsterisk     = "T_MULT"
	nameSlash        = "T_DIV"
	nameQuestion     = "T_QUESTION_MARK"
	nameBang         = "T_EXCLAMATION_MARK"
	nameColon        = "T_COLON"
	nameDoubleQuote  = "T_DOUBLE_QUOTES"
	nameAt           = "T_AT"
	namePercent      = "T_PERCENT"
	nameBitwiseOr    = "T_PIPE"
	nameDollar       = "T_DOLLAR"
	nameBitwiseXor   = "T_CARET"
	nameTilde        = "T_TILDE"
	nameBacktick     = "T_BACKTICK"
)

// characters has the names that php-code-coverage gives the tokens for which PHP has none.
var characters = map[token.Kind]string{
	token.LeftParen:    nameLeftParen,
	token.RightParen:   nameRightParen,
	token.LeftBracket:  nameLeftBracket,
	token.RightBracket: nameRightBracket,
	token.LeftBrace:    nameLeftBrace,
	token.RightBrace:   nameRightBrace,
	token.Semicolon:    nameSemicolon,
	token.Dot:          nameDot,
	token.Comma:        nameComma,
	token.Equals:       nameEquals,
	token.LessThan:     nameLessThan,
	token.GreaterThan:  nameGreaterThan,
	token.Plus:         namePlus,
	token.Minus:        nameMinus,
	token.Asterisk:     nameAsterisk,
	token.Slash:        nameSlash,
	token.Question:     nameQuestion,
	token.Bang:         nameBang,
	token.Colon:        nameColon,
	token.DoubleQuote:  nameDoubleQuote,
	token.At:           nameAt,
	token.Percent:      namePercent,
	token.BitwiseOr:    nameBitwiseOr,
	token.Dollar:       nameDollar,
	token.BitwiseXor:   nameBitwiseXor,
	token.Tilde:        nameTilde,
	token.Backtick:     nameBacktick,
}

// SourceToken is a token of a source, or the part of it on one line.
type SourceToken struct {
	Name, Text string
	Line       uint32
}

// Source gives the tokens of a source in the names and on the lines that php-code-coverage has them,
// with one of no text where a line ends.
func Source(src string, version token.Version) iter.Seq[SourceToken] {
	return func(yield func(SourceToken) bool) {
		line, at, last := uint32(1), uint32(0), uint32(1)
		for _, t := range lexer.Lex(src, version) {
			line += breaks(src, at, t.Start)
			at = t.Start
			text := src[t.Start:t.End]
			if name, is := characters[t.Kind]; is {
				if !yield(SourceToken{name, text, last}) {
					return
				}
				continue
			}
			name := t.Kind.String()
			if !utf8.ValidString(text) {
				if !yield(SourceToken{name, binaryText, line}) {
					return
				}
				continue
			}
			last = line
			for more := true; more; last++ {
				var part string
				part, text, more = cutLine(text)
				if !yield(SourceToken{name, part, last}) {
					return
				}
			}
			last--
		}
	}
}

// breaks counts the lines that end in a part of a source as PHP counts them.
func breaks(src string, from, to uint32) (n uint32) {
	for at := from; at < to; at++ {
		if src[at] == token.CharNewline || src[at] == token.CharCarriageReturn && (int(at)+1 == len(src) || src[at+1] != token.CharNewline) {
			n++
		}
	}
	return n
}

// cutLine takes the first line off a text, of which php-code-coverage has more kinds than PHP.
func cutLine(text string) (line, rest string, more bool) {
	at := strings.IndexAny(text, lineBreaks)
	if at < 0 {
		return text, token.TextNone, false
	}
	if strings.HasPrefix(text[at:], token.TextCRLF) {
		return text[:at], text[at+len(token.TextCRLF):], true
	}
	_, size := utf8.DecodeRuneInString(text[at:])
	return text[:at], text[at+size:], true
}
