package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	ignoreMark      = "@php-cs-fixer-ignore"
	ignoreSeparator = ","
	commentEdges    = "*/"
)

var (
	beforeIgnores = tokens.SetOf(token.OpenTag, token.OpenTagWithEcho, token.Whitespace, token.Semicolon)
	afterIgnores  = tokens.SetOf(token.CloseTag, token.Whitespace, token.Semicolon)
)

// ignoredRules gives the rules that comments at the start or the end of a file turn off.
func ignoredRules(l *tokens.List) []string {
	var rules []string
	i := 0
	for ; i < l.Len(); i++ {
		t := l.At(i)
		if t.Is(token.Declare) {
			i = l.BlockEnd(l.Next(i))
		} else if t.IsComment() {
			rules = appendIgnored(rules, t.Text)
		} else if !t.In(beforeIgnores) {
			break
		}
	}
	for end := l.Len() - 1; end > i; end-- {
		if t := l.At(end); t.IsComment() {
			rules = appendIgnored(rules, t.Text)
		} else if !t.In(afterIgnores) {
			break
		}
	}
	return rules
}

func appendIgnored(rules []string, comment string) []string {
	if !strings.Contains(comment, ignoreMark) {
		return rules
	}
	for line := range strings.Lines(comment) {
		line = strings.TrimLeft(line, token.TextBlanks)
		text := strings.TrimLeft(line, commentEdges)
		rest, ok := strings.CutPrefix(strings.TrimLeft(text, token.TextBlanks), ignoreMark)
		if !ok || text == line || text[0] != token.CharSpace && text[0] != token.CharTab {
			continue
		}
		if names := strings.Fields(rest); len(names) > 0 && len(rest) > len(strings.TrimLeft(rest, token.TextBlanks)) {
			rules = append(rules, strings.Split(names[0], ignoreSeparator)...)
		}
	}
	return rules
}
