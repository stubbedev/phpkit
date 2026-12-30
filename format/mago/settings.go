package mago

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/token"
)

// Settings are the settings of the formatter. The tag of a field is the name that a configuration has for it.
type Settings struct {
	PrintWidth                                             int                      `json:"print-width"`
	TabWidth                                               int                      `json:"tab-width"`
	UseTabs                                                bool                     `json:"use-tabs"`
	EndOfLine                                              EndOfLine                `json:"end-of-line"`
	SingleQuote                                            bool                     `json:"single-quote"`
	TrailingComma                                          bool                     `json:"trailing-comma"`
	TrailingCommaInArguments                               Optional                 `json:"trailing-comma-in-arguments"`
	RemoveTrailingCloseTag                                 bool                     `json:"remove-trailing-close-tag"`
	ControlBraceStyle                                      BraceStyle               `json:"control-brace-style"`
	FollowingClauseOnNewline                               bool                     `json:"following-clause-on-newline"`
	ClosureBraceStyle                                      BraceStyle               `json:"closure-brace-style"`
	FunctionBraceStyle                                     BraceStyle               `json:"function-brace-style"`
	MethodBraceStyle                                       BraceStyle               `json:"method-brace-style"`
	ClasslikeBraceStyle                                    BraceStyle               `json:"classlike-brace-style"`
	InlineEmptyControlBraces                               bool                     `json:"inline-empty-control-braces"`
	InlineEmptyClosureBraces                               bool                     `json:"inline-empty-closure-braces"`
	InlineEmptyFunctionBraces                              bool                     `json:"inline-empty-function-braces"`
	InlineEmptyMethodBraces                                bool                     `json:"inline-empty-method-braces"`
	InlineEmptyConstructorBraces                           bool                     `json:"inline-empty-constructor-braces"`
	InlineEmptyClasslikeBraces                             bool                     `json:"inline-empty-classlike-braces"`
	InlineEmptyAnonymousClassBraces                        bool                     `json:"inline-empty-anonymous-class-braces"`
	MethodChainBreakingStyle                               MethodChainBreakingStyle `json:"method-chain-breaking-style"`
	FirstMethodChainOnNewLine                              bool                     `json:"first-method-chain-on-new-line"`
	MethodChainSemicolonOnNextLine                         bool                     `json:"method-chain-semicolon-on-next-line"`
	PreserveBreakingMemberAccessChain                      bool                     `json:"preserve-breaking-member-access-chain"`
	PreserveBreakingMemberAccessChainFirstMethodOnSameLine bool                     `json:"preserve-breaking-member-access-chain-first-method-on-same-line"`
	PreserveBreakingArgumentList                           bool                     `json:"preserve-breaking-argument-list"`
	InlineSingleBreakingValueArgument                      bool                     `json:"inline-single-breaking-value-argument"`
	PreserveBreakingArrayLike                              bool                     `json:"preserve-breaking-array-like"`
	PreserveBreakingParameterList                          bool                     `json:"preserve-breaking-parameter-list"`
	PreserveBreakingAttributeList                          bool                     `json:"preserve-breaking-attribute-list"`
	PreserveBreakingConditionalExpression                  bool                     `json:"preserve-breaking-conditional-expression"`
	PreserveBreakingConditionExpression                    bool                     `json:"preserve-breaking-condition-expression"`
	PreserveBreakingBinaryExpression                       bool                     `json:"preserve-breaking-binary-expression"`
	PreserveBreakingPipeExpression                         bool                     `json:"preserve-breaking-pipe-expression"`
	BreakPromotedPropertiesList                            bool                     `json:"break-promoted-properties-list"`
	ParameterAttributeOnNewLine                            bool                     `json:"parameter-attribute-on-new-line"`
	LineBeforeBinaryOperator                               bool                     `json:"line-before-binary-operator"`
	IndentBinaryExpressionContinuation                     bool                     `json:"indent-binary-expression-continuation"`
	OmitRedundantArithmeticBinaryExpressionParentheses     bool                     `json:"omit-redundant-arithmetic-binary-expression-parentheses"`
	OmitRedundantBitwiseBinaryExpressionParentheses        bool                     `json:"omit-redundant-bitwise-binary-expression-parentheses"`
	PreserveRedundantLogicalBinaryExpressionParentheses    bool                     `json:"preserve-redundant-logical-binary-expression-parentheses"`
	AlwaysBreakNamedArgumentsList                          bool                     `json:"always-break-named-arguments-list"`
	AlwaysBreakAttributeNamedArgumentLists                 bool                     `json:"always-break-attribute-named-argument-lists"`
	AlignNamedArguments                                    bool                     `json:"align-named-arguments"`
	AlignParameters                                        bool                     `json:"align-parameters"`
	ArrayTableStyleAlignment                               bool                     `json:"array-table-style-alignment"`
	AlignAssignmentLike                                    bool                     `json:"align-assignment-like"`
	SortUses                                               SortUses                 `json:"sort-uses"`
	SortClassMethods                                       bool                     `json:"sort-class-methods"`
	SeparateUseTypes                                       bool                     `json:"separate-use-types"`
	ExpandUseGroups                                        bool                     `json:"expand-use-groups"`
	NullTypeHint                                           NullTypeHint             `json:"null-type-hint"`
	ParenthesesAroundNewInMemberAccess                     bool                     `json:"parentheses-around-new-in-member-access"`
	ParenthesesAroundAssignmentOperand                     bool                     `json:"parentheses-around-assignment-operand"`
	ParenthesesInNewExpression                             bool                     `json:"parentheses-in-new-expression"`
	ParenthesesInExitAndDie                                bool                     `json:"parentheses-in-exit-and-die"`
	ParenthesesInAttribute                                 bool                     `json:"parentheses-in-attribute"`
	SpaceBeforeArrowFunctionParameterListParenthesis       bool                     `json:"space-before-arrow-function-parameter-list-parenthesis"`
	SpaceBeforeClosureParameterListParenthesis             bool                     `json:"space-before-closure-parameter-list-parenthesis"`
	SpaceBeforeHookParameterListParenthesis                bool                     `json:"space-before-hook-parameter-list-parenthesis"`
	InlineAbstractPropertyHooks                            bool                     `json:"inline-abstract-property-hooks"`
	SpaceBeforeClosureUseClauseParenthesis                 bool                     `json:"space-before-closure-use-clause-parenthesis"`
	SpaceAfterCastUnaryPrefixOperators                     bool                     `json:"space-after-cast-unary-prefix-operators"`
	SpaceAfterReferenceUnaryPrefixOperator                 bool                     `json:"space-after-reference-unary-prefix-operator"`
	SpaceAfterErrorControlUnaryPrefixOperator              bool                     `json:"space-after-error-control-unary-prefix-operator"`
	SpaceAfterLogicalNotUnaryPrefixOperator                bool                     `json:"space-after-logical-not-unary-prefix-operator"`
	SpaceAfterBitwiseNotUnaryPrefixOperator                bool                     `json:"space-after-bitwise-not-unary-prefix-operator"`
	SpaceAfterIncrementUnaryPrefixOperator                 bool                     `json:"space-after-increment-unary-prefix-operator"`
	SpaceAfterDecrementUnaryPrefixOperator                 bool                     `json:"space-after-decrement-unary-prefix-operator"`
	SpaceAfterAdditiveUnaryPrefixOperator                  bool                     `json:"space-after-additive-unary-prefix-operator"`
	SpaceAroundConcatenationBinaryOperator                 bool                     `json:"space-around-concatenation-binary-operator"`
	SpaceAroundAssignmentInDeclare                         bool                     `json:"space-around-assignment-in-declare"`
	SpaceWithinGroupingParenthesis                         bool                     `json:"space-within-grouping-parenthesis"`
	EmptyLineAfterControlStructure                         bool                     `json:"empty-line-after-control-structure"`
	OpeningTagOnOwnLine                                    bool                     `json:"opening-tag-on-own-line"`
	EmptyLineAfterOpeningTag                               bool                     `json:"empty-line-after-opening-tag"`
	EmptyLineAfterDeclare                                  bool                     `json:"empty-line-after-declare"`
	CombineOpeningTagAndDeclare                            bool                     `json:"combine-opening-tag-and-declare"`
	EmptyLineAfterNamespace                                bool                     `json:"empty-line-after-namespace"`
	EmptyLineAfterUse                                      bool                     `json:"empty-line-after-use"`
	EmptyLineAfterSymbols                                  bool                     `json:"empty-line-after-symbols"`
	EmptyLineBetweenSameSymbols                            bool                     `json:"empty-line-between-same-symbols"`
	EmptyLineAfterClassLikeConstant                        bool                     `json:"empty-line-after-class-like-constant"`
	EmptyLineAfterClassLikeOpen                            bool                     `json:"empty-line-after-class-like-open"`
	EmptyLineBeforeClassLikeClose                          bool                     `json:"empty-line-before-class-like-close"`
	EmptyLineAfterEnumCase                                 bool                     `json:"empty-line-after-enum-case"`
	EmptyLineAfterTraitUse                                 bool                     `json:"empty-line-after-trait-use"`
	EmptyLineAfterProperty                                 bool                     `json:"empty-line-after-property"`
	EmptyLineAfterMethod                                   bool                     `json:"empty-line-after-method"`
	EmptyLineBeforeReturn                                  bool                     `json:"empty-line-before-return"`
	EmptyLineBeforeDanglingComments                        bool                     `json:"empty-line-before-dangling-comments"`
	SeparateClassLikeMembers                               bool                     `json:"separate-class-like-members"`
	AttributesOrder                                        SortOrder                `json:"attributes-order"`
	SeparateAttributes                                     bool                     `json:"separate-attributes"`
	SeparateTraitUse                                       bool                     `json:"separate-trait-use"`
	IndentHeredoc                                          bool                     `json:"indent-heredoc"`
	UppercaseLiteralKeyword                                bool                     `json:"uppercase-literal-keyword"`
}

