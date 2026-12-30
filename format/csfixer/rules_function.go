package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var functionRules = []definition{
	{name: ruleArraySyntax, priority: 37, build: newArraySyntax},
	{name: ruleBracesPosition, priority: -2, build: newBracesPosition},
	{name: ruleEncoding, priority: 100, build: plain(encoding{})},
	{name: ruleFunctionDeclaration, priority: 31, build: newFunctionDeclaration},
	{name: ruleLambdaNotUsedImport, priority: 31, build: plain(lambdaNotUsedImport{onAll{token.Function, tokens.UseLambda}})},
	{name: ruleMethodArgumentSpace, priority: 30, build: newMethodArgumentSpace},
	{name: ruleNoMultilineWhitespaceAroundDoubleArrow, priority: 31, build: plain(noMultilineWhitespaceAroundDoubleArrow{onKind(token.DoubleArrow)})},
	{name: ruleNoMultipleStatementsPerLine, priority: -1, build: plain(noMultipleStatementsPerLine{onKind(token.Semicolon)})},
	{name: ruleNoSpacesAfterFunctionName, priority: 3, build: plain(noSpacesAfterFunctionName{onAny(functionLike.With(token.Identifier))})},
	{name: ruleNoTrailingCommaInSingleline, priority: 0, build: newNoTrailingCommaInSingleline},
	{name: ruleNoUnreachableDefaultArgumentValue, priority: 0, risky: true, build: plain(noUnreachableDefaultArgumentValue{onAny(tokens.Functions)})},
	{name: ruleNoWhitespaceBeforeCommaInArray, priority: 0, build: newNoWhitespaceBeforeCommaInArray},
	{name: ruleNormalizeIndexBrace, priority: 0, build: plain(normalizeIndexBrace{})},
	{name: ruleNullableTypeDeclarationForDefaultNullValue, priority: 3, build: newNullableTypeDeclarationForDefaultNullValue},
	{name: ruleReturnTypeDeclaration, priority: -17, build: newReturnTypeDeclaration},
	{name: ruleSingleLineEmptyBody, priority: -19, build: plain(singleLineEmptyBody{onAny(tokens.Classy.With(token.Function))})},
	{name: ruleSingleLineThrow, priority: 36, build: plain(singleLineThrow{onKind(token.Throw)})},
	{name: ruleTrimArraySpaces, priority: 0, build: plain(trimArraySpaces{onAny(arrayStarts.With(tokens.DestructuringOpen))})},
	{name: ruleWhitespaceAfterCommaInArray, priority: 0, build: newWhitespaceAfterCommaInArray},
}
