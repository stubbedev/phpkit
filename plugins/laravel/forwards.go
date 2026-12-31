package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	frameworkNamespace   = `Illuminate\`
	passthruProperty     = "passthru"
	throughPrefix        = "through"
	callScopeMethod      = "callScope"
	forwardCallTo        = "forwardCallTo"
	forwardDecorated     = "forwardDecoratedCallTo"
	resolveRelationUsing = "resolveRelationUsing"
	relationResolver     = "relationResolver"
)

// The methods by which the framework passes a call on. Where a class of the application has its
// own, nothing is known of where the call leads.
var (
	modelForwards    = slices.Concat(modelQueries[:], scopeResolution[:], []string{token.TextCall, token.TextCallStatic, forwardCallTo, relationResolver, scopeFromAttribute})
	builderForwards  = []string{hasMacroMethod, hasGlobalMacroMethod, hasNamedScope, callNamedScope, callScopeMethod, forwardCallTo}
	relationForwards = []string{hasMacroMethod, forwardCallTo, forwardDecorated}
)

func (r *resolver) queryForwardings() []analyzer.ForwardingExtension {
	return []analyzer.ForwardingExtension{extension.Forwarding{On: slices.Concat(
		extension.Callees(classModel, token.TextCall, token.TextCallStatic),
		extension.Callees(classEloquentBuilder, token.TextCall),
		extension.Callees(classRelation, token.TextCall),
	), Of: r.forwardedQuery}}
}

func (r *resolver) forwardedQuery(c analyzer.Call) (analyzer.Forwarded, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return analyzer.Forwarded{}, false
	}
	to := r.passed.Get(k.Name(), c.Callee.Name, func() passedOn { return r.passOn(k, c.Callee.Name) })
	out := analyzer.Forwarded{To: to.method}
	if to.gives != token.TextNone {
		out.Gives = c.Arena.Named(to.gives, types.Exact)
	}
	return out, to != passedOn{}
}

// passedOn is where a call leads that a magic method answers: the method that runs, and the class
// of what the call gives where that is not what the method gives.
type passedOn struct {
	method analyzer.Callee
	gives  string
}

func (r *resolver) passOn(k codex.Class, name string) passedOn {
	family, ok := r.family(k, name)
	if !ok {
		return passedOn{}
	}
	switch {
	case k.Extends(classRelation):
		return r.passedByRelation(family, name)
	case k.Extends(classModel):
		return r.passedByModel(family, name)
	case k.Extends(classEloquentBuilder):
		return passedOn{gives: r.givenByBuilder(family, r.allModels(), name)}
	}
	return passedOn{}
}

// passedByRelation follows a call to the query of a relation. What gives that query gives the
// relation.
func (r *resolver) passedByRelation(relations []codex.Class, name string) passedOn {
	if ownsAny(relations, relationForwards) || r.maybeAddedTo(name, classRelation) {
		return passedOn{}
	}
	builder, ok := r.cb.Class(classEloquentBuilder)
	if !ok {
		return passedOn{}
	}
	relation := relations[0].Name()
	if builders, lacks := r.family(builder, name); lacks {
		if r.givenByBuilder(builders, r.allModels(), name) != builder.Name() || r.hasScope(r.allModels(), name) {
			return passedOn{}
		}
		return passedOn{gives: relation}
	}
	if !reallyHas(r.cb, builder, name) {
		return passedOn{}
	}
	to := passedOn{method: analyzer.Callee{Class: builder.Name(), Name: name}}
	overrides, all := r.cb.Overrides(builder.Name(), symbols.Method, name)
	if all && len(overrides) == 0 && slices.ContainsFunc(queryChains, func(chain string) bool { return strings.EqualFold(chain, name) }) {
		to.gives = relation
	}
	return to
}

func (r *resolver) passedByModel(models []codex.Class, name string) passedOn {
	if ownsAny(models, modelForwards) || extension.HasPrefixFold(name, throughPrefix) || r.maybeAddedTo(name, classModel) {
		return passedOn{}
	}
	queried := token.TextNone
	for _, model := range models {
		used := r.builder(model).Class()
		if queried != token.TextNone && !strings.EqualFold(used, queried) || strings.EqualFold(used, classEloquentBuilder) && overridden(model, newEloquentBuilder) {
			return passedOn{}
		}
		queried = used
	}
	builder, ok := r.cb.Class(queried)
	if !ok {
		return passedOn{}
	}
	if builders, lacks := r.family(builder, name); lacks {
		return passedOn{gives: r.givenByBuilder(builders, models, name)}
	}
	if reallyHas(r.cb, builder, name) {
		return passedOn{method: analyzer.Callee{Class: builder.Name(), Name: name}}
	}
	return passedOn{}
}

// givenByBuilder gives the class of what an Eloquent builder gives for a method that it lacks: the
// builder itself whatever its query gives, unless one of the models that it may query has a scope
// of that name, and nothing where that may give another object.
func (r *resolver) givenByBuilder(builders, models []codex.Class, name string) string {
	if ownsAny(builders, builderForwards) || strings.EqualFold(name, macroMethod) || strings.EqualFold(name, mixinMethod) || r.maybeAdded(name) {
		return token.TextNone
	}
	for _, builder := range builders {
		if passesThrough(builder, name) {
			return token.TextNone
		}
	}
	given := builders[0].Name()
	for _, model := range models {
		if ownsAny([]codex.Class{model}, scopeResolution[:]) {
			return token.TextNone
		}
		s, ok := r.scopesIn(model).named(name)
		if !ok {
			continue
		}
		look, ok := model.Method(s.method)
		if !ok || !r.givesBuilder(look.Native(r.arena)) {
			return token.TextNone
		}
		given = classEloquentBuilder
	}
	return given
}

func (r *resolver) givesBuilder(native types.Type) bool {
	if native.IsNil() {
		return false
	}
	for atom := range native.Atoms() {
		switch atom.Kind() {
		case types.KindVoid, types.KindNull:
		case types.KindNamed:
			if !r.cb.Extends(atom.Class(), classEloquentBuilder) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (r *resolver) hasScope(models []codex.Class, name string) bool {
	return slices.ContainsFunc(models, func(model codex.Class) bool {
		_, ok := r.scopesIn(model).named(name)
		return ok
	})
}

func (r *resolver) allModels() []codex.Class {
	models, _ := r.cb.Subtypes(classModel)
	return models
}

// family gives a class with all of its subclasses, and whether these are all and none has a method.
func (r *resolver) family(k codex.Class, lacking string) ([]codex.Class, bool) {
	subtypes, all := r.cb.Subtypes(k.Name())
	family := append([]codex.Class{k}, subtypes...)
	return family, all && !slices.ContainsFunc(family, func(k codex.Class) bool { return reallyHas(r.cb, k, lacking) })
}

// reallyHas tells whether a class has a method that is more than a @method tag, even if a tag of
// the same name hides it.
func reallyHas(by codex.MemberReader, k codex.Class, name string) bool {
	look, ok := k.Method(name)
	if !ok || look.Member().Origin() != codex.PseudoMethod {
		return ok
	}
	for decl := range extension.Declarations(k) {
		for m := range decl.Members(by) {
			if m.Kind() == symbols.Method && m.Origin() != codex.PseudoMethod && strings.EqualFold(m.Name(), name) {
				return true
			}
		}
	}
	return false
}

func ownsAny(classes []codex.Class, methods []string) bool {
	return slices.ContainsFunc(classes, func(k codex.Class) bool {
		return slices.ContainsFunc(methods, func(method string) bool {
			look, ok := k.Method(method)
			return ok && !extension.HasPrefixFold(look.Declaring().Name(), frameworkNamespace)
		})
	})
}

// passesThrough tells whether a builder may give what its query gives for a method.
func passesThrough(builder codex.Class, name string) bool {
	look, ok := builder.Property(passthruProperty)
	if !ok {
		return false
	}
	listed := look.Member().Value()
	if listed.Kind() != types.KindShape || listed.Unsealed() {
		return true
	}
	for item := range listed.Elems() {
		if through, ok := item.Value().StringValue(); !ok || strings.EqualFold(through, name) {
			return true
		}
	}
	return false
}
