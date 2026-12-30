package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var classRules = []definition{
	{name: ruleAttributeBlockNoSpaces, priority: 0, build: plain(attributeBlockNoSpaces{onKind(token.Attribute)})},
	{name: ruleCastSpaces, priority: -10, build: newCastSpaces},
	{name: ruleClassAttributesSeparation, priority: 55, build: newClassAttributesSeparation},
	{name: ruleClassDefinition, priority: 36, build: newClassDefinition},
	{name: ruleLowercaseCast, priority: 0, build: plain(lowercaseCast{onAny(tokens.Casts)})},
	{name: ruleModifierKeywords, priority: 56, build: newModifierKeywords},
	{name: ruleNoBlankLinesAfterClassOpening, priority: 0, build: plain(noBlankLinesAfterClassOpening{onAny(tokens.Classy)})},
	{name: ruleNoNullPropertyInitialization, priority: 0, build: plain(noNullPropertyInitialization{})},
	{name: ruleNoShortBoolCast, priority: -9, build: plain(noShortBoolCast{onKind(token.Bang)})},
	{name: ruleNoUnsetCast, priority: 0, build: plain(noUnsetCast{onKind(token.UnsetCast)})},
	{name: ruleOrderedClassElements, priority: 65, build: newOrderedClassElements},
	{name: ruleOrderedInterfaces, priority: 0, build: newOrderedInterfaces},
	{name: ruleOrderedTraits, priority: 0, risky: true, build: newOrderedTraits},
	{name: ruleOrderedTypes, priority: 0, build: newOrderedTypes},
	{name: rulePhpUnitFqcnAnnotation, priority: -9, build: plain(phpUnitFqcnAnnotation{phpUnitCandidate})},
	{name: rulePhpUnitMethodCasing, priority: 0, build: newPhpUnitMethodCasing},
	{name: rulePhpUnitSetUpTearDownVisibility, priority: 0, risky: true, build: plain(phpUnitSetUpTearDownVisibility{phpUnitCandidate})},
	{name: ruleProtectedToPrivate, priority: 66, build: plain(protectedToPrivate{})},
	{name: ruleSelfStaticAccessor, priority: -10, build: plain(selfStaticAccessor{})},
	{name: ruleShortScalarCast, priority: 0, build: plain(shortScalarCast{onAny(tokens.Casts)})},
	{name: ruleSingleClassElementPerStatement, priority: 56, build: newSingleClassElementPerStatement},
	{name: ruleSingleTraitInsertPerStatement, priority: 36, build: plain(singleTraitInsertPerStatement{onKind(tokens.UseTrait)})},
}

var (
	memberModifiers = tokens.SetScopes.With(token.Abstract, token.Final, token.Private, token.Protected, token.Public,
		token.Static, token.Var, token.Readonly)
	memberTypeParts = typeOperators.With(token.Identifier, token.NamespaceSeparator, tokens.NullableType,
		tokens.ArrayTypeHint, tokens.TypeParenOpen, tokens.TypeParenClose)
)

// textOrder gives how names are compared by the option that tells whether their case counts.
func textOrder(o *options) func(a, b string) int {
	if o.flag(optionCaseSensitive, false) {
		return strings.Compare
	}
	return token.CompareFoldASCII[string, string]
}
