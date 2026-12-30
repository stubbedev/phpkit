// Package tree has the syntax of a file in the shape in which mago 1.74.0 has it: a node for each part
// of the grammar, each with its own keywords, brackets and commas, and with the parentheses around
// expressions. The names of the kinds are those of mago, whose licence is in LICENSE.mago of the
// package mago.
package tree

// Kind is what a node is.
type Kind uint8

const (
	// Token is an operator or a punctuation of the node that it is in, and Keyword a word of it.
	Token Kind = iota
	Keyword
	Program

	Inline
	InlineShebang
	OpeningTag
	ClosingTag
	Terminator
	Modifier

	AttributeList
	Attribute

	LocalIdentifier
	QualifiedIdentifier
	FullyQualifiedIdentifier

	DirectVariable
	IndirectVariable
	NestedVariable

	LiteralString
	LiteralInteger
	LiteralFloat
	LiteralTrue
	LiteralFalse
	LiteralNull
	MagicConstant

	InterpolatedString
	DocumentString
	ShellExecuteString
	LiteralStringPart
	BracedExpressionStringPart

	StaticExpression
	SelfExpression
	ParentExpression
	ConstantAccess
	Parenthesized
	Binary
	BinaryOperator
	UnaryPrefix
	UnaryPrefixOperator
	UnaryPostfix
	UnaryPostfixOperator
	Assignment
	AssignmentOperator
	Conditional
	Pipe
	Clone
	Instantiation
	Throw
	YieldValue
	YieldPair
	YieldFrom

	Array
	LegacyArray
	List
	KeyValueArrayElement
	ValueArrayElement
	VariadicArrayElement
	MissingArrayElement
	ArrayAccess
	ArrayAppend

	PropertyAccess
	NullSafePropertyAccess
	StaticPropertyAccess
	ClassConstantAccess
	ClassLikeMemberExpressionSelector

	FunctionCall
	MethodCall
	NullSafeMethodCall
	StaticMethodCall
	FunctionPartialApplication
	MethodPartialApplication
	StaticMethodPartialApplication
	ArgumentList
	PartialArgumentList
	PositionalArgument
	NamedArgument
	PlaceholderArgument
	NamedPlaceholderArgument
	VariadicPlaceholderArgument

	IssetConstruct
	EmptyConstruct
	EvalConstruct
	IncludeConstruct
	IncludeOnceConstruct
	RequireConstruct
	RequireOnceConstruct
	PrintConstruct
	ExitConstruct
	DieConstruct

	Match
	MatchExpressionArm
	MatchDefaultArm

	Closure
	ClosureUseClause
	ClosureUseClauseVariable
	ArrowFunction
	Function
	FunctionLikeParameterList
	FunctionLikeParameter
	FunctionLikeParameterDefaultValue
	FunctionLikeReturnTypeHint

	NullableHint
	ParenthesizedHint
	UnionHint
	IntersectionHint
	HintNull
	HintTrue
	HintFalse
	HintArray
	HintCallable
	HintStatic
	HintSelf
	HintParent
	HintVoid
	HintNever
	HintFloat
	HintBool
	HintInt
	HintString
	HintObject
	HintMixed
	HintIterable

	Class
	AnonymousClass
	Interface
	Trait
	Enum
	EnumBackingTypeHint
	Extends
	Implements
	ClassLikeConstant
	ClassLikeConstantItem
	EnumCase
	EnumCaseUnitItem
	EnumCaseBackedItem
	Method
	MethodAbstractBody
	PlainProperty
	HookedProperty
	PropertyAbstractItem
	PropertyConcreteItem
	PropertyHookList
	PropertyHook
	PropertyHookAbstractBody
	PropertyHookConcreteExpressionBody
	TraitUse
	TraitUseAbstractSpecification
	TraitUseConcreteSpecification
	TraitUsePrecedenceAdaptation
	TraitUseAliasAdaptation
	TraitUseAbsoluteMethodReference

	ExpressionStatement
	Noop
	Block
	EchoTag
	Echo
	Return
	Break
	Continue
	Goto
	Label
	Global
	Unset
	HaltCompiler
	Static
	StaticAbstractItem
	StaticConcreteItem
	Constant
	ConstantItem
	Declare
	DeclareItem
	DeclareColonDelimitedBody
	Namespace
	NamespaceImplicitBody
	Use
	UseItemSequence
	TypedUseItemSequence
	TypedUseItemList
	MixedUseItemList
	MaybeTypedUseItem
	UseType
	UseItem
	UseItemAlias

	If
	IfStatementBody
	IfStatementBodyElseIfClause
	IfStatementBodyElseClause
	IfColonDelimitedBody
	IfColonDelimitedBodyElseIfClause
	IfColonDelimitedBodyElseClause
	Switch
	SwitchBraceDelimitedBody
	SwitchColonDelimitedBody
	SwitchExpressionCase
	SwitchDefaultCase
	SwitchCaseSeparator
	While
	WhileColonDelimitedBody
	DoWhile
	For
	ForColonDelimitedBody
	Foreach
	ForeachValueTarget
	ForeachKeyValueTarget
	ForeachColonDelimitedBody
	Try
	TryCatchClause
	TryFinallyClause

	// Statement and the kinds after it are the enums of mago around other nodes. No node of a tree has
	// one: they are for a printer that keeps track of what it is in.
	Statement
	Expression
	Identifier
	Variable
	Literal
	CompositeString
	StringPart
	Access
	Call
	PartialApplication
	Construct
	Yield
	Hint
	Argument
	PartialArgument
	ArrayElement
	MatchArm
	ClassLikeMember
	ClassLikeMemberSelector
	ClassLikeConstantSelector
	Property
	PropertyItem
	PropertyHookBody
	PropertyHookConcreteBody
	EnumCaseItem
	MethodBody
	TraitUseAdaptation
	TraitUseMethodReference
	TraitUseSpecification
	StaticItem
	IfBody
	SwitchBody
	SwitchCase
	WhileBody
	ForBody
	ForeachBody
	ForeachTarget
	DeclareBody
	NamespaceBody
	UseItems

	numKinds
)

