package phpunit

import (
	"strings"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/mocking"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	attributesNS     = `PHPUnit\Framework\Attributes\`
	attributeTest    = attributesNS + `Test`
	aroundTests      = "Before After BeforeClass AfterClass PreCondition PostCondition"
	testStart        = "test"
	aroundTest       = "setUp tearDown setUpBeforeClass tearDownAfterClass assertPreConditions assertPostConditions onNotSuccessfulTest"
	methodConfigured = "method"
	methodOnly       = "onlyMethods"
	methodAdd        = "setMethods"
	docTags          = "@test @before @after @beforeClass @afterClass @preCondition @postCondition"
)

var doubles = mocking.Doubles{
	Making: []string{
		methodCreateMock, methodCreateConfiguredMock, methodCreatePartialMock, methodCreateTestProxy, methodGetMockForAbstractClass,
		methodCreateMockIntersection, methodCreateStub, methodCreateConfiguredStub, methodCreateStubIntersection, methodGetMockBuilder,
	},
	Naming: []string{methodConfigured, methodOnly, methodAdd},
}

// calls tells what PHPUnit runs: the tests, what is around them, and what gives them data.
func calls() calling.Rules {
	rules := calling.Rules{
		Own: []string{functionPrefix},
		Conventions: []calling.Convention{
			{Kind: calling.Test, Base: ClassTestCase, Methods: calling.Methods{Each: append([]string{testStart + calling.Any}, strings.Fields(aroundTest)...)}},
		},
		Marking: []calling.Marking{
			{Kind: calling.Test, Attribute: attributeTest},
		},
		Code: []calling.Code{doubles.Code(), {In: func(_, src string) bool {
			return strings.Contains(src, testStart)
		}, Read: documentedTests}},
	}
	for name := range strings.FieldsSeq(aroundTests) {
		rules.Marking = append(rules.Marking, calling.Marking{Kind: calling.Test, Attribute: attributesNS + name})
	}
	return rules
}

// documentedTests finds the tests that a docblock marks, and the data that one names.
func documentedTests(in calling.Reading, found *calling.Found) {
	p := providers{}
	src := codex.Source{Text: in.Src, Names: in.Names}
	for class, m := range in.Methods() {
		if !in.Below(class, ClassTestCase) {
			continue
		}
		p.pending = attributed(p.annotated(p.pending[:0], class, m, in.Src), class, m, src)
		for _, of := range p.pending {
			found.Run(calling.Call{Kind: calling.Test, Runs: calling.Target{Class: strings.TrimPrefix(of.class, token.TextNamespaceSeparator), Method: of.method}, At: of.at})
		}
		words := strings.Fields(m.Doc().Text(in.Src))
		for tag := range strings.FieldsSeq(docTags) {
			for _, word := range words {
				if word == tag {
					found.Run(calling.Call{Kind: calling.Test, Runs: calling.Target{Class: class, Method: m.Name().Span().Text(in.Src)}, At: m.Name().Span(), Itself: true})
				}
			}
		}
	}
}
