package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var docblockRules = []definition{
	{name: ruleCommentToPhpdoc, priority: 26, risky: true, build: newCommentToPhpdoc},
	{name: ruleGeneralPhpdocAnnotationRemove, priority: 10, build: newPhpdocAnnotationRemove},
	{name: ruleHeaderComment, priority: -30, build: newHeaderComment},
	{name: ruleMultilineCommentOpeningClosing, priority: 0, build: plain(singleAsteriskEdges{onAny(tokens.Comments)})},
	{name: ruleNoTrailingCommaInSinglelineArray, priority: 0, build: plain(noTrailingCommaInSingleline{inArray: true})},
	{name: ruleNoWhitespaceInEmptyArray, priority: 0, build: plain(noWhitespaceInEmptyArray{onKind(tokens.ArrayBracketOpen)})},
	{name: rulePhpdocAddMissingParamAnnotation, priority: 10, build: newPhpdocAddMissingParam},
	{name: rulePhpdocArrayType, priority: 2, risky: true, build: plain(phpdocArrayType{onDoc})},
	{name: rulePhpdocLineSpan, priority: 5, build: newPhpdocLineSpan},
	{name: rulePhpdocListType, priority: 1, risky: true, build: plain(phpdocListType{onDoc})},
	{name: rulePhpdocNoDuplicateTypes, priority: 0, build: plain(phpdocNoDuplicateTypes{onDoc})},
	{name: rulePhpdocNoEmptyReturn, priority: 4, build: plain(phpdocTagRemove{onDoc, saysNoReturn})},
	{name: rulePhpdocOrderByValue, priority: -10, build: newPhpdocOrderByValue},
	{name: rulePhpdocParamOrder, priority: 0, build: plain(phpdocParamOrder{onDoc})},
	{name: rulePhpdocTagCasing, priority: 11, build: newPhpdocTagCasing},
	{name: rulePhpdocTagNoNamedArguments, priority: 0, build: newPhpdocNoNamedArguments},
	{name: rulePhpdocTypesNoDuplicates, priority: 0, build: plain(phpdocNoDuplicateTypes{onDoc})},
	{name: ruleReturnAssignment, priority: -15, build: newReturnAssignment},
	{name: ruleReturnToYieldFrom, priority: 1, build: plain(returnToYieldFrom{})},
	{name: ruleSimplifiedNullReturn, priority: 16, build: plain(simplifiedNullReturn{onKind(token.Return)})},
	{name: ruleYieldFromArrayToYields, priority: 0, risky: true, build: plain(yieldFromArrayToYields{onKind(token.YieldFrom)})},
}

// saysNoReturn tells whether an annotation is a @return of nothing.
func saysNoReturn(a *docs.Annotation) bool {
	if a.Tag() != docs.TagReturn {
		return false
	}
	types := a.NormalizedTypes()
	return len(types) == 1 && (types[0] == token.TextNull || types[0] == token.TextVoid)
}
