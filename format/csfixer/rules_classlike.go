package csfixer

import "github.com/stubbedev/phpkit/token"

var classlikeRules = []definition{
	{name: ruleAttributeEmptyParentheses, priority: 0, build: newAttributeEmptyParentheses},
	{name: ruleDateTimeImmutable, priority: 0, risky: true, build: plain(dateTimeImmutable{onKind(token.Identifier)})},
	{name: ruleDoctrineAnnotationArrayAssignment, priority: 1, build: newDoctrineAnnotationArrayAssignment},
	{name: ruleDoctrineAnnotationBraces, priority: 0, build: newDoctrineAnnotationBraces},
	{name: ruleDoctrineAnnotationIndentation, priority: 0, build: newDoctrineAnnotationIndentation},
	{name: ruleDoctrineAnnotationSpaces, priority: 0, build: newDoctrineAnnotationSpaces},
	{name: ruleFinalClass, priority: 67, risky: true, build: plain(finalClass)},
	{name: ruleFinalInternalClass, priority: 67, risky: true, build: newFinalInternalClass},
	{name: ruleFinalPublicMethodForAbstractClass, priority: 0, risky: true, build: plain(finalPublicMethodForAbstractClass{onAll{token.Abstract, token.Public, token.Function}})},
	{name: ruleGeneralAttributeRemove, priority: 0, build: newGeneralAttributeRemove},
	{name: ruleModernSerializationMethods, priority: 0, risky: true, build: plain(modernSerializationMethods{onAny(classOrFunction)})},
	{name: ruleNoPhp4Constructor, priority: 75, risky: true, build: plain(noPhp4Constructor{onKind(token.Class)})},
	{name: ruleNoRedundantReadonlyProperty, priority: 3, build: plain(noRedundantReadonlyProperty{onKind(token.Class)})},
	{name: ruleNoUnneededFinalMethod, priority: 0, risky: true, build: newNoUnneededFinalMethod},
	{name: ruleOrderedAttributes, priority: 0, build: newOrderedAttributes},
	{name: rulePhpdocReadonlyClassCommentToKeyword, priority: 4, risky: true, build: plain(phpdocReadonlyClassCommentToKeyword{onDoc})},
	{name: ruleSelfAccessor, priority: -11, risky: true, build: plain(selfAccessor{onAny(classOrInterface)})},
	{name: ruleStaticPrivateMethod, priority: 1, risky: true, build: plain(staticPrivateMethod{onAll{token.Class, token.Private, token.Function}})},
	{name: ruleStringableForToString, priority: 37, build: plain(stringableForToString{onAll{token.Class, token.Identifier}})},
	{name: ruleVisibilityRequired, priority: 56, build: newModifierKeywords},
}
