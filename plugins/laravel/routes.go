package laravel

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	routeAlias = "Route"
	routeCall  = routeAlias + token.TextDoubleColon

	routeName         = "name"
	routeAs           = "as"
	routeGroup        = "group"
	routeOnly         = "only"
	routeExcept       = "except"
	routeNamesOf      = "names"
	routeShallow      = "shallow"
	routeCreatable    = "creatable"
	routeDestroyable  = "destroyable"
	resourceMethod    = "resource"
	apiResourceMethod = "apiresource"
	resourcesMethod   = "resources"
	apiResources      = "apiresources"
	softResources     = "softdeletableresources"
	singletonResource = "singleton"
	singletonsMethod  = "singletons"
	apiSingleton      = "apisingleton"
	apiSingletons     = "apisingletons"
	actionIndex       = "index"
	actionCreate      = "create"
	actionStore       = "store"
	actionShow        = "show"
	actionEdit        = "edit"
	actionUpdate      = "update"
	actionDestroy     = "destroy"
	optionsAt         = 2
	optionsOfManyAt   = 1

	// makesRoute are the methods that make a route. Of the names before them the last one counts, and
	// one behind them is put behind that.
	makesRoute = "get post put patch delete options query any match view redirect permanentredirect fallback"
	// routeWords are the other methods of a router, of routes, of groups and of resources, which give
	// no name by themselves. A method that is not among them is a macro.
	routeWords = "allowstrashedbindings attribute bind bindingfieldfor bindingfields block can controller controllermiddleware defaults domain " +
		"enforcesscopedbindings excludedmiddleware httponly httpsonly macro metadata middleware middlewarefor middlewaregroup aliasmiddleware missing mixin model namespace " +
		"parameter parameters parameternames pattern patterns prefix prependmiddlewaretogroup preventsscopedbindings pushmiddlewaretogroup removemiddlewarefromgroup flushmiddlewaregroups " +
		"resourceparameters resourceverbs scopebindings scoped secure setbindingfields setdefaults setmetadata setwheres seturi singularresourceparameters " +
		"substituteimplicitbindingsusing uses waitsfor where wherealpha wherealphanumeric wherein wherenumber whereulid whereuuid withoutblocking " +
		"withoutmiddleware withoutmiddlewarefor withoutscopedbindings withtrashed " + routeShallow + " " + routeCreatable + " " + routeDestroyable + " " + routeOnly + " " + routeExcept + " " + routeNamesOf
	// asksRouter are the methods that tell something of the routes there are.
	asksRouter = "getroutes has is uses current currentrouteaction currentroutename currentroutenamed currentrouteuses getcurrentroute getcurrentrequest " +
		"dispatch dispatchtoroute gathermiddleware gatherroutemiddleware getbindingcallback getgroupstack getlastgroupprefix getmiddleware getmiddlewaregroups getpatterns " +
		"hasgroupstack hasmiddlewaregroup input prepareresponse resolvemiddleware respondwithroute substitutebindings substituteimplicitbindings toresponse uniquemiddleware matched " +
		"setcontainer tap prepareforserialization mergewithlastgroup setroutes"

	routerWord         = "router"
	withRouting        = "withRouting"
	loadRoutesFrom     = "loadRoutesFrom"
	authRoutes         = "routes"
	missingRoutes      = "resolveMissingNamedRoutesUsing"
	authCall           = "Auth" + token.TextDoubleColon + authRoutes
	frameworkStorage   = "src/Illuminate/Filesystem/FilesystemServiceProvider.php"
	routeMentions      = routeCall + " " + withRouting + " " + loadRoutesFrom + " $" + routerWord + " " + token.TextObjectOperator + routerWord + " '" + routerWord + "' " + authCall + " " + missingRoutes
	packagedRouteWords = `Facades\Route; ['router'] Illuminate\Routing\ Illuminate\Contracts\Routing\ ` + missingRoutes + " " + authCall
	routesPart         = slash + routesDir + slash
)

// resourceActions are those that a method makes a route for each of, by its name in lower case.
var resourceActions = map[string][]string{
	resourceMethod:    {actionIndex, actionCreate, actionStore, actionShow, actionEdit, actionUpdate, actionDestroy},
	apiResourceMethod: {actionIndex, actionStore, actionShow, actionUpdate, actionDestroy},
	singletonResource: {actionShow, actionEdit, actionUpdate},
	apiSingleton:      {actionShow, actionUpdate},
}

// manyResources are the methods that take an array of what another one takes one of.
var manyResources = map[string]string{resourcesMethod: resourceMethod, apiResources: apiResourceMethod, softResources: resourceMethod, singletonsMethod: singletonResource, apiSingletons: apiSingleton}

func namesRoutes(_, src string) bool { return nameread.Mentions(src, list(routeMentions)) }

