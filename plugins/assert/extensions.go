package assert

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
)

func Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{cb: cb}
		beberlei := r.beberlei()
		chained := newChains(cb, beberlei)
		return analyzer.Extensions{Specifiers: slices.Concat(
			extension.Specifiers(slices.Concat(r.webmozart().rules(), beberlei.rules())),
			[]analyzer.TypeSpecifyingExtension{chainAssertion{chained}, lazyAssertion{chained}},
		)}
	}
}
