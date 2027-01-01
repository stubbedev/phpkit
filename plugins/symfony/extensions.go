package symfony

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type resolver struct {
	cb       *codex.Codebase
	app      *App
	arena    *types.Arena
	services extension.Memo[types.Type]
	commands map[string][]int
	consoles extension.Memo[*console]
	forms    extension.Once[map[string]types.Type]
	messages extension.Once[map[string]types.Type]
	lower    []byte
}

func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{cb: cb, app: app, arena: types.NewArena(), services: extension.NewMemo[types.Type](cb)}
		r.commands, r.consoles = commandIndex(app.commands), extension.NewMemo[*console](cb)
		r.forms, r.messages = extension.NewOnce[map[string]types.Type](cb), extension.NewOnce[map[string]types.Type](cb)
		return analyzer.Extensions{
			ReturnTypes: extension.ReturnTypes(r.containerReturns(), r.httpReturns(), r.consoleReturns(), r.formReturns(), r.messengerReturns()),
			Checks:      extension.Checks(r.containerChecks(), r.consoleChecks()),
			Guards:      []analyzer.GuardingExtension{&serviceGuards{r: r}},
		}
	}
}

func (r *resolver) lowered(class string) []byte {
	r.lower = token.AppendLowerASCII(r.lower[:0], class)
	return r.lower
}

func (r *resolver) inherited(k codex.Class, in map[string]types.Type) (types.Type, bool) {
	for decl := range extension.Declarations(k) {
		if t, ok := in[string(r.lowered(decl.Name()))]; ok {
			return t, true
		}
	}
	return types.Type{}, false
}

func textArg(c analyzer.Call, param string) (string, bool) {
	return extension.Text(extension.ArgNamed(c, 0, param))
}

func (r *resolver) intConstant(class, name string) (int64, bool) {
	k, ok := r.cb.Class(class)
	if !ok {
		return 0, false
	}
	look, ok := k.Constant(name)
	if !ok {
		return 0, false
	}
	v := look.Member().Value()
	if v.Kind() != types.KindIntLit {
		return 0, false
	}
	return v.IntValue(), true
}
