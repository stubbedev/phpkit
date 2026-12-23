package yii

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	oneMethod     = "one"
	allMethod     = "all"
	asArrayMethod = "asArray"
	paramValue    = "value"
)

func (r *resolver) recordReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classBaseActiveRecord, findMethod), Of: r.find},
		{On: extension.Callees(classBaseActiveRecord, hasOneMethod, hasManyMethod), Of: r.relationQuery},
		{On: []analyzer.Callee{{Class: classBaseActiveRecord}}, Of: r.relationGetter},
		{On: extension.Callees(classActiveQuery, oneMethod), Of: r.one},
		{On: extension.Callees(classActiveQuery, allMethod), Of: r.all},
		{On: extension.Callees(classActiveQuery, asArrayMethod), Of: r.asArray},
	}
}

func (r *resolver) find(c analyzer.Call) (types.Type, bool) {
	ret := c.Returns
	if ret.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	if ret.Len() > 0 {
		if k, ok := r.cb.Class(c.Callee.Class); !ok || !r.findsOwn(k) {
			return types.Type{}, false
		}
	}
	return extension.Imported(c.Arena, r.finds.Get(c.Callee.Class, func() types.Type { return r.findQuery(c.Callee.Class, ret.Class()) }))
}

func (r *resolver) findQuery(class, declared string) types.Type {
	k, ok := r.cb.Class(class)
	if !ok || !r.record(k) {
		return types.Type{}
	}
	model := r.arena.Named(k.Name(), types.Exact)
	if query, ok := r.finder(k); ok {
		return r.arena.Named(query, types.Exact, model)
	}
	if !r.cb.Extends(declared, classActiveQuery) {
		return types.Type{}
	}
	if _, typed := r.declaredModel(declared); typed {
		return types.Type{}
	}
	return r.arena.Named(declared, types.Exact, model)
}

// findsOwn reports whether the class finds its records with a query class of its
// own.
func (r *resolver) findsOwn(k codex.Class) bool {
	_, own := r.finder(k)
	return own
}

func (r *resolver) finder(k codex.Class) (string, bool) {
	look, ok := k.Method(findMethod)
	if !ok {
		return classActiveQuery, false
	}
	if query, ok := r.app.finders[look.Declaring().Name()]; ok {
		return query, true
	}
	return classActiveQuery, false
}

func (r *resolver) relationQuery(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return types.Type{}, false
	}
	name, ok := classLiteral(c.Args[0])
	if !ok {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(name)
	if !ok || !k.Extends(classBaseActiveRecord) {
		return types.Type{}, false
	}
	return r.query(c.Arena, k), true
}

func (r *resolver) relationGetter(c analyzer.Call) (types.Type, bool) {
	return extension.Imported(c.Arena, r.getters.Get(c.Callee.Class, c.Callee.Name, func() types.Type { return r.relationQueryOf(c.Callee) }))
}

func (r *resolver) relationQueryOf(m analyzer.Callee) types.Type {
	k, ok := r.cb.Class(m.Class)
	if !ok {
		return types.Type{}
	}
	getter, ok := k.Method(m.Name)
	if !ok {
		return types.Type{}
	}
	model, _, ok := r.relationOf(getter)
	if !ok {
		return types.Type{}
	}
	return r.query(r.arena, model)
}

func (r *resolver) query(dst *types.Arena, model codex.Class) types.Type {
	query, _ := r.finder(model)
	return dst.Named(query, types.Exact, dst.Named(model.Name(), types.Exact))
}

func (r *resolver) one(c analyzer.Call) (types.Type, bool) {
	model, ok := r.modelOf(c.Arena, c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(model, c.Arena.Null()), true
}

func (r *resolver) all(c analyzer.Call) (types.Type, bool) {
	model, ok := r.modelOf(c.Arena, c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Array(c.Arena.ArrayKey(), model, types.MaybeEmpty), true
}

// asArray changes what the query gives. Turned off again, the query gives
// records, which its type no longer names once it gave arrays.
func (r *resolver) asArray(c analyzer.Call) (types.Type, bool) {
	if c.Receiver.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	a := c.Arena
	row := a.Array(a.String(0), a.Mixed(types.MixedAny), types.MaybeEmpty)
	value := extension.ArgNamed(c, 0, paramValue)
	if value.IsNil() || value.Kind() == types.KindTrue {
		return a.Named(c.Receiver.Class(), types.Exact, row), true
	}
	model, ok := r.modelOf(a, c.Receiver)
	if !ok || model.Kind() == types.KindArray {
		model = a.Named(classBaseActiveRecord, types.Exact)
	}
	if value.Kind() != types.KindFalse {
		model = a.Union(model, row)
	}
	return a.Named(c.Receiver.Class(), types.Exact, model), true
}

func (r *resolver) modelOf(dst *types.Arena, query types.Type) (types.Type, bool) {
	if query.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	if query.Len() > 0 {
		return query.At(0), r.model(query.At(0))
	}
	t, ok := r.declaredModel(query.Class())
	if !ok {
		return types.Type{}, false
	}
	return dst.Import(t), true
}

func (r *resolver) declaredModel(query string) (types.Type, bool) {
	t := r.models.Get(query, func() types.Type { return r.queryModel(query) })
	return t, !t.IsNil()
}

func (r *resolver) queryModel(query string) types.Type {
	k, ok := r.cb.Class(query)
	if !ok {
		return types.Type{}
	}
	if !strings.EqualFold(k.Name(), classActiveQuery) {
		if lifted, ok := r.cb.Lift(r.arena, r.arena.Named(k.Name(), types.Exact), classActiveQuery); ok && lifted.Len() > 0 && r.model(lifted.At(0)) {
			return lifted.At(0)
		}
	}
	model, ok := r.app.queries[k.Name()]
	if !ok {
		return types.Type{}
	}
	if m, ok := r.cb.Class(model); ok {
		return r.arena.Named(m.Name(), types.Exact)
	}
	return types.Type{}
}

func (r *resolver) model(t types.Type) bool {
	switch t.Kind() {
	case types.KindArray:
		return true
	case types.KindNamed:
		k, ok := r.cb.Class(t.Class())
		return ok && r.record(k)
	}
	return false
}

func (r *resolver) record(k codex.Class) bool {
	return k.Extends(classBaseActiveRecord) && !strings.EqualFold(k.Name(), classBaseActiveRecord) && !strings.EqualFold(k.Name(), classActiveRecord)
}
