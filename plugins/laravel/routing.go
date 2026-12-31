package laravel

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	routesDir       = "routes"
	webRoutes       = "web"
	apiRoutes       = "api"
	allRoutes       = "global"
	routePrefix     = "prefix"
	routeController = "controller"
	routeMiddleware = "middleware"
	routeAny        = "any"
	routeMatch      = "match"
	parameterOpen   = "{"
	parameterClose  = "}"
	idParameter     = "id"
	verbGet         = "GET"
	verbPost        = "POST"
	verbPut         = "PUT"
	verbPatch       = "PATCH"
	verbDelete      = "DELETE"
	verbOptions     = "OPTIONS"
	verbHead        = "HEAD"
	callJSON        = "json"
	callAny         = "call"
	jsonEnd         = "json"
	urlFunction     = "url"
	pestLaravel     = `pest\laravel\`
	makesRequests   = `Illuminate\Foundation\Testing\Concerns\MakesHttpRequests`
	testCase        = `Illuminate\Foundation\Testing\TestCase`
	requestDefines  = "get post put patch delete options head json call getJson postJson putJson patchJson deleteJson optionsJson followingRedirects"
)

// verbs are the methods that a route is for, by the name of the call that defines it.
var verbs = map[string]string{
	strings.ToLower(verbGet): verbGet, strings.ToLower(verbPost): verbPost, strings.ToLower(verbPut): verbPut,
	strings.ToLower(verbPatch): verbPatch, strings.ToLower(verbDelete): verbDelete, strings.ToLower(verbOptions): verbOptions,
	routeAny: calling.Any,
}

// actionVerbs are the methods of the actions of a resource.
var actionVerbs = map[string]string{
	actionIndex: verbGet, actionCreate: verbGet, actionStore: verbPost, actionShow: verbGet, actionEdit: verbGet, actionUpdate: verbPut, actionDestroy: verbDelete,
}

// routing is what the groups around a route give it.
type routing struct {
	prefix, name string
	controller   string
	middleware   []calling.Handler
	// included is the middleware of the files that may include this one.
	included []calling.Handler
}

// routeCalls finds the routes of a file: their actions and middleware by their method and path,
// and by their name.
type routeCalls struct {
	routeReader
	in    calling.Reading
	found *calling.Found
}

func mayRoute(path, src string) bool {
	return strings.Contains(src, routeAlias) || strings.Contains(filepath.ToSlash(path), slash+routesDir+slash)
}

func readRoutes(in calling.Reading, found *calling.Found) {
	r := routeCalls{in: in, found: found, File: in.File, isRouter: func(x ast.Node) bool {
		if k := x.Kind(); k != ast.KindVariable && k != ast.KindPropertyFetch {
			return false
		}
		for atom := range in.TypeOf(x.ID()).Atoms() {
			if name := atom.Class(); name != token.TextNone && slices.ContainsFunc(list(routers), func(base string) bool { return in.Below(name, base) }) {
				return true
			}
		}
		return false
	}}
	around := routing{middleware: []calling.Handler{named(allRoutes)}}
	switch filepath.Base(in.Name) {
	case webRoutes + token.TextSourceExtension:
		around.middleware = append(around.middleware, named(webRoutes))
	case apiRoutes + token.TextSourceExtension:
		around.prefix, around.middleware = apiRoutes, append(around.middleware, named(apiRoutes))
	default:
		around.included = []calling.Handler{named(webRoutes), named(apiRoutes)}
	}
	r.within(in.Tree.Program().Node(), around)
}

func named(middleware string) calling.Handler {
	return calling.Handler{Form: calling.IsName, Target: calling.Target{Function: middleware}}
}

func (r routeCalls) within(n ast.Node, around routing) {
	ast.Walk(n, func(n ast.Node) bool {
		if k := n.Kind(); k != ast.KindMethodCall && k != ast.KindStaticCall {
			return true
		}
		links, ok := r.chain(n)
		if ok {
			r.route(links, around)
		}
		return !ok
	})
}

func (r routeCalls) route(links []link, around routing) {
	around.middleware = slices.Clip(around.middleware)
	var action ast.Expr
	var verb, uri, resource string
	var at ast.Span
	var actions []string
	for i, l := range links {
		switch l.method {
		case routePrefix:
			if text, ok := r.Text(l.arg(0)); ok {
				if uri != token.TextNone || at != (ast.Span{}) {
					uri = joined(text, uri)
				} else {
					around.prefix = joined(around.prefix, text)
				}
			}
		case routeName, routeAs:
			if text, ok := r.Text(l.arg(0)); ok {
				around.name += text
			}
		case routeController:
			around.controller = r.ClassName(classOf(l.arg(0)))
		case routeMiddleware:
			for _, arg := range l.args.Args().All() {
				around.middleware = append(around.middleware, r.in.Handlers(arg.Value())...)
			}
		case routeGroup:
			r.group(l, around)
			return
		case resourcesMethod, apiResources:
			if all, ok := ast.As[ast.Array](l.arg(0)); ok {
				for _, item := range all.Items().All() {
					if text, ok := r.Text(item.Key()); !item.IsNil() && ok {
						r.resource(text, item.Value(), r.actionsLeft(resourceActions[manyResources[l.method]], links[i+1:]), around)
					}
				}
			}
			return
		case routeMatch:
			verb, action, at = calling.Any, l.arg(2), l.args.Args().At(0).Span()
			uri, _ = r.Text(l.arg(1))
		case routeFallback:
			verb, uri, action, at = calling.Any, calling.Any, l.arg(0), l.args.Args().At(0).Span()
		default:
			if of, ok := resourceActions[l.method]; ok && l.args.Args().Len() > 1 {
				resource, _ = r.Text(l.arg(0))
				actions, action = r.actionsLeft(of, links[i+1:]), l.arg(1)
				continue
			}
			if v, ok := verbs[l.method]; ok && l.args.Args().Len() > 1 {
				verb, action, at = v, l.arg(1), l.args.Args().At(0).Span()
				uri, _ = r.Text(l.arg(0))
			}
		}
	}
	switch {
	case resource != token.TextNone:
		r.resource(resource, action, actions, around)
	case at != (ast.Span{}):
		r.runs(verb, joined(around.prefix, uri), around, r.handlers(action, around.controller), at)
	}
}

// classOf gives the class of Post::class.
func classOf(x ast.Expr) ast.Expr {
	if fetch, ok := ast.As[ast.ClassConstFetch](x); ok {
		return fetch.Class()
	}
	return x
}

func (r routeCalls) actionsLeft(actions []string, behind []link) []string {
	for _, l := range behind {
		switch l.method {
		case routeOnly:
			only := r.texts(l)
			actions = slices.DeleteFunc(slices.Clone(actions), func(a string) bool { return !slices.Contains(only, a) })
		case routeExcept:
			except := r.texts(l)
			actions = slices.DeleteFunc(slices.Clone(actions), func(a string) bool { return slices.Contains(except, a) })
		}
	}
	return actions
}

func (r routeCalls) group(l link, around routing) {
	if attributes, ok := ast.As[ast.Array](l.arg(0)); ok {
		if text, ok := r.TextItem(attributes, routePrefix); ok {
			around.prefix = joined(around.prefix, text)
		}
		if text, ok := r.TextItem(attributes, routeAs); ok {
			around.name += text
		}
		if x, ok := r.Item(attributes, routeController); ok {
			around.controller = r.ClassName(classOf(x))
		}
		if x, ok := r.Item(attributes, routeMiddleware); ok {
			around.middleware = append(around.middleware, r.in.Handlers(x)...)
		}
	}
	for _, arg := range l.args.Args().All() {
		r.within(arg.Node(), around)
	}
}

// joined gives a path below another one, without slashes around it.
func joined(prefix, uri string) string {
	return strings.Trim(strings.Trim(prefix, slash)+slash+strings.Trim(uri, slash), slash)
}

func (r routeCalls) handlers(action ast.Expr, controller string) []calling.Handler {
	if action.IsNil() {
		return nil
	}
	if array, ok := ast.As[ast.Array](action); ok {
		if uses, ok := r.Item(array, routeUses); ok {
			action = uses
		}
	}
	handlers := r.in.Handlers(action)
	for i := range handlers {
		if handlers[i].Form == calling.IsName && controller != token.TextNone {
			handlers[i].Form = calling.IsMethod
			handlers[i].Target = calling.Target{Class: controller, Method: handlers[i].Target.Function}
		}
	}
	return handlers
}

// resource registers a route for each action of a resource, as photos.comments for
// photos/{photo}/comments/{comment}.
func (r routeCalls) resource(name string, controller ast.Expr, actions []string, around routing) {
	pieces := strings.Split(name, keySeparator)
	base := token.TextNone
	for i, piece := range pieces {
		if i > 0 {
			base += slash + parameterOpen + pieces[i-1] + parameterClose
		}
		base = joined(base, piece)
	}
	one := base + slash + parameterOpen + idParameter + parameterClose
	base, one = joined(around.prefix, base), joined(around.prefix, one)
	short := name[strings.LastIndex(name, slash)+1:]
	prefix := around.name
	for _, h := range r.in.Handlers(controller) {
		if h.Form != calling.IsClass {
			continue
		}
		for _, action := range actions {
			uri := base
			switch action {
			case actionShow, actionUpdate, actionDestroy:
				uri = one
			case actionCreate:
				uri = joined(base, actionCreate)
			case actionEdit:
				uri = joined(one, actionEdit)
			}
			around.name = prefix + short + keySeparator + action
			handler := calling.Handler{Form: calling.IsMethod, Target: calling.Target{Class: h.Target.Class, Method: action}, At: h.At}
			r.runs(actionVerbs[action], uri, around, []calling.Handler{handler}, h.At)
			if action == actionUpdate {
				r.runs(verbPatch, uri, around, []calling.Handler{handler}, h.At)
			}
		}
	}
}

// runs registers what runs for a route.
func (r routeCalls) runs(verb, uri string, around routing, action []calling.Handler, at ast.Span) {
	subjects := []calling.Subject{calling.Request(verb, uri)}
	if around.name != token.TextNone && !strings.HasSuffix(around.name, keySeparator) {
		subjects = append(subjects, calling.Subject{Name: around.name})
	}
	for _, h := range action {
		switch h.Form {
		case calling.IsMethod:
			subjects = append(subjects, calling.Subject{Class: h.Target.Class, Name: h.Target.Method})
		case calling.IsClass:
			subjects = append(subjects, calling.Subject{Class: h.Target.Class, Name: listInvoke})
		}
	}
	for _, on := range subjects {
		r.runsFor(on, around.middleware, calling.Middleware, at, calling.Certain)
		r.runsFor(on, around.included, calling.Middleware, at, calling.Possible)
		r.runsFor(on, action, calling.Route, at, calling.Certain)
		if on.Class != token.TextNone {
			continue
		}
		// A group in another file may include this one below a prefix.
		on = on.Included()
		r.runsFor(on, around.middleware, calling.Middleware, at, calling.Possible)
		r.runsFor(on, action, calling.Route, at, calling.Possible)
	}
}

func (r routeCalls) runsFor(on calling.Subject, handlers []calling.Handler, kind calling.Kind, at ast.Span, certainty calling.Certainty) {
	run := func(target calling.Target) {
		r.found.Run(calling.Call{Kind: calling.Route, On: on, Runs: target, At: at, Certainty: certainty})
	}
	for _, h := range handlers {
		switch h.Form {
		case calling.IsMethod:
			run(h.Target)
			r.constructs(h.Target.Class, run)
		case calling.IsFunction, calling.InPlace:
			run(h.Target)
		case calling.IsClass:
			k, ok := r.in.Class(h.Target.Class)
			if !ok {
				continue
			}
			methods := first(listInvoke)
			if kind == calling.Middleware {
				methods = each(middlewareRuns)
			}
			for _, method := range methods.Of(k) {
				run(calling.Target{Class: k.Name(), Method: method})
			}
			r.constructs(k.Name(), run)
		case calling.IsName:
			if kind == calling.Middleware {
				r.found.Run(calling.Call{Kind: calling.Route, On: on, At: at, Certainty: certainty, Leads: &calling.Trigger{Kind: kind, On: calling.Subject{Name: beforeColon(h.Target.Function)}}})
			}
		}
	}
}

func (r routeCalls) constructs(class string, run func(calling.Target)) {
	if k, ok := r.in.Class(class); ok {
		if look, ok := k.Method(token.TextConstructor); ok {
			run(calling.Target{Class: k.Name(), Method: look.Name()})
		}
	}
}

// requests finds the route that a call of a test asks for.
func requests(in calling.Reading, c calling.Called, found *calling.Found) {
	certainty := calling.Certain
	if call, ok := ast.As[ast.Call](c.Node); ok {
		fetch, ok := ast.As[ast.ConstFetch](call.Callee())
		if !ok || !strings.HasPrefix(in.Function(fetch), pestLaravel) {
			return
		}
	} else if certainty, ok = in.IsOf(c, requestOwners); !ok {
		return
	}
	verb, position := strings.ToUpper(strings.TrimSuffix(token.ToLowerASCII(c.Name), jsonEnd)), 0
	if token.EqualFoldASCII(c.Name, callJSON) || token.EqualFoldASCII(c.Name, callAny) {
		position, verb = 1, calling.Any
		if x, ok := in.Argument(c, 0); ok {
			if text, ok := in.File.Text(x); ok {
				verb = strings.ToUpper(text)
			}
		}
	}
	x, ok := in.Argument(c, position)
	if !ok {
		return
	}
	for _, on := range asked(in, verb, x) {
		found.Trigger(calling.Trigger{Kind: calling.Route, On: on, At: c.At, Certainty: certainty})
	}
}

var requestOwners = []string{makesRequests, testCase}

// asked gives the routes that a request for the address in an expression may run.
func asked(in calling.Reading, verb string, x ast.Expr) []calling.Subject {
	return in.Requested(verb, x, func(c calling.Called) ([]calling.Subject, bool) {
		first, has := in.Argument(c, 0)
		if !has || c.Kind() != ast.KindCall {
			return nil, false
		}
		switch c.Name {
		case functionAction:
			return actionsNamed(in, first), true
		case functionRoute:
			return in.Subjects(first), true
		case urlFunction:
			return asked(in, verb, first), true
		}
		return nil, false
	})
}

// actionsNamed gives the actions that a call of action() asks for the address of.
func actionsNamed(in calling.Reading, x ast.Expr) (all []calling.Subject) {
	for _, h := range in.Handlers(x) {
		switch h.Form {
		case calling.IsMethod:
			all = append(all, calling.Subject{Class: h.Target.Class, Name: h.Target.Method})
		case calling.IsClass:
			all = append(all, calling.Subject{Class: h.Target.Class, Name: listInvoke})
		default:
			all = append(all, calling.Subject{Open: true})
		}
	}
	return all
}
