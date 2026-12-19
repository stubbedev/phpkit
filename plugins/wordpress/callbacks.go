package wordpress

import (
	"fmt"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	addAction           = "add_action"
	addFilter           = "add_filter"
	callbackArg         = 1
	acceptedArgsArg     = 3
	defaultAcceptedArgs = 1

	codeHookArguments = "wordpress-hook-arguments"
	codeActionReturn  = "wordpress-action-return"
	codeFilterReturn  = "wordpress-filter-return"
	fmtHookArguments  = "callback expects %s, $accepted_args is set to %d"
	fmtActionReturn   = "action callback returns %s but should not return anything"
	fmtFilterReturn   = "filter callback return statement is missing"
	idArgumentsCount  = "arguments.count"
	idReturnVoid      = "return.void"
	idReturnMissing   = "return.missing"

	expectsOne         = "%d parameter"
	expectsMany        = "%d parameters"
	expectsRange       = "%d-%d parameters"
	expectsAtLeastOne  = "at least %d parameter"
	expectsAtLeastMany = "at least %d parameters"
)

var (
	HookArguments = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeHookArguments, Format: fmtHookArguments, PHPStan: idArgumentsCount})
	ActionReturn  = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeActionReturn, Format: fmtActionReturn, PHPStan: idReturnVoid})
	FilterReturn  = analyzer.RegisterCode(analyzer.CodeSpec{Name: codeFilterReturn, Format: fmtFilterReturn, PHPStan: idReturnMissing})
)

type callback struct {
	min, max int
	variadic bool
	returns  types.Type
}

func (cb callback) accepts(n int) bool {
	return n >= cb.min && (n <= cb.max || cb.variadic) || cb.min == 0 && n == 1
}

func (cb callback) expects() string {
	switch {
	case cb.variadic && cb.min == 1:
		return fmt.Sprintf(expectsAtLeastOne, cb.min)
	case cb.variadic:
		return fmt.Sprintf(expectsAtLeastMany, cb.min)
	case cb.min != cb.max:
		return fmt.Sprintf(expectsRange, cb.min, cb.max)
	case cb.min == 1:
		return fmt.Sprintf(expectsOne, cb.min)
	}
	return fmt.Sprintf(expectsMany, cb.min)
}

type returnRule func(c analyzer.Call, returns types.Type) bool

type hookCallbacks struct {
	cb *codex.Codebase
}

func (h hookCallbacks) returns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(token.TextNone, addAction), Of: h.checked(actionReturns)},
		{On: extension.Callees(token.TextNone, addFilter), Of: h.checked(filterReturns)},
	}
}

func (h hookCallbacks) checked(rule returnRule) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		h.check(c, rule)
		return types.Type{}, false
	}
}

func (h hookCallbacks) check(c analyzer.Call, rule returnRule) {
	if len(c.Args) <= callbackArg || named(c) {
		return
	}
	cb, ok := h.callback(c.Args[callbackArg])
	if !ok || !cb.returns.IsNil() && rule(c, cb.returns) {
		return
	}
	accepted := defaultAcceptedArgs
	if len(c.Args) > acceptedArgsArg {
		n := c.Args[acceptedArgsArg]
		if n.Kind() != types.KindIntLit {
			return
		}
		accepted = int(n.IntValue())
	}
	if !cb.accepts(accepted) {
		c.Report(HookArguments, callbackArg, cb.expects(), accepted)
	}
}

func named(c analyzer.Call) bool {
	for _, name := range c.Names {
		if name != token.TextNone {
			return true
		}
	}
	return false
}

func (h hookCallbacks) callback(t types.Type) (callback, bool) {
	switch t.Kind() {
	case types.KindCallable:
		return callableCallback(t)
	case types.KindStringLit:
		fn, ok := h.cb.Function(t.Literal())
		if !ok {
			return callback{}, false
		}
		return functionCallback(fn), true
	}
	return callback{}, false
}

func callableCallback(t types.Type) (callback, bool) {
	if !t.HasSignature() {
		return callback{}, false
	}
	cb := callback{returns: t.Return()}
	for p := range t.Elems() {
		cb.count(!p.Optional() && !p.Variadic(), p.Variadic())
	}
	return cb, true
}

func functionCallback(fn codex.Member) callback {
	cb := callback{returns: fn.Type()}
	for i := range fn.NumParams() {
		flags := fn.Param(i).Flags()
		cb.count(flags&(symbols.Optional|symbols.Variadic) == 0, flags&symbols.Variadic != 0)
	}
	return cb
}

func (cb *callback) count(required, variadic bool) {
	cb.max++
	if required {
		cb.min++
	}
	cb.variadic = cb.variadic || variadic
}

func actionReturns(c analyzer.Call, returns types.Type) bool {
	switch returns.Kind() {
	case types.KindVoid, types.KindNever, types.KindMixed:
		return false
	}
	c.Report(ActionReturn, callbackArg, returns)
	return true
}

func filterReturns(c analyzer.Call, returns types.Type) bool {
	if returns.Kind() != types.KindVoid {
		return false
	}
	c.Report(FilterReturn, callbackArg)
	return true
}
