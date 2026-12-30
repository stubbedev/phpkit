package twig

import (
	"strings"

	"github.com/stubbedev/phpkit/plugins/calling"
)

const (
	namespaceTwig    = `Twig\`
	classExtension   = `Twig\Extension\ExtensionInterface`
	classRuntime     = `Twig\Extension\RuntimeExtensionInterface`
	extensionMethods = "getFilters getFunctions getTests getTokenParsers getNodeVisitors getOperators getExpressionParsers getGlobals"
)

// calls tells what Twig runs of an application, beside what a template names. What a runtime has is
// for filters and the like, so that one of its methods may be run where nothing is known to name it.
func calls() calling.Rules {
	return calling.Rules{
		Own: []string{namespaceTwig},
		Conventions: []calling.Convention{
			{Kind: calling.Template, Base: classExtension, Methods: calling.Methods{Each: strings.Fields(extensionMethods)}},
			{Kind: calling.Template, Base: classRuntime, Methods: calling.Methods{Each: []string{calling.Any}}, Certainty: calling.Possible},
		},
	}
}
