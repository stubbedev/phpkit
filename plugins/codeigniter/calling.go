package codeigniter

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceFramework = `CodeIgniter\`
	classController    = `CodeIgniter\Controller`
	classRoutes        = `CodeIgniter\Router\RouteCollection`
	classRouteService  = `CodeIgniter\Router\RouteCollectionInterface`
	classEvents        = `CodeIgniter\Events\Events`
	classCommand       = `CodeIgniter\CLI\BaseCommand`
	classFilter        = `CodeIgniter\Filters\FilterInterface`
	classMigration     = `CodeIgniter\Database\Migration`
	classSeeder        = `CodeIgniter\Database\Seeder`
	classFeature       = `CodeIgniter\Test\FeatureTestTrait`
	appControllers     = `App\Controllers\`
	modelHooks         = "beforeInsert afterInsert beforeInsertBatch afterInsertBatch beforeUpdate afterUpdate beforeUpdateBatch afterUpdateBatch beforeFind afterFind beforeDelete afterDelete"
	filterMethods      = "before after"
	controllerHooks    = "initController"
	migrationMethods   = "up down run"
	verbCalls          = "get post put patch delete options head cli add"
	matchCall          = "match"
	addCall            = "add"
	callCall           = "call"
	resourceCalls      = "resource presenter"
	resourceActions    = "index show new create edit update delete remove"
	seedCall           = "call"
	listenCall         = "on"
	triggerCall        = "trigger"
	setterStart        = "set"
	getterStart        = "get"
	actionArguments    = "/"
	groupMark          = "("
	braceOpen          = "{"
	braceClose         = "}"
	space              = " "
	groupEnd           = ")"
	pathSlash          = "/"
	remapMethod        = "_remap"
	routeNamespace     = "namespace"
)

// Calls tells what CodeIgniter runs of an application.
func (a *App) Calls(plugins.Project) calling.Rules {
	const none = calling.None
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	convention := func(kind calling.Kind, base, methods string) calling.Convention {
		return calling.Convention{Kind: kind, Base: base, Methods: each(methods)}
	}
	return calling.Rules{
		Own: []string{namespaceFramework},
		Conventions: []calling.Convention{
			{Kind: calling.Route, Base: classController, Methods: each(calling.Any), Certainty: calling.Possible},
			convention(calling.Route, classController, controllerHooks),
			convention(calling.Middleware, classFilter, filterMethods),
			convention(calling.Migration, classMigration, migrationMethods), convention(calling.Migration, classSeeder, migrationMethods),
		},
		Holding: []calling.Holding{{Kind: calling.Model, Base: classBaseModel, Members: strings.Fields(modelHooks), Own: true}},
		Registering: []calling.Registering{
			{Kind: calling.Event, Classes: []string{classEvents}, Functions: []string{listenCall}, Handler: 1},
			{Kind: calling.Migration, Classes: []string{classSeeder}, Functions: []string{seedCall}, On: none, Methods: each(migrationMethods)},
		},
		Triggering: []calling.Triggering{{Kind: calling.Event, Classes: []string{classEvents}, Functions: []string{triggerCall}, Of: none}},
		Hidden: []calling.Hidden{{
			Kind: calling.Model, Base: classEntity,
			Reads:  func(name string) []string { return []string{getterStart + studly(name)} },
			Writes: func(name string) []string { return []string{setterStart + studly(name)} },
		}},
		Code: []calling.Code{{In: func(string, string) bool { return true }, Read: routes}},
	}
}

func studly(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, string(rune(token.CharUnderscore))) {
		if part != token.TextNone {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return out.String()
}

// routes finds the actions of routes, as in $routes->get('posts/(:num)', 'Posts::show/$1'), and the
// requests of tests.
func routes(in calling.Reading, found *calling.Found) {
	verbs := strings.Fields(verbCalls + space + matchCall + space + resourceCalls + space + callCall)
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Kind() != ast.KindMethodCall || !contains(verbs, c.Name) {
			return true
		}
		c, _ = in.Call(n)
		if certainty, ok := in.IsOf(c, []string{classFeature}); ok && certainty == calling.Certain {
			requests(in, c, found)
			return true
		}
		if _, ok := in.IsOf(c, []string{classRoutes, classRouteService}); !ok {
			return true
		}
		at, verb := 0, strings.ToUpper(c.Name)
		switch {
		case c.Name == matchCall:
			at, verb = 1, calling.Any
		case c.Name == addCall:
			verb = calling.Any
		case contains(strings.Fields(resourceCalls), c.Name):
			resource(in, c, found)
			return true
		}
		path, ok := textAt(in, c, at)
		x, has := in.Argument(c, at+1)
		if !ok || !has {
			return true
		}
		for _, target := range actions(in, x) {
			found.Run(calling.Call{Kind: calling.Route, On: calling.Request(verb, braced(path)).Included(), Runs: target, At: x.Span()})
		}
		return true
	})
}

func contains(names []string, name string) bool {
	for _, one := range names {
		if token.EqualFoldASCII(one, name) {
			return true
		}
	}
	return false
}

func textAt(in calling.Reading, c calling.Called, at int) (string, bool) {
	x, ok := in.Argument(c, at)
	if !ok {
		return token.TextNone, false
	}
	return in.File.Text(x)
}

func requests(in calling.Reading, c calling.Called, found *calling.Found) {
	at, verb := 0, strings.ToUpper(c.Name)
	if c.Name == callCall {
		at, verb = 1, calling.Any
		if named, ok := textAt(in, c, 0); ok {
			verb = strings.ToUpper(named)
		}
	}
	x, ok := in.Argument(c, at)
	if !ok {
		return
	}
	for _, on := range in.Requested(verb, x, nil) {
		found.Trigger(calling.Trigger{Kind: calling.Route, On: on, At: c.At})
	}
}

// actions gives what 'Posts::show/$1' names, which is below the namespace of the controllers.
func actions(in calling.Reading, x ast.Expr) (all []calling.Target) {
	if name, ok := in.File.Text(x); ok {
		class, method, _ := strings.Cut(name, token.TextDoubleColon)
		method, _, _ = strings.Cut(method, actionArguments)
		class = strings.TrimPrefix(class, token.TextNamespaceSeparator)
		for _, namespace := range [...]string{appControllers, token.TextNone} {
			if k, ok := in.Class(namespace + class); ok {
				return []calling.Target{{Class: k.Name(), Method: method}}
			}
		}
		return nil
	}
	for _, h := range in.Handlers(x) {
		if h.Form == calling.IsMethod || h.Form == calling.InPlace {
			all = append(all, h.Target)
		}
	}
	return all
}

func resource(in calling.Reading, c calling.Called, found *calling.Found) {
	name, ok := textAt(in, c, 0)
	if !ok {
		return
	}
	k, ok := in.Class(appControllers + studly(name))
	if !ok {
		return
	}
	for method := range strings.FieldsSeq(resourceActions) {
		if _, ok := k.Method(method); ok {
			found.Run(calling.Call{Kind: calling.Route, On: calling.Request(calling.Any, name+pathSlash+calling.Any).Included(), Runs: calling.Target{Class: k.Name(), Method: method}, At: c.At, Certainty: calling.Possible})
		}
	}
}

// braced gives a path with (:num) as one with its parameters in braces.
func braced(path string) string {
	return strings.NewReplacer(groupMark, braceOpen, groupEnd, braceClose).Replace(path)
}
