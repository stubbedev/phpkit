package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var textsRules = []definition{
	{name: ruleAssignNullCoalescingToCoalesceEqual, priority: -1, build: plain(assignNullCoalescingToCoalesceEqual{onKind(token.Coalesce)})},
	{name: ruleCompactNullableTypehint, build: plain(compactNullableTypeDeclaration{onKind(tokens.NullableType)})},
	{name: ruleCurlyBracesPosition, priority: -2, build: newBracesPosition},
	{name: ruleEscapeImplicitBackslashes, priority: 15, build: newEscapeImplicitBackslashes},
	{name: ruleExplicitStringVariable, priority: 6, build: plain(explicitStringVariable{onKind(token.Variable)})},
	{name: ruleHeredocClosingMarker, build: newHeredocClosingMarker},
	{name: ruleHeredocIndentation, priority: -26, build: newHeredocIndentation},
	{name: ruleLogicalOperators, risky: true, build: plain(logicalOperators{onAny(tokens.SetOf(token.And, token.Or))})},
	{name: ruleLongToShorthandOperator, priority: 17, risky: true, build: plain(longToShorthandOperator{onAny(longOperators)})},
	{name: ruleMultilineStringToHeredoc, priority: 16, build: plain(multilineStringToHeredoc{onAny(stringContents)})},
	{name: ruleNewExpressionParentheses, priority: 29, build: newNewExpressionParentheses},
	{name: ruleNewWithBraces, priority: 38, build: newNewWithParentheses},
	{name: ruleNoBlankLinesBeforeNamespace, build: plain(blankLinesBeforeNamespace{onKind: onKind(token.Namespace), most: 1})},
	{name: ruleNoHomoglyphNames, risky: true, build: plain(noHomoglyphNames{onAny(nameOrVariable)})},
	{name: ruleNoSpacesInsideParenthesis, priority: 3, build: plain(spacesInsideParentheses{onAny: onAny(leftParen)})},
	{name: ruleNoTrailingWhitespaceInString, risky: true, build: plain(noTrailingWhitespaceInString{onAny(textContents)})},
	{name: ruleNonPrintableCharacter, risky: true, build: newNonPrintableCharacter},
	{name: ruleNotOperatorWithSpace, priority: -10, build: plain(notOperatorWithSpace{onKind(token.Bang)})},
	{name: ruleNumericLiteralSeparator, build: newNumericLiteralSeparator},
	{name: ruleOctalNotation, build: plain(octalNotation{onKind(token.IntegerLiteral)})},
	{name: rulePsrAutoloading, priority: -10, risky: true, build: newPsrAutoloading},
	{name: ruleSingleBlankLineBeforeNamespace, priority: -31, build: plain(blankLinesBeforeNamespace{
		onKind: onKind(token.Namespace), least: defaultNamespaceBreaks, most: defaultNamespaceBreaks,
	})},
	{name: ruleStringImplicitBackslashes, priority: 15, build: newStringImplicitBackslashes},
	{name: ruleStringLengthToEmpty, priority: 1, risky: true, build: plain(stringLengthToEmpty{onKind(token.Identifier)})},
	{name: ruleStringLineEnding, risky: true, build: plain(stringLineEnding{onAny(textContents)})},
	{name: ruleTernaryToElvisOperator, priority: 2, risky: true, build: plain(ternaryToElvisOperator{onKind(token.Question)})},
	{name: ruleTernaryToNullCoalescing, build: plain(ternaryToNullCoalescing{onKind(token.Isset)})},
}

var (
	stringContents = tokens.SetOf(token.ConstantString, token.EncapsedAndWhitespace)
	textContents   = stringContents.With(token.InlineHTML)
)
