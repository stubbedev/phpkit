package codeigniter

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	modelFunction   = "model"
	configFunction  = "config"
	serviceFunction = "service"
	singleService   = "single_service"
	getMethod       = "get"
	findMethod      = "find"
	findAllMethod   = "findAll"
	firstMethod     = "first"
	asArrayMethod   = "asArray"
	asObjectMethod  = "asObject"
	joinMethod      = "join"
	selectPrefix    = "select"
	componentModels = "models"
	componentModel  = "model"
	componentConfig = configFunction
	returnTypeProp  = "returnType"
	tableProp       = "table"
	castsProp       = "casts"
	datamapProp     = "datamap"
	datesProp       = "dates"
	returnsArray    = "array"
	returnsObject   = "object"
	getterPrefix    = "get"
	privateGetter   = "_get"
	wordSeparators  = "_-"
	componentArg    = 0
	aliasArg        = 1
	paramName       = "name"
	paramComponent  = "component"
	paramAlias      = "alias"
)

var serviceClasses = [...]string{classAppServices, classServices}

type resolver struct {
	cb      *codex.Codebase
	app     *App
	arena   *types.Arena
	rows    extension.Memo[types.Type]
	models  extension.Once[map[string]string]
	props   extension.Members[types.Type]
	methods extension.Members[analyzer.ResolvedMethod]
}

func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{
			cb: cb, app: app, arena: types.NewArena(), rows: extension.NewMemo[types.Type](cb),
			models: extension.NewOnce[map[string]string](cb), props: extension.NewMembers[types.Type](cb), methods: extension.NewMembers[analyzer.ResolvedMethod](cb),
		}
		return analyzer.Extensions{
			ReturnTypes: extension.ReturnTypes([]extension.Return{
				{On: []analyzer.Callee{{Name: modelFunction}}, Of: r.named(r.model)},
				{On: []analyzer.Callee{{Name: configFunction}}, Of: r.named(r.config)},
				{On: []analyzer.Callee{{Name: serviceFunction}, {Name: singleService}}, Of: r.service},
				{On: extension.Callees(classFactories, getMethod), Of: r.factory},
				{On: extension.Callees(classBaseModel, findMethod), Of: r.find},
				{On: extension.Callees(classBaseModel, findAllMethod), Of: r.findAll},
				{On: extension.Callees(classBaseModel, firstMethod), Of: r.first},
			}, requestReturns()),
			Methods: []analyzer.MethodsExtension{r}, Properties: []analyzer.PropertiesExtension{r},
		}
	}
}

func (r *resolver) model(name string) (string, bool) {
	if class, ok := extension.Canonical(r.cb, name); ok && strings.Contains(name, token.TextNamespaceSeparator) {
		return class, true
	}
	return extension.Canonical(r.cb, r.app.namespace+modelsNamespace+name)
}

func (r *resolver) config(name string) (string, bool) {
	if class, ok := extension.Canonical(r.cb, name); ok && strings.Contains(name, token.TextNamespaceSeparator) {
		return class, true
	}
	if class, ok := extension.Canonical(r.cb, configNamespace+name); ok {
		return class, true
	}
	return extension.Canonical(r.cb, frameworkConfigNS+name)
}

func (r *resolver) named(resolve func(string) (string, bool)) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		return r.resolved(c.Arena, resolve, extension.ArgNamed(c, 0, paramName))
	}
}

func (r *resolver) resolved(dst *types.Arena, resolve func(string) (string, bool), arg types.Type) (types.Type, bool) {
	name, ok := extension.Text(arg)
	if !ok {
		return types.Type{}, false
	}
	class, ok := resolve(name)
	if !ok {
		return dst.Null(), true
	}
	return dst.Named(class, types.Exact), true
}

func (r *resolver) factory(c analyzer.Call) (types.Type, bool) {
	component, alias := extension.ArgNamed(c, componentArg, paramComponent), extension.ArgNamed(c, aliasArg, paramAlias)
	if component.Kind() != types.KindStringLit || alias.IsNil() {
		return types.Type{}, false
	}
	switch strings.ToLower(component.Literal()) {
	case componentModels, componentModel:
		return r.resolved(c.Arena, r.model, alias)
	case componentConfig:
		return r.resolved(c.Arena, r.config, alias)
	}
	return types.Type{}, false
}

func (r *resolver) service(c analyzer.Call) (types.Type, bool) {
	name := extension.ArgNamed(c, 0, paramName)
	if name.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	_, look, ok := r.serviceMethod(name.Literal())
	if !ok {
		return c.Arena.Null(), true
	}
	return look.Type(c.Arena), true
}

func (r *resolver) serviceMethod(name string) (codex.Class, codex.Lookup, bool) {
	for _, class := range serviceClasses {
		k, ok := r.cb.Class(class)
		if !ok {
			continue
		}
		look, ok := k.Method(name)
		if ok && look.Member().Flags()&symbols.Static != 0 && look.Visibility() == symbols.Public && !strings.EqualFold(look.Declaring().Name(), classBaseService) {
			return k, look, true
		}
	}
	return codex.Class{}, codex.Lookup{}, false
}
