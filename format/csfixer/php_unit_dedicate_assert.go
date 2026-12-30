package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// The functions that an assertion of its own is for, each followed by the version of PHPUnit that has it,
// the assertion and the one for the opposite, or a - when there is none.
const (
	phpUnitNoAssert        = "-"
	phpUnitAssertsOfValues = `
empty 3.5 assertEmpty assertNotEmpty
file_exists 3.0 assertFileExists assertFileNotExists
is_dir 5.6 assertDirectoryExists assertDirectoryNotExists
is_infinite 5.0 assertInfinite assertFinite
is_nan 5.0 assertNan -
is_null 3.0 assertNull assertNotNull
is_readable 5.6 assertIsReadable assertNotIsReadable
is_writable 5.6 assertIsWritable assertNotIsWritable
`
	phpUnitAssertsOfKeys = `
array_key_exists 3.0 assertArrayHasKey assertArrayNotHasKey
`
	// phpUnitAssertsOfTexts are of functions that take their two arguments the other way around.
	phpUnitAssertsOfTexts = `
str_contains 7.5 assertStringContainsString assertStringNotContainsString
str_ends_with 3.0 assertStringEndsWith assertStringEndsNotWith
str_starts_with 3.0 assertStringStartsWith assertStringStartsNotWith
`
)

const (
	typeFunctionPrefix = "is_"
	// phpUnitTypeFunctions are the functions that PHPUnit 3.5 has assertInternalType() for.
	phpUnitTypeFunctions = `
is_array is_bool is_boolean is_callable is_double is_float is_int is_integer is_long is_numeric is_object is_real
is_scalar is_string
`

	phpUnitAssertCount         = "assertCount"
	phpUnitAssertNotCount      = "assertNotCount"
	phpUnitAssertInstanceOf    = "assertInstanceOf"
	phpUnitAssertNotInstanceOf = "assertNotInstanceOf"

	functionCount  = "count"
	functionSizeof = "sizeof"
)

// dedicatedAssert is what stands for the assertion that a function gives true or false.
type dedicatedAssert struct {
	assertPair
	arguments int
	// swapped tells that the assertion takes the two arguments the other way around.
	swapped bool
	// ofType tells that the assertion takes the name of the type that the function is for.
	ofType bool
}

type phpUnitDedicateAssert struct {
	onAll
	functions map[string]dedicatedAssert
}

func newPhpUnitDedicateAssert(o *options) fixer {
	target := newPhpUnitTarget(o, phpUnitNewest, phpUnit30, phpUnit35, phpUnit50, phpUnit56, phpUnitNewest)
	r := phpUnitDedicateAssert{onAll: phpUnitCandidate, functions: map[string]dedicatedAssert{}}
	r.add(target, phpUnitAssertsOfValues, dedicatedAssert{arguments: 1})
	r.add(target, phpUnitAssertsOfKeys, dedicatedAssert{arguments: 2})
	r.add(target, phpUnitAssertsOfTexts, dedicatedAssert{arguments: 2, swapped: true})
	if target.has(phpUnit35) {
		ofType := dedicatedAssert{assertPair{phpUnitAssertInternalType, phpUnitAssertNotInternalType}, 1, false, true}
		for function := range strings.FieldsSeq(phpUnitTypeFunctions) {
			r.functions[function] = ofType
		}
	}
	return r
}

func (r phpUnitDedicateAssert) add(target phpUnitTarget, table string, as dedicatedAssert) {
	for line := range strings.Lines(table) {
		words := strings.Fields(line)
		if len(words) == 0 || !target.has(words[1]) {
			continue
		}
		as.assertPair = assertPair{words[2], words[3]}
		if as.negative == phpUnitNoAssert {
			as.negative = token.TextNone
		}
		r.functions[words[0]] = as
	}
}

var (
	testedStarts   = tokens.SetOf(token.Empty, token.Identifier)
	countedStarts  = tokens.SetOf(token.IntegerLiteral, token.Variable)
	instanceParts  = nameKinds.With(token.Variable)
	comparedAssert = map[string]string{
		token.ToLowerASCII(phpUnitAssertSame):      phpUnitAssertCount,
		token.ToLowerASCII(phpUnitAssertEquals):    phpUnitAssertCount,
		token.ToLowerASCII(phpUnitAssertNotSame):   phpUnitAssertNotCount,
		token.ToLowerASCII(phpUnitAssertNotEquals): phpUnitAssertNotCount,
	}
)

func (r phpUnitDedicateAssert) fix(f *file) {
	f.eachTestCase(func(start, end int) {
		f.eachAssertCall(start, end, func(name, open int) {
			assert := f.At(name)
			isTrue := assert.IsWord(token.Identifier, phpUnitAssertTrue)
			if isTrue || assert.IsWord(token.Identifier, phpUnitAssertFalse) {
				if !f.assertInstance(name, open, isTrue) {
					r.assertFunction(f, name, open, isTrue)
				}
				return
			}
			if to, ok := comparedAssert[token.ToLowerASCII(assert.Text)]; ok {
				f.assertCount(name, open, to)
			}
		})
	})
}

// calledFunction is a call of a function: the places of its name, its parentheses and of a \ before it,
// or None.
type calledFunction struct {
	slash, name, open, closing int
}

