package laravel

import (
	"maps"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
)

const (
	tableProperty    = "table"
	fillableProperty = "fillable"
	guardedProperty  = "guarded"
	castsName        = "casts"
)

type RelationKind uint8

const (
	HasOne RelationKind = iota
	HasMany
	BelongsTo
	BelongsToMany
	HasOneThrough
	HasManyThrough
	MorphTo
	MorphOne
	MorphMany
	MorphToMany
	MorphedByMany
	numRelationKinds
)

const (
	relationHasOne         = "hasOne"
	relationHasMany        = "hasMany"
	relationBelongsTo      = "belongsTo"
	relationBelongsToMany  = "belongsToMany"
	relationHasOneThrough  = "hasOneThrough"
	relationHasManyThrough = "hasManyThrough"
	relationMorphTo        = "morphTo"
	relationMorphOne       = "morphOne"
	relationMorphMany      = "morphMany"
	relationMorphToMany    = "morphToMany"
	relationMorphedByMany  = "morphedByMany"
)

var relationNames = [numRelationKinds]string{
	HasOne:         relationHasOne,
	HasMany:        relationHasMany,
	BelongsTo:      relationBelongsTo,
	BelongsToMany:  relationBelongsToMany,
	HasOneThrough:  relationHasOneThrough,
	HasManyThrough: relationHasManyThrough,
	MorphTo:        relationMorphTo,
	MorphOne:       relationMorphOne,
	MorphMany:      relationMorphMany,
	MorphToMany:    relationMorphToMany,
	MorphedByMany:  relationMorphedByMany,
}

func (k RelationKind) String() string { return relationNames[k] }

func relationKind(method string) (RelationKind, bool) {
	for k, name := range relationNames {
		if strings.EqualFold(method, name) {
			return RelationKind(k), true
		}
	}
	return 0, false
}

type Relation struct {
	Method  string
	Kind    RelationKind
	Related string
}

type Model struct {
	Table     string
	Fillable  []string
	Guarded   []string
	Casts     map[string]string
	Relations []Relation
}

func ModelOf(f *phpfile.File, decl symbols.ClassDecl) (Model, bool) {
	in := consteval.New(f.Src, f.Names, consteval.Options{File: consteval.StringValue(f.Name)})
	r := modelReader{f: f, in: &in}
	var m Model
	found := false
	for _, member := range decl.Members.All() {
		switch member.Kind() {
		case ast.KindProperty:
			found = r.property(&m, ast.Narrow[ast.Property](member)) || found
		case ast.KindMethod:
			found = r.method(&m, ast.Narrow[ast.Method](member)) || found
		}
	}
	if r.castsMethod != nil {
		m.Casts = mergedCasts(m.Casts, r.castsMethod)
	}
	return m, found
}

func mergedCasts(property, method map[string]string) map[string]string {
	if property == nil {
		return method
	}
	maps.Copy(property, method)
	return property
}

type modelReader struct {
	f           *phpfile.File
	in          *consteval.Evaluator
	castsMethod map[string]string
}

func (r modelReader) property(m *Model, p ast.Property) bool {
	found := false
	for _, item := range p.Items().All() {
		if item.Default().IsNil() {
			continue
		}
		value := r.in.Eval(item.Default())
		switch r.f.Variable(item.Var()) {
		case tableProperty:
			table, ok := value.Text()
			if !ok {
				continue
			}
			m.Table = strings.Clone(table)
		case fillableProperty:
			m.Fillable = texts(value)
		case guardedProperty:
			m.Guarded = texts(value)
		case castsName:
			m.Casts = textMap(value)
		default:
			continue
		}
		found = true
	}
	return found
}

func (r *modelReader) method(m *Model, method ast.Method) bool {
	if method.Body().IsNil() {
		return false
	}
	name := method.Name().Span().Text(r.f.Src)
	for _, s := range method.Body().Stmts().All() {
		ret, ok := ast.As[ast.Return](s)
		if !ok || ret.Value().IsNil() {
			continue
		}
		if strings.EqualFold(name, castsName) && ret.Value().Kind() == ast.KindArray {
			r.castsMethod = textMap(r.in.Eval(ret.Value()))
			return true
		}
		if relation, ok := r.relation(name, ret.Value()); ok {
			m.Relations = append(m.Relations, relation)
			return true
		}
	}
	return false
}

func (r modelReader) relation(method string, x ast.Expr) (Relation, bool) {
	for {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return Relation{}, false
		}
		if !r.f.IsThis(call.Object()) {
			x = call.Object()
			continue
		}
		kind, ok := relationKind(r.f.Identifier(call.Name()))
		if !ok {
			return Relation{}, false
		}
		relation := Relation{Method: strings.Clone(method), Kind: kind}
		if args := call.Args().Args(); kind != MorphTo && args.Len() > 0 {
			if related, ok := r.in.Eval(args.At(0).Value()).Text(); ok {
				relation.Related = strings.Clone(related)
			}
		}
		return relation, true
	}
}

func texts(v consteval.Value) []string {
	if v.Kind() != consteval.Array {
		return nil
	}
	out := make([]string, 0, v.Items().Len())
	for _, item := range v.Items().All() {
		if s, ok := item.Value.Text(); ok {
			out = append(out, strings.Clone(s))
		}
	}
	return out
}

func textMap(v consteval.Value) map[string]string {
	if v.Kind() != consteval.Array {
		return nil
	}
	out := make(map[string]string, v.Items().Len())
	for _, item := range v.Items().All() {
		key, isKey := item.Key.StringCast()
		value, isText := item.Value.Text()
		if isKey && isText {
			out[strings.Clone(key)] = strings.Clone(value)
		}
	}
	return out
}
