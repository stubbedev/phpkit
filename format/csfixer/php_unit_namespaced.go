package csfixer

import (
	"regexp"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitUnderscored  = "PHPUnit_"
	phpUnitAnyClass     = patternAnyCase + `^PHPUnit_[\p{L}\p{N}\p{Mn}\p{Pc}]+$`
	phpUnitFirstClasses = patternAnyCase + `^PHPUnit_Framework_(?:TestCase|Assert|BaseTestListener|TestListener)+$`
	phpUnitTestCase     = patternAnyCase + `^PHPUnit_Framework_TestCase$`

	// phpUnitRenamedClasses has the classes that did not only get a namespace for each part of their
	// name, each followed by its new name.
	phpUnitRenamedClasses = `
phpunit_extensions_phpttestcase PHPUnit\Runner\PhptTestCase
phpunit_framework_constraint PHPUnit\Framework\Constraint\Constraint
phpunit_framework_constraint_stringmatches PHPUnit\Framework\Constraint\StringMatchesFormatDescription
phpunit_framework_constraint_jsonmatches_errormessageprovider PHPUnit\Framework\Constraint\JsonMatchesErrorMessageProvider
phpunit_framework_constraint_pcrematch PHPUnit\Framework\Constraint\RegularExpression
phpunit_framework_constraint_exceptionmessageregexp PHPUnit\Framework\Constraint\ExceptionMessageRegularExpression
phpunit_framework_constraint_and PHPUnit\Framework\Constraint\LogicalAnd
phpunit_framework_constraint_or PHPUnit\Framework\Constraint\LogicalOr
phpunit_framework_constraint_not PHPUnit\Framework\Constraint\LogicalNot
phpunit_framework_constraint_xor PHPUnit\Framework\Constraint\LogicalXor
phpunit_framework_error PHPUnit\Framework\Error\Error
phpunit_framework_testsuite_dataprovider PHPUnit\Framework\DataProviderTestSuite
phpunit_framework_mockobject_invocation_static PHPUnit\Framework\MockObject\Invocation\StaticInvocation
phpunit_framework_mockobject_invocation_object PHPUnit\Framework\MockObject\Invocation\ObjectInvocation
phpunit_framework_mockobject_stub_return PHPUnit\Framework\MockObject\Stub\ReturnStub
phpunit_runner_filter_group_exclude PHPUnit\Runner\Filter\ExcludeGroupFilterIterator
phpunit_runner_filter_group_include PHPUnit\Runner\Filter\IncludeGroupFilterIterator
phpunit_runner_filter_test PHPUnit\Runner\Filter\NameFilterIterator
phpunit_util_php PHPUnit\Util\PHP\AbstractPhpProcess
phpunit_util_php_default PHPUnit\Util\PHP\DefaultPhpProcess
phpunit_util_php_windows PHPUnit\Util\PHP\WindowsPhpProcess
phpunit_util_regex PHPUnit\Util\RegularExpression
phpunit_util_testdox_resultprinter_xml PHPUnit\Util\TestDox\XmlResultPrinter
phpunit_util_testdox_resultprinter_html PHPUnit\Util\TestDox\HtmlResultPrinter
phpunit_util_testdox_resultprinter_text PHPUnit\Util\TestDox\TextResultPrinter
phpunit_util_testsuiteiterator PHPUnit\Framework\TestSuiteIterator
phpunit_util_xml PHPUnit\Util\Xml
`
)

var (
	matchPhpUnitAnyClass     = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(phpUnitAnyClass) })
	matchPhpUnitFirstClasses = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(phpUnitFirstClasses) })
	matchPhpUnitTestCase     = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(phpUnitTestCase) })
	phpUnitRenamedClassOf    = wordPairs(phpUnitRenamedClasses)
	notClassNameBefore       = tokens.SetOf(token.Const, token.DoubleColon)
)

type phpUnitNamespaced struct {
	onKind
	classes func() *regexp.Regexp
	renamed map[string]string
}

func newPhpUnitNamespaced(o *options) fixer {
	r := phpUnitNamespaced{onKind: onKind(token.Identifier), classes: matchPhpUnitTestCase}
	switch target := newPhpUnitTarget(o, phpUnitNewest, phpUnit48, phpUnit57, phpUnit60, phpUnitNewest); {
	case target.has(phpUnit60):
		r.classes, r.renamed = matchPhpUnitAnyClass, phpUnitRenamedClassOf
	case target.has(phpUnit57):
		r.classes = matchPhpUnitFirstClasses
	}
	return r
}

func (r phpUnitNamespaced) fix(f *file) {
	imported := map[string]bool{}
	for i := 1; i < f.Len(); i++ {
		class := f.At(i)
		if !class.Is(token.Identifier) || !token.HasPrefixFold(class.Text, phpUnitUnderscored) ||
			f.At(f.Prev(i)).In(notClassNameBefore) || !f.IsClassUse(i) && !f.isImported(i) ||
			!r.classes().MatchString(class.Text) {
			continue
		}
		name := tokens.NameTokens(r.namespaced(class.Text))
		if imported[class.Text] {
			name = name[len(name)-1:]
		}
		f.Override(i, i, name)
		if f.isImported(i) {
			imported[class.Text] = true
		}
	}
}

func (r phpUnitNamespaced) namespaced(class string) string {
	if name, ok := r.renamed[token.ToLowerASCII(class)]; ok {
		return name
	}
	return strings.ReplaceAll(class, string(rune(token.CharUnderscore)), token.TextNamespaceSeparator)
}

// isImported tells whether the name that starts at a place, or after a \ before it, is in a use statement.
func (f *file) isImported(i int) bool {
	before := f.Prev(i)
	if f.At(before).Is(token.NamespaceSeparator) {
		before = f.Prev(before)
	}
	return f.At(before).Is(token.Use)
}
