package laravel

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	bootMarks            = `Illuminate\Database\Eloquent\Attributes\Boot Illuminate\Database\Eloquent\Attributes\Initialize`
	userAsked            = userMethod + "("
	directiveMark        = "@"
	escapedSeparator     = token.TextNamespaceSeparator + token.TextNamespaceSeparator
	classFacade          = `Illuminate\Support\Facades\Facade`
	realTimeFacades      = `Facades\`
	resourceNamespace    = `App\Http\Resources\`
	dumps                = "dump dd"
	resourceEnd          = "Resource"
	collectionEnd        = "Collection"
	resourceMany         = `Illuminate\Http\Resources\Json\ResourceCollection`
	resourceCollects     = "collects"
	resourceOf           = "toResource"
	resourcesOf          = "toResourceCollection"
	resourceMakers       = resourceStarts + " newCollection"
	abilityMapMethod     = "resourceAbilityMap"
	factoryStores        = "create"
	factoryMakes         = factoryStarts + " createManyQuietly createOneQuietly makeMany"
	pendingEvents        = `Illuminate\Contracts\Broadcasting\ShouldBroadcast`
	pendingToOthers      = "toOthers"
	namedCallPattern     = `\\?((?:[A-Za-z_]\w*\\)+[A-Za-z_]\w*)::(\w+)\s*\(`
	authorizeResourceAll = "authorizeResource"
)

var namedCall = regexp.MustCompile(namedCallPattern)

// given finds what a call runs by the object that it is on or that it gives.
func (app *App) given(in calling.Reading, c calling.Called, found *calling.Found) {
	modelsMade(in, calling.HeldClasses(in.TypeOf(c.ID())), c.Span(), found)
	name := c.Name
	switch {
	case strings.HasPrefix(name, directiveMark):
		found.Trigger(calling.Trigger{Kind: calling.Template, On: calling.Subject{Name: name}, At: c.At})
	case name == pendingToOthers && unknownPending(c):
		found.Miss(calling.Gap{Kind: calling.Broadcast, At: c.At, Why: analyzer.UnknownName, Class: pendingEvents})
	case name == authorizeResourceAll:
		ownAbilities(in, c, found)
	case slices.Contains(list(bladeDirectives), name):
		directiveCode(in, c, found)
	case name == resourceOf || name == resourcesOf:
		app.resourcesOf(in, c, found)
	case slices.Contains(list(resourceMakers), name):
		classes := c.Classes
		if around, _ := in.Scan.Around(c.At.Start); c.Kind() == ast.KindStaticCall && slices.ContainsFunc(classes, func(class string) bool { return slices.Contains(ancestorNames(in, around.Name()), class) }) {
			classes = append(slices.Clip(classes), around.Name())
		}
		for _, class := range classes {
			resourceRuns(in, class, calling.Certain, c.At, found, nil)
		}
	case c.Kind() == ast.KindCall && name == serializers:
		if x, ok := in.Argument(c, 0); ok {
			for _, class := range classesWithin(in.TypeOf(x.ID()), nil) {
				resourceRuns(in, class, calling.Certain, c.At, found, nil)
			}
		}
	case slices.Contains(list(serializes), name):
		for _, class := range c.Held {
			resourceRuns(in, class, calling.Certain, c.At, found, nil)
		}
	}
	if c.Kind() == ast.KindCall && slices.Contains(list(dumps), name) {
		for _, arg := range c.Args.Args().All() {
			if !arg.Value().IsNil() {
				dumped(in, classesWithin(in.TypeOf(arg.Value().ID()), nil), c.At, found)
			}
		}
	}
	if slices.Contains(list(factoryMakes), name) {
		if _, ok := in.IsOf(c, []string{classFactory}); ok && !c.Open {
			app.factoryMakes(in, c, found)
		}
	}
	switch c.Kind() {
	case ast.KindStaticCall:
		behindFacade(in, c, found)
	case ast.KindMethodCall:
		app.boundElsewhere(in, c, found)
		app.otherGuards(in, c, found)
	}
}

// unknownPending tells whether nothing says which event a broadcast is of, as where it comes from elsewhere.
func unknownPending(c calling.Called) bool {
	call, ok := ast.As[ast.MethodCall](c.Node)
	if !ok {
		return false
	}
	switch call.Object().Kind() {
	case ast.KindCall, ast.KindStaticCall, ast.KindMethodCall:
		return c.Open
	}
	return true
}

func ancestorNames(in calling.Reading, class string) []string {
	k, ok := in.Class(class)
	if !ok {
		return nil
	}
	return ancestors(k)
}

// classesWithin gives the classes of all objects that a value holds, as those in the arrays of an array
// and in a collection.
func classesWithin(t types.Type, classes []string) []string {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindShape:
			for item := range atom.Elems() {
				classes = classesWithin(item.Value(), classes)
			}
		case types.KindArray, types.KindList, types.KindIterable:
			classes = classesWithin(atom.Value(), classes)
		case types.KindNamed:
			classes = append(classes, atom.Class())
			for arg := range atom.Elems() {
				classes = classesWithin(arg, classes)
			}
		}
	}
	return classes
}

// dumped runs what an object shows of itself, and those that its properties hold.
func dumped(in calling.Reading, classes []string, at ast.Span, found *calling.Found) {
	for i := 0; i < len(classes); i++ {
		k, ok := in.Class(classes[i])
		if !ok || slices.Contains(classes[:i], classes[i]) {
			continue
		}
		if look, ok := k.Method(token.TextDebugInfo); ok {
			found.Run(calling.Call{Kind: calling.Hook, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: at})
		}
		for look := range k.Members() {
			if m := look.Member(); m.Kind() == symbols.Property {
				classes = classesWithin(m.Type(), classes)
			}
		}
	}
}

func mayBeAny(t types.Type) bool {
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindMixed || atom.Kind() == types.KindObject {
			return true
		}
	}
	return false
}

// related boots the models that a property gives, and runs what is told of their query where it stands for
// a relation.
func related(in calling.Reading, fetch ast.PropertyFetch, found *calling.Found) {
	name, _ := codex.PropertyName(fetch, in.Src)
	queried := false
	for _, k := range modelsOf(in, calling.HeldClasses(in.TypeOf(fetch.Object().ID()))) {
		if look, ok := k.Method(name); ok && look.Member().Origin() == codex.Declared {
			queried = true
		}
	}
	models := calling.HeldClasses(in.TypeOf(fetch.ID()))
	modelsMade(in, models, fetch.Span(), found)
	if queried {
		modelsRun(in, models, eventQueried+space+eventsOnRead, fetch.Span(), found)
	}
}

// modelsRun runs what is told of some events of models.
func modelsRun(in calling.Reading, classes []string, events string, at ast.Span, found *calling.Found) {
	for _, k := range modelsOf(in, classes) {
		for _, name := range list(events) {
			found.Trigger(calling.Trigger{Kind: calling.Model, On: calling.Subject{Class: k.Name(), Name: name}, At: at})
		}
	}
}

// modelsMade boots some models.
func modelsMade(in calling.Reading, classes []string, at ast.Span, found *calling.Found) {
	for i, k := range modelsOf(in, classes) {
		if slices.Contains(classes[:i], k.Name()) {
			continue
		}
		for _, method := range append(each(modelBoots).Of(k), bootsMarked(k)...) {
			found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: method}, At: at})
		}
	}
}

// bootsMarked gives the methods of a model that an attribute has run as it boots.
func bootsMarked(k codex.Class) (methods []string) {
	for look := range k.Members() {
		if look.Member().Kind() != symbols.Method {
			continue
		}
		for a := range look.Member().Attributes() {
			if slices.Contains(list(bootMarks), a.Name()) {
				methods = append(methods, look.Name())
			}
		}
	}
	return methods
}

// factoryMakes runs what making the models of a factory does: their mutators, casts and events.
func (app *App) factoryMakes(in calling.Reading, c calling.Called, found *calling.Found) {
	for _, k := range modelsOf(in, append(calling.HeldClasses(in.TypeOf(c.ID())), c.Held...)) {
		app.allAttributes(in, k, each(castWrites), c.At, found, func(name string) bool {
			return strings.HasPrefix(name, mutatorStart) && strings.HasSuffix(name, attributeEnd)
		})
		if !strings.HasPrefix(c.Name, factoryStores) {
			continue
		}
		for _, name := range list(eventsOnCreate) {
			found.Trigger(calling.Trigger{Kind: calling.Model, On: calling.Subject{Class: k.Name(), Name: name}, At: c.At})
		}
	}
}

// resourceRuns runs what makes a response of a resource, and of those that a collection of them has.
func resourceRuns(in calling.Reading, class string, certainty calling.Certainty, at ast.Span, found *calling.Found, seen []string) {
	k, ok := in.Class(class)
	if !ok || !k.Extends(resourceClass) || slices.Contains(seen, k.Name()) {
		return
	}
	for _, method := range append(each(resourceHooks).Of(k), token.TextConstructor) {
		found.Run(calling.Call{Kind: calling.Response, Runs: calling.Target{Class: k.Name(), Method: method, IfAny: true}, At: at, Certainty: certainty})
	}
	if !k.Extends(resourceMany) {
		return
	}
	collected := slices.DeleteFunc(collectedBy(k), func(class string) bool { _, ok := in.Class(class); return !ok })
	if len(collected) == 0 {
		found.Miss(calling.Gap{Kind: calling.Response, At: at, Why: analyzer.UnknownName, Class: resourceClass})
	}
	for _, of := range collected {
		resourceRuns(in, of, certainty, at, found, append(seen, k.Name()))
	}
}

// collectedBy gives the resources that a collection makes: that of its $collects, or by its name User or
// UserResource for a UserCollection.
func collectedBy(k codex.Class) []string {
	if look, ok := k.Property(resourceCollects); ok {
		if class, ok := look.Member().Value().StringValue(); ok {
			return []string{class}
		}
	}
	if stem, ok := strings.CutSuffix(k.Name(), collectionEnd); ok {
		return []string{stem, stem + resourceEnd}
	}
	return nil
}

// resourcesOf runs the resource that toResource() makes of a model, which is the one that is given or that
// has the name of the model.
func (app *App) resourcesOf(in calling.Reading, c calling.Called, found *calling.Found) {
	if x, ok := in.Argument(c, 0); ok {
		for _, on := range in.Subjects(x) {
			resourceRuns(in, on.Class, calling.Certain, c.At, found, nil)
		}
		return
	}
	for _, k := range modelsOf(in, c.Held) {
		name := k.Name()
		if _, below, ok := strings.Cut(name, modelsPart); ok {
			name = below
		}
		names := []string{resourceNamespace + name + resourceEnd, resourceNamespace + name}
		if c.Name == resourcesOf {
			names = append(names, resourceNamespace+name+collectionEnd)
		}
		for _, class := range names {
			resourceRuns(in, class, calling.Certain, c.At, found, nil)
		}
	}
}

// ownAbilities asks for the abilities that a controller names itself for its actions.
func ownAbilities(in calling.Reading, c calling.Called, found *calling.Found) {
	around, _ := in.Scan.Around(c.At.Start)
	x, ok := in.Argument(c, 0)
	if !ok {
		return
	}
	for class, method := range in.Methods() {
		if class != around.Name() || !token.EqualFoldASCII(method.Name().Span().Text(in.Src), abilityMapMethod) {
			continue
		}
		for _, on := range in.Subjects(x) {
			for value := range calling.Returned(method.Body().Node()) {
				array, ok := ast.As[ast.Array](value)
				if !ok {
					continue
				}
				for _, item := range array.Items().All() {
					if item.IsNil() {
						continue
					}
					if text, ok := in.File.Text(item.Value()); ok {
						found.Trigger(calling.Trigger{Kind: calling.Policy, On: calling.Subject{Class: on.Class, Name: ability(text)}, At: c.At})
					}
				}
			}
		}
	}
}

// directiveCode runs what the PHP calls that a directive writes for a template.
func directiveCode(in calling.Reading, c calling.Called, found *calling.Found) {
	by, ok := in.Argument(c, 1)
	if !ok {
		return
	}
	for _, at := range namedCall.FindAllStringSubmatch(strings.ReplaceAll(by.Span().Text(in.Src), escapedSeparator, token.TextNamespaceSeparator), -1) {
		found.Run(calling.Call{Kind: calling.Template, Runs: calling.Target{Class: at[1], Method: at[2]}, At: by.Span()})
	}
}

// behindFacade runs the method of the class that a real-time facade names, and those of that name where the
// class behind a facade is not known or lacks it, as another one may be bound.
func behindFacade(in calling.Reading, c calling.Called, found *calling.Found) {
	for _, class := range c.Classes {
		if of, ok := strings.CutPrefix(class, realTimeFacades); ok {
			found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: of, Method: c.Name}, At: c.At})
			return
		}
	}
	if len(c.Classes) == 0 || !in.Below(c.Classes[0], classFacade) || strings.HasPrefix(c.Classes[0], illuminate) {
		return
	}
	havingNamed(in, c, found)
}

// boundElsewhere runs the methods of the name of a call on what the container makes, where what it binds
// depends on a condition.
func (app *App) boundElsewhere(in calling.Reading, c calling.Called, found *calling.Found) {
	call, ok := ast.As[ast.MethodCall](c.Node)
	if !ok {
		return
	}
	made, ok := in.Written(call.Object().Node())
	if !ok || !slices.Contains(list(containerAsks+space+containerMakes), made.Name) {
		return
	}
	made, _ = in.Call(call.Object().Node())
	x, ok := in.Argument(made, 0)
	if !ok {
		return
	}
	for _, on := range in.Subjects(x) {
		abstract := on.Class
		if abstract == token.TextNone {
			abstract = on.Name
		}
		if made := app.resolve(abstract); made.known && (!made.settled || len(made.unbound) > 0) {
			havingNamed(in, c, found)
			return
		}
	}
}

// otherGuards runs the method of the users of all guards, as a middleware may have another guard than that
// of the configuration be the default one.
func (app *App) otherGuards(in calling.Reading, c calling.Called, found *calling.Found) {
	if !strings.Contains(in.Src, userAsked) || !slices.ContainsFunc(c.Held, app.isUser) {
		return
	}
	for _, name := range slices.Sorted(maps.Keys(app.guards)) {
		k, ok := in.Class(app.guards[name].model)
		if !ok || slices.Contains(c.Held, k.Name()) {
			continue
		}
		if look, ok := k.Method(c.Name); ok {
			found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: c.At, Certainty: calling.Possible})
		}
	}
}

func (app *App) isUser(class string) bool {
	for _, g := range app.guards {
		if g.model != token.TextNone && token.EqualFoldASCII(g.model, class) {
			return true
		}
	}
	return false
}

// havingNamed runs each method that has the name of a call.
func havingNamed(in calling.Reading, c calling.Called, found *calling.Found) {
	classes, _ := in.Declared.Having(c.Name)
	for _, k := range classes {
		found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: k.Name(), Method: c.Name}, At: c.At, Certainty: calling.ByName})
	}
}

// castsUnknown tells of the casts of a model whose casts() computes some of them.
func (app *App) castsUnknown(in calling.Reading, fetch ast.PropertyFetch, found *calling.Found) {
	for _, k := range modelsOf(in, calling.HeldClasses(in.TypeOf(fetch.Object().ID()))) {
		for _, name := range append([]string{k.Name()}, ancestors(k)...) {
			of, ok := in.Class(name)
			if !ok || name == classModel {
				continue
			}
			if look, ok := of.Method(castsMethod); ok && look.Declaring().Name() == name && !app.models[strings.ToLower(name)].MethodCasts.Read() {
				found.Miss(calling.Gap{Kind: calling.Model, At: fetch.Span(), Why: analyzer.UnknownName, Class: classCastsAttributes})
				return
			}
		}
	}
}
