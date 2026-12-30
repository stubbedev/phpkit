package syntax

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// form is what a lexeme of Twig is.
type form uint8

const (
	formEnd form = iota
	formName
	formInteger
	formFloat
	formString
	// formTemplate is the quote that begins a string with expressions in it.
	formTemplate
	formInvalid

	formSpaceship
	formSame
	formNotSame
	formSpread
	formEqual
	formNotEqual
	formLessOrEqual
	formGreaterOrEqual
	formArrow
	formCoalesce
	formPower
	formElvis
	formSafeDot
	formRange
	formFloor
	formLeftParen
	formRightParen
	formLeftBracket
	formRightBracket
	formLeftBrace
	formRightBrace
	formDot
	formComma
	formColon
	formQuestion
	formFilter
	formConcat
	formAssign
	formPlus
	formMinus
	formTimes
	formDivide
	formModulo
	formLess
	formGreater
	numForms

	firstMark = formSpaceship
)

// The precedences are those of Twig 3.
const (
	bindsLowest   = 0
	bindsElvis    = 5
	bindsOr       = 10
	bindsXor      = 12
	bindsAnd      = 15
	bindsBitOr    = 16
	bindsBitXor   = 17
	bindsBitAnd   = 18
	bindsCompare  = 20
	bindsRange    = 25
	bindsSum      = 30
	bindsConcat   = 40
	bindsNot      = 50
	bindsProduct  = 60
	bindsTest     = 100
	bindsPower    = 200
	bindsCoalesce = 300
	bindsSign     = 500
)

const (
	textElvis   = "?:"
	textSafeDot = "?."
	textRange   = ".."
	textFloor   = "//"

	wordOr         = "or"
	wordXor        = "xor"
	wordAnd        = "and"
	wordBitOr      = "b-or"
	wordBitXor     = "b-xor"
	wordBitAnd     = "b-and"
	wordNotIn      = "not in"
	wordMatches    = "matches"
	wordStartsWith = "starts with"
	wordEndsWith   = "ends with"
	wordHasSome    = "has some"
	wordHasEvery   = "has every"
)

// operator is one between two operands. It has the kind Identifier if PHP has none like it, which
// makes it a use of the template by its name.
type operator struct {
	kind  token.Kind
	binds int
	right bool
	// chains tells that a row of them needs no parentheses in PHP either.
	chains bool
}

// spec is what a form is in PHP. The operator is of those that stand between two operands.
type spec struct {
	text string
	kind token.Kind
	operator
}

// specs has the marks in the order in which they are looked for: a longer one before those that it
// begins with.
var specs = [numForms]spec{
	formEnd:      {kind: token.CloseTag},
	formName:     {kind: token.Identifier},
	formInteger:  {kind: token.IntegerLiteral},
	formFloat:    {kind: token.FloatLiteral},
	formString:   {kind: token.ConstantString},
	formTemplate: {kind: token.DoubleQuote},
	formInvalid:  {kind: token.BadCharacter},

	formSpaceship:      {token.TextSpaceship, token.Spaceship, operator{kind: token.Spaceship, binds: bindsCompare}},
	formSame:           {token.TextIsIdentical, token.IsIdentical, operator{kind: token.IsIdentical, binds: bindsCompare}},
	formNotSame:        {token.TextIsNotIdentical, token.IsNotIdentical, operator{kind: token.IsNotIdentical, binds: bindsCompare}},
	formSpread:         {text: token.TextEllipsis, kind: token.Ellipsis},
	formEqual:          {token.TextIsEqual, token.IsEqual, operator{kind: token.IsEqual, binds: bindsCompare}},
	formNotEqual:       {token.TextIsNotEqual, token.IsNotEqual, operator{kind: token.IsNotEqual, binds: bindsCompare}},
	formLessOrEqual:    {token.TextIsSmallerOrEqual, token.IsSmallerOrEqual, operator{kind: token.IsSmallerOrEqual, binds: bindsCompare}},
	formGreaterOrEqual: {token.TextIsGreaterOrEqual, token.IsGreaterOrEqual, operator{kind: token.IsGreaterOrEqual, binds: bindsCompare}},
	formArrow:          {text: token.TextDoubleArrow, kind: token.DoubleArrow},
	formCoalesce:       {token.TextCoalesce, token.Coalesce, operator{kind: token.Coalesce, binds: bindsCoalesce, right: true}},
	formPower:          {token.TextPow, token.Pow, operator{kind: token.Pow, binds: bindsPower, right: true}},
	formElvis:          {text: textElvis, kind: token.Question},
	formSafeDot:        {text: textSafeDot, kind: token.TemplateSafeMember},
	formRange:          {textRange, token.BadCharacter, operator{kind: token.Identifier, binds: bindsRange}},
	formFloor:          {textFloor, token.BadCharacter, operator{kind: token.Identifier, binds: bindsProduct}},
	formLeftParen:      {text: string(rune(token.CharLeftParen)), kind: token.LeftParen},
	formRightParen:     {text: string(rune(token.CharRightParen)), kind: token.RightParen},
	formLeftBracket:    {text: string(rune(token.CharLeftBracket)), kind: token.LeftBracket},
	formRightBracket:   {text: string(rune(token.CharRightBracket)), kind: token.RightBracket},
	formLeftBrace:      {text: string(rune(token.CharLeftBrace)), kind: token.LeftBracket},
	formRightBrace:     {text: string(rune(token.CharRightBrace)), kind: token.RightBracket},
	formDot:            {text: string(rune(token.CharDot)), kind: token.TemplateMember},
	formComma:          {text: string(rune(token.CharComma)), kind: token.Comma},
	formColon:          {text: string(rune(token.CharColon)), kind: token.Colon},
	formQuestion:       {text: string(rune(token.CharQuestion)), kind: token.Question},
	formFilter:         {text: string(rune(token.CharVerticalBar)), kind: token.TemplateFilter},
	formConcat:         {string(rune(token.CharTilde)), token.Dot, operator{kind: token.Dot, binds: bindsConcat, chains: true}},
	formAssign:         {text: string(rune(token.CharEquals)), kind: token.Equals},
	formPlus:           {string(rune(token.CharPlus)), token.Plus, operator{kind: token.Plus, binds: bindsSum, chains: true}},
	formMinus:          {string(rune(token.CharMinus)), token.Minus, operator{kind: token.Minus, binds: bindsSum, chains: true}},
	formTimes:          {string(rune(token.CharAsterisk)), token.Asterisk, operator{kind: token.Asterisk, binds: bindsProduct, chains: true}},
	formDivide:         {string(rune(token.CharSlash)), token.Slash, operator{kind: token.Slash, binds: bindsProduct, chains: true}},
	formModulo:         {string(rune(token.CharPercent)), token.Percent, operator{kind: token.Percent, binds: bindsProduct, chains: true}},
	formLess:           {string(rune(token.CharLessThan)), token.LessThan, operator{kind: token.LessThan, binds: bindsCompare}},
	formGreater:        {string(rune(token.CharGreaterThan)), token.GreaterThan, operator{kind: token.GreaterThan, binds: bindsCompare}},
}

