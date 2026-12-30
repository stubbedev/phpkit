package csfixer

import (
	"regexp"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/pcre"
	"github.com/stubbedev/phpkit/token"
)

const (
	patternInvalid     = "%s: %q: %v"
	patternUnreadable  = "%s: %q has what cannot be read"
	patternFlagStart   = "(?"
	patternEnd         = "(?:\\n?\\z)"
	patternWord        = "\\p{L}\\p{N}\\p{Mn}\\p{Pc}"
	patternBlanks      = "\\t\\x{180E}\\p{Zs}"
	patternLineEnds    = "\\n-\\r\\x{85}\\x{2028}\\x{2029}"
	patternClassStart  = "["
	patternClassEnd    = "]"
	patternNegated     = "^"
	flagsRead          = "imsU"
	flagsIgnored       = "uDS \r\n"
	flagMultiline      = "m"
	flagDollarAtEnd    = "D"
	escapesOfClasses   = "wdshv"
	inlineMultiline    = "\\(\\?[a-zA-Z^-]*m[a-zA-Z-]*[:)]"
	escapesKeptAsAre   = "tnrfexpPAz0123456789"
	escapeAnyNewline   = 'R'
	escapeLastLine     = 'Z'
	patternPOSIXStart  = "[:"
	patternEscapeStart = token.TextNamespaceSeparator
)

// classesOfEscapes are what the escapes for several characters stand for in a pattern with the flag u,
// which PHP CS Fixer gives to all, in the order of escapesOfClasses.
var classesOfEscapes = [...]string{patternWord, patternDigits, patternSpaces, patternBlanks, patternLineEnds}

var hasInlineMultiline = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(inlineMultiline) })

const patternDigits = "\\p{Nd}"

// pattern gives an option that is a pattern of PHP with its delimiters, or nil. It refuses a pattern
// with anything that means something else in Go.
func (o *options) pattern(name string) *regexp.Regexp {
	if v, _ := o.value(name); v == nil {
		return nil
	}
	pattern := o.text(name, token.TextNone)
	body, flags, err := pcre.Split(pattern)
	if err == nil {
		err = pcre.Check(pattern)
	}
	if err != nil {
		o.refuse(patternInvalid, name, pattern, err)
		return nil
	}
	translated, ok := translatePattern(body, flags)
	if !ok {
		o.refuse(patternUnreadable, name, pattern)
		return nil
	}
	compiled, err := regexp.Compile(translated)
	if err != nil {
		o.refuse(patternInvalid, name, pattern, err)
		return nil
	}
	return compiled
}

func translatePattern(body, flags string) (string, bool) {
	if strings.Trim(flags, flagsRead+flagsIgnored) != token.TextNone {
		return token.TextNone, false
	}
	var out strings.Builder
	if read := strings.Map(keepIn(flagsRead), flags); read != token.TextNone {
		out.WriteString(patternFlagStart + read + patternGroupEnds)
	}
	lastLine := !strings.Contains(flags, flagMultiline) && !strings.Contains(flags, flagDollarAtEnd)
	if lastLine && hasInlineMultiline().MatchString(body) {
		return token.TextNone, false
	}
	inClass := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == token.CharBackslash:
			i++
			text, ok := translateEscape(body[i], inClass)
			if !ok || text == patternEnd && !endsBranch(body[i+1:]) {
				return token.TextNone, false
			}
			out.WriteString(text)
			continue
		case inClass:
			if strings.HasPrefix(body[i:], patternPOSIXStart) {
				return token.TextNone, false
			}
			inClass = c != token.CharRightBracket
		case c == token.CharLeftBracket:
			inClass = true
			start := i
			if strings.HasPrefix(body[i+1:], patternNegated) {
				i++
			}
			if strings.HasPrefix(body[i+1:], patternClassEnd) {
				i++
			}
			out.WriteString(body[start : i+1])
			continue
		case c == token.CharDollar && lastLine:
			if !endsBranch(body[i+1:]) {
				return token.TextNone, false
			}
			out.WriteString(patternEnd)
			continue
		}
		out.WriteByte(c)
	}
	return out.String(), true
}

// endsBranch tells whether nothing has to match after a place in a pattern.
func endsBranch(rest string) bool {
	return strings.Trim(rest, patternGroupEnds) == token.TextNone || rest[0] == token.CharVerticalBar
}

func keepIn(kept string) func(r rune) rune {
	return func(r rune) rune {
		if strings.ContainsRune(kept, r) {
			return r
		}
		return -1
	}
}

// translateEscape gives what Go has for a backslash with a character after it.
func translateEscape(c byte, inClass bool) (string, bool) {
	if at := strings.IndexByte(escapesOfClasses, token.LowerASCII(c)); at >= 0 {
		class := classesOfEscapes[at]
		switch {
		case token.IsUpperASCII(c) && inClass:
			return token.TextNone, false
		case token.IsUpperASCII(c):
			return patternClassStart + patternNegated + class + patternClassEnd, true
		case inClass:
			return class, true
		default:
			return patternClassStart + class + patternClassEnd, true
		}
	}
	switch {
	case c == escapeAnyNewline && !inClass:
		return patternNewline, true
	case c == escapeLastLine && !inClass:
		return patternEnd, true
	case !token.IsLetterASCII(c) && !token.IsDigit(c), strings.IndexByte(escapesKeptAsAre, c) >= 0:
		return patternEscapeStart + string([]byte{c}), true
	default:
		return token.TextNone, false
	}
}
