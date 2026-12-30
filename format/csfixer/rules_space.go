package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var spaceRules = []definition{
	{name: ruleArrayIndentation, priority: 29, build: plain(arrayIndentation{onAny(arrayBrackets.Or(arrayWords))})},
	{name: ruleBlankLineAfterOpeningTag, priority: 1, build: plain(blankLineAfterOpeningTag{})},
	{name: ruleBlankLineBeforeStatement, priority: -21, build: newBlankLineBeforeStatement},
	{name: ruleBlankLineBetweenImportGroups, priority: -40, build: plain(blankLineBetweenImportGroups{onKind(token.Use)})},
	{name: ruleCompactNullableTypeDeclaration, priority: 0, build: plain(compactNullableTypeDeclaration{onKind(tokens.NullableType)})},
	{name: ruleEchoTagSyntax, priority: 0, build: newEchoTagSyntax},
	{name: ruleFullOpeningTag, priority: 98, build: plain(fullOpeningTag{})},
	{name: ruleIndentationType, priority: 50, build: plain(indentationType{onAny(tokens.Comments.With(token.Whitespace))})},
	{name: ruleLineEnding, priority: 0, build: plain(lineEnding{})},
	{name: ruleLinebreakAfterOpeningTag, priority: 0, build: plain(linebreakAfterOpeningTag{})},
	{name: ruleMethodChainingIndentation, priority: 0, build: plain(methodChainingIndentation{onAny(tokens.ObjectOperators)})},
	{name: ruleMultilineWhitespaceBeforeSemicolons, priority: 0, build: newMultilineWhitespaceBeforeSemicolons},
	{name: ruleNoClosingTag, priority: 0, build: plain(noClosingTag{})},
	{name: ruleNoEmptyStatement, priority: 40, build: plain(noEmptyStatement{onKind(token.Semicolon)})},
	{name: ruleNoExtraBlankLines, priority: -20, build: newNoExtraBlankLines},
	{name: ruleNoSinglelineWhitespaceBeforeSemicolons, priority: 0, build: plain(noSinglelineWhitespaceBeforeSemicolons{onKind(token.Semicolon)})},
	{name: ruleNoSpacesAroundOffset, priority: 0, build: newNoSpacesAroundOffset},
	{name: ruleNoWhitespaceInBlankLine, priority: -99, build: plain(noWhitespaceInBlankLine{})},
	{name: ruleSemicolonAfterInstruction, priority: 2, build: plain(semicolonAfterInstruction{onKind(token.CloseTag)})},
	{name: ruleSingleBlankLineAtEof, priority: -100, build: plain(singleBlankLineAtEOF{})},
	{name: ruleSpaceAfterSemicolon, priority: -1, build: newSpaceAfterSemicolon},
	{name: ruleSpacesInsideParentheses, priority: 3, build: newSpacesInsideParentheses},
	{name: ruleStatementIndentation, priority: -3, build: newStatementIndentation},
	{name: ruleTypeDeclarationSpaces, priority: 0, build: newTypeDeclarationSpaces},
}
