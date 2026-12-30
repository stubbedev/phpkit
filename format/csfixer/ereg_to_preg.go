package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/pcre"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionEreg         = "ereg"
	functionEregi        = "eregi"
	functionEregReplace  = "ereg_replace"
	functionEregiReplace = "eregi_replace"
	functionSplit        = "split"
	functionSpliti       = "spliti"
	functionPregMatch    = "preg_match"
	functionPregReplace  = "preg_replace"
	functionPregSplit    = "preg_split"
	pregDelimiters       = "/#!"
	pregModifiers        = "D"
	pregInsensitive      = "Di"
)

type eregToPreg struct{ onKind }

var eregFunctions = [...]struct{ ereg, preg, modifiers string }{
	{functionEreg, functionPregMatch, pregModifiers},
	{functionEregi, functionPregMatch, pregInsensitive},
	{functionEregReplace, functionPregReplace, pregModifiers},
	{functionEregiReplace, functionPregReplace, pregInsensitive},
	{functionSplit, functionPregSplit, pregModifiers},
	{functionSpliti, functionPregSplit, pregInsensitive},
}

func (eregToPreg) fix(f *file) {
	for _, to := range eregFunctions {
		at := 0
		for {
			call := f.FindSequence(at, f.Len()-1, tokens.Match{Kind: token.Identifier, Text: to.ereg},
				tokens.Match{Kind: token.LeftParen}, tokens.Match{Kind: token.ConstantString})
			if call == nil {
				break
			}
			name, pattern := call[0], call[2]
			at = pattern
			if !f.IsGlobalCall(name) || !f.At(f.Next(pattern)).In(argumentEnds) {
				continue
			}
			if text, ok := eregPattern(f.At(pattern).Text, to.modifiers); ok {
				f.Set(name, tokens.Name(to.preg))
				f.SetText(pattern, text)
			}
		}
	}
}

// eregPattern makes the string with a pattern of ereg one with a pattern of preg, or gives false when PHP
// does not compile that.
func eregPattern(text, modifiers string) (string, bool) {
	start := 1
	if hasBinaryPrefix(text) {
		start++
	}
	quote, content := text[:start], text[start:len(text)-1]
	delimiter := pregDelimiter(content)
	pattern := delimiter + strings.ReplaceAll(content, delimiter, token.TextNamespaceSeparator+delimiter) + delimiter + modifiers
	return quote + pattern + text[len(text)-1:], pcre.Check(pattern) == nil
}

// pregDelimiter gives the first of the delimiters that a pattern has least of.
func pregDelimiter(pattern string) string {
	best, least := token.TextNone, len(pattern)+1
	for i := range pregDelimiters {
		delimiter := pregDelimiters[i : i+1]
		if n := strings.Count(pattern, delimiter); n < least {
			best, least = delimiter, n
		}
	}
	return best
}