// DefaultSettings gives the settings of a project that sets none.
func DefaultSettings() Settings {
	return Settings{
		PrintWidth:                                 120,
		TabWidth:                                   4,
		EndOfLine:                                  EndOfLineAuto,
		SingleQuote:                                true,
		TrailingComma:                              true,
		RemoveTrailingCloseTag:                     true,
		ControlBraceStyle:                          BraceSameLine,
		ClosureBraceStyle:                          BraceSameLine,
		FunctionBraceStyle:                         BraceNextLine,
		MethodBraceStyle:                           BraceNextLine,
		ClasslikeBraceStyle:                        BraceAlwaysNextLine,
		InlineEmptyClosureBraces:                   true,
		InlineEmptyFunctionBraces:                  true,
		InlineEmptyMethodBraces:                    true,
		InlineEmptyConstructorBraces:               true,
		InlineEmptyClasslikeBraces:                 true,
		InlineEmptyAnonymousClassBraces:            true,
		MethodChainBreakingStyle:                   ChainNextLine,
		FirstMethodChainOnNewLine:                  true,
		PreserveBreakingArrayLike:                  true,
		BreakPromotedPropertiesList:                true,
		ParameterAttributeOnNewLine:                true,
		LineBeforeBinaryOperator:                   true,
		ArrayTableStyleAlignment:                   true,
		SortUses:                                   SortUses{SortAlphanumericAscending},
		SeparateUseTypes:                           true,
		ExpandUseGroups:                            true,
		NullTypeHint:                               NullQuestion,
		ParenthesesAroundAssignmentOperand:         true,
		ParenthesesInNewExpression:                 true,
		ParenthesesInExitAndDie:                    true,
		SpaceBeforeClosureParameterListParenthesis: true,
		InlineAbstractPropertyHooks:                true,
		SpaceBeforeClosureUseClauseParenthesis:     true,
		SpaceAfterCastUnaryPrefixOperators:         true,
		SpaceAroundConcatenationBinaryOperator:     true,
		OpeningTagOnOwnLine:                        true,
		EmptyLineAfterOpeningTag:                   true,
		EmptyLineAfterDeclare:                      true,
		EmptyLineAfterNamespace:                    true,
		EmptyLineAfterUse:                          true,
		EmptyLineAfterSymbols:                      true,
		EmptyLineBetweenSameSymbols:                true,
		EmptyLineAfterMethod:                       true,
		EmptyLineBeforeDanglingComments:            true,
		SeparateClassLikeMembers:                   true,
		SeparateTraitUse:                           true,
		IndentHeredoc:                              true,
	}
}

