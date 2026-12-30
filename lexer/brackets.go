package lexer

import "github.com/stubbedev/phpkit/token"

var closingKinds = map[token.Kind]token.Kind{
	token.LeftParen:             token.RightParen,
	token.LeftBracket:           token.RightBracket,
	token.Attribute:             token.RightBracket,
	token.LeftBrace:             token.RightBrace,
	token.CurlyOpen:             token.RightBrace,
	token.DollarOpenCurlyBraces: token.RightBrace,
}

// ClosedBy gives the kind of the bracket that closes one of another kind, if that opens any.
func ClosedBy(open token.Kind) (token.Kind, bool) {
	closer, ok := closingKinds[open]
	return closer, ok
}

// MatchingClose returns the index of the bracket that closes the `(`, `[`,
// `#[`, `{`, or the `{$` or `${` inside a string, at tokens[open], or -1.
func MatchingClose(tokens []Token, open int) int {
	closer, ok := ClosedBy(tokens[open].Kind)
	if !ok {
		return -1
	}
	depth := 0
	for i := open; i < len(tokens); i++ {
		kind := tokens[i].Kind
		switch {
		case closingKinds[kind] == closer:
			depth++
		case kind == closer:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
