package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitTestSuffix      = "Test"
	phpUnitTestCaseSuffix  = "TestCase"
	phpUnitInterfaceSuffix = "Interface"
	phpUnitTestAttribute   = `PHPUnit\Framework\Attributes\Test`
)

var (
	phpUnitCandidate = onAll{token.Class, token.Identifier}
	extendsOrBody    = tokens.SetOf(token.LeftBrace, token.Extends)
	attributeOrBlock = tokens.SetOf(token.LeftBrace, token.Attribute)
	documentedParts  = tokens.SetOf(token.Public, token.Protected, token.Private, token.Final, token.Abstract,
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
	i := f.PrevOf(function, attributeOrBlock)
	for _, group := range f.AttributeGroups(i) {
		for _, a := range group.Attributes {
			if token.EqualFoldASCII(f.Resolve(a.Name, a.Start, tokens.ImportClass), phpUnitTestAttribute) {
				return true
			}
		}
	}
	return false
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
