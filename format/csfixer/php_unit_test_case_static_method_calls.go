package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	// phpUnitStaticMethods are the methods of a test case that are static in some version of PHPUnit.
	phpUnitStaticMethods = `
anything arrayHasKey assertArrayHasKey assertArrayIsEqualToArrayIgnoringListOfKeys
assertArrayIsEqualToArrayOnlyConsideringListOfKeys assertArrayIsIdenticalToArrayIgnoringListOfKeys
assertArrayIsIdenticalToArrayOnlyConsideringListOfKeys assertArrayNotHasKey assertArraySubset
assertArraysAreIdentical assertArraysAreIdenticalIgnoringOrder assertArraysHaveIdenticalValues
assertArraysHaveIdenticalValuesIgnoringOrder assertArraysAreEqual assertArraysAreEqualIgnoringOrder
assertArraysHaveEqualValues assertArraysHaveEqualValuesIgnoringOrder assertAttributeContains
assertAttributeContainsOnly assertAttributeCount assertAttributeEmpty assertAttributeEquals
assertAttributeGreaterThan assertAttributeGreaterThanOrEqual assertAttributeInstanceOf
assertAttributeInternalType assertAttributeLessThan assertAttributeLessThanOrEqual assertAttributeNotContains
assertAttributeNotContainsOnly assertAttributeNotCount assertAttributeNotEmpty assertAttributeNotEquals
assertAttributeNotInstanceOf assertAttributeNotInternalType assertAttributeNotSame assertAttributeSame
assertClassHasAttribute assertClassHasStaticAttribute assertClassNotHasAttribute
assertClassNotHasStaticAttribute assertContains assertContainsEquals assertContainsNotOnlyArray
assertContainsNotOnlyBool assertContainsNotOnlyCallable assertContainsNotOnlyClosedResource
assertContainsNotOnlyFloat assertContainsNotOnlyInstancesOf assertContainsNotOnlyInt
assertContainsNotOnlyIterable assertContainsNotOnlyNull assertContainsNotOnlyNumeric
assertContainsNotOnlyObject assertContainsNotOnlyResource assertContainsNotOnlyScalar
assertContainsNotOnlyString assertContainsOnly assertContainsOnlyArray assertContainsOnlyBool
assertContainsOnlyCallable assertContainsOnlyClosedResource assertContainsOnlyFloat
assertContainsOnlyInstancesOf assertContainsOnlyInt assertContainsOnlyIterable assertContainsOnlyNull
assertContainsOnlyNumeric assertContainsOnlyObject assertContainsOnlyResource assertContainsOnlyScalar
assertContainsOnlyString assertCount assertDirectoryDoesNotExist assertDirectoryExists
assertDirectoryIsNotReadable assertDirectoryIsNotWritable assertDirectoryIsReadable assertDirectoryIsWritable
assertDirectoryNotExists assertDirectoryNotIsReadable assertDirectoryNotIsWritable
assertDoesNotMatchRegularExpression assertEmpty assertEquals assertEqualsCanonicalizing
assertEqualsIgnoringCase assertEqualsWithDelta assertEqualXMLStructure assertFalse assertFileDoesNotExist
assertFileEquals assertFileEqualsCanonicalizing assertFileEqualsFileIgnoringWhitespace
assertFileEqualsIgnoringCase assertFileExists assertFileIsNotReadable assertFileIsNotWritable
assertFileIsReadable assertFileIsWritable assertFileMatchesFormat assertFileMatchesFormatFile
assertFileNotEquals assertFileNotEqualsCanonicalizing assertFileNotEqualsFileIgnoringWhitespace
assertFileNotEqualsIgnoringCase assertFileNotExists assertFileNotIsReadable assertFileNotIsWritable
assertFinite assertGreaterThan assertGreaterThanOrEqual assertInfinite assertInstanceOf assertInternalType
assertIsArray assertIsBool assertIsCallable assertIsClosedResource assertIsFloat assertIsInt assertIsIterable
assertIsList assertIsNotArray assertIsNotBool assertIsNotCallable assertIsNotClosedResource assertIsNotFloat
assertIsNotInt assertIsNotIterable assertIsNotNumeric assertIsNotObject assertIsNotReadable
assertIsNotResource assertIsNotScalar assertIsNotString assertIsNotWritable assertIsNumeric assertIsObject
assertIsReadable assertIsResource assertIsScalar assertIsString assertIsWritable assertJson
assertJsonFileEqualsJsonFile assertJsonFileNotEqualsJsonFile assertJsonStringEqualsJsonFile
assertJsonStringEqualsJsonString assertJsonStringNotEqualsJsonFile assertJsonStringNotEqualsJsonString
assertLessThan assertLessThanOrEqual assertMatchesRegularExpression assertNan assertNotContains
assertNotContainsEquals assertNotContainsOnly assertNotCount assertNotEmpty assertNotEquals
assertNotEqualsCanonicalizing assertNotEqualsIgnoringCase assertNotEqualsWithDelta assertNotFalse
assertNotInstanceOf assertNotInternalType assertNotIsReadable assertNotIsWritable assertNotNull
assertNotRegExp assertNotSame assertNotSameSize assertNotTrue assertNull assertObjectEquals
assertObjectHasAttribute assertObjectHasProperty assertObjectNotEquals assertObjectNotHasAttribute
assertObjectNotHasProperty assertRegExp assertSame assertSameSize assertStringContainsString
assertStringContainsStringIgnoringCase assertStringContainsStringIgnoringLineEndings assertStringEndsNotWith
assertStringEndsWith assertStringEqualsFile assertStringEqualsFileCanonicalizing
assertStringEqualsFileIgnoringCase assertStringEqualsFileIgnoringWhitespace
assertStringEqualsStringIgnoringLineEndings assertStringEqualsStringIgnoringWhitespace
assertStringMatchesFormat assertStringMatchesFormatFile assertStringNotContainsString
assertStringNotContainsStringIgnoringCase assertStringNotEqualsFile assertStringNotEqualsFileCanonicalizing
assertStringNotEqualsFileIgnoringCase assertStringNotEqualsFileIgnoringWhitespace
assertStringNotEqualsStringIgnoringWhitespace assertStringNotMatchesFormat assertStringNotMatchesFormatFile
assertStringStartsNotWith assertStringStartsWith assertThat assertTrue assertXmlFileEqualsXmlFile
assertXmlFileEqualsXmlFileConsideringComments assertXmlFileNotEqualsXmlFile
assertXmlFileNotEqualsXmlFileConsideringComments assertXmlStringEqualsXmlFile
assertXmlStringEqualsXmlFileConsideringComments assertXmlStringEqualsXmlString
assertXmlStringEqualsXmlStringConsideringComments assertXmlStringNotEqualsXmlFile
assertXmlStringNotEqualsXmlFileConsideringComments assertXmlStringNotEqualsXmlString
assertXmlStringNotEqualsXmlStringConsideringComments attribute attributeEqualTo callback classHasAttribute
classHasStaticAttribute contains containsEqual containsIdentical containsOnly containsOnlyArray
containsOnlyBool containsOnlyCallable containsOnlyClosedResource containsOnlyFloat containsOnlyInstancesOf
containsOnlyInt containsOnlyIterable containsOnlyNull containsOnlyNumeric containsOnlyObject
containsOnlyResource containsOnlyScalar containsOnlyString countOf directoryExists equalTo
equalToCanonicalizing equalToIgnoringCase equalToWithDelta fail fileExists getCount getObjectAttribute
getStaticAttribute greaterThan greaterThanOrEqual identicalTo isArray isBool isCallable isClosedResource
isEmpty isFalse isFinite isFloat isInfinite isInstanceOf isInt isIterable isJson isList isNan isNull isNumeric
isObject isReadable isResource isScalar isString isTrue isType isWritable lessThan lessThanOrEqual logicalAnd
logicalNot logicalOr logicalXor markTestIncomplete markTestSkipped matches matchesRegularExpression
objectEquals objectHasAttribute readAttribute resetCount stringContains stringEndsWith
stringEqualsStringIgnoringLineEndings stringEqualsStringIgnoringWhitespace stringStartsWith any at atLeast
atLeastOnce atMost createStub createConfiguredStub createStubForIntersectionOfInterfaces exactly
getStubBuilder never once onConsecutiveCalls returnArgument returnCallback returnSelf returnValue
returnValueMap setUpBeforeClass tearDownAfterClass throwException
`
	// phpUnitInstanceMethods are those of them that are not static from PHPUnit 11 on, and
	// phpUnitRemovedMethods those that are only there up to it.
	phpUnitInstanceMethods = `any atLeast atLeastOnce atMost exactly never once throwException`
	phpUnitRemovedMethods  = `onConsecutiveCalls returnArgument returnCallback returnSelf returnValue returnValueMap`
)

