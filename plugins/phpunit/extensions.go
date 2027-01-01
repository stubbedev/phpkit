package phpunit

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

type resolver struct {
	cb    *codex.Codebase
	parts []types.Type
}

func Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{cb: cb}
		return analyzer.Extensions{
			ReturnTypes:  extension.ReturnTypes(r.mockReturns()),
			Specifiers:   extension.Specifiers(r.assertRules()),
			Declarations: []analyzer.DeclarationExtension{newProviders(cb)},
		}
	}
}
