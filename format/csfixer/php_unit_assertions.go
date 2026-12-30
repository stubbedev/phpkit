package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitAssertEquals             = "assertEquals"
	phpUnitAssertNotEquals          = "assertNotEquals"
	phpUnitAssertSame               = "assertSame"
	phpUnitAssertNotSame            = "assertNotSame"
	phpUnitAssertAttributeEquals    = "assertAttributeEquals"
	phpUnitAssertAttributeNotEquals = "assertAttributeNotEquals"
	phpUnitAssertAttributeSame      = "assertAttributeSame"
	phpUnitAssertAttributeNotSame   = "assertAttributeNotSame"
	phpUnitAssertTrue               = "assertTrue"
	phpUnitAssertFalse              = "assertFalse"
	phpUnitAssertNull               = "assertNull"
	phpUnitAssertNotTrue            = "assertNotTrue"
	phpUnitAssertNotFalse           = "assertNotFalse"
	phpUnitAssertNotNull            = "assertNotNull"

	// phpUnitNewNames has the assertions that PHPUnit 9.1 renamed, each followed by its new name.
	phpUnitNewNames = `
assertnotisreadable assertIsNotReadable
assertnotiswritable assertIsNotWritable
assertdirectorynotexists assertDirectoryDoesNotExist
assertfilenotexists assertFileDoesNotExist
assertdirectorynotisreadable assertDirectoryIsNotReadable
assertdirectorynotiswritable assertDirectoryIsNotWriteable
assertfilenotisreadable assertFileIsNotReadable
assertfilenotiswritable assertFileIsNotWriteable
assertregexp assertMatchesRegularExpression
assertnotregexp assertDoesNotMatchRegularExpression
`
)

var phpUnitNewNameOf = wordPairs(phpUnitNewNames)

type phpUnitAssertNewNames struct{ onAll }

func (phpUnitAssertNewNames) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		f.eachAssertCall(open, end, func(name, _ int) {
			if to, ok := phpUnitNewNameOf[token.ToLowerASCII(f.At(name).Text)]; ok {
				f.SetText(name, to)
			}
		})
	})
}

type phpUnitStrict struct {
	onAll
	assertions []string
}

var phpUnitStrictOf = map[string]string{
	phpUnitAssertAttributeEquals:    phpUnitAssertAttributeSame,
	phpUnitAssertAttributeNotEquals: phpUnitAssertAttributeNotSame,
	phpUnitAssertEquals:             phpUnitAssertSame,
	phpUnitAssertNotEquals:          phpUnitAssertNotSame,
}

func newPhpUnitStrict(o *options) fixer {
	all := []string{phpUnitAssertAttributeEquals, phpUnitAssertAttributeNotEquals, phpUnitAssertEquals, phpUnitAssertNotEquals}
	return phpUnitStrict{onAll: phpUnitCandidate, assertions: o.texts(optionAssertions, all, all)}
}

func (r phpUnitStrict) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := open; i < end; {
			i = f.NextOf(i, tokens.SetOf(token.Identifier))
			if i == tokens.None {
				return
			}
			name := f.At(i).Text
			if !slices.Contains(r.assertions, name) || !f.IsOwnCall(i) {
				continue
			}
			if n := f.countArguments(f.Next(i)); n == 2 || n == 3 {
				f.SetText(i, phpUnitStrictOf[name])
			}
		}
	})
}

type phpUnitConstruct struct {
	onAll
	assertions []string
}

// phpUnitConstructOf has for each assertion those that need no true, false or null as an argument.
var phpUnitConstructOf = map[string]map[string]string{
	phpUnitAssertEquals:    phpUnitAssertConstant,
	phpUnitAssertSame:      phpUnitAssertConstant,
	phpUnitAssertNotEquals: phpUnitAssertNotConstant,
	phpUnitAssertNotSame:   phpUnitAssertNotConstant,
}

var (
	phpUnitAssertConstant = map[string]string{
		token.TextTrue: phpUnitAssertTrue, token.TextFalse: phpUnitAssertFalse, token.TextNull: phpUnitAssertNull,
	}
	phpUnitAssertNotConstant = map[string]string{
		token.TextTrue: phpUnitAssertNotTrue, token.TextFalse: phpUnitAssertNotFalse, token.TextNull: phpUnitAssertNotNull,
	}
)

func newPhpUnitConstruct(o *options) fixer {
	all := []string{phpUnitAssertEquals, phpUnitAssertNotEquals, phpUnitAssertNotSame, phpUnitAssertSame}
	return phpUnitConstruct{onAll: phpUnitCandidate, assertions: o.texts(optionAssertions, all, all)}
}

func (r phpUnitConstruct) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for _, assertion := range r.assertions {
			for i := open; i < end; i++ {
				name := f.nextCall(i, assertion)
				if name == tokens.None || !f.IsOwnCall(name) {
					break
				}
				i = f.assertConstant(name, phpUnitConstructOf[assertion])
			}
		}
	})
}

// assertConstant makes an assertion that compares with true, false or null the one for that, and gives
// the place that it read up to.
func (f *file) assertConstant(name int, assertions map[string]string) int {
	constant := f.Next(f.Next(name))
	to, ok := assertions[token.ToLowerASCII(f.At(constant).Text)]
	if !ok || !f.At(constant).Is(token.Identifier) {
		return constant
	}
	comma := f.Next(constant)
	if f.At(comma).Is(token.Comma) {
		f.SetText(name, to)
		f.ClearRange(constant, f.NextNonSpace(comma)-1)
	}
	return comma
}
