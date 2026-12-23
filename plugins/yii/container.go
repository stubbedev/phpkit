package yii

import (
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	createObjectMethod = "createObject"
	getMethod          = "get"
	getIdentityMethod  = "getIdentity"
	appProperty        = "app"
	identityProperty   = "identity"
)

func (r *resolver) containerReturns() []extension.Return {
	return []extension.Return{
		{On: []analyzer.Callee{{Class: classBaseYii, Name: createObjectMethod}, {Class: classContainer, Name: getMethod}, {Class: extension.ClassPsrContainer, Name: getMethod}}, Of: r.instance},
		{On: extension.Callees(classModule, getMethod), Of: r.located},
		{On: extension.Callees(classWebUser, getIdentityMethod), Of: func(c analyzer.Call) (types.Type, bool) { return r.signedIn(c.Arena) }},
	}
}

// createdTypes accepts the names the container has a definition for beside what
// createObject() documents.
func (r *resolver) createdTypes(c analyzer.Call, param int) (types.Type, bool) {
	if param != 0 || len(r.app.definitions) == 0 {
		return types.Type{}, false
	}
	a := c.Arena
	accepted := []types.Type{a.ClassString(types.AnyClass, types.Type{}), a.MixedArray(types.MaybeEmpty), a.Callable(types.CallableSpec{})}
	for _, id := range slices.Sorted(maps.Keys(r.app.definitions)) {
		accepted = append(accepted, a.StringLit(id))
	}
	return a.Union(accepted...), true
}

func (r *resolver) instance(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	id, ok := r.requested(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	if k, ok := r.cb.Class(id); ok {
		return c.Arena.Named(k.Name(), types.Exact), true
	}
	class, ok := r.app.definitions[id]
	if !ok {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(class)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}

func (r *resolver) requested(arg types.Type) (string, bool) {
	if id, ok := classLiteral(arg); ok {
		return id, true
	}
	if arg.Kind() != types.KindShape {
		return token.TextNone, false
	}
	for item := range arg.Elems() {
		key := item.Key()
		if key.Kind() == types.KindStringLit && (key.Literal() == classKey || key.Literal() == legacyClassKey) {
			return classLiteral(item.Value())
		}
	}
	return token.TextNone, false
}

func (r *resolver) located(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok || !k.Extends(classModule) {
		return types.Type{}, false
	}
	t, ok := r.component(k, c.Args[0].Literal())
	if !ok {
		return types.Type{}, false
	}
	if len(c.Args) > 1 && c.Args[1].Kind() == types.KindFalse {
		return c.Arena.Union(c.Arena.Import(t), c.Arena.Null()), true
	}
	return c.Arena.Import(t), true
}

func (r *resolver) signedIn(dst *types.Arena) (types.Type, bool) {
	t, ok := r.objects(r.app.identities)
	if !ok {
		return types.Type{}, false
	}
	return dst.Union(dst.Import(t), dst.Null()), true
}