func packagesRoutes(path, src string) bool {
	return nameread.Mentions(src, list(packagedRouteWords)) || strings.Contains(src, routeCall) && strings.Contains(filepath.ToSlash(path), routesPart)
}

// routeNames finds the names of the routes that a file registers, with the prefixes of the groups
// around them in the file. Those of a group that includes another file are for the names in that.
func routeNames(env discovery.Environment, vendored func(path string) bool) reading {
	return func(f *phpfile.File, to saying) {
		(routeReader{File: f, to: to, env: env, vendored: vendored, isRouter: func(x ast.Node) bool { return isRouter(f, x) }}).within(f.Tree.Program().Node(), nameread.Whole(token.TextNone))
	}
}

// isRouter tells whether an expression is the router by how it is called: $router, $this->router,
// $app['router'] or app('router').
func isRouter(f *phpfile.File, x ast.Node) bool {
	switch x.Kind() {
	case ast.KindVariable:
		return f.Variable(ast.Narrow[ast.Variable](x)) == routerWord
	case ast.KindPropertyFetch:
		return f.Is(ast.Narrow[ast.PropertyFetch](x).Name(), routerWord)
	case ast.KindArrayDimFetch:
		key, ok := f.Text(ast.Narrow[ast.ArrayDimFetch](x).Dim())
		return ok && key == routerWord
	case ast.KindCall, ast.KindMethodCall:
		key, ok := firstText(f, ast.ArgsOf(x))
		return ok && key == routerWord
	}
	return false
}

type routeReader struct {
	*phpfile.File
	to  saying
	env discovery.Environment
	// vendored tells whether a file is one of a package.
	vendored func(path string) bool
	// isRouter tells whether an expression is an object that takes routes.
	isRouter func(ast.Node) bool
}

type link struct {
	method string
	args   ast.ArgList
}

func (r routeReader) within(n ast.Node, prefix nameread.Written) {
	ast.Walk(n, func(n ast.Node) bool {
		if links, ok := r.chain(n); ok {
			r.registered(links, prefix)
			return false
		}
		r.other(n, prefix)
		return true
	})
}

// other reads what is no call of the router: another file that is included, and a name for a route
// that something else gives.
func (r routeReader) other(n ast.Node, prefix nameread.Written) {
	switch n.Kind() {
	case ast.KindInclude:
		for _, path := range r.files(ast.Narrow[ast.Include](n).Operand(), prefix) {
			r.to.Include(path, prefix)
		}
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](n)
		if r.Is(call.Name(), authRoutes) && strings.EqualFold(r.ClassName(call.Class()), classAuthFacade) {
			r.to.Open(prefix.Pattern)
		}
		if r.Is(call.Name(), missingRoutes) {
			r.to.Open(naming.Pattern{})
		}
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		args := call.Args().Args()
		switch {
		case r.Is(call.Name(), withRouting), r.Is(call.Name(), loadRoutesFrom):
			for _, arg := range args.All() {
				if !arg.Value().IsNil() && arg.Value().Kind() != ast.KindClosure && arg.Value().Kind() != ast.KindArrowFunction {
					r.file(arg.Value(), prefix)
				}
			}
		case r.Is(call.Name(), missingRoutes):
			r.to.Open(naming.Pattern{})
		case r.Is(call.Name(), routeName) && args.Len() == 1 && !args.At(0).Placeholder():
			of, ok := ast.As[ast.StaticCall](call.Object())
			for _, name := range nameread.All(r.File, args.At(0).Value()) {
				if ok && r.Is(of.Name(), methodRoute) {
					r.to.Name(prefix.Then(name), args.At(0).Value().Span())
				}
				r.to.Open(nameread.Written{Computed: true}.Then(name).Pattern)
			}
		}
	}
}

// file has the routes in another file below a prefix. The names in one of a package are read only if
// that has them itself.
func (r routeReader) file(x ast.Expr, prefix nameread.Written) {
	for _, path := range r.files(x, prefix) {
		r.to.Include(path, prefix)
		if r.vendored(path) && !r.vendored(r.Name) {
			r.to.Open(naming.Pattern{Begins: prefix.Begins})
		}
	}
}

// files gives those that an expression names. One that is not known may be any of the project, which
// have their names without a prefix too.
func (r routeReader) files(x ast.Expr, prefix nameread.Written) (paths []string) {
	in := consteval.New(r.Src, r.Names, r.env.Options(r.Name))
	v := in.Eval(x)
	files := []consteval.Value{v}
	if v.Kind() == consteval.Array {
		files = files[:0]
		for _, item := range v.Items().All() {
			files = append(files, item.Value)
		}
	}
	for _, one := range files {
		if path, ok := one.Text(); !ok {
			if prefix.Computed || prefix.Begins != token.TextNone {
				r.to.Open(naming.Pattern{Begins: prefix.Begins})
			}
		} else if strings.HasSuffix(path, token.TextSourceExtension) {
			paths = append(paths, r.env.Absolute(path))
		}
	}
	return paths
}

