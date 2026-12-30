package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var phpdocRules = []definition{
	{name: ruleAlignMultilineComment, priority: 27, build: newAlignMultilineComment},
	{name: ruleGeneralPhpdocTagRename, priority: 11, build: newPhpdocTagRename},
	{name: ruleNoBlankLinesAfterPhpdoc, priority: -20, build: plain(noBlankLinesAfterPhpdoc{onDoc})},
	{name: ruleNoEmptyPhpdoc, priority: 3, build: plain(noEmptyPhpdoc{onDoc})},
	{name: ruleNoSuperfluousPhpdocTags, priority: 6, build: newNoSuperfluousPhpdocTags},
	{name: rulePhpdocAlign, priority: -42, build: newPhpdocAlign},
	{name: rulePhpdocAnnotationWithoutDot, priority: 17, build: plain(phpdocAnnotationWithoutDot{onDoc})},
	{name: rulePhpdocIndent, priority: 20, build: plain(phpdocIndent{onDoc})},
	{name: rulePhpdocInlineTagNormalizer, priority: 0, build: newPhpdocInlineTagNormalizer},
	{name: rulePhpdocNoAccess, priority: 10, build: plain(phpdocTagRemove{onDoc, taggedWith(tagAccess)})},
	{name: rulePhpdocNoAliasTag, priority: 11, build: newPhpdocNoAliasTag},
	{name: rulePhpdocNoPackage, priority: 10, build: plain(phpdocTagRemove{onDoc, taggedWith(tagPackage, tagSubpackage)})},
	{name: rulePhpdocNoUselessInheritdoc, priority: 6, build: plain(phpdocNoUselessInheritdoc{})},
	{name: rulePhpdocOrder, priority: -2, build: newPhpdocOrder},
	{name: rulePhpdocReturnSelfReference, priority: 10, build: newPhpdocReturnSelfReference},
	{name: rulePhpdocScalar, priority: 15, build: newPhpdocScalar},
	{name: rulePhpdocSeparation, priority: -3, build: newPhpdocSeparation},
	{name: rulePhpdocSingleLineVarSpacing, priority: -10, build: plain(phpdocSingleLineVarSpacing{onAny(tokens.Comments)})},
	{name: rulePhpdocSummary, priority: 0, build: plain(phpdocSummary{onDoc})},
	{name: rulePhpdocTagType, priority: 0, build: newPhpdocTagType},
	{name: rulePhpdocToComment, priority: 25, build: newPhpdocToComment},
	{name: rulePhpdocTrimConsecutiveBlankLineSeparation, priority: -41, build: plain(phpdocTrimBlankLines{onDoc})},
	{name: rulePhpdocTypes, priority: 16, build: newPhpdocTypes},
	{name: rulePhpdocTypesOrder, priority: 0, build: newPhpdocTypesOrder},
	{name: rulePhpdocVarAnnotationCorrectOrder, priority: 0, build: plain(phpdocVarOrder{onDoc})},
	{name: rulePhpdocVarWithoutName, priority: 0, build: plain(phpdocVarWithoutName{})},
}

var defaultTagGroups = [][]string{
	{tagAuthor, tagCopyright, tagLicense},
	{tagCategory, tagPackage, tagSubpackage},
	{docs.TagProperty, docs.TagPropertyRead, docs.TagPropertyWrite},
	{tagDeprecated, tagLink, tagSee, token.TextSince},
}
