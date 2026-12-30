package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var basicRules = []definition{
	{name: rulePintTypeAnnotationsOnly, priority: 56, build: plain(pintTypeAnnotationsOnly{onAny(tokens.Comments)})},
	{name: ruleElseif, priority: 40, build: plain(elseif{onAll{token.If, token.Else}})},
	{name: ruleNoTrailingWhitespace, priority: 0, build: plain(noTrailingWhitespace{})},
	{name: rulePhpdocTrim, priority: -5, build: plain(phpdocTrim{onKind(token.DocComment)})},
	{name: ruleTypesSpaces, priority: -1, build: newTypesSpaces},
}

var typeOperators = tokens.SetOf(tokens.TypeAlternation, tokens.TypeIntersection)
