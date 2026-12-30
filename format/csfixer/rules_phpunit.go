package csfixer

var phpUnitRules = []definition{
	{name: rulePhpUnitAssertNewNames, priority: -10, risky: true, build: plain(phpUnitAssertNewNames{phpUnitCandidate})},
	{name: rulePhpUnitAttributes, priority: 8, build: newPhpUnitAttributes},
	{name: rulePhpUnitConstruct, priority: -8, risky: true, build: newPhpUnitConstruct},
	{name: rulePhpUnitDataProviderMethodOrder, priority: 64, build: newPhpUnitDataProviderMethodOrder},
	{name: rulePhpUnitDataProviderName, priority: 0, risky: true, build: newPhpUnitDataProviderName},
	{name: rulePhpUnitDataProviderReturnType, priority: 9, risky: true, build: plain(phpUnitDataProviderReturnType{phpUnitCandidate})},
	{name: rulePhpUnitDataProviderStatic, priority: 0, risky: true, build: newPhpUnitDataProviderStatic},
	{name: rulePhpUnitDedicateAssert, priority: -9, risky: true, build: newPhpUnitDedicateAssert},
	{name: rulePhpUnitDedicateAssertInternalType, priority: -16, risky: true, build: newPhpUnitDedicateAssertInternalType},
	{name: rulePhpUnitExpectation, priority: 0, risky: true, build: newPhpUnitExpectation},
	{name: rulePhpUnitInternalClass, priority: 68, build: newPhpUnitInternalClass},
	{name: rulePhpUnitMock, priority: 0, risky: true, build: newPhpUnitMock},
	{name: rulePhpUnitMockShortWillReturn, priority: 0, risky: true, build: plain(phpUnitMockShortWillReturn{phpUnitCandidate})},
	{name: rulePhpUnitNamespaced, priority: 2, risky: true, build: newPhpUnitNamespaced},
	{name: rulePhpUnitNoExpectationAnnotation, priority: 10, risky: true, build: newPhpUnitNoExpectationAnnotation},
	{name: rulePhpUnitSizeClass, priority: 9, build: newPhpUnitSizeClass},
	{name: rulePhpUnitStrict, priority: 0, risky: true, build: newPhpUnitStrict},
	{name: rulePhpUnitTestAnnotation, priority: 10, risky: true, build: newPhpUnitTestAnnotation},
	{name: rulePhpUnitTestCaseStaticMethodCalls, priority: 0, risky: true, build: newPhpUnitTestCaseStaticMethodCalls},
	{name: rulePhpUnitTestClassRequiresCovers, priority: 9, build: plain(phpUnitTestClassRequiresCovers{phpUnitCandidate})},
}