var phpUnitStaticMethod = func() map[string]bool {
	methods := map[string]bool{}
	for name := range strings.FieldsSeq(phpUnitStaticMethods) {
		methods[name] = true
	}
	return methods
}()

// callStyle is how the own methods of a class are called.
type callStyle struct {
	reference, operator tokens.Token
}

var callStyles = map[string]callStyle{
	valueThis:   {phpUnitThisVariable, tokens.Of(token.ObjectOperator)},
	valueSelf:   {tokens.Name(token.TextSelf), tokens.Of(token.DoubleColon)},
	valueStatic: {tokens.Of(token.Static), tokens.Of(token.DoubleColon)},
}

type phpUnitTestCaseStaticMethodCalls struct {
	onAll
	style string
	// methods has the methods that are called in another style.
	methods map[string]string
}

func newPhpUnitTestCaseStaticMethodCalls(o *options) fixer {
	styles := []string{valueThis, valueSelf, valueStatic}
	r := phpUnitTestCaseStaticMethodCalls{
		onAll:   phpUnitCandidate,
		style:   o.choice(optionCallType, valueStatic, styles...),
		methods: map[string]string{},
	}
	for method, v := range o.table(optionMethods) {
		style, ok := v.(string)
		if !ok || !slices.Contains(styles, style) || !phpUnitStaticMethod[method] {
			o.refuse(optionIs, method, v)
			continue
		}
		r.methods[method] = style
	}
	target := newPhpUnitTarget(o, phpUnit100, phpUnit100, phpUnit110, phpUnitNewest)
	if !target.has(phpUnit110) {
		return r
	}
	r.callOnThis(o, phpUnitInstanceMethods)
	if target == phpUnit110 {
		r.callOnThis(o, phpUnitRemovedMethods)
	}
	return r
}

