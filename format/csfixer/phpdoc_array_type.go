package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/token"
)

const (
	nullableMark     = string(rune(token.CharQuestion))
	genericArrayOpen = token.TextArray + string(rune(token.CharLessThan))
	genericClose     = string(rune(token.CharGreaterThan))
	openBracketText  = string(rune(token.CharLeftBracket))
	closeBracketText = string(rune(token.CharRightBracket))
	closeParenText   = string(rune(token.CharRightParen))
)

type phpdocArrayType struct{ onKind }

func (phpdocArrayType) fix(f *file) {
	f.replaceDocTypes(genericArray)
}

// genericArray gives array<T> for T[].
func genericArray(name string) string {
	bare, nullable := strings.CutPrefix(name, nullableMark)
	if start := strings.TrimLeftFunc(bare, docs.IsSpace); start != token.TextNone && strings.IndexByte(annotationQuotes, start[0]) >= 0 {
		return name
	}
	of, levels := cutArrayLevels(bare)
	if levels == 0 || strings.Contains(of, token.TextNewline) {
		return name
	}
	if strings.HasPrefix(of, token.TextLeftParen) && strings.HasSuffix(of, closeParenText) {
		of = of[len(token.TextLeftParen) : len(of)-len(closeParenText)]
	}
	array := strings.Repeat(genericArrayOpen, levels) + of + strings.Repeat(genericClose, levels)
	if nullable {
		return nullableMark + array
	}
	return array
}

// cutArrayLevels gives a type without the [] that it ends with, and how many those are.
func cutArrayLevels(name string) (of string, levels int) {
	for {
		inner, closed := strings.CutSuffix(name, closeBracketText)
		inner, opened := strings.CutSuffix(strings.TrimRightFunc(inner, docs.IsBlank), openBracketText)
		inner = strings.TrimRightFunc(inner, docs.IsBlank)
		if !closed || !opened || inner == token.TextNone {
			return name, levels
		}
		name = inner
		levels++
	}
}
