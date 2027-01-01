package magento

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	named "github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	getWord         = "get"
	createMethod    = "create"
	getObjectMethod = "getObject"
	magicSet        = "set"
	magicUnset      = "uns"
	magicHas        = "has"
	magicPrefix     = 3
	indexParam      = "index"
	valueParam      = "value"
)

var objectManagerCallees = []analyzer.Callee{
	{Class: classObjectManager, Name: getWord},
	{Class: classObjectManager, Name: createMethod},
	{Class: classTestObjectManager, Name: getObjectMethod},
}

func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		return analyzer.Extensions{
			ReturnTypes: []analyzer.ReturnTypeExtension{&objectManager{cb: cb, app: app, resolved: named.NewMemo[string](cb)}},
			Methods:     []analyzer.MethodsExtension{dataObject{}},
		}
	}
}

type objectManager struct {
	cb       *codex.Codebase
	app      *App
	resolved named.Memo[string]
}

func (*objectManager) Callees() []analyzer.Callee { return objectManagerCallees }

func (o *objectManager) ReturnType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	switch arg := c.Args[0]; arg.Kind() {
	case types.KindClassStringLit:
		return c.Arena.Named(o.implementation(arg.Class()), types.Exact), true
	case types.KindStringLit:
		k, ok := o.cb.Class(className(arg.Literal()))
		if !ok {
			return types.Type{}, false
		}
		return c.Arena.Named(o.implementation(k.Name()), types.Exact), true
	}
	return types.Type{}, false
}

func (o *objectManager) implementation(name string) string {
	return o.resolved.Get(token.ToLowerASCII(name), func() string { return o.preferred(name) })
}

func (o *objectManager) preferred(name string) string {
	impl := name
	for range len(o.app.preferences) {
		next, ok := o.app.preferences[token.ToLowerASCII(impl)]
		if !ok {
			break
		}
		k, ok := o.cb.Class(next.typ)
		if !ok || !k.Extends(impl) || token.EqualFoldASCII(k.Name(), impl) {
			break
		}
		impl = k.Name()
	}
	return strings.Clone(impl)
}

type dataObject struct{}

func (dataObject) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if len(x.Name) <= magicPrefix || !x.Class.Extends(classDataObject) {
		return analyzer.ResolvedMethod{}, false
	}
	switch x.Name[:magicPrefix] {
	case getWord:
		return analyzer.ResolvedMethod{Callable: accessor(dst, indexParam, dst.Mixed(types.MixedAny))}, true
	case magicSet:
		return analyzer.ResolvedMethod{Callable: accessor(dst, valueParam, x.Receiver)}, true
	case magicUnset:
		return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: x.Receiver})}, true
	case magicHas:
		return analyzer.ResolvedMethod{Callable: dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Return: dst.Bool()})}, true
	}
	return analyzer.ResolvedMethod{}, false
}

func accessor(dst *types.Arena, param string, returns types.Type) types.Type {
	params := [...]types.Type{dst.Param(types.ParamSpec{Type: dst.Mixed(types.MixedAny), Name: param, Optional: true})}
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: params[:], Return: returns})
}
