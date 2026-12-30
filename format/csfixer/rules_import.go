package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var importRules = []definition{
	{name: ruleBlankLineAfterNamespace, priority: -20, build: plain(blankLineAfterNamespace{onKind(token.Namespace)})},
	{name: ruleBlankLinesBeforeNamespace, priority: -31, build: newBlankLinesBeforeNamespace},
	{name: ruleClassReferenceNameCasing, priority: 0, build: plain(classReferenceNameCasing{onKind(token.Identifier)})},
	{name: ruleCleanNamespace, priority: 10, build: plain(cleanNamespace{onKind(token.NamespaceSeparator)})},
	{name: ruleConstantCase, priority: 0, build: newConstantCase},
	{name: ruleFullyQualifiedStrictTypes, priority: 7, build: newFullyQualifiedStrictTypes},
	{name: ruleGlobalNamespaceImport, priority: 0, build: newGlobalNamespaceImport},
	{name: ruleGroupImport, priority: 0, build: newGroupImport},
	{name: ruleIntegerLiteralCase, priority: 0, build: plain(integerLiteralCase{onKind(token.IntegerLiteral)})},
	{name: ruleLowercaseKeywords, priority: 0, build: plain(lowercaseKeywords{onAny(tokens.Keywords)})},
	{name: ruleLowercaseStaticReference, priority: 0, build: plain(lowercaseStaticReference{onAny(staticReferences)})},
	{name: ruleMagicConstantCasing, priority: 0, build: plain(magicConstantCasing{onAny(casedConstants)})},
	{name: ruleMagicMethodCasing, priority: 0, build: plain(magicMethodCasing{})},
	{name: ruleNativeFunctionCasing, priority: 0, build: plain(nativeFunctionCasing{onKind(token.Identifier)})},
	{name: ruleNativeTypeDeclarationCasing, priority: 0, build: plain(nativeTypeDeclarationCasing{})},
	{name: ruleNoLeadingImportSlash, priority: -20, build: plain(noLeadingImportSlash{onKind(token.Use)})},
	{name: ruleNoLeadingNamespaceWhitespace, priority: 0, build: plain(noLeadingNamespaceWhitespace{onKind(token.Namespace)})},
	{name: ruleNoUnneededImportAlias, priority: 1, build: plain(noUnneededImportAlias{onAll{token.Use, token.As}})},
	{name: ruleNoUnusedImports, priority: -10, build: plain(noUnusedImports{onKind(token.Use)})},
	{name: ruleOrderedImports, priority: -30, build: newOrderedImports},
	{name: ruleSingleImportPerStatement, priority: 1, build: newSingleImportPerStatement},
	{name: ruleSingleLineAfterImports, priority: -11, build: plain(singleLineAfterImports{onKind(token.Use)})},
}

var importKeywords = tokens.SetOf(tokens.FunctionImport, tokens.ConstImport)