// Printer gives the settings that the printer of documents goes by.
func (s Settings) Printer() layout.Settings {
	return layout.Settings{
		PrintWidth: s.PrintWidth,
		TabWidth:   s.TabWidth,
		UseTabs:    s.UseTabs,
		Newline:    s.EndOfLine.Newline(),
	}
}

const (
	newlineCr = "\r"

	namesEndOfLineAuto              = "auto Auto"
	namesEndOfLineLf                = "lf Lf"
	namesEndOfLineCrlf              = "crlf Crlf"
	namesEndOfLineCr                = "cr Cr"
	namesSameLine                   = "same_line SameLine same-line"
	namesNextLine                   = "next_line NextLine next-line"
	namesBraceAlwaysNextLine        = "always_next_line AlwaysNextLine always-next-line"
	namesNullPipe                   = "null_pipe NullPipe pipe long |"
	namesNullPipeLast               = "null_pipe_last NullPipeLast pipe_last long_last"
	namesNullQuestion               = "question Question short ?"
	namesSortPreserve               = "preserve as-is none keep"
	namesSortAlphanumericAscending  = "alphanumeric-ascending alpha-ascending ascending"
	namesSortAlphanumericDescending = "alphanumeric-descending alpha-descending descending"
	namesSortLengthAscending        = "length-ascending"
	namesSortLengthDescending       = "length-descending"
)