type group uint16

const (
	groupStatement group = 1 << iota
	groupExpression
	groupIdentifier
	groupVariable
	groupLiteral
	groupCompositeString
	groupAccess
	groupCall
	groupPartialApplication
	groupConstruct
	groupYield
	groupHint
)

var groups = func() (of [numKinds]group) {
	join := func(g group, kinds ...Kind) {
		for _, k := range kinds {
			of[k] |= g
		}
	}
	join(groupStatement, Inline, InlineShebang, OpeningTag, ClosingTag, Namespace, Use, Class, Interface, Trait,
		Enum, Block, Constant, Function, Declare, Goto, Label, Try, Foreach, For, While, DoWhile, Continue, Break,
		Switch, If, Return, ExpressionStatement, EchoTag, Echo, Global, Static, HaltCompiler, Unset, Noop)
	join(groupIdentifier|groupExpression|groupHint, LocalIdentifier, QualifiedIdentifier, FullyQualifiedIdentifier)
	join(groupVariable|groupExpression, DirectVariable, IndirectVariable, NestedVariable)
	join(groupLiteral|groupExpression, LiteralString, LiteralInteger, LiteralFloat, LiteralTrue, LiteralFalse,
		LiteralNull)
	join(groupCompositeString|groupExpression, InterpolatedString, DocumentString, ShellExecuteString)
	join(groupAccess|groupExpression, PropertyAccess, NullSafePropertyAccess, StaticPropertyAccess,
		ClassConstantAccess)
	join(groupCall|groupExpression, FunctionCall, MethodCall, NullSafeMethodCall, StaticMethodCall)
	join(groupPartialApplication|groupExpression, FunctionPartialApplication, MethodPartialApplication,
		StaticMethodPartialApplication)
	join(groupConstruct|groupExpression, IssetConstruct, EmptyConstruct, EvalConstruct, IncludeConstruct,
		IncludeOnceConstruct, RequireConstruct, RequireOnceConstruct, PrintConstruct, ExitConstruct, DieConstruct)
	join(groupYield|groupExpression, YieldValue, YieldPair, YieldFrom)
	join(groupExpression, StaticExpression, SelfExpression, ParentExpression, ConstantAccess, Parenthesized,
		MagicConstant, Binary, UnaryPrefix, UnaryPostfix, Assignment, Conditional, Pipe, Clone, Instantiation,
		Throw, Array, LegacyArray, List, ArrayAccess, ArrayAppend, Match, Closure, ArrowFunction, AnonymousClass)
	for k := NullableHint; k <= HintIterable; k++ {
		join(groupHint, k)
	}
	return of
}()

