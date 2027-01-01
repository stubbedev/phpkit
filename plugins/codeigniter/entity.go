package codeigniter

import (
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

func (r *resolver) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if !x.Class.Extends(classEntity) {
		return types.Type{}, false
	}
	return extension.Imported(dst, r.props.Get(x.Class.Name(), x.Name, func() types.Type { return r.entityProperty(x.Class, x.Name) }))
}

func (r *resolver) entityProperty(k codex.Class, name string) types.Type {
	attribute := name
	if mapped, ok := text(value(k, datamapProp), name); ok {
		attribute = mapped
	}
	model, hasModel := r.modelOf(k.Name())
	var schema column
	hasColumn := false
	if hasModel {
		if table := value(model, tableProp); table.Kind() == types.KindStringLit {
			schema, hasColumn = r.app.field(table.Literal(), attribute)
		}
	}
	if hasColumn && listed(value(k, datesProp), attribute) {
		return nullable(r.arena, r.arena.Named(classTime, types.Exact), schema.nullable)
	}
	if cast, ok := text(value(k, castsProp), attribute); ok {
		if t, ok := castType(r.arena, cast); ok {
			return t
		}
	}
	words := strings.Map(dropSeparators, attribute)
	for _, prefix := range getterPrefixes {
		if look, ok := k.Method(prefix + words); ok {
			return look.Type(r.arena)
		}
	}
	if hasModel {
		if cast, ok := text(value(model, castsProp), attribute); ok {
			if t, ok := castType(r.arena, cast); ok {
				return t
			}
		}
	}
	if hasColumn {
		return schema.of(r.arena)
	}
	return types.Type{}
}

var getterPrefixes = [...]string{getterPrefix, privateGetter}

func dropSeparators(c rune) rune {
	if strings.ContainsRune(wordSeparators, c) {
		return -1
	}
	return c
}

func (r *resolver) modelOf(entity string) (codex.Class, bool) {
	name, ok := r.models.Get(r.entityModels)[entity]
	if !ok {
		return codex.Class{}, false
	}
	return r.cb.Class(name)
}

func (r *resolver) entityModels() map[string]string {
	models := map[string]string{}
	for _, name := range r.app.models {
		k, ok := r.cb.Class(name)
		if !ok || !k.Extends(classBaseModel) {
			continue
		}
		if row, ok := r.row(k.Name()); ok && row.Kind() == types.KindNamed {
			if _, taken := models[row.Class()]; !taken {
				models[strings.Clone(row.Class())] = strings.Clone(k.Name())
			}
		}
	}
	return models
}

func (r *resolver) Method(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	if !x.Class.Extends(classBaseService) {
		return analyzer.ResolvedMethod{}, false
	}
	return extension.ImportedMethod(dst, r.methods.Get(x.Class.Name(), x.Name, func() analyzer.ResolvedMethod {
		k, look, ok := r.serviceMethod(x.Name)
		if !ok {
			return analyzer.ResolvedMethod{}
		}
		return extension.Forwarded(k, look, extension.Callable(r.arena, look, look.Type(r.arena)))
	}))
}