func (r phpUnitTestCaseStaticMethodCalls) callOnThis(o *options, methods string) {
	for method := range strings.FieldsSeq(methods) {
		if style, given := r.methods[method]; given {
			o.refuse(optionIs, method, style)
		}
		r.methods[method] = valueThis
	}
}

func (r phpUnitTestCaseStaticMethodCalls) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := open; i < end; i++ {
			switch t := f.At(i); t.Kind {
			case token.Class:
				i = f.endOfNextBody(i)
			case token.Function:
				if f.IsLambda(i) || r.style == valueThis && f.MethodModifiers(i).Static != tokens.None {
					i = f.endOfNextBody(i)
				}
			case token.Identifier:
				if !phpUnitStaticMethod[t.Text] {
					continue
				}
				if next := f.Next(i); f.At(next).Is(token.LeftParen) {
					r.restyle(f, i, next)
				} else {
					i = next
				}
			}
		}
	})
}

// endOfNextBody gives where the next body ends, or the ; that comes before any.
func (f *file) endOfNextBody(i int) int {
	i = f.NextOf(i, bodyOrEnd)
	if f.At(i).Is(token.LeftBrace) {
		return f.BlockEnd(i)
	}
	return i
}

func (r phpUnitTestCaseStaticMethodCalls) restyle(f *file, name, open int) {
	if f.At(f.Next(open)).Is(tokens.FirstClassCallable) || !f.IsOwnCall(name) {
		return
	}
	style, ok := r.methods[f.At(name).Text]
	if !ok {
		style = r.style
	}
	to := callStyles[style]
	operator := f.Prev(name)
	reference := f.Prev(operator)
	if f.At(reference).IsWord(to.reference.Kind, to.reference.Text) {
		return
	}
	f.Set(operator, to.operator)
	f.Set(reference, to.reference)
}