func (k Kind) in(g group) bool { return groups[k]&g != 0 }

func IsStatement(k Kind) bool { return k.in(groupStatement) }

// IsExpression holds for identifiers too, as they are one where they name what is called or whose
// member is read. In other places their role tells that they are a name.
func IsExpression(k Kind) bool { return k.in(groupExpression) }

func IsIdentifier(k Kind) bool { return k.in(groupIdentifier) }

func IsVariable(k Kind) bool { return k.in(groupVariable) }

func IsLiteral(k Kind) bool { return k.in(groupLiteral) }

func IsCompositeString(k Kind) bool { return k.in(groupCompositeString) }

func IsAccess(k Kind) bool { return k.in(groupAccess) }

func IsCall(k Kind) bool { return k.in(groupCall) }

func IsPartialApplication(k Kind) bool { return k.in(groupPartialApplication) }

func IsConstruct(k Kind) bool { return k.in(groupConstruct) }

func IsYield(k Kind) bool { return k.in(groupYield) }

// IsHint holds for identifiers too: a class is one where a type is written.
func IsHint(k Kind) bool { return k.in(groupHint) }

// Role is what a node is to the one that it is in: the field of mago's struct that has it.
type Role uint8

const (
	NoRole Role = iota
	// RoleKeyword is the word that a node starts with, and RoleEnd one such as endif.
	RoleKeyword
	RoleEnd
	// RoleOtherKeyword is the while of a do, the class after a new and an insteadof.
	RoleOtherKeyword
	RoleStatic
	RoleVar
	RoleFrom
	RoleAs
	RoleOpen
	RoleClose
	// RoleBodyOpen and RoleBodyClose are the braces of a match, after the parentheses.
	RoleBodyOpen
	RoleBodyClose
	RoleComma
	RoleColon
	RoleDoubleColon
	RoleArrow
	RoleEquals
	RoleQuestion
	RoleByRef
	RoleVariadic
	// RoleSeparator is a semicolon in the head of a for, what follows the head of a case, the last
	// separator of the namespace of a group and the line end within a pair of tags.
	RoleSeparator
	RoleTerminator
	// RoleLeadingTerminator is a terminator before the first case of a switch.
	RoleLeadingTerminator
	RolePrefix
	RoleAttribute
	RoleModifier
	RoleName
	RoleAlias
	RoleNamespace
	RoleType
	RoleHint
	RoleReturnHint
	RoleKey
	RoleValue
	RoleDefault
	RoleIndex
	// RoleObject is what a member is read from, what is cloned, and what an index is applied to.
	RoleObject
	RoleClass
	RoleFunction
	RoleSelector
	RoleArguments
	RoleArgument
	RoleElement
	RoleLeft
	RoleOperator
	RoleRight
	RoleOperand
	RoleCondition
	RoleThen
	RoleElse
	RoleElseIf
	RoleExpression
	RolePart
	RoleVariable
	RoleParameter
	RoleParameters
	RoleUseClause
	RoleStatement
	RoleBody
	RoleBlock
	RoleCatch
	RoleFinally
	RoleItem
	RoleExtends
	RoleImplements
	RoleMember
	RoleHooks
	RoleHook
	RoleArm
	RoleCase
	RoleTarget
	RoleLabel
	RoleLevel
	RoleTrait
	RoleSpecification
	RoleAdaptation
	RoleReference
	RoleInitialization
	RoleIncrement
)
