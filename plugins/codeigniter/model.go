package codeigniter

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func (r *resolver) row(class string) (types.Type, bool) {
	t := r.rows.Get(class, func() types.Type {
		k, ok := r.cb.Class(class)
		if !ok {
			return types.Type{}
		}
		return r.rowOf(k, value(k, returnTypeProp), wholeRow)
	})
	return t, !t.IsNil()
}

// selection says whether a query gives the columns of the table.
type selection uint8

const (
	wholeRow selection = iota
	chosenColumns
)

func (r *resolver) rowOf(k codex.Class, returns types.Type, columns selection) types.Type {
	switch v := returns; v.Kind() {
	case types.KindClassStringLit:
		return r.arena.Named(v.Class(), types.Exact)
	case types.KindStringLit:
		switch v.Literal() {
		case returnsArray:
			return r.arrayRow(k, columns)
		case returnsObject:
			return r.objectRow(k, columns)
		}
		if class, ok := extension.Canonical(r.cb, v.Literal()); ok {
			return r.arena.Named(class, types.Exact)
		}
	}
	return types.Type{}
}

func value(k codex.Class, property string) types.Type {
	look, ok := k.Property(property)
	if !ok {
		return types.Type{}
	}
	return look.Member().Value()
}

func (r *resolver) columns(k codex.Class, chosen selection) []types.Type {
	table := value(k, tableProp)
	if chosen == chosenColumns || table.Kind() != types.KindStringLit {
		return nil
	}
	fields := r.app.schemas[table.Literal()]
	if len(fields) == 0 {
		return nil
	}
	modelCasts := value(k, castsProp)
	items := make([]types.Type, 0, len(fields))
	for _, f := range fields {
		t := f.of(r.arena)
		if cast, ok := text(modelCasts, f.name); ok {
			if c, ok := castType(r.arena, cast); ok {
				t = c
			}
		}
		items = append(items, r.arena.ShapeItem(r.arena.ArrayKeyLit(f.name), t, false))
	}
	return items
}

func (r *resolver) arrayRow(k codex.Class, columns selection) types.Type {
	items := r.columns(k, columns)
	if items == nil {
		return r.arena.Array(r.arena.String(0), r.arena.Mixed(types.MixedAny), types.MaybeEmpty)
	}
	return r.arena.Shape(types.ShapeSpec{Items: items})
}

func (r *resolver) objectRow(k codex.Class, columns selection) types.Type {
	items := r.columns(k, columns)
	if items == nil {
		return r.arena.Named(token.TextStdClass, types.Exact)
	}
	return r.arena.ObjectShape(items, false)
}

func text(shape types.Type, key string) (string, bool) {
	for item := range shape.Elems() {
		if k := item.Key(); k.Kind() == types.KindStringLit && k.Literal() == key && item.Value().Kind() == types.KindStringLit {
			return item.Value().Literal(), true
		}
	}
	return token.TextNone, false
}

func listed(list types.Type, entry string) bool {
	for item := range list.Elems() {
		if v := item.Value(); v.Kind() == types.KindStringLit && v.Literal() == entry {
			return true
		}
	}
	return false
}

// receiverRow is a row of the model, as the calls chained before the query
// shape it.
func (r *resolver) receiverRow(c analyzer.Call) (types.Type, bool) {
	var returns types.Type
	columns := wholeRow
	for i := 1; ; i++ {
		link, ok := c.Link(i)
		if !ok {
			break
		}
		switch name := link.Callee.Name; {
		case !returns.IsNil():
		case strings.EqualFold(name, asArrayMethod):
			returns = r.arena.StringLit(returnsArray)
		case strings.EqualFold(name, asObjectMethod) && len(link.Args) == 0:
			returns = r.arena.StringLit(returnsObject)
		case strings.EqualFold(name, asObjectMethod):
			returns = link.Args[0]
		}
		if strings.EqualFold(link.Callee.Name, selectPrefix) || extension.HasPrefixFold(link.Callee.Name, selectPrefix) || strings.EqualFold(link.Callee.Name, joinMethod) {
			columns = chosenColumns
		}
	}
	if returns.IsNil() && columns == wholeRow {
		t, _ := r.row(c.Callee.Class)
		return extension.Imported(c.Arena, t)
	}
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	if returns.IsNil() {
		returns = value(k, returnTypeProp)
	}
	return extension.Imported(c.Arena, r.rowOf(k, returns, columns))
}

func (r *resolver) first(c analyzer.Call) (types.Type, bool) {
	t, ok := r.receiverRow(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Union(t, c.Arena.Null()), true
}

func (r *resolver) findAll(c analyzer.Call) (types.Type, bool) {
	t, ok := r.receiverRow(c)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.List(t, types.MaybeEmpty), true
}

func (r *resolver) find(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 {
		return r.findAll(c)
	}
	id := c.Args[0]
	one, many := false, false
	for i := range id.NumAtoms() {
		switch id.Atom(i).Kind() {
		case types.KindInt, types.KindIntLit, types.KindString, types.KindStringLit:
			one = true
		case types.KindNull, types.KindArray, types.KindList, types.KindShape:
			many = true
		default:
			return types.Type{}, false
		}
	}
	if one && many {
		return types.Type{}, false
	}
	if one {
		return r.first(c)
	}
	return r.findAll(c)
}