var (
	endOfLineNames                = names{namesEndOfLineAuto, namesEndOfLineLf, namesEndOfLineCrlf, namesEndOfLineCr}
	braceStyleNames               = names{namesSameLine, namesNextLine, namesBraceAlwaysNextLine}
	methodChainBreakingStyleNames = names{namesSameLine, namesNextLine}
	nullTypeHintNames             = names{namesNullPipe, namesNullPipeLast, namesNullQuestion}
	sortOrderNames                = names{namesSortPreserve, namesSortAlphanumericAscending, namesSortAlphanumericDescending, namesSortLengthAscending, namesSortLengthDescending}
)

// EndOfLine is the line ending that is written.
type EndOfLine uint8

const (
	EndOfLineAuto EndOfLine = iota
	EndOfLineLf
	EndOfLineCrlf
	EndOfLineCr
)

func (v EndOfLine) String() string { return endOfLineNames.name(uint8(v)) }

func (v EndOfLine) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *EndOfLine) UnmarshalText(text []byte) error {
	value, err := endOfLineNames.read(string(text))
	*v = EndOfLine(value)
	return err
}

// Newline gives the text of a line ending, which is that of Unix for EndOfLineAuto.
func (v EndOfLine) Newline() string {
	switch v {
	case EndOfLineCrlf:
		return token.TextCRLF
	case EndOfLineCr:
		return newlineCr
	default:
		return token.TextNewline
	}
}

// BraceStyle tells on which line an opening brace goes.
type BraceStyle uint8

const (
	BraceSameLine BraceStyle = iota
	BraceNextLine
	BraceAlwaysNextLine
)

func (v BraceStyle) String() string { return braceStyleNames.name(uint8(v)) }

func (v BraceStyle) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *BraceStyle) UnmarshalText(text []byte) error {
	value, err := braceStyleNames.read(string(text))
	*v = BraceStyle(value)
	return err
}

// MethodChainBreakingStyle tells on which line the first call of a broken chain goes.
type MethodChainBreakingStyle uint8

const (
	ChainSameLine MethodChainBreakingStyle = iota
	ChainNextLine
)

func (v MethodChainBreakingStyle) String() string {
	return methodChainBreakingStyleNames.name(uint8(v))
}

func (v MethodChainBreakingStyle) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *MethodChainBreakingStyle) UnmarshalText(text []byte) error {
	value, err := methodChainBreakingStyleNames.read(string(text))
	*v = MethodChainBreakingStyle(value)
	return err
}

// NullTypeHint tells how a type that can be null is written.
type NullTypeHint uint8

const (
	NullPipe NullTypeHint = iota
	NullPipeLast
	NullQuestion
)

func (v NullTypeHint) String() string { return nullTypeHintNames.name(uint8(v)) }

func (v NullTypeHint) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *NullTypeHint) UnmarshalText(text []byte) error {
	value, err := nullTypeHintNames.read(string(text))
	*v = NullTypeHint(value)
	return err
}

// SortOrder is the order that names are put in.
type SortOrder uint8

const (
	SortPreserve SortOrder = iota
	SortAlphanumericAscending
	SortAlphanumericDescending
	SortLengthAscending
	SortLengthDescending
)

func (v SortOrder) String() string { return sortOrderNames.name(uint8(v)) }

func (v SortOrder) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *SortOrder) UnmarshalText(text []byte) error {
	value, err := sortOrderNames.read(string(text))
	*v = SortOrder(value)
	return err
}

// SortUses is the order of imports, for which a configuration can also have true or false.
type SortUses struct{ SortOrder }

func (s *SortUses) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	if d.PeekKind() == jsontext.KindString {
		return json.UnmarshalDecode(d, &s.SortOrder)
	}
	var sorted bool
	err := json.UnmarshalDecode(d, &sorted)
	s.SortOrder = SortPreserve
	if sorted {
		s.SortOrder = SortAlphanumericAscending
	}
	return err
}

// Optional is a setting that can be left out, so that another one decides.
type Optional uint8

const (
	NotSet Optional = iota
	No
	Yes
)

// Or gives the value, or another one when it is not set.
func (o Optional) Or(other bool) bool {
	if o == NotSet {
		return other
	}
	return o == Yes
}

func (o Optional) MarshalJSONTo(e *jsontext.Encoder) error {
	if o == NotSet {
		return e.WriteToken(jsontext.Null)
	}
	return e.WriteToken(jsontext.Bool(o == Yes))
}

func (o *Optional) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	var set bool
	err := json.UnmarshalDecode(d, &set)
	*o = No
	if set {
		*o = Yes
	}
	return err
}