// chain gives the calls that begin with one of the Route facade or on the router, in the order in which
// they run.
func (r routeReader) chain(n ast.Node) (links []link, ok bool) {
	for {
		if len(links) > 0 && r.isRouter != nil && n.Kind() != ast.KindStaticCall && r.isRouter(n) {
			slices.Reverse(links)
			return links, true
		}
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			links = append(links, link{strings.ToLower(r.Identifier(call.Name())), call.Args()})
			n = call.Object().Node()
			continue
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			links = append(links, link{strings.ToLower(r.Identifier(call.Name())), call.Args()})
			slices.Reverse(links)
			class := r.ClassName(call.Class())
			return links, strings.EqualFold(class, classRouteFacade) || strings.EqualFold(class, routeAlias)
		}
		return nil, false
	}
}

func (l link) arg(i int) ast.Expr {
	if i >= l.args.Args().Len() {
		return ast.Expr{}
	}
	return l.args.Args().At(i).Value()
}

func (r routeReader) registered(links []link, prefix nameread.Written) {
	if slices.Contains(list(asksRouter), links[0].method) {
		return
	}
	names, at, named, made := []nameread.Written{nameread.Whole(token.TextNone)}, ast.Span{}, false, false
	sets := func(x ast.Expr) {
		if x.IsNil() {
			return
		}
		next := nameread.All(r.File, x)
		if made {
			next = nameread.Joined(names, next)
		}
		names, at, named = next, x.Span(), true
	}
	each := func(use func(name nameread.Written)) {
		for _, name := range names {
			use(name)
		}
	}
	for i, l := range links {
		many, isMany := manyResources[l.method]
		_, isResource := resourceActions[l.method]
		switch {
		case l.method == routeGroup:
			each(func(name nameread.Written) { r.group(l, i == 0, prefix, name) })
			return
		case isResource:
			each(func(name nameread.Written) {
				r.resource(l.method, l.arg(0), l.arg(optionsAt), links[i+1:], prefix, name)
			})
			return
		case isMany:
			all, ok := ast.As[ast.Array](l.arg(0))
			if !ok {
				r.to.Open(prefix.Pattern)
				return
			}
			for _, item := range all.Items().All() {
				each(func(name nameread.Written) {
					r.resource(many, item.Key(), l.arg(optionsOfManyAt), links[i+1:], prefix, name)
				})
			}
			return
		case l.method == routeName, l.method == routeAs:
			sets(l.arg(0))
		case slices.Contains(list(makesRoute), l.method):
			for _, arg := range l.args.Args().All() {
				if action, ok := ast.As[ast.Array](arg.Value()); ok {
					if as, ok := r.Item(action, routeAs); ok {
						sets(as)
					}
				}
			}
			made = true
		case !slices.Contains(list(routeWords), l.method):
			r.to.Open(naming.Pattern{Begins: prefix.Begins})
			r.arguments(l, prefix)
		case !made:
			r.arguments(l, prefix)
		}
	}
	if named {
		each(func(name nameread.Written) { r.to.Name(prefix.Then(name), at) })
	}
}

// arguments reads the closures that a call is given, as a macro.
func (r routeReader) arguments(l link, prefix nameread.Written) {
	for _, arg := range l.args.Args().All() {
		if x := arg.Value(); x.Kind() == ast.KindClosure || x.Kind() == ast.KindArrowFunction {
			r.within(x.Node(), prefix)
		}
	}
}

// group reads the routes of one, which a router takes with its attributes and a registrar without.
func (r routeReader) group(l link, onRouter bool, prefix, name nameread.Written) {
	if onRouter {
		if l.args.Args().Len() > 1 {
			for _, as := range nameread.Below(r.File, l.arg(0), routeAs) {
				r.grouped(l, onRouter, prefix.Then(as))
			}
			return
		}
	}
	r.grouped(l, onRouter, prefix.Then(name))
}

func (r routeReader) grouped(l link, onRouter bool, prefix nameread.Written) {
	for i, arg := range l.args.Args().All() {
		if onRouter && i == 0 && l.args.Args().Len() > 1 || arg.Value().IsNil() {
			continue
		}
		switch x := arg.Value(); x.Kind() {
		case ast.KindClosure, ast.KindArrowFunction:
			r.within(x.Node(), prefix)
		default:
			r.file(x, prefix)
		}
	}
}

// resourceOptions are what decides on the names of the routes of a resource.
type resourceOptions struct {
	actions []string
	own     map[string]ast.Expr
	base    ast.Expr
	// unread tells that the names are computed.
	unread, shallow bool
}

