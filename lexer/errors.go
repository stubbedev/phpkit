package lexer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type ErrorKind uint8

const (
	UnterminatedString ErrorKind = iota
	UnterminatedHeredoc
	UnterminatedComment
	InvalidCharacter
	InvalidOctalDigit
	HaltCompilerLeftParen
	HaltCompilerRightParen
	HaltCompilerTerminator
	InterpolationTooDeep
	numErrorKinds
)

const (
	msgUnterminatedString     = "unterminated string"
	msgUnterminatedHeredoc    = "unterminated heredoc"
	msgUnterminatedComment    = "unterminated comment"
	msgInvalidCharacter       = "invalid character"
	msgInvalidOctalDigit      = "invalid digit in an octal literal"
	msgHaltCompilerLeftParen  = token.TextHaltCompiler + " must be followed by ("
	msgHaltCompilerRightParen = token.TextHaltCompiler + "( must be followed by )"
	msgHaltCompilerTerminator = token.TextHaltCompiler + "() must be followed by ; or " + token.TextCloseTag
	msgInterpolationTooDeep   = "string interpolation is nested too deep"
)

var errorMessages = [numErrorKinds]string{
	UnterminatedString:     msgUnterminatedString,
	UnterminatedHeredoc:    msgUnterminatedHeredoc,
	UnterminatedComment:    msgUnterminatedComment,
	InvalidCharacter:       msgInvalidCharacter,
	InvalidOctalDigit:      msgInvalidOctalDigit,
	HaltCompilerLeftParen:  msgHaltCompilerLeftParen,
	HaltCompilerRightParen: msgHaltCompilerRightParen,
	HaltCompilerTerminator: msgHaltCompilerTerminator,
	InterpolationTooDeep:   msgInterpolationTooDeep,
}

func (k ErrorKind) Message() string { return errorMessages[k] }

// Error is a lexical error in the bytes [Start, End) of the source: the
// opening delimiter of what is unterminated, the character or digit that is
// invalid, or the token that `__halt_compiler` does not allow, which is empty
// at the end of the source when the source ends there.
type Error struct {
	Start uint32
	End   uint32
	Kind  ErrorKind
}

type openLiteral struct {
	token  uint32
	braces uint32
}

type haltStage uint8

const (
	haltNotSeen haltStage = iota
	haltLeftParen
	haltRightParen
	haltTerminator
	haltComplete
)

var haltErrors = [...]ErrorKind{
	haltLeftParen:  HaltCompilerLeftParen,
	haltRightParen: HaltCompilerRightParen,
	haltTerminator: HaltCompilerTerminator,
}

func (s haltStage) pending() bool { return haltNotSeen < s && s < haltComplete }

func (s haltStage) accepts(kind token.Kind) bool {
	switch s {
	case haltLeftParen:
		return kind == token.LeftParen
	case haltRightParen:
		return kind == token.RightParen
	}
	return kind == token.Semicolon || kind == token.CloseTag
}

// AppendErrors appends the lexical errors of src to dst, ordered by Start.
// The tokens are all those of src, from any of the lexing functions, with or
// without whitespace, and version is the one they were lexed for: before
// PHP 8.0 an unterminated comment and an invalid character are only warnings
// and not reported. After a misused `__halt_compiler` or interpolation nested
// too deep the rest of src is not lexed as PHP, so that error is the last.
func AppendErrors(dst []Error, src string, tokens []Token, version token.Version) []Error {
	var buf [maxNesting + 1]openLiteral
	open := buf[:0]
	halt := haltNotSeen
	first := len(dst)
	onlyWarns := version < token.PHP80
	for i, t := range tokens {
		if halt.pending() && !t.Kind.IsTrivia() {
			if onlyWarns && t.Kind == token.BadCharacter {
				return dst
			}
			if !halt.accepts(t.Kind) {
				return append(dst, Error{Start: t.Start, End: t.End, Kind: haltErrors[halt]})
			}
			halt++
			continue
		}
		switch t.Kind {
		case token.BadCharacter:
			if len(open) > maxNesting {
				return append(dst, Error{Start: t.Start, End: t.End, Kind: InterpolationTooDeep})
			}
			if !onlyWarns {
				dst = append(dst, Error{Start: t.Start, End: t.End, Kind: InvalidCharacter})
			}
		case token.IntegerLiteral, token.FloatLiteral:
			if digit := invalidOctalDigit(t.Text(src)); digit >= 0 {
				at := t.Start + uint32(digit)
				dst = append(dst, Error{Start: at, End: at + 1, Kind: InvalidOctalDigit})
			}
		case token.HaltCompiler:
			if halt == haltNotSeen {
				halt = haltLeftParen
			}
		case token.DoubleQuote, token.Backtick, token.StartHeredoc, token.EndHeredoc:
			if inLiteral(open) {
				open = open[:len(open)-1]
			} else {
				open = append(open, openLiteral{token: uint32(i)})
			}
		case token.CurlyOpen, token.DollarOpenCurlyBraces, token.LeftBrace:
			if len(open) > 0 {
				open[len(open)-1].braces++
			}
		case token.RightBrace:
			if len(open) > 0 {
				open[len(open)-1].braces--
			}
		}
	}
	for _, literal := range open {
		t := tokens[literal.token]
		kind := UnterminatedString
		if t.Kind == token.StartHeredoc {
			kind = UnterminatedHeredoc
		}
		dst = append(dst, Error{Start: t.Start, End: t.End, Kind: kind})
	}
	if len(open) > 0 {
		slices.SortFunc(dst[first:], func(a, b Error) int { return cmp.Compare(a.Start, b.Start) })
	}
	if len(tokens) == 0 {
		return dst
	}
	last := tokens[len(tokens)-1]
	text := last.Text(src)
	switch {
	case last.Kind == token.EncapsedAndWhitespace && !inLiteral(open):
		quote := strings.IndexByte(text, token.CharSingleQuote)
		return append(dst, Error{Start: last.Start, End: last.Start + uint32(quote) + 1, Kind: UnterminatedString})
	case !onlyWarns && last.Kind.IsTrivia() && isUnterminatedComment(text):
		return append(dst, Error{Start: last.Start, End: last.Start + uint32(len(token.TextBlockCommentStart)), Kind: UnterminatedComment})
	case halt.pending():
		return append(dst, Error{Start: uint32(len(src)), End: uint32(len(src)), Kind: haltErrors[halt]})
	}
	return dst
}

func inLiteral(open []openLiteral) bool {
	return len(open) > 0 && open[len(open)-1].braces == 0
}

func isUnterminatedComment(text string) bool {
	body, ok := strings.CutPrefix(text, token.TextBlockCommentStart)
	return ok && !strings.HasSuffix(body, token.TextBlockCommentEnd)
}

func invalidOctalDigit(number string) int {
	if len(number) < 2 || number[0] != token.CharDigitZero || !isDigit(number[1]) && number[1] != token.CharUnderscore {
		return -1
	}
	invalid := -1
	for i := range len(number) {
		switch c := number[i]; {
		case c == token.CharDot || token.LowerASCII(c) == exponentMarker:
			return -1
		case invalid < 0 && isDigit(c) && !isOctalDigit(c):
			invalid = i
		}
	}
	return invalid
}
