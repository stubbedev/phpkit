package cakephp

import (
	"cmp"
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	findMethod       = "find"
	getTargetMethod  = "getTarget"
	fetchTableMethod = "fetchTable"
	getMethod        = "get"
	loadComponent    = "loadComponent"
	loadHelper       = "loadHelper"
	templateEntity   = "TEntity"
	entityArg        = 1
	defaultTableProp = "defaultTable"
	entityClassProp  = "_entityClass"
	tableNameProp    = "_table"
	findByPrefix     = "findBy"
	findAllByPrefix  = "findAllBy"
	accessorPrefix   = "_get"
	magicArguments   = "args"
	finderList       = "list"
	paramType        = "type"
	paramAlias       = "alias"
	paramName        = "name"
)

type resolver struct {
	cb       *codex.Codebase
	app      *App
	arena    *types.Arena
	names    [registries]extension.Memo[string]
	entities extension.Memo[string]
	tablesOf extension.Once[map[string]string]
	rebound  extension.Members[types.Type]
	props    extension.Members[types.Type]
	methods  extension.Members[analyzer.ResolvedMethod]
}

func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) analyzer.Extensions {
		r := &resolver{
			cb: cb, app: app, arena: types.NewArena(), entities: extension.NewMemo[string](cb), tablesOf: extension.NewOnce[map[string]string](cb),
			rebound: extension.NewMembers[types.Type](cb), props: extension.NewMembers[types.Type](cb), methods: extension.NewMembers[analyzer.ResolvedMethod](cb),
		}
		for in := range r.names {
			r.names[in] = extension.NewMemo[string](cb)
		}
		return analyzer.Extensions{
			ReturnTypes: extension.ReturnTypes([]extension.Return{
				{On: []analyzer.Callee{{Class: classTable}}, Of: r.tableReturn},
				{On: extension.Callees(classAssociation, findMethod), Of: r.associationFind},
				{On: extension.Callees(classAssociation, getTargetMethod), Of: r.associationTarget},
				{On: extension.Callees(classLocatorAware, fetchTableMethod), Of: r.fetchTable},
				{On: extension.Callees(classLocator, getMethod), Of: r.registered(tables, paramAlias)},
				{On: extension.Callees(classController, loadComponent), Of: r.registered(components, paramName)},
				{On: extension.Callees(classView, loadHelper), Of: r.registered(helpers, paramName)},
			}, r.collectionReturns()),
			Methods:    []analyzer.MethodsExtension{r},
			Properties: []analyzer.PropertiesExtension{r},
		}
	}
}

func (r *resolver) tableReturn(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	return r.found(c, k)
}

// found is what a method of the table returns. The list finder makes an array of
// keys and values, not of entities.
func (r *resolver) found(c analyzer.Call, k codex.Class) (types.Type, bool) {
	if strings.EqualFold(c.Callee.Name, findMethod) {
		finder := extension.ArgNamed(c, 0, paramType)
		if !finder.IsNil() && (finder.Kind() != types.KindStringLit || strings.EqualFold(finder.Literal(), finderList)) {
			return c.Arena.Named(classSelectQuery, types.Exact, c.Arena.Mixed(types.MixedAny)), true
		}
	}
	return extension.Imported(c.Arena, r.reboundReturn(k, c.Callee.Name))
}

func (r *resolver) reboundReturn(k codex.Class, method string) types.Type {
	return r.rebound.Get(k.Name(), method, func() types.Type { return r.rebind(k, method) })
}

func (r *resolver) rebind(k codex.Class, method string) types.Type {
	if _, ok := r.declaredEntity(k); ok {
		return types.Type{}
	}
	entity, ok := r.entity(k)
	if !ok {
		return types.Type{}
	}
	look, ok := k.Method(method)
	if !ok || !strings.EqualFold(look.Declaring().Name(), classTable) {
		return types.Type{}
	}
	e := r.arena.Named(entity, types.Exact)
	found := false
	out := r.arena.Map(look.Member().Type(), func(atom types.Type) (types.Type, bool) {
		if atom.Kind() == types.KindTemplate && atom.Name() == templateEntity && strings.EqualFold(atom.Owner(), classTable) {
			found = true
			return e, true
		}
		return types.Type{}, false
	})
	if !found || types.HasTemplate(out) {
		return types.Type{}
	}
	return out
}

func (r *resolver) target(receiver types.Type) (codex.Class, bool) {
	arg, ok := extension.TypeArg(receiver)
	if !ok || arg.Kind() != types.KindNamed {
		return codex.Class{}, false
	}
	k, ok := r.cb.Class(arg.Class())
	if !ok || strings.EqualFold(k.Name(), classTable) {
		return codex.Class{}, false
	}
	return k, true
}