func (r routeReader) optionsOf(method string, given ast.Expr, behind []link) resourceOptions {
	all := resourceActions[method]
	single := method == singletonResource || method == apiSingleton
	of := resourceOptions{actions: all, own: map[string]ast.Expr{}}
	left := func(of []string, keep func(action string) bool) []string {
		return slices.DeleteFunc(slices.Clone(of), func(a string) bool { return !keep(a) })
	}
	names := func(x ast.Expr) {
		listed, isArray := ast.As[ast.Array](x)
		if !isArray {
			of.base = x
			return
		}
		for _, item := range listed.Items().All() {
			if action, ok := r.Text(item.Key()); ok {
				of.own[action] = item.Value()
			} else {
				of.unread = true
			}
		}
	}
	apply := func(option string, l link) {
		switch option {
		case routeOnly:
			if only := r.texts(l); len(only) > 0 {
				of.actions = left(resourceActions[resourceMethod], func(a string) bool { return slices.Contains(only, a) && (!single || slices.Contains(all, a)) })
			}
		case routeExcept:
			except := r.texts(l)
			of.actions = left(of.actions, func(a string) bool { return !slices.Contains(except, a) })
		case routeShallow:
			of.shallow = true
		case routeCreatable:
			of.actions = append(slices.Clone(of.actions), actionStore, actionDestroy)
			if method == singletonResource {
				of.actions = append(of.actions, actionCreate)
			}
		case routeDestroyable:
			of.actions = append(slices.Clone(of.actions), actionDestroy)
		}
	}
	if options, ok := ast.As[ast.Array](given); ok {
		for _, item := range options.Items().All() {
			switch option, ok := r.Text(item.Key()); {
			case !ok:
				of.unread = true
			case option == routeNamesOf:
				names(item.Value())
			case option == routeOnly || option == routeExcept:
				only := r.textsIn(item.Value())
				if option == routeOnly && len(only) > 0 {
					of.actions = left(resourceActions[resourceMethod], func(a string) bool { return slices.Contains(only, a) })
				} else {
					of.actions = left(of.actions, func(a string) bool { return !slices.Contains(only, a) })
				}
			default:
				apply(option, link{})
			}
		}
	} else if !given.IsNil() {
		of.unread = true
	}
	for _, l := range behind {
		switch {
		case l.method == routeName && !l.arg(1).IsNil():
			if action, ok := r.Text(l.arg(0)); ok {
				of.own[action] = l.arg(1)
			} else {
				of.unread = true
			}
		case l.method == routeNamesOf:
			names(l.arg(0))
		default:
			apply(l.method, l)
		}
	}
	of.actions = slices.Sorted(slices.Values(of.actions))
	of.actions = slices.Compact(of.actions)
	return of
}

// resource adds a name for each action of a resource, as ResourceRegistrar::getResourceRouteName() gives
// it.
func (r routeReader) resource(method string, x, given ast.Expr, behind []link, prefix, as nameread.Written) {
	if x.IsNil() {
		return
	}
	of := r.optionsOf(method, given, behind)
	base, at := nameread.In(r.File, x), x.Span()
	if !base.Computed {
		base.Begins = base.Begins[strings.LastIndex(base.Begins, slash)+1:]
	}
	if of.unread {
		r.to.Open(naming.Pattern{Begins: prefix.Begins})
	}
	for _, action := range of.actions {
		if own, ok := of.own[action]; ok {
			r.to.Name(prefix.Then(nameread.In(r.File, own)), own.Span())
			continue
		}
		name := base
		if of.shallow && !base.Computed && slices.Contains(list(shallowActions), action) {
			name.Begins = base.Begins[strings.LastIndex(base.Begins, keySeparator)+1:]
		}
		if !of.base.IsNil() {
			name = nameread.In(r.File, of.base)
		}
		if as.Computed || as.Begins != token.TextNone {
			name = as.Then(nameread.Whole(keySeparator)).Then(name)
		}
		if name = name.Then(nameread.Whole(keySeparator + action)); !name.Computed {
			name.Begins = strings.Trim(name.Begins, keySeparator)
		}
		r.to.Name(prefix.Then(name), at)
	}
}

const shallowActions = actionShow + " " + actionEdit + " " + actionUpdate + " " + actionDestroy

// texts gives the strings that a call is given, one by one or as an array.
func (r routeReader) texts(l link) (all []string) {
	for _, arg := range l.args.Args().All() {
		all = append(all, r.textsIn(arg.Value())...)
	}
	return all
}

func (r routeReader) textsIn(x ast.Expr) (all []string) {
	if array, ok := ast.As[ast.Array](x); ok {
		for _, item := range array.Items().All() {
			if text, ok := r.Text(item.Value()); ok {
				all = append(all, text)
			}
		}
	} else if text, ok := r.Text(x); ok {
		all = append(all, text)
	}
	return all
}
