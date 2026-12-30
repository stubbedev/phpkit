package csfixer

import (
	"fmt"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	textHashComment = string(rune(token.CharHash))
	noneFrom        = "%w: from token %d"
)

// isLineEnd tells whether a character is \R in a pattern of PHP with the flag u.
func isLineEnd(r rune) bool {
	return docs.IsSpace(r) && !docs.IsBlank(r)
}

var (
	colonOrSemicolon = tokens.SetOf(token.Colon, token.Semicolon)
	switchOnly       = tokens.SetOf(token.Switch)
	conditionedLoops = tokens.SetOf(token.For, token.Foreach, token.While)
	inclusions       = tokens.SetOf(token.Require, token.RequireOnce, token.Include, token.IncludeOnce)
)

// afterCondition gives the place of the parenthesis that ends the condition of the keyword at a place.
func (f *file) afterCondition(i int) int {
	return f.BlockEnd(f.NextOf(i, leftParen))
}

// mustNextOf is NextOf for what has to follow: without it, the file makes no sense to the rule.
func (f *file) mustNextOf(i int, kinds tokens.Set) int {
	next := f.NextOf(i, kinds)
	if next == tokens.None {
		panic(fmt.Errorf(noneFrom, tokens.ErrUnbalanced, i))
	}
	return next
}