func (r *resolver) associationFind(c analyzer.Call) (types.Type, bool) {
	k, ok := r.target(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return r.found(c, k)
}

func (r *resolver) associationTarget(c analyzer.Call) (types.Type, bool) {
	k, ok := r.target(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

func (r *resolver) registered(in registry, param string) func(c analyzer.Call) (types.Type, bool) {
	return func(c analyzer.Call) (types.Type, bool) {
		name := extension.ArgNamed(c, 0, param)
		if name.Kind() != types.KindStringLit {
			return types.Type{}, false
		}
		class, ok := r.lookup(in, name.Literal())
		if !ok {
			return types.Type{}, false
		}
		return c.Arena.Named(class, types.Exact), true
	}
}

func (r *resolver) fetchTable(c analyzer.Call) (types.Type, bool) {
	if alias := extension.ArgNamed(c, 0, paramAlias); !alias.IsNil() && alias.Kind() != types.KindNull {
		return r.registered(tables, paramAlias)(c)
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	_, class, ok := r.defaultTable(k)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(class, types.Exact), true
}

func (r *resolver) defaultTable(k codex.Class) (alias, class string, ok bool) {
	if look, found := k.Property(defaultTableProp); found {
		if v := look.Member().Value(); v.Kind() == types.KindStringLit {
			_, alias = pluginSplit(v.Literal())
			class, ok = r.lookup(tables, v.Literal())
			return alias, class, ok
		}
	}
	if !k.Extends(classController) {
		return token.TextNone, token.TextNone, false
	}
	name := k.Name()
	namespace := lexer.Namespace(name)
	base, _, found := strings.CutLast(namespace, dirController)
	if !found {
		return token.TextNone, token.TextNone, false
	}
	alias = strings.TrimSuffix(shortName(name), suffixControl)
	class = r.existing(base + token.TextNamespaceSeparator + dirModelTable + token.TextNamespaceSeparator + alias + suffixTable)
	return alias, class, class != token.TextNone
}

func (r *resolver) entity(k codex.Class) (string, bool) {
	e := r.entities.Get(k.Name(), func() string { return strings.Clone(r.entityOf(k)) })
	return e, e != token.TextNone
}

func (r *resolver) entityOf(k codex.Class) string {
	if class, ok := r.declaredEntity(k); ok {
		return r.existing(class)
	}
	for t := range r.discovered(k) {
		if t.entity != token.TextNone {
			class, _ := r.lookup(entities, t.entity)
			return class
		}
	}
	if look, ok := k.Property(entityClassProp); ok {
		switch v := look.Member().Value(); v.Kind() {
		case types.KindClassStringLit:
			return r.existing(v.Class())
		case types.KindStringLit:
			class, _ := r.lookup(entities, v.Literal())
			return class
		}
	}
	models, name, ok := strings.CutLast(k.Name(), token.TextNamespaceSeparator)
	if !ok {
		return r.existing(classEntity)
	}
	namespace, _, ok := strings.CutLast(models, token.TextNamespaceSeparator)
	if !ok || strings.EqualFold(k.Name(), classTable) {
		return r.existing(classEntity)
	}
	conventional := namespace + token.TextNamespaceSeparator + dirEntity + token.TextNamespaceSeparator + classify(underscore(strings.TrimSuffix(name, suffixTable)))
	return cmp.Or(r.existing(conventional), r.existing(classEntity))
}

func (r *resolver) declaredEntity(k codex.Class) (string, bool) {
	args, _ := k.ArgsOf(classTable)
	if len(args) <= entityArg || args[entityArg].Kind() != types.KindNamed || strings.EqualFold(args[entityArg].Class(), classEntityInterface) {
		return token.TextNone, false
	}
	return args[entityArg].Class(), true
}

func (r *resolver) discovered(k codex.Class) iter.Seq[*table] {
	return func(yield func(*table) bool) {
		if t, ok := r.app.tables[k.Name()]; ok && !yield(t) {
			return
		}
		for a := range k.Ancestors() {
			if t, ok := r.app.tables[a.Name()]; ok && a.Name() != k.Name() && !yield(t) {
				return
			}
		}
	}
}

func (r *resolver) dbTable(k codex.Class) string {
	for t := range r.discovered(k) {
		if t.name != token.TextNone {
			return t.name
		}
	}
	if look, ok := k.Property(tableNameProp); ok {
		if v := look.Member().Value(); v.Kind() == types.KindStringLit {
			return v.Literal()
		}
	}
	return underscore(strings.TrimSuffix(shortName(k.Name()), suffixTable))
}

func (r *resolver) tableOf(entity string) (codex.Class, bool) {
	name, ok := r.tablesOf.Get(r.entityTables)[entity]
	if !ok {
		return codex.Class{}, false
	}
	return r.cb.Class(name)
}

func (r *resolver) entityTables() map[string]string {
	tablesOf := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(r.app.tables)) {
		k, ok := r.cb.Class(name)
		if !ok {
			continue
		}
		if e, ok := r.entity(k); ok && !strings.EqualFold(e, classEntity) {
			if _, taken := tablesOf[e]; !taken {
				tablesOf[e] = name
			}
		}
	}
	return tablesOf
}

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	k := x.Class
	if k.Extends(classAssociation) {
		target, ok := r.target(x.Receiver)
		if !ok {
			return types.Type{}, false
		}
		k = target
	}
	return extension.Imported(dst, r.props.Get(k.Name(), x.Name, func() types.Type { return r.property(k, x.Name) }))
}

type magicProperty struct {
	class    string
	property func(r *resolver, k codex.Class, name string) types.Type
}

var magicProperties = [...]magicProperty{
	{classTable, (*resolver).associationProperty},
	{classController, (*resolver).controllerProperty},
	{classComponent, (*resolver).componentProperty},
	{classView, (*resolver).helperProperty},
	{classEntityInterface, (*resolver).entityProperty},
}

func (r *resolver) property(k codex.Class, name string) types.Type {
	for _, m := range magicProperties {
		if k.Extends(m.class) {
			return m.property(r, k, name)
		}
	}
	return types.Type{}
}

func (r *resolver) associationProperty(k codex.Class, name string) types.Type {
	for t := range r.discovered(k) {
		for _, a := range t.associations {
			if a.alias != name {
				continue
			}
			target, ok := r.lookup(tables, a.target)
			if !ok {
				return types.Type{}
			}
			return r.arena.Named(associationKinds[a.kind].class, types.Exact, r.arena.Named(target, types.Exact))
		}
	}
	return types.Type{}
}

func (r *resolver) controllerProperty(k codex.Class, name string) types.Type {
	if alias, class, ok := r.defaultTable(k); ok && alias == name {
		return r.arena.Named(class, types.Exact)
	}
	return r.componentProperty(k, name)
}

func (r *resolver) componentProperty(_ codex.Class, name string) types.Type {
	return r.registeredType(components, name)
}

func (r *resolver) helperProperty(_ codex.Class, name string) types.Type {
	return r.registeredType(helpers, name)
}

func (r *resolver) registeredType(in registry, name string) types.Type {
	class, ok := r.lookup(in, name)
	if !ok {
		return types.Type{}
	}
	return r.arena.Named(class, types.Exact)
}

func (r *resolver) entityProperty(k codex.Class, name string) types.Type {
	if look, ok := k.Method(accessorPrefix + strings.ReplaceAll(name, textUnderscore, token.TextNone)); ok {
		return look.Type(r.arena)
	}
	table, ok := r.tableOf(k.Name())
	if !ok {
		return types.Type{}
	}
	for t := range r.discovered(table) {
		for _, a := range t.associations {
			if a.property == name {
				return r.associated(a)
			}
		}
	}
	if c, ok := r.app.schemas[r.dbTable(table)][name]; ok {
		return c.of(r.arena)
	}
	return types.Type{}
}

func (r *resolver) associated(a association) types.Type {
	class, ok := r.lookup(tables, a.target)
	if !ok {
		return types.Type{}
	}
	target, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}
	}
	entity, ok := r.entity(target)
	if !ok {
		return types.Type{}
	}
	e := r.arena.Named(entity, types.Exact)
	if associationKinds[a.kind].many {
		return r.arena.List(e, types.MaybeEmpty)
	}
	return r.arena.Union(e, r.arena.Null())
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	k := x.Class
	if k.Extends(classAssociation) {
		target, ok := r.target(x.Receiver)
		if !ok {
			return analyzer.ResolvedMethod{}, false
		}
		k = target
	}
	if !k.Extends(classTable) {
		return analyzer.ResolvedMethod{}, false
	}
	return extension.ImportedMethod(dst, r.methods.Get(k.Name(), x.Name, func() analyzer.ResolvedMethod { return r.tableMethod(k, x.Name) }))
}

func (r *resolver) tableMethod(k codex.Class, name string) analyzer.ResolvedMethod {
	if look, ok := k.Method(name); ok {
		ret := r.reboundReturn(k, name)
		if ret.IsNil() {
			ret = look.Type(r.arena)
		}
		return extension.Forwarded(k, look, extension.Callable(r.arena, look, ret))
	}
	for t := range r.discovered(k) {
		for _, behavior := range t.behaviors {
			class, ok := r.lookup(behaviors, behavior)
			if !ok {
				continue
			}
			b, ok := r.cb.Class(class)
			if !ok {
				continue
			}
			if look, ok := b.Method(name); ok {
				return extension.Forwarded(b, look, extension.Callable(r.arena, look, look.Type(r.arena)))
			}
		}
	}
	if extension.HasPrefixFold(name, findByPrefix) || extension.HasPrefixFold(name, findAllByPrefix) {
		ret := r.reboundReturn(k, findMethod)
		if ret.IsNil() {
			ret = r.arena.Named(classSelectQuery, types.Exact)
		}
		return analyzer.ResolvedMethod{Callable: extension.Variadic(r.arena, magicArguments, ret)}
	}
	return analyzer.ResolvedMethod{}
}
