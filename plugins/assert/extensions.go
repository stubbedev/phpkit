package assert

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
)

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb}
	return analyzer.Extensions{Specifiers: extension.Specifiers(slices.Concat(r.webmozart().rules(), r.beberlei().rules()))}
}
