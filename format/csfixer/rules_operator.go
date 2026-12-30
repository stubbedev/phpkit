package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var operatorRules = []definition{
	{name: ruleBacktickToShellExec, priority: 17, build: plain(backtickToShellExec{onKind(token.Backtick)})},
	{name: ruleBinaryOperatorSpaces, priority: -32, build: newBinaryOperatorSpaces},
	{name: ruleConcatSpace, build: newConcatSpace},
	{name: ruleDeclareEqualNormalize, build: newDeclareEqualNormalize},
	{name: ruleDeclareParentheses, build: plain(declareParentheses{onKind(token.Declare)})},
	{name: ruleHeredocToNowdoc, build: plain(heredocToNowdoc{onKind(token.StartHeredoc)})},
	{name: ruleIncrementStyle, priority: 15, build: newIncrementStyle},
	{name: ruleNewWithParentheses, priority: 38, build: newNewWithParentheses},
	{name: ruleNoAliasFunctions, priority: 40, risky: true, build: newNoAliasFunctions},
	{name: ruleNoAliasLanguageConstructCall, build: plain(noAliasLanguageConstructCall{onKind(token.Exit)})},
	{name: ruleNoBinaryString, priority: 40, build: plain(noBinaryString{onAny(tokens.SetOf(token.ConstantString, token.StartHeredoc, token.DoubleQuote))})},
	{name: ruleNoMixedEchoPrint, priority: -10, build: newNoMixedEchoPrint},
	{name: ruleNoSpaceAroundDoubleColon, priority: 1, build: plain(noSpaceAroundDoubleColon{onKind(token.DoubleColon)})},
	{name: ruleNoUselessConcatOperator, priority: 5, build: newNoUselessConcatOperator},
	{name: ruleNoUselessNullsafeOperator, build: plain(noUselessNullsafeOperator{onAll{token.Variable, token.NullsafeObjectOperator}})},
	{name: ruleNotOperatorWithSuccessorSpace, priority: -10, build: plain(notOperatorWithSuccessorSpace{onKind(token.Bang)})},
	{name: ruleNullableTypeDeclaration, priority: 2, build: newNullableTypeDeclaration},
	{name: ruleObjectOperatorWithoutWhitespace, build: plain(objectOperatorWithoutWhitespace{onAny(tokens.ObjectOperators)})},
	{name: ruleOperatorLinebreak, build: newOperatorLinebreak},
	{name: ruleSimpleToComplexStringVariable, priority: -10, build: plain(simpleToComplexStringVariable{onKind(token.DollarOpenCurlyBraces)})},
	{name: ruleSingleQuote, priority: 10, build: newSingleQuote},
	{name: ruleSingleSpaceAroundConstruct, priority: 36, build: newSingleSpaceAroundConstruct},
	{name: ruleStandardizeIncrement, priority: 16, build: plain(standardizeIncrement{onAny(addingAssignments)})},
	{name: ruleStandardizeNotEquals, build: plain(standardizeNotEquals{onKind(token.IsNotEqual)})},
	{name: ruleTernaryOperatorSpaces, priority: 1, build: plain(ternaryOperatorSpaces{onAll{token.Question, token.Colon}})},
	{name: ruleUnaryOperatorSpaces, build: newUnaryOperatorSpaces},
}
