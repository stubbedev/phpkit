package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var controlRules = []definition{
	{name: ruleBraces, priority: 35, build: newBraces},
	{name: ruleControlStructureBraces, priority: 1, build: plain(controlStructureBraces{})},
	{name: ruleControlStructureContinuationPosition, priority: 0, build: newControlStructureContinuationPosition},
	{name: ruleEmptyLoopBody, priority: 39, build: newEmptyLoopBody},
	{name: ruleEmptyLoopCondition, priority: 1, build: newEmptyLoopCondition},
	{name: ruleInclude, priority: 0, build: plain(include{onAny(inclusions)})},
	{name: ruleListSyntax, priority: 2, build: newListSyntax},
	{name: ruleNoAlternativeSyntax, priority: 42, build: newNoAlternativeSyntax},
	{name: ruleNoBreakComment, priority: 0, build: newNoBreakComment},
	{name: ruleNoEmptyComment, priority: 2, build: plain(noEmptyComment{onKind(token.Comment)})},
	{name: ruleNoTrailingWhitespaceInComment, priority: 0, build: plain(noTrailingWhitespaceInComment{onAny(tokens.Comments)})},
	{name: ruleNoUnneededBraces, priority: 40, build: newNoUnneededBraces},
	{name: ruleNoUnneededControlParentheses, priority: 30, build: newNoUnneededControlParentheses},
	{name: ruleNoUselessElse, priority: 39, build: plain(noUselessElse{onKind(token.Else)})},
	{name: ruleNoUselessReturn, priority: -18, build: plain(noUselessReturn{onAll{token.Function, token.Return}})},
	{name: ruleSingleLineCommentSpacing, priority: 1, build: plain(singleLineCommentSpacing{onKind(token.Comment)})},
	{name: ruleSingleLineCommentStyle, priority: -31, build: newSingleLineCommentStyle},
	{name: ruleSwitchCaseSemicolonToColon, priority: 0, build: plain(switchCaseSemicolonToColon{onKind(token.Switch)})},
	{name: ruleSwitchCaseSpace, priority: 0, build: plain(switchCaseSpace{onKind(token.Switch)})},
	{name: ruleSwitchContinueToBreak, priority: 0, build: plain(switchContinueToBreak{})},
	{name: ruleTrailingCommaInMultiline, priority: 0, build: newTrailingCommaInMultiline},
	{name: ruleYodaStyle, priority: 0, build: newYodaStyle},
}
