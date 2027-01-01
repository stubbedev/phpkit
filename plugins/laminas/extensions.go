package laminas

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodGet      = "get"
	methodBuild    = "build"
	methodPlugin   = "plugin"
	methodQuery    = "query"
	methodCreate   = "createService"
	getterPrefix   = "get"
	wordSeparator  = "_"
	queryPrepare   = "prepare"
	queryExecute   = "execute"
	pluginArgument = "arguments"
	paramID        = "id"
	paramName      = "name"
	paramMode      = "parametersOrQueryMode"
	paramPrototype = "resultPrototype"
	modeArg        = 1
	prototypeArg   = 2
)

type resolver struct {
	cb  *codex.Codebase
	app *App
}

type pluginHost struct {
	class   string
	section section
}

var pluginHosts = [...]pluginHost{
	{classAbstractController, controllerPlugins},
	{classPhpRenderer, viewHelpers},
}

func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := resolver{cb: cb, app: app}
		pluginCallees := make([]analyzer.Callee, 0, len(pluginHosts))
		for _, h := range pluginHosts {
			pluginCallees = append(pluginCallees, analyzer.Callee{Class: h.class, Name: methodPlugin})
		}
		return analyzer.Extensions{
			ReturnTypes: extension.ReturnTypes([]extension.Return{
				{On: extension.Callees(extension.ClassPsrContainer, methodGet), Of: r.containerGet(paramID)},
				{On: extension.Callees(classServiceLocator, methodBuild), Of: r.containerGet(paramName)},
				{On: pluginCallees, Of: r.pluginGet},
				{On: extension.Callees(classDbAdapter, methodQuery), Of: dbQuery},
			}),
			Methods:    []analyzer.MethodsExtension{r},
			Properties: []analyzer.PropertiesExtension{r},
		}
	}
}

func (r resolver) containerGet(param string) func(analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		name, ok := extension.Text(extension.ArgNamed(c, 0, param))
		if !ok {
			return types.Type{}, false
		}
		return r.service(c.Arena, r.managerOf(c.Callee.Class), name)
	}
}

func (r resolver) managerOf(class string) section {
	k, ok := r.cb.Class(class)
	if !ok {
		return services
	}
	for s := services + 1; s < numSections; s++ {
		if k.Extends(sections[s].manager) {
			return s
		}
	}
	return services
}

func (r resolver) pluginGet(c analyzer.Call) (types.Type, bool) {
	name, ok := extension.Text(extension.ArgNamed(c, 0, paramName))
	s, hosted := r.hostOf(c.Callee.Class)
	if !ok || !hosted {
		return types.Type{}, false
	}
	return r.service(c.Arena, s, name)
}

func (r resolver) hostOf(class string) (section, bool) {
	k, ok := r.cb.Class(class)
	if !ok {
		return services, false
	}
	return hostSection(k)
}

func hostSection(k codex.Class) (section, bool) {
	for _, h := range pluginHosts {
		if k.Extends(h.class) {
			return h.section, true
		}
	}
	return services, false
}

func (r resolver) service(dst *types.Arena, s section, name string) (types.Type, bool) {
	g := &r.app.registries[s]
	target := name
	for range maxDepth {
		next, ok := g[Alias][target]
		if !ok {
			break
		}
		target = next
	}
	if class, ok := g[Invokable][target]; ok {
		target = class
	}
	if k, ok := r.cb.Class(target); ok {
		return dst.Named(k.Name(), types.Exact), true
	}
	factory, ok := g[Factory][target]
	if !ok {
		return types.Type{}, false
	}
	return r.created(dst, factory)
}

func (r resolver) created(dst *types.Arena, factory string) (types.Type, bool) {
	k, ok := r.cb.Class(factory)
	if !ok {
		return types.Type{}, false
	}
	for _, name := range [...]string{token.TextInvoke, methodCreate} {
		look, ok := k.Method(name)
		if !ok {
			continue
		}
		if t := look.Type(dst); specific(t) {
			return t, true
		}
	}
	return types.Type{}, false
}

func specific(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for i := range t.NumAtoms() {
		if kind := t.Atom(i).Kind(); kind == types.KindMixed || kind == types.KindObject {
			return false
		}
	}
	return true
}

func (r resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	s, ok := hostSection(x.Class)
	if !ok {
		return analyzer.ResolvedMethod{}, false
	}
	plugin, ok := r.service(dst, s, x.Name)
	if !ok {
		return analyzer.ResolvedMethod{}, false
	}
	return r.invocation(dst, plugin), true
}

func (r resolver) invocation(dst *types.Arena, plugin types.Type) analyzer.ResolvedMethod {
	if plugin.Kind() == types.KindNamed {
		if k, ok := r.cb.Class(plugin.Class()); ok {
			if look, ok := k.Method(token.TextInvoke); ok {
				return extension.Forwarded(k, look, extension.BoundCallable(dst, look, extension.Late(plugin)))
			}
		}
	}
	return analyzer.ResolvedMethod{Callable: extension.Variadic(dst, pluginArgument, plugin)}
}

func (r resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classAbstractOptions) {
		return types.Type{}, false
	}
	look, ok := x.Class.Method(getterPrefix + strings.ReplaceAll(x.Name, wordSeparator, token.TextNone))
	if !ok {
		return types.Type{}, false
	}
	return look.Type(dst), true
}

func dbQuery(c analyzer.Call) (types.Type, bool) {
	dst := c.Arena
	mode := extension.ArgNamed(c, modeArg, paramMode)
	if mode.IsNil() {
		return dst.Named(classDbStatement, types.Exact), true
	}
	switch {
	case mode.Kind() == types.KindStringLit && mode.Literal() == queryPrepare:
		return dst.Named(classDbStatement, types.Exact), true
	case mode.Kind() == types.KindStringLit && mode.Literal() == queryExecute, parameters(mode):
		set := dst.Named(classDbResultSet, types.Exact)
		if prototype := extension.ArgNamed(c, prototypeArg, paramPrototype); prototype.Kind() == types.KindNamed {
			set = dst.Import(prototype)
		}
		return dst.Union(set, dst.Named(classDbResult, types.Exact)), true
	}
	return types.Type{}, false
}

func parameters(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return true
	case types.KindNamed:
		return strings.EqualFold(t.Class(), classDbParameters)
	}
	return false
}