// worded are the operators that are written as words, of which one blank stands for any.
var worded = [...]struct {
	text string
	operator
}{
	{wordOr, operator{kind: token.BooleanOr, binds: bindsOr, chains: true}},
	{wordXor, operator{kind: token.Xor, binds: bindsXor, chains: true}},
	{wordAnd, operator{kind: token.BooleanAnd, binds: bindsAnd, chains: true}},
	{wordBitOr, operator{kind: token.BitwiseOr, binds: bindsBitOr, chains: true}},
	{wordBitXor, operator{kind: token.BitwiseXor, binds: bindsBitXor, chains: true}},
	{wordBitAnd, operator{kind: token.AmpersandNotFollowedByVarOrVararg, binds: bindsBitAnd, chains: true}},
	{wordIn, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordNotIn, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordMatches, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordStartsWith, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordEndsWith, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordHasSome, operator{kind: token.Identifier, binds: bindsCompare}},
	{wordHasEvery, operator{kind: token.Identifier, binds: bindsCompare}},
}

// lexeme is a part of the code of a template.
type lexeme struct {
	form     form
	from, to int
}

// lex measures what code begins with, which is not empty and has no blanks before it.
func lex(s string) (form, int) {
	switch c := s[0]; {
	case isDigit(c):
		return number(s)
	case lexer.IsLabelChar(c):
		return formName, labelLength(s)
	case c == token.CharSingleQuote || c == token.CharDoubleQuote:
		return quoted(s)
	}
	for f := firstMark; f < numForms; f++ {
		if strings.HasPrefix(s, specs[f].text) {
			return f, len(specs[f].text)
		}
	}
	return formInvalid, 1
}

func isDigit(c byte) bool { return token.CharDigitZero <= c && c <= token.CharDigitNine }

func labelLength(s string) int {
	n := 0
	for n < len(s) && lexer.IsLabelChar(s[n]) {
		n++
	}
	return n
}

func digits(s string) int {
	n := 0
	for n < len(s) && (isDigit(s[n]) || n > 0 && s[n] == token.CharUnderscore && n+1 < len(s) && isDigit(s[n+1])) {
		n++
	}
	return n
}

func number(s string) (form, int) {
	f, n := formInteger, digits(s)
	if n < len(s) && s[n] == token.CharDot {
		if fraction := digits(s[n+1:]); fraction > 0 {
			f, n = formFloat, n+1+fraction
		}
	}
	if n < len(s) && token.LowerASCII(s[n]) == token.CharLowerE {
		sign := n + 1
		if sign < len(s) && (s[sign] == token.CharPlus || s[sign] == token.CharMinus) {
			sign++
		}
		if exponent := digits(s[sign:]); exponent > 0 {
			f, n = formFloat, sign+exponent
		}
	}
	return f, n
}

// quoted measures a string. One that is not closed ends with its line.
func quoted(s string) (form, int) {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case s[0]:
			return formString, i + 1
		case token.CharBackslash:
			i++
		case token.CharHash:
			if s[0] == token.CharDoubleQuote && strings.HasPrefix(s[i:], interpolationOpen) {
				return formTemplate, 1
			}
		}
	}
	return formInvalid, lineEnd(s)
}

func lineEnd(s string) int {
	if end := strings.IndexAny(s, lineEnds); end >= 0 {
		return end
	}
	return len(s)
}

// phrase measures the words of a text, between which there may be any blanks, and gives 0 if the
// code does not begin with them.
func phrase(s, words string) int {
	at := 0
	for {
		word, rest, more := strings.Cut(words, blank)
		if !strings.HasPrefix(s[at:], word) {
			return 0
		}
		at += len(word)
		if at < len(s) && lexer.IsLabelChar(s[at]) {
			return 0
		}
		if !more {
			return at
		}
		blanks := len(s[at:]) - len(strings.TrimLeft(s[at:], spaces))
		if blanks == 0 {
			return 0
		}
		at, words = at+blanks, rest
	}
}
