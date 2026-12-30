package mago

import "strings"

const (
	namesPresetDefault = "default per-cs percs"
	namesPresetPsr12   = "psr-12 psr12"
	namesPresetPint    = "pint laravel-pint laravel_pint laravel"
	namesPresetTempest = "tempest tempest-php tempest_php"
	namesPresetHack    = "hack hackfmt hhvm"
	namesPresetDrupal  = "drupal"
)

var presetNames = names{namesPresetDefault, namesPresetPsr12, namesPresetPint, namesPresetTempest, namesPresetHack, namesPresetDrupal}

// Preset is a set of settings that a configuration can start from.
type Preset uint8

const (
	PresetDefault Preset = iota
	PresetPsr12
	PresetPint
	PresetTempest
	PresetHack
	PresetDrupal
)

func (p Preset) String() string { return presetNames.name(uint8(p)) }

func (p Preset) MarshalText() ([]byte, error) { return []byte(p.String()), nil }

func (p *Preset) UnmarshalText(text []byte) error {
	value, err := presetNames.read(strings.ToLower(string(text)))
	*p = Preset(value)
	return err
}

// Settings gives the settings of the preset.
func (p Preset) Settings() Settings {
	s := DefaultSettings()
	switch p {
	case PresetDefault:
	case PresetPsr12:
		s.EndOfLine = EndOfLineLf
		s.TrailingComma = false
		s.InlineEmptyFunctionBraces = false
		s.InlineEmptyMethodBraces = false
		s.InlineEmptyConstructorBraces = false
		s.InlineEmptyClasslikeBraces = false
		s.PreserveBreakingParameterList = true
		s.SortUses = SortUses{SortPreserve}
		s.ExpandUseGroups = false
		s.SpaceWithinGroupingParenthesis = true
	case PresetPint:
		s.EndOfLine = EndOfLineLf
		s.InlineEmptyControlBraces = true
		s.FirstMethodChainOnNewLine = false
		s.PreserveBreakingMemberAccessChain = true
		s.PreserveBreakingArgumentList = true
		s.PreserveBreakingParameterList = true
		s.PreserveBreakingAttributeList = true
		s.PreserveBreakingConditionalExpression = true
		s.PreserveBreakingConditionExpression = true
		s.ParenthesesInNewExpression = false
		s.SpaceBeforeArrowFunctionParameterListParenthesis = true
		s.SpaceAfterLogicalNotUnaryPrefixOperator = true
		s.SpaceAroundConcatenationBinaryOperator = false
		s.EmptyLineBeforeReturn = true
		s.SeparateTraitUse = false
	case PresetTempest:
		s.PrintWidth = 180
		s.InlineEmptyFunctionBraces = false
		s.InlineEmptyMethodBraces = false
		s.PreserveBreakingMemberAccessChain = true
		s.PreserveBreakingArgumentList = true
		s.InlineSingleBreakingValueArgument = true
		s.PreserveBreakingParameterList = true
		s.PreserveBreakingAttributeList = true
		s.PreserveBreakingConditionalExpression = true
		s.PreserveBreakingConditionExpression = true
		s.SpaceBeforeArrowFunctionParameterListParenthesis = true
		s.SpaceAfterLogicalNotUnaryPrefixOperator = true
		s.OpeningTagOnOwnLine = false
		s.EmptyLineAfterOpeningTag = false
		s.SeparateTraitUse = false
		s.IndentHeredoc = false
	case PresetHack:
		s.PrintWidth = 80
		s.TabWidth = 2
		s.EndOfLine = EndOfLineLf
		s.FunctionBraceStyle = BraceSameLine
		s.MethodBraceStyle = BraceSameLine
		s.ClasslikeBraceStyle = BraceSameLine
		s.InlineEmptyControlBraces = true
		s.FirstMethodChainOnNewLine = false
		s.PreserveBreakingArrayLike = false
		s.AlwaysBreakNamedArgumentsList = true
		s.AlwaysBreakAttributeNamedArgumentLists = true
		s.ParenthesesAroundNewInMemberAccess = true
		s.SpaceBeforeArrowFunctionParameterListParenthesis = true
		s.OpeningTagOnOwnLine = false
		s.EmptyLineAfterOpeningTag = false
		s.EmptyLineBeforeReturn = true
		s.SeparateTraitUse = false
		s.IndentHeredoc = false
	case PresetDrupal:
		s.TabWidth = 2
		s.EndOfLine = EndOfLineLf
		s.FollowingClauseOnNewline = true
		s.FunctionBraceStyle = BraceSameLine
		s.MethodBraceStyle = BraceSameLine
		s.ClasslikeBraceStyle = BraceSameLine
		s.InlineEmptyFunctionBraces = false
		s.InlineEmptyMethodBraces = false
		s.PreserveBreakingMemberAccessChain = true
		s.PreserveBreakingArgumentList = true
		s.InlineSingleBreakingValueArgument = true
		s.PreserveBreakingParameterList = true
		s.PreserveBreakingAttributeList = true
		s.PreserveBreakingConditionalExpression = true
		s.PreserveBreakingConditionExpression = true
		s.PreserveRedundantLogicalBinaryExpressionParentheses = true
		s.ArrayTableStyleAlignment = false
		s.SpaceBeforeArrowFunctionParameterListParenthesis = true
		s.EmptyLineAfterClassLikeOpen = true
		s.EmptyLineBeforeClassLikeClose = true
		s.SeparateTraitUse = false
		s.UppercaseLiteralKeyword = true
	}
	return s
}