// calledFunctionAt reads the call that is all of an argument that starts at a place.
func (f *file) calledFunctionAt(i int) (calledFunction, bool) {
	c := calledFunction{slash: tokens.None, name: i}
	if f.At(i).Is(token.NamespaceSeparator) {
		c.slash, c.name = i, f.Next(i)
	}
	c.open = f.Next(c.name)
	if !f.At(c.name).In(testedStarts) || !f.At(c.open).Is(token.LeftParen) {
		return c, false
	}
	c.closing = f.BlockEnd(c.open)
	return c, f.At(f.Next(c.closing)).In(argumentEnds)
}

func (r phpUnitDedicateAssert) assertFunction(f *file, name, open int, isTrue bool) {
	call, ok := f.calledFunctionAt(f.Next(open))
	if !ok {
		return
	}
	function := token.ToLowerASCII(f.At(call.name).Text)
	to, ok := r.functions[function]
	arguments := f.Arguments(call.open, call.closing)
	if !ok || to.of(isTrue) == token.TextNone || len(arguments) != to.arguments {
		return
	}
	f.SetText(name, to.of(isTrue))
	if to.ofType {
		f.assertType(call, strings.TrimPrefix(function, typeFunctionPrefix))
		return
	}
	f.unwrapCall(call)
	if to.swapped {
		f.swapArguments(arguments[0], arguments[1])
	}
}

// assertType makes a call the name of a type and the argument of the call.
func (f *file) assertType(call calledFunction, name string) {
	f.Set(call.name, quoted(name))
	f.Set(call.open, tokens.Of(token.Comma))
	f.ClearMerging(call.closing)
	f.clearTrailingComma(call.closing)
	if !f.At(call.open + 1).IsWhitespace() {
		f.Insert(call.open+1, tokens.Space(oneSpace))
	}
	if call.slash != tokens.None {
		f.ClearMerging(call.slash)
	}
}

// unwrapCall leaves nothing of a call but its arguments.
func (f *file) unwrapCall(call calledFunction) {
	f.ClearMerging(call.name)
	if call.slash != tokens.None {
		f.ClearMerging(call.slash)
	}
	f.ClearMerging(call.open)
	f.clearTrailingComma(call.closing)
	f.ClearMerging(call.closing)
}

func (f *file) swapArguments(first, second tokens.Span) {
	before, after := f.take(first), f.take(second)
	if !before[0].IsWhitespace() {
		before = append([]tokens.Token{tokens.Space(oneSpace)}, before...)
	}
	f.Insert(second.Start, before...)
	if after[0].IsWhitespace() {
		after = after[1:]
	}
	f.Insert(first.Start, after...)
}

// take clears tokens and gives those that were there.
func (f *file) take(s tokens.Span) []tokens.Token {
	taken := make([]tokens.Token, 0, s.End-s.Start+1)
	for i := s.Start; i <= s.End; i++ {
		if t := f.At(i); !t.IsEmpty() {
			taken = append(taken, t)
			f.Clear(i)
		}
	}
	return taken
}

// assertInstance makes the assertion about a variable that is an instance of a class or not the one for
// that, and tells whether it is such an assertion.
func (f *file) assertInstance(name, open int, isTrue bool) bool {
	start := f.Next(open)
	variable := start
	if f.At(start).Is(token.Bang) {
		variable = f.Next(start)
		isTrue = !isTrue
	}
	operator := f.Next(variable)
	if !f.At(variable).Is(token.Variable) || !f.At(operator).Is(token.InstanceOf) {
		return false
	}
	end := f.Next(operator)
	class := []tokens.Token{f.At(end)}
	for end = f.Next(end); f.At(end).In(instanceParts); end = f.Next(end) {
		class = append(class, f.At(end))
	}
	if !f.At(end).In(argumentEnds) {
		return true
	}
	arguments := class
	if !class[0].Is(token.Variable) {
		arguments = append(arguments, tokens.Of(token.DoubleColon), tokens.Of(token.Class).WithKind(tokens.ClassConstant))
	}
	arguments = append(arguments, tokens.Of(token.Comma), tokens.Space(oneSpace), f.At(variable))
	for i := end - 1; i >= start; i-- {
		if !f.At(i).IsComment() {
			f.ClearMerging(i)
		}
	}
	inserts := make([]tokens.Slice, len(arguments))
	for i, t := range arguments {
		inserts[i] = tokens.Slice{Index: start + i, Tokens: []tokens.Token{t}}
	}
	f.InsertAll(inserts)
	f.SetText(name, assertPair{phpUnitAssertInstanceOf, phpUnitAssertNotInstanceOf}.of(isTrue))
	return true
}

// assertCount makes an assertion that compares with what count() gives the one for that.
func (f *file) assertCount(name, open int, to string) {
	expected := f.Next(open)
	comma := f.Next(expected)
	if !f.At(expected).In(countedStarts) || !f.At(comma).Is(token.Comma) {
		return
	}
	call, ok := f.calledFunctionAt(f.Next(comma))
	if function := f.At(call.name); !ok || !function.IsWord(token.Identifier, functionCount) &&
		!function.IsWord(token.Identifier, functionSizeof) {
		return
	}
	f.unwrapCall(call)
	f.SetText(name, to)
}
