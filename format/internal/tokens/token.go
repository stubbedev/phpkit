// Package tokens is the list of tokens that the rules of PHP CS Fixer change, with the kinds that it
// tells apart beyond those of PHP. It follows its Tokens, Transformers and analyzers, so that a rule
// written on it gives the same text.
package tokens

import (
	"math"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// The kinds that PHP has no token for. What closes a block has a kind of its own when what opens it does.
const (
	ArrayBracketOpen token.Kind = token.NumKinds + 1 + iota
	ArrayBracketClose
	ArrayTypeHint
	NewOpen
	NewClose
	ClassConstant
	ConstImport
	CurlyClose
	DestructuringOpen
	DestructuringClose
	DollarCurlyClose
	DynamicPropOpen
	DynamicPropClose
	DynamicVarOpen
	DynamicVarClose
	FunctionImport
	GroupImportOpen
	GroupImportClose
	NamespaceOperator
	NullableType
	ReturnRef
	TypeAlternation
	TypeColon
	UseLambda
	UseTrait
	PromotedPublic
	PromotedProtected
	PromotedPrivate
	AttributeClose
	NamedArgumentName
	NamedArgumentColon
	FirstClassCallable
	TypeIntersection
	TypeParenOpen
	TypeParenClose
	DynamicConstOpen
	DynamicConstClose
	HookOpen
	HookClose

	numKinds
)

var _ [math.MaxUint8 - int(numKinds)]struct{}

// Blanks is what PHP takes for white space around text.
const Blanks = " \t\n\r\x00\x0B"

// Token is a token and its text. The zero value is a place that a rule has cleared.
type Token struct {
	Kind token.Kind
	Text string
}

// Of gives the token of a kind that is always written alike.
func Of(kind token.Kind) Token {
	return Token{Kind: kind, Text: kind.Text()}
}

func Space(text string) Token {
	return Token{Kind: token.Whitespace, Text: text}
}

func Name(text string) Token {
	return Token{Kind: token.Identifier, Text: text}
}

// WithText gives a token of the same kind with other text.
func (t Token) WithText(text string) Token {
	return Token{Kind: t.Kind, Text: text}
}

func (t Token) WithKind(kind token.Kind) Token {
	return Token{Kind: kind, Text: t.Text}
}

func (t Token) IsEmpty() bool {
	return t.Kind == token.Invalid
}

func (t Token) Is(kind token.Kind) bool {
	return t.Kind == kind
}

func (t Token) In(kinds Set) bool {
	return kinds.Has(t.Kind)
}

// IsWord tells whether the token is of the kind and has the text in any case.
func (t Token) IsWord(kind token.Kind, text string) bool {
	return t.Kind == kind && token.EqualFoldASCII(t.Text, text)
}

// IsWhitespace tells whether the token is white space or cleared.
func (t Token) IsWhitespace() bool {
	return t.Kind == token.Whitespace || t.Kind == token.Invalid
}

// IsWhitespaceOf tells whether the token is white space with none but the characters given.
func (t Token) IsWhitespaceOf(characters string) bool {
	return t.IsWhitespace() && strings.Trim(t.Text, characters) == token.TextNone
}

func (t Token) IsComment() bool {
	return t.Kind == token.Comment || t.Kind == token.DocComment
}

// IsAmpersand tells whether the token is an & that is neither part of a type nor of a function that
// returns by reference.
func (t Token) IsAmpersand() bool {
	return t.In(Ampersands)
}

func (t Token) IsClassy() bool {
	return t.In(Classy)
}

func (t Token) IsObjectOperator() bool {
	return t.In(ObjectOperators)
}

// HasNewline tells whether the text goes over a line.
func (t Token) HasNewline() bool {
	return strings.IndexByte(t.Text, token.CharNewline) >= 0
}

// Set is a set of kinds.
type Set [(math.MaxUint8 + 1) / wordBits]uint64

const wordBits = 64

func SetOf(kinds ...token.Kind) Set {
	var s Set
	for _, k := range kinds {
		s[k/wordBits] |= 1 << (k % wordBits)
	}
	return s
}

func (s Set) Has(k token.Kind) bool {
	return s[k/wordBits]&(1<<(k%wordBits)) != 0
}

// With gives the set with more kinds.
func (s Set) With(kinds ...token.Kind) Set {
	return s.Or(SetOf(kinds...))
}

func (s Set) Or(o Set) Set {
	for i := range s {
		s[i] |= o[i]
	}
	return s
}

func (s Set) Without(kinds ...token.Kind) Set {
	for i, w := range SetOf(kinds...) {
		s[i] &^= w
	}
	return s
}

var (
	Ampersands = SetOf(token.Ampersand, token.AmpersandFollowedByVarOrVararg, token.AmpersandNotFollowedByVarOrVararg)
	Classy     = SetOf(token.Class, token.Trait, token.Interface, token.Enum)
	Comments   = SetOf(token.Comment, token.DocComment)
	Casts      = SetOf(token.ArrayCast, token.BoolCast, token.FloatCast, token.IntCast, token.ObjectCast,
		token.StringCast, token.UnsetCast, token.VoidCast)
	ObjectOperators = SetOf(token.ObjectOperator, token.NullsafeObjectOperator)
	MagicConstants  = SetOf(token.ClassConst, token.DirConst, token.FileConst, token.FunctionConst, token.LineConst,
		token.MethodConst, token.NamespaceConst, token.TraitConst)
	Promotions = SetOf(PromotedPublic, PromotedProtected, PromotedPrivate)
	SetScopes  = SetOf(token.PublicSet, token.ProtectedSet, token.PrivateSet)
	// Keywords are the kinds that PHP CS Fixer takes for keywords.
	Keywords = SetOf(token.Abstract, token.Array, token.As, token.Break, token.Callable, token.Case, token.Catch,
		token.Class, token.Clone, token.Const, token.Continue, token.Declare, token.Default, token.Do, token.Echo,
		token.Else, token.ElseIf, token.Empty, token.EndDeclare, token.EndFor, token.EndForeach, token.EndIf,
		token.EndSwitch, token.EndWhile, token.Eval, token.Exit, token.Extends, token.Final, token.Finally, token.Fn,
		token.For, token.Foreach, token.Function, token.Global, token.Goto, token.HaltCompiler, token.If,
		token.Implements, token.Include, token.IncludeOnce, token.InstanceOf, token.InsteadOf, token.Interface,
		token.Isset, token.List, token.And, token.Or, token.Xor, token.Namespace, token.New, token.Print,
		token.Private, token.Protected, token.Public, token.Require, token.RequireOnce, token.Return, token.Static,
		token.Switch, token.Throw, token.Trait, token.Try, token.Unset, token.Use, token.Var, token.While,
		token.Yield, token.YieldFrom, ArrayTypeHint, ClassConstant, ConstImport, PromotedPrivate, PromotedProtected,
		PromotedPublic, FunctionImport, NamespaceOperator, UseLambda, UseTrait, token.Enum, token.Match,
		token.PrivateSet, token.ProtectedSet, token.PublicSet, token.Readonly)
)
