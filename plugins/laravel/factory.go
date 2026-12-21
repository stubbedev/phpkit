package laravel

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
	factoryMethod      = "factory"
	newFactoryMethod   = "newFactory"
	factoryModel       = "model"
	factoryProperty    = "factory"
	useFactoryParam    = "factoryClass"
	appNamespace       = `App\`
	modelsNamespace    = `App\Models\`
	factoriesNamespace = `Database\Factories\`
	factorySuffix      = "Factory"
	countMethod        = "count"
	paramCount         = "count"
	timesMethod        = "times"
	createMethod       = "create"
	makeMethod         = "make"
	createQuietly      = "createQuietly"
	factoryArgs        = 2
	factoryForPrefix   = "for"
	factoryHasPrefix   = "has"
	camelSeparators    = "-_"
)

func (r *resolver) factoryReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classModel, factoryMethod), Of: r.modelFactory},
		{On: extension.Callees(classFactory, countMethod, timesMethod), Of: r.countFactory},
		{On: extension.Callees(classFactory, createMethod, makeMethod, createQuietly), Of: r.factoryCreate},
	}
}

func (r *resolver) modelFactory(c analyzer.Call) (types.Type, bool) {
	k, ok := r.cb.Class(c.Callee.Class)
	if !ok {
		return types.Type{}, false
	}
	factory, ok := r.factoryOf(k)
	if !ok {
		return types.Type{}, false
	}
	model := c.Arena.Named(k.Name(), types.Exact)
	if count := extension.ArgNamed(c, 0, paramCount); !count.IsNil() && count.Kind() != types.KindNull {
		return c.Arena.Named(factory, types.Exact, model, c.Arena.Int()), true
	}
	return c.Arena.Named(factory, types.Exact, model), true
}

func (r *resolver) factoryOf(k codex.Class) (string, bool) {
	f := r.factories.Get(k.Name(), func() string { return r.declaredFactory(k) })
	return f, f != token.TextNone
}

var factoryMethods = [...]string{newFactoryMethod, factoryMethod}

func (r *resolver) declaredFactory(k codex.Class) string {
	for _, name := range factoryMethods {
		look, ok := k.Method(name)
		if !ok {
			continue
		}
		if t := look.Type(r.arena); t.Kind() == types.KindNamed && !strings.EqualFold(t.Class(), classFactory) && r.cb.Extends(t.Class(), classFactory) {
			return strings.Clone(t.Class())
		}
	}
	f, _ := conventionalFactory(r.cb, k)
	return f
}

func conventionalFactory(cb *codex.Codebase, k codex.Class) (string, bool) {
	relative, ok := strings.CutPrefix(k.Name(), modelsNamespace)
	if !ok {
		relative = strings.TrimPrefix(k.Name(), appNamespace)
	}
	f, ok := cb.Class(factoriesNamespace + relative + factorySuffix)
	if !ok {
		return token.TextNone, false
	}
	return strings.Clone(f.Name()), true
}

func FactoryOf(cb *codex.Codebase, model string) (string, bool) {
	k, ok := cb.Class(model)
	if !ok || !k.Extends(classModel) {
		return token.TextNone, false
	}
	if look, ok := k.Method(newFactoryMethod); ok && !strings.EqualFold(look.Declaring().Name(), classHasFactory) {
		return factoryClass(cb, look.Type(types.NewArena()))
	}
	if look, ok := k.Property(factoryProperty); ok && look.Member().Flags()&symbols.Static != 0 {
		return factoryClass(cb, look.Member().Value())
	}
	if f, ok := useFactory(k.Decl()); ok {
		return factoryClass(cb, f)
	}
	return conventionalFactory(cb, k)
}

func factoryClass(cb *codex.Codebase, t types.Type) (string, bool) {
	if t.Kind() != types.KindNamed && t.Kind() != types.KindClassStringLit {
		return token.TextNone, false
	}
	f, ok := cb.Class(t.Class())
	if !ok || !f.Extends(classFactory) {
		return token.TextNone, false
	}
	return f.Name(), true
}

func useFactory(decl codex.ClassLike) (types.Type, bool) {
	for attr := range decl.Attributes() {
		if !strings.EqualFold(attr.Name(), classUseFactory) {
			continue
		}
		for arg := range attr.Args().Elems() {
			if key, named := arg.Key().StringValue(); arg.Key().Kind() == types.KindIntLit || named && key == useFactoryParam {
				return arg.Value(), true
			}
		}
	}
	return types.Type{}, false
}

func (r *resolver) countFactory(c analyzer.Call) (types.Type, bool) {
	model, ok := r.factoryModel(c.Receiver)
	if !ok || extension.ArgNamed(c, 0, paramCount).Kind() == types.KindNull {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Receiver.Class(), types.Exact, c.Arena.Import(model), c.Arena.Int()), true
}

func (r *resolver) factoryCreate(c analyzer.Call) (types.Type, bool) {
	model, ok := r.factoryModel(c.Receiver)
	if !ok {
		return types.Type{}, false
	}
	model = c.Arena.Import(model)
	if c.Receiver.Len() == factoryArgs {
		return eloquentCollectionOf(c.Arena, model), true
	}
	return model, true
}

func (r *resolver) factoryModel(receiver types.Type) (types.Type, bool) {
	if receiver.Kind() != types.KindNamed {
		return types.Type{}, false
	}
	if receiver.Len() > 0 && receiver.At(0).Kind() == types.KindNamed && !strings.EqualFold(receiver.At(0).Class(), classModel) {
		return receiver.At(0), true
	}
	model := r.models.Get(receiver.Class(), func() types.Type { return r.declaredModel(receiver.Class()) })
	return model, !model.IsNil()
}

func (r *resolver) declaredModel(factory string) types.Type {
	k, ok := r.cb.Class(factory)
	if !ok {
		return types.Type{}
	}
	look, ok := k.Property(factoryModel)
	if !ok {
		return types.Type{}
	}
	if v := look.Member().Value(); v.Kind() == types.KindClassStringLit {
		return r.arena.Named(v.Class(), types.Exact)
	}
	return types.Type{}
}

func (r *resolver) factoryRelationMethod(dst *types.Arena, x analyzer.MemberAccess) (analyzer.ResolvedMethod, bool) {
	relationship, ok := factoryRelationship(x.Name)
	if !ok || x.Receiver.Kind() != types.KindNamed {
		return analyzer.ResolvedMethod{}, false
	}
	lifted, ok := r.cb.Lift(dst, x.Receiver, classFactory)
	if !ok || lifted.Len() == 0 || lifted.At(0).Kind() != types.KindNamed {
		return analyzer.ResolvedMethod{}, false
	}
	model, ok := r.cb.Class(lifted.At(0).Class())
	if !ok {
		return analyzer.ResolvedMethod{}, false
	}
	if _, ok := model.Method(relationship); !ok {
		return analyzer.ResolvedMethod{}, false
	}
	return analyzer.ResolvedMethod{Callable: extension.Variadic(dst, dynamicWhereParam, x.Receiver)}, true
}

func factoryRelationship(method string) (string, bool) {
	rest, ok := strings.CutPrefix(method, factoryForPrefix)
	if !ok {
		rest, ok = strings.CutPrefix(method, factoryHasPrefix)
	}
	if !ok {
		return token.TextNone, false
	}
	words := strings.FieldsFunc(rest, func(r rune) bool { return strings.ContainsRune(camelSeparators, r) })
	var b strings.Builder
	for i, word := range words {
		if i == 0 {
			b.WriteString(strings.ToLower(word[:1]) + word[1:])
			continue
		}
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return b.String(), b.Len() > 0
}
