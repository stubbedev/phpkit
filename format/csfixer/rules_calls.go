package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const onName = onKind(token.Identifier)

var callsRules = []definition{
	{name: ruleCombineNestedDirname, priority: 35, risky: true, build: plain(combineNestedDirname{onName})},
	{name: ruleDateTimeCreateFromFormatCall, priority: 0, risky: true, build: plain(dateTimeCreateFromFormatCall{onKind(token.DoubleColon)})},
	{name: ruleDeclareStrictTypes, priority: 2, risky: true, build: newDeclareStrictTypes},
	{name: ruleFopenFlagOrder, priority: 0, risky: true, build: plain(fopenFlagOrder{onStringArgument})},
	{name: ruleFopenFlags, priority: 0, risky: true, build: newFopenFlags},
	{name: ruleFunctionTypehintSpace, priority: 0, build: plain(typeDeclarationSpaces{onAny: onAny(tokens.Functions), functions: true})},
	{name: ruleImplodeCall, priority: 37, risky: true, build: plain(implodeCall{onName})},
	{name: ruleModernizeTypesCasting, priority: 31, risky: true, build: plain(modernizeTypesCasting{onName})},
	{name: ruleMultilinePromotedProperties, priority: 1, build: newMultilinePromotedProperties},
	{name: ruleNativeFunctionInvocation, priority: 1, risky: true, build: newNativeFunctionInvocation},
	{name: ruleNativeFunctionTypeDeclarationCasing, priority: 0, build: plain(nativeTypeDeclarationCasing{})},
	{name: ruleNoTrailingCommaInSinglelineFunctionCall, priority: 3, build: plain(noTrailingCommaInSingleline{inArguments: true, inDestructuring: true})},
	{name: ruleNoUselessPrintf, priority: 10, risky: true, build: plain(noUselessPrintf{onName})},
	{name: ruleNoUselessSprintf, priority: 42, risky: true, build: plain(noUselessSprintf{onName})},
	{name: rulePhpdocToParamType, priority: 8, risky: true, build: newPhpdocToParamType},
	{name: rulePhpdocToPropertyType, priority: 8, risky: true, build: newPhpdocToPropertyType},
	{name: rulePhpdocToReturnType, priority: 13, risky: true, build: newPhpdocToReturnType},
	{name: ruleRegularCallableCall, priority: 2, risky: true, build: plain(regularCallableCall{onName})},
	{name: ruleStaticLambda, priority: 0, risky: true, build: plain(staticLambda{onAny(tokens.Functions)})},
	{name: ruleStrictComparison, priority: 38, risky: true, build: plain(strictComparison{onAny(looseComparisons)})},
	{name: ruleStrictParam, priority: 31, risky: true, build: plain(strictParam{onName})},
	{name: ruleUseArrowFunctions, priority: 32, risky: true, build: plain(useArrowFunctions{onAll{token.Function, token.Return}})},
	{name: ruleVoidReturn, priority: 5, risky: true, build: newVoidReturn},
}
