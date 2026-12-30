package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitTestSuffix      = "Test"
	phpUnitTestCaseSuffix  = "TestCase"
	phpUnitInterfaceSuffix = "Interface"
	phpUnitAttributeSpace  = `PHPUnit\Framework\Attributes\`
	phpUnitTestAttribute   = phpUnitAttributeSpace + phpUnitTestSuffix
	phpUnitAssertPrefix    = "assert"
)

var (
	phpUnitCandidate    = onAll{token.Class, token.Identifier}
	phpUnitThisVariable = tokens.Token{Kind: token.Variable, Text: token.TextVariablePrefix + token.TextThis}
	extendsOrBody       = tokens.SetOf(token.LeftBrace, token.Extends)
	attributeOrBlock    = tokens.SetOf(token.LeftBrace, token.Attribute)
	documentedParts     = tokens.SetOf(token.Public, token.Protected, token.Private, token.Final, token.Abstract,
		token.Comment, token.Attribute, token.Readonly)
)

// eachTestCase goes over the bodies of the classes that look like tests, from the last to the first.
func (f *file) eachTestCase(visit func(open, end int)) {
	for i := f.Len() - 1; i > 0; i-- {
		if f.isTestCase(i) {
			open := f.NextOf(i, leftBrace)
			visit(open, f.BlockEnd(open))
		}
	}
}

func (f *file) isTestCase(i int) bool {
	if !f.At(i).Is(token.Class) || !f.At(f.NextOf(i, extendsOrBody)).Is(token.Extends) {
		return false
	}
	for i = f.Next(i); i != tokens.None && !f.At(i).Is(token.LeftBrace); i = f.Next(i) {
		if f.At(i).Is(token.Identifier) && isTestCaseName(f.At(i).Text) {
			return true
		}
	}
	return false
}

func isTestCaseName(name string) bool {
	name = strings.TrimSuffix(name, phpUnitInterfaceSuffix)
	return strings.HasSuffix(name, phpUnitTestSuffix) || strings.HasSuffix(name, phpUnitTestCaseSuffix)
}

func (f *file) isNamedFunction(i int) bool {
	return f.At(i).Is(token.Function) && !f.IsLambda(i)
}

// hasTestAttribute tells whether the method at a place has the attribute that makes it a test.
func (f *file) hasTestAttribute(function int) bool {
	return f.hasAttribute(f.PrevOf(function, attributeOrBlock), phpUnitTestAttribute)
}

// methodDoc gives the place of what is before the modifiers and attributes of the method at a place,
// where its docblock is if it has one.
func (f *file) methodDoc(i int) int {
	for {
		i = f.PrevNonSpace(i)
		if f.At(i).Is(tokens.AttributeClose) {
			i = f.PrevOf(i, tokens.SetOf(token.Attribute))
		}
		if !f.At(i).In(documentedParts) {
			return i
		}
	}
}

// eachAssertCall goes over the calls of the own assertions of a test case, from the last to the first.
func (f *file) eachAssertCall(open, end int, visit func(name, open int)) {
	for i := end; i > open; i-- {
		i = f.PrevOf(i, tokens.SetOf(token.Identifier))
		if token.HasPrefixFold(f.At(i).Text, phpUnitAssertPrefix) && f.IsOwnCall(i) {
			visit(i, f.Next(i))
		}
	}
}

// nextCall gives the place of the next name from a place on that is written as given and called.
func (f *file) nextCall(from int, name string) int {
	for i := from; i < f.Len(); i++ {
		if f.At(i) == tokens.Name(name) && f.At(f.Next(i)).Is(token.LeftParen) {
			return i
		}
	}
	return tokens.None
}

func (f *file) countArguments(open int) int {
	return len(f.Arguments(open, f.BlockEnd(open)))
}

// clearTrailingComma clears a comma before what closes a call, with the white space after it.
func (f *file) clearTrailingComma(closing int) {
	if comma := f.Prev(closing); f.At(comma).Is(token.Comma) {
		f.RemoveSpaceAfter(comma, tokens.Blanks)
		f.Clear(comma)
	}
}

// wordPairs reads a table of words that are each followed by the one for it.
func wordPairs(text string) map[string]string {
	words := strings.Fields(text)
	pairs := make(map[string]string, len(words)/2)
	for pair := range slices.Chunk(words, 2) {
		pairs[pair[0]] = pair[1]
	}
	return pairs
}

func quoted(text string) tokens.Token {
	return tokens.Token{Kind: token.ConstantString, Text: singleQuoteText + text + singleQuoteText}
}

func upperFirst(text string) string {
	first := min(1, len(text))
	return token.ToUpperASCII(text[:first]) + text[first:]
}

func lowerFirst(text string) string {
	first := min(1, len(text))
	return token.ToLowerASCII(text[:first]) + text[first:]
}

// The versions of PHPUnit that rules may be told to write for.
const (
	phpUnit30     = "3.0"
	phpUnit32     = "3.2"
	phpUnit35     = "3.5"
	phpUnit43     = "4.3"
	phpUnit48     = "4.8"
	phpUnit50     = "5.0"
	phpUnit52     = "5.2"
	phpUnit54     = "5.4"
	phpUnit55     = "5.5"
	phpUnit56     = "5.6"
	phpUnit57     = "5.7"
	phpUnit60     = "6.0"
	phpUnit75     = "7.5"
	phpUnit84     = "8.4"
	phpUnit100    = "10.0"
	phpUnit110    = "11.0"
	phpUnitNewest = valueNewest
)

var phpUnitVersions = []string{
	phpUnit30, phpUnit32, phpUnit35, phpUnit43, phpUnit48, phpUnit50, phpUnit52, phpUnit54, phpUnit55, phpUnit56,
	phpUnit57, phpUnit60, phpUnit75, phpUnit84, phpUnit100, phpUnit110, phpUnitNewest,
}

// phpUnitTarget is the version of PHPUnit that a rule writes for.
type phpUnitTarget string

func newPhpUnitTarget(o *options, otherwise string, allowed ...string) phpUnitTarget {
	return phpUnitTarget(o.choice(optionTarget, otherwise, allowed...))
}

func (t phpUnitTarget) has(version string) bool {
	return slices.Index(phpUnitVersions, string(t)) >= slices.Index(phpUnitVersions, version)
}
