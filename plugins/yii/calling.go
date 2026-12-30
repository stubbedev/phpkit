package yii

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	ownNamespaces    = `yii\ Yiisoft\ Psr\`
	classController  = `yii\base\Controller`
	classWebAction   = `yii\web\Controller`
	classConsole     = `yii\console\Controller`
	classAction      = `yii\base\Action`
	classEvent       = `yii\base\Event`
	classBehavior    = `yii\base\Behavior`
	classModel       = `yii\base\Model`
	classMigration   = `yii\db\MigrationInterface`
	classWidget      = `yii\base\Widget`
	classJob         = `yii\queue\JobInterface`
	classRouteGroup  = `Yiisoft\Router\Route`
	routeActions     = "action middleware"
	actionMethods    = "action*"
	runMethods       = "run"
	widgetMethods    = "init run beforeRun afterRun"
	migrationMethods = "up down safeUp safeDown"
	jobMethods       = "execute"
	eventsMethod     = "events"
	listenCall       = "on"
	triggerCall      = "trigger"
	getterStart      = "get"
	setterStart      = "set"
	rulesMethod      = "rules"
	queryCalls       = "with joinWith innerJoinWith via"
	queryPart        = "ith("
	viaPart          = "via("
	nestedMark       = "."
)

// Calls tells what Yii runs of an application: actions by their names, handlers of events, getters
// behind properties and validators.
func (a *App) Calls(plugins.Project) calling.Rules {
	const none = calling.None
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	convention := func(kind calling.Kind, base, methods string) calling.Convention {
		return calling.Convention{Kind: kind, Base: base, Methods: each(methods)}
	}
	return calling.Rules{
		Own: strings.Fields(ownNamespaces),
		Conventions: []calling.Convention{
			convention(calling.Command, classConsole, actionMethods), convention(calling.Route, classWebAction, actionMethods),
			{Kind: calling.Route, Base: classController, Methods: each(actionMethods), Except: []string{classConsole, classWebAction}},
			convention(calling.Route, classAction, runMethods), convention(calling.Template, classWidget, widgetMethods),
			convention(calling.Migration, classMigration, migrationMethods), convention(calling.Job, classJob, jobMethods),
		},
		Holding: []calling.Holding{{Kind: calling.Event, Base: classBehavior, Members: []string{eventsMethod}, On: calling.IsSubject, Own: true}},
		Registering: []calling.Registering{
			{Kind: calling.Event, Classes: []string{classComponent}, Functions: []string{listenCall}, Handler: 1},
			{Kind: calling.Event, Classes: []string{classEvent}, Functions: []string{listenCall}, On: 1, Handler: 2},
			{Kind: calling.Route, Classes: []string{classRouteGroup}, Functions: strings.Fields(routeActions), On: none, Methods: calling.Methods{First: []string{token.TextInvoke}}},
		},
		Triggering: []calling.Triggering{
			{Kind: calling.Event, Classes: []string{classComponent}, Functions: []string{triggerCall}, Of: none},
			{Kind: calling.Event, Classes: []string{classEvent}, Functions: []string{triggerCall}, On: 1, Of: none},
		},
		Hidden: []calling.Hidden{{
			Kind: calling.Model, Base: classBaseObject,
			Reads:  func(name string) []string { return []string{getterStart + name} },
			Writes: func(name string) []string { return []string{setterStart + name} },
		}},
		Code: []calling.Code{
			{In: func(_, src string) bool { return strings.Contains(src, rulesMethod) }, Read: validators},
			{In: func(_, src string) bool { return strings.Contains(src, queryPart) || strings.Contains(src, viaPart) }, Read: relations},
		},
	}
}

// validators finds the methods that the rules of a model name.
func validators(in calling.Reading, found *calling.Found) {
	for class, m := range in.Methods() {
		k, ok := in.Class(class)
		if !ok || !token.EqualFoldASCII(m.Name().Span().Text(in.Src), rulesMethod) || !k.Extends(classModel) {
			continue
		}
		ast.Walk(m.Node(), func(n ast.Node) bool {
			lit, ok := ast.As[ast.Literal](n)
			if !ok {
				return true
			}
			if name, ok := ast.StringValue(lit.Expr(), in.Src); ok {
				if look, ok := k.Method(name); ok {
					found.Run(calling.Call{Kind: calling.Validation, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: n.Span()})
				}
			}
			return true
		})
	}
}

// relations finds the getters of the relations that a query names, as with('orders.items').
func relations(in calling.Reading, found *calling.Found) {
	names := strings.Fields(queryCalls)
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Kind() != ast.KindMethodCall {
			return true
		}
		for _, name := range names {
			if !token.EqualFoldASCII(name, c.Name) {
				continue
			}
			c, _ = in.Call(n)
			if certainty, ok := in.IsOf(c, []string{classActiveQueryIface}); ok {
				for _, arg := range c.Args.Args().All() {
					for _, on := range in.Subjects(arg.Value()) {
						related(in, c, on.Name, max(certainty, calling.Possible), found)
					}
				}
			}
		}
		return true
	})
}

func related(in calling.Reading, c calling.Called, path string, certainty calling.Certainty, found *calling.Found) {
	for name := range strings.SplitSeq(path, nestedMark) {
		if name == token.TextNone {
			continue
		}
		classes, _ := in.Declared.Having(getterStart + name)
		for _, k := range classes {
			if k.Extends(classBaseActiveRecord) {
				look, _ := k.Method(getterStart + name)
				found.Run(calling.Call{Kind: calling.Model, Runs: calling.Target{Class: k.Name(), Method: look.Name()}, At: c.At, Certainty: certainty})
			}
		}
	}
}
