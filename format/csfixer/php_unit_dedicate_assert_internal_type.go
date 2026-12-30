package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitAssertInternalType    = "assertInternalType"
	phpUnitAssertNotInternalType = "assertNotInternalType"

	// phpUnitTypeAsserts has the types that assertInternalType() takes, each followed by the assertion
	// for it and by the one for all others.
	phpUnitTypeAsserts = `
array assertIsArray assertIsNotArray
boolean assertIsBool assertIsNotBool
bool assertIsBool assertIsNotBool
double assertIsFloat assertIsNotFloat
float assertIsFloat assertIsNotFloat
integer assertIsInt assertIsNotInt
int assertIsInt assertIsNotInt
null assertNull assertNotNull
numeric assertIsNumeric assertIsNotNumeric
object assertIsObject assertIsNotObject
real assertIsFloat assertIsNotFloat
resource assertIsResource assertIsNotResource
string assertIsString assertIsNotString
scalar assertIsScalar assertIsNotScalar
callable assertIsCallable assertIsNotCallable
iterable assertIsIterable assertIsNotIterable
`
)

// assertPair is an assertion and the one for the opposite, which is empty when there is none.
type assertPair struct {
	positive, negative string
}

func (p assertPair) of(positive bool) string {
	if positive {
		return p.positive
	}
	return p.negative
}

var phpUnitTypeAssertOf = func() map[string]assertPair {
	asserts := map[string]assertPair{}
	for line := range strings.Lines(phpUnitTypeAsserts) {
		if words := strings.Fields(line); len(words) > 0 {
			asserts[words[0]] = assertPair{words[1], words[2]}
		}
	}
	return asserts
}()

type phpUnitDedicateAssertInternalType struct{ onAll }

func newPhpUnitDedicateAssertInternalType(o *options) fixer {
	newPhpUnitTarget(o, phpUnitNewest, phpUnit75, phpUnitNewest)
	return phpUnitDedicateAssertInternalType{phpUnitCandidate}
}

func (phpUnitDedicateAssertInternalType) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		anonymous := map[int]int{}
		for i := open; i < end; i++ {
			if f.IsAnonymousClass(i) {
				body := f.NextOf(i, leftBrace)
				anonymous[f.BlockEnd(body)] = body
			}
		}
		for i := end - 1; i > open; i-- {
			if body, ok := anonymous[i]; ok {
				i = body
				continue
			}
			f.dedicateInternalType(i)
		}
	})
}

func (f *file) dedicateInternalType(name int) {
	is := f.At(name).IsWord(token.Identifier, phpUnitAssertInternalType)
	if !is && !f.At(name).IsWord(token.Identifier, phpUnitAssertNotInternalType) {
		return
	}
	open := f.Next(name)
	expected := f.Next(open)
	comma := f.Next(expected)
	if !f.At(open).Is(token.LeftParen) || !f.At(expected).Is(token.ConstantString) || !f.At(comma).Is(token.Comma) {
		return
	}
	if assert, ok := phpUnitTypeAssertOf[strings.Trim(f.At(expected).Text, token.TextQuotes)]; ok {
		f.Override(name, f.Next(comma)-1, []tokens.Token{tokens.Name(assert.of(is)), tokens.Of(token.LeftParen)})
	}
}
