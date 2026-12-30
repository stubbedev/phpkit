package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var (
	leftParen           = tokens.SetOf(token.LeftParen)
	leftBrace           = tokens.SetOf(token.LeftBrace)
	semicolon           = tokens.SetOf(token.Semicolon)
	bodyOrEnd           = tokens.SetOf(token.LeftBrace, token.Semicolon)
	nameKinds           = tokens.SetOf(token.Identifier, token.NamespaceSeparator)
	statementEnds       = tokens.SetOf(token.Semicolon, token.CloseTag)
	statementEdges      = tokens.SetOf(token.Semicolon, token.LeftBrace, token.CloseTag)
	nestedStarts        = tokens.SetOf(token.LeftParen, tokens.ArrayBracketOpen, token.LeftBrace)
	openParens          = tokens.SetOf(token.LeftParen, tokens.NewOpen)
	caseLabels          = tokens.SetOf(token.Case, token.Default)
	switchEnds          = tokens.SetOf(token.EndSwitch, token.RightBrace)
	bodyOrStatementEnds = tokens.SetOf(token.RightBrace, token.Semicolon)
)
