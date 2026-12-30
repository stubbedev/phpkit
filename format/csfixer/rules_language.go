package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var languageRules = []definition{
	{name: ruleArrayPush, risky: true, build: plain(arrayPush{})},
	{name: ruleClassKeyword, priority: 8, risky: true, build: plain(classKeyword{onKind(token.ConstantString)})},
	{name: ruleClassKeywordRemove, build: plain(classKeywordRemove{onKind(tokens.ClassConstant)})},
	{name: ruleCombineConsecutiveIssets, priority: 4, build: plain(combineConsecutiveIssets{onAll{token.Isset, token.BooleanAnd}})},
	{name: ruleCombineConsecutiveUnsets, priority: 24, build: plain(combineConsecutiveUnsets{onKind(token.Unset)})},
	{name: ruleDirConstant, priority: 40, risky: true, build: plain(dirConstant{onAll{token.Identifier, token.FileConst}})},
	{name: ruleEregToPreg, risky: true, build: plain(eregToPreg{onKind(token.Identifier)})},
	{name: ruleErrorSuppression, risky: true, build: newErrorSuppression},
	{name: ruleExplicitIndirectVariable, build: plain(explicitIndirectVariable{onKind(token.Variable)})},
	{name: ruleFunctionToConstant, priority: 2, risky: true, build: newFunctionToConstant},
	{name: ruleGetClassToClassKeyword, priority: 1, risky: true, build: plain(getClassToClassKeyword{onAll{token.Identifier, token.Variable}})},
	{name: ruleIsNull, priority: 1, risky: true, build: plain(isNull{onKind(token.Identifier)})},
	{name: ruleMbStrFunctions, priority: 2, risky: true, build: plain(mbStrFunctions{onKind(token.Identifier)})},
	{name: ruleModernizeStrpos, priority: 37, risky: true, build: newModernizeStrpos},
	{name: ruleNativeConstantInvocation, priority: 1, risky: true, build: newNativeConstantInvocation},
	{name: ruleNoSuperfluousElseif, priority: 39, build: plain(noSuperfluousElseif{onAny(elseKinds)})},
	{name: ruleNoTrailingCommaInListCall, build: plain(noTrailingCommaInSingleline{inDestructuring: true})},
	{name: ruleNoUnneededCurlyBraces, priority: 40, build: newNoUnneededBraces},
	{name: ruleNoUnsetOnProperty, priority: 25, risky: true, build: plain(noUnsetOnProperty{})},
	{name: rulePowToExponentiation, priority: 32, risky: true, build: plain(powToExponentiation{})},
	{name: ruleRandomApiMigration, risky: true, build: newRandomAPIMigration},
	{name: ruleSetTypeToCast, risky: true, build: plain(setTypeToCast{onAll{token.ConstantString, token.Identifier, token.Variable}})},
	{name: ruleSimplifiedIfReturn, priority: 1, build: plain(simplifiedIfReturn{onAll{token.If, token.Return, token.Identifier}})},
	{name: ruleSingleSpaceAfterConstruct, priority: 36, build: newSingleSpaceAfterConstruct},
}
