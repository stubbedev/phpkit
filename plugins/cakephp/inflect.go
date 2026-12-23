package cakephp

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/internal/inflect"
	"github.com/stubbedev/phpkit/token"
)

const (
	textUnderscore = string(rune(token.CharUnderscore))
	textSlash      = string(rune(token.CharSlash))
	textDot        = string(rune(token.CharDot))
)

//go:embed inflector.tsv
var inflectorRules string

var english = sync.OnceValue(func() inflect.Rules { return inflect.Parse(inflectorRules) })

// singular is Inflector::singularize().
func singular(word string) string {
	in := english()
	for at := range len(word) {
		if !startsWord(word, at) {
			continue
		}
		if to, ok := in.Irregular(token.ToLowerASCII(word[at:])); ok {
			return word[:at+1] + to[1:]
		}
	}
	if in.Uninflected(word) {
		return word
	}
	return in.Apply(word)
}

// startsWord reports whether an irregular word can start here: at a word
// boundary, or as a capitalised word after a lower case letter.
func startsWord(text string, at int) bool {
	if at == 0 {
		return true
	}
	if before := text[at-1]; !token.IsLowerASCII(before) {
		return !token.IsUpperASCII(before) && !token.IsDigit(before)
	}
	rest := text[at+1:]
	return token.IsUpperASCII(text[at]) && token.ToLowerASCII(rest) == rest
}

// classify is Inflector::classify().
func classify(table string) string {
	words := strings.Split(singular(table), textUnderscore)
	for i, word := range words {
		if word != token.TextNone {
			words[i] = string(token.UpperASCII(word[0])) + word[1:]
		}
	}
	return strings.Join(words, token.TextNone)
}

func underscore(camel string) string {
	var b strings.Builder
	b.Grow(len(camel) + len(camel)/4)
	for i := range len(camel) {
		c := camel[i]
		if token.IsUpperASCII(c) {
			if i > 0 {
				b.WriteByte(token.CharUnderscore)
			}
			c = token.LowerASCII(c)
		}
		b.WriteByte(c)
	}
	return b.String()
}

func pluginSplit(name string) (plugin, base string) {
	plugin, base, ok := strings.Cut(name, textDot)
	if !ok {
		return token.TextNone, name
	}
	return plugin, base
}

func shortName(class string) string {
	return class[strings.LastIndexByte(class, token.CharBackslash)+1:]
}
