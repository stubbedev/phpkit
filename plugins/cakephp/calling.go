package cakephp

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceCake   = `Cake\`
	classBehavior   = `Cake\ORM\Behavior`
	classHelper     = `Cake\View\Helper`
	classCell       = `Cake\View\Cell`
	classMailer     = `Cake\Mailer\Mailer`
	classCommand    = `Cake\Command\Command`
	classShell      = `Cake\Console\BaseCommand`
	classListener   = `Cake\Event\EventListenerInterface`
	classEventing   = `Cake\Event\EventManagerInterface`
	classDispatcher = `Cake\Event\EventDispatcherInterface`
	classEvent      = `Cake\Event\Event`
	classValidator  = `Cake\Validation\Validator`
	classRequests   = `Cake\TestSuite\IntegrationTestTrait`
	classSeed       = `Migrations\AbstractSeed`
	classMigration  = `Migrations\AbstractMigration`

	implementedEvents = "implementedEvents"
	listens           = "on"
	dispatches        = "dispatch dispatchEvent"
	tableMethods      = "initialize validation* buildRules beforeMarshal afterMarshal beforeFind beforeRules afterRules beforeSave afterSave afterSaveCommit beforeDelete afterDelete afterDeleteCommit"
	controllerHooks   = "initialize beforeFilter beforeRender beforeRedirect afterFilter shutdown startup"
	viewHooks         = "initialize beforeRender afterRender beforeRenderFile afterRenderFile beforeLayout afterLayout"
	commandMethods    = "execute initialize buildOptionParser defaultName getDescription"
	migrationMethods  = "up down change run getDependencies"
	accessorStart     = "_get"
	mutatorStart      = "_set"
	finderStart       = "find"
	sends             = "send"
	addsRule          = "add"
	finders           = "find findList findOrCreate"
	verbCalls         = "get post put patch delete head options"
	controllerEnd     = "Controller"
	pathSlash         = "/"
	dashes            = "-_"
	urlRest           = "/" + "*"
	keyController     = "controller"
	keyAction         = "action"
	connects          = "connect get post put patch delete head options"
	classRoutes       = `Cake\Routing\RouteBuilder`
	defaultAction     = "index"
)

// Calls tells what CakePHP runs of an application, most of it by the names of classes and methods.
func (a *App) Calls(plugins.Project) calling.Rules {
	const none = calling.None
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	convention := func(kind calling.Kind, base, methods string) calling.Convention {
		return calling.Convention{Kind: kind, Base: base, Methods: each(methods)}
	}
	return calling.Rules{
		Own: []string{namespaceCake},
		Conventions: []calling.Convention{
			convention(calling.Route, classController, calling.Any), convention(calling.Route, classController, controllerHooks),
			convention(calling.Route, classComponent, controllerHooks),
			convention(calling.Model, classTable, tableMethods), convention(calling.Model, classBehavior, tableMethods),
			convention(calling.Template, classHelper, viewHooks), convention(calling.Template, classCell, calling.Any),
			convention(calling.Command, classCommand, commandMethods), convention(calling.Command, classShell, commandMethods),
			convention(calling.Migration, classMigration, migrationMethods), convention(calling.Migration, classSeed, migrationMethods),
		},
		Holding: []calling.Holding{{Kind: calling.Event, Base: classListener, Members: []string{implementedEvents}, On: calling.IsSubject, Own: true}},
		Registering: []calling.Registering{
			{Kind: calling.Event, Classes: []string{classEventing}, Functions: []string{listens}, Handler: 1},
			{Kind: calling.Event, Classes: []string{classEventing}, Functions: []string{listens}, On: none, Handler: 0, Methods: each(implementedEvents)},
			{Kind: calling.Validation, Classes: []string{classValidator}, Functions: []string{addsRule}, On: none, Handler: 2},
		},
		Triggering: []calling.Triggering{
			{Kind: calling.Event, Classes: []string{classDispatcher, classEventing}, Functions: strings.Fields(dispatches), Of: none},
			{Kind: calling.Event, Classes: []string{classEvent}, Functions: []string{token.TextConstructor}, Of: none},
		},
		Hidden: []calling.Hidden{{
			Kind: calling.Model, Base: classEntity,
			Reads:  func(name string) []string { return []string{accessorStart + studly(name)} },
			Writes: func(name string) []string { return []string{mutatorStart + studly(name)} },
		}},
		Code: []calling.Code{
			{In: func(_, src string) bool { return strings.Contains(src, finderStart) || strings.Contains(src, sends) }, Read: namedMethods},
			{In: func(string, string) bool { return true }, Read: routes},
		},
	}
}

func studly(name string) string {
	var out strings.Builder
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune(dashes, r) }) {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}

// namedMethods finds the finder that a table is asked for by its name, find('published') for
// findPublished(), and the mail that a mailer sends by the name of its method.
func namedMethods(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Kind() == ast.KindCall || c.Name != finderStart && c.Name != sends {
			return true
		}
		c, _ = in.Call(n)
		x, ok := in.Argument(c, 0)
		if !ok {
			return true
		}
		name, ok := in.File.Text(x)
		if !ok {
			return true
		}
		run := func(kind calling.Kind, k codex.Class, method string, certainty calling.Certainty) {
			if look, ok := k.Method(method); ok {
				found.Run(calling.Call{Kind: kind, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: x.Span(), Certainty: certainty})
			}
		}
		for _, class := range c.Held {
			k, ok := in.Class(class)
			switch {
			case !ok:
			case c.Name == sends && k.Extends(classMailer):
				run(calling.Mail, k, name, calling.Certain)
			case c.Name == finderStart:
				run(calling.Model, k, finderStart+studly(name), calling.Certain)
			}
		}
		if c.Name != finderStart {
			return true
		}
		classes, _ := in.Declared.Having(finderStart + studly(name))
		for _, k := range classes {
			if k.Extends(classBehavior) || c.Open && k.Extends(classTable) {
				run(calling.Model, k, finderStart+studly(name), calling.Possible)
			}
		}
		return true
	})
}

// routes registers the actions of controllers by the addresses that they have without a route of their
// own, and finds the requests of tests.
func routes(in calling.Reading, found *calling.Found) {
	for class := range in.Scan.Classes() {
		k, ok := in.Class(class.Name())
		if !ok || !k.Extends(classController) {
			continue
		}
		name := strings.TrimSuffix(class.Name()[strings.LastIndex(class.Name(), token.TextNamespaceSeparator)+1:], controllerEnd)
		for _, action := range (calling.Methods{Each: []string{calling.Any}}).Of(k) {
			paths := []string{pathSlash + dashed(name) + pathSlash + dashed(action), pathSlash + dashed(name) + pathSlash + dashed(action) + urlRest}
			if action == defaultAction {
				paths = append(paths, pathSlash+dashed(name))
			}
			for _, path := range paths {
				found.Run(calling.Call{Kind: calling.Route, On: calling.Request(calling.Any, path).Included(), Runs: calling.Target{Class: k.Name(), Method: action}, At: class.NameSpan(), Itself: true, Certainty: calling.Possible})
			}
		}
	}
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Kind() != ast.KindMethodCall || !strings.Contains(verbCalls, c.Name) {
			return true
		}
		c, _ = in.Call(n)
		if x, has := in.Argument(c, 0); has {
			if certainty, ok := in.IsOf(c, []string{classRequests}); ok && certainty == calling.Certain {
				for _, on := range in.Requested(strings.ToUpper(c.Name), x, nil) {
					found.Trigger(calling.Trigger{Kind: calling.Route, On: on, At: c.At})
				}
			}
		}
		return true
	})
}

// dashed gives view-all for viewAll.
func dashed(name string) string {
	var out strings.Builder
	for i := range len(name) {
		if token.IsUpperASCII(name[i]) && i > 0 {
			out.WriteByte(dashes[0])
		}
		out.WriteByte(token.LowerASCII(name[i]))
	}
	return out.String()
}
