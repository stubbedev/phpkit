package composer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type pcrePattern struct {
	match   *regexp.Regexp
	exclude *regexp.Regexp
}

func (p pcrePattern) matches(s string) bool {
	loc := p.match.FindStringIndex(s)
	if loc == nil {
		return false
	}
	return p.exclude == nil || !p.exclude.MatchString(s[loc[1]:])
}

const (
	pcreNegativeLookahead = "(?!"
	pcreNonCapturing      = "(?:"
	pcreQuantifierNoMin   = "{,"
	pcrePosixClass        = "[:"
	pcreLeadingBracket    = "[]"
	pcreNegatedBracket    = "[^]"
	pcreMetaCharacters    = `\.^$|?*+()[]{}`
	pcreDigit             = 'd'
	pcreSpace             = 's'
	goUnicodeDigit        = `\p{Nd}`
	goSubjectEnd          = `(?:\n?\z)`
	goAnchoredGroup       = `^(?:%s)`
	pcreUCPSpaceSet       = `\t\n\v\f\r \x{85}\x{A0}\x{1680}\x{180E}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}`

	errPatternEscape     = "pattern %q: escape \\%c at offset %d has no RE2 equivalent under PHP's /u modifier"
	errPatternConstruct  = "pattern %q: construct at offset %d has no RE2 equivalent"
	errPatternDollar     = "pattern %q: $ at offset %d does not end a top-level alternative"
	errPatternLookahead  = "pattern %q: a negative lookahead is supported only as the last group after an anchored literal"
	errPatternUnbalanced = "pattern %q: unbalanced parentheses"
	errPatternCompile    = "pattern %q: %w"
)

func compilePCRE(pattern string) (pcrePattern, error) {
	at := strings.Index(pattern, pcreNegativeLookahead)
	if at < 0 {
		re, err := compileTranslated(pattern, pattern)
		return pcrePattern{match: re}, err
	}
	end, err := groupEnd(pattern, at)
	if err != nil {
		return pcrePattern{}, err
	}
	prefix := pattern[:at]
	if end != len(pattern)-1 || prefix == token.TextNone || prefix[0] != token.CharCaret || strings.ContainsAny(prefix[1:], pcreMetaCharacters) {
		return pcrePattern{}, fmt.Errorf(errPatternLookahead, pattern)
	}
	match, err := compileTranslated(pattern, prefix)
	if err != nil {
		return pcrePattern{}, err
	}
	lookahead, err := translatePCRE(pattern[at+len(pcreNegativeLookahead) : end])
	if err != nil {
		return pcrePattern{}, err
	}
	exclude, err := regexp.Compile(fmt.Sprintf(goAnchoredGroup, lookahead))
	if err != nil {
		return pcrePattern{}, fmt.Errorf(errPatternCompile, pattern, err)
	}
	return pcrePattern{match: match, exclude: exclude}, nil
}

func compileTranslated(pattern, part string) (*regexp.Regexp, error) {
	translated, err := translatePCRE(part)
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(translated)
	if err != nil {
		return nil, fmt.Errorf(errPatternCompile, pattern, err)
	}
	return re, nil
}

func groupEnd(pattern string, open int) (int, error) {
	depth := 0
	inClass := false
	for i := open; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == token.CharBackslash:
			i++
		case inClass:
			inClass = c != token.CharRightBracket
		case c == token.CharLeftBracket:
			inClass = true
		case c == token.CharLeftParen:
			depth++
		case c == token.CharRightParen:
			depth--
			if depth == 0 {
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf(errPatternUnbalanced, pattern)
}

func translatePCRE(pattern string) (string, error) {
	var b strings.Builder
	depth := 0
	inClass := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == token.CharBackslash:
			if i+1 == len(pattern) {
				return token.TextNone, fmt.Errorf(errPatternConstruct, pattern, i)
			}
			i++
			if err := translateEscape(&b, pattern, i, inClass); err != nil {
				return token.TextNone, err
			}
		case inClass:
			if strings.HasPrefix(pattern[i:], pcrePosixClass) {
				return token.TextNone, fmt.Errorf(errPatternConstruct, pattern, i)
			}
			inClass = c != token.CharRightBracket
			b.WriteByte(c)
		case c == token.CharLeftBracket:
			if strings.HasPrefix(pattern[i:], pcreLeadingBracket) || strings.HasPrefix(pattern[i:], pcreNegatedBracket) {
				return token.TextNone, fmt.Errorf(errPatternConstruct, pattern, i)
			}
			inClass = true
			b.WriteByte(c)
		case c == token.CharLeftParen:
			if pattern[i+1:] != token.TextNone && pattern[i+1] == token.CharQuestion && !strings.HasPrefix(pattern[i:], pcreNonCapturing) {
				return token.TextNone, fmt.Errorf(errPatternConstruct, pattern, i)
			}
			depth++
			b.WriteByte(c)
		case c == token.CharRightParen:
			depth--
			b.WriteByte(c)
		case c == token.CharDollar:
			if depth != 0 || (i+1 < len(pattern) && pattern[i+1] != token.CharVerticalBar) {
				return token.TextNone, fmt.Errorf(errPatternDollar, pattern, i)
			}
			b.WriteString(goSubjectEnd)
		case strings.HasPrefix(pattern[i:], pcreQuantifierNoMin):
			return token.TextNone, fmt.Errorf(errPatternConstruct, pattern, i)
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

func translateEscape(b *strings.Builder, pattern string, at int, inClass bool) error {
	switch e := pattern[at]; {
	case e == pcreDigit:
		b.WriteString(goUnicodeDigit)
	case e == pcreSpace && inClass:
		b.WriteString(pcreUCPSpaceSet)
	case e == pcreSpace:
		b.WriteByte(token.CharLeftBracket)
		b.WriteString(pcreUCPSpaceSet)
		b.WriteByte(token.CharRightBracket)
	case isASCIIPunctuation(e):
		b.WriteByte(token.CharBackslash)
		b.WriteByte(e)
	default:
		return fmt.Errorf(errPatternEscape, pattern, e, at-1)
	}
	return nil
}

func isASCIIPunctuation(c byte) bool {
	return (c > token.CharSpace && c < token.CharDigitZero) ||
		(c > token.CharDigitNine && c < token.CharUpperA) ||
		(c > token.CharUpperZ && c < token.CharLowerA) ||
		(c > token.CharLowerZ && c < asciiDelete)
}

const asciiDelete = 0x7F
