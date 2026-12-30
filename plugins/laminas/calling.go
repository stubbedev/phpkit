package laminas

import (
	"strings"

	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	ownNamespaces   = `Laminas\ Mezzio\ Psr\`
	classEvents     = `Laminas\EventManager\EventManagerInterface`
	classShared     = `Laminas\EventManager\SharedEventManagerInterface`
	classMezzio     = `Mezzio\Application`
	classCollector  = `Mezzio\Router\RouteCollectorInterface`
	classMiddle     = `Psr\Http\Server\MiddlewareInterface`
	classHandler    = `Psr\Http\Server\RequestHandlerInterface`
	attachCall      = "attach"
	triggerCalls    = "trigger triggerUntil triggerEvent"
	routeCalls      = "get post put patch delete any route"
	pipeCall        = "pipe"
	actionMethods   = "*Action"
	middlewareRuns  = "process handle"
	moduleName      = `\Module`
	moduleConfigs   = "getConfig onBootstrap init getAutoloaderConfig getModuleDependencies getConsoleUsage " + getServiceConfig + " " + getControllerConfig + " " + getPluginConfig + " " + getViewHelperConfig + " " + getFormElementConfig + " " + getFilterConfig + " " + getValidatorConfig + " " + getInputFilterConfig + " " + getHydratorConfig + " " + getRouteConfig
	providerName    = `\ConfigProvider`
	sharedHandlerAt = 2
)

// Calls tells what Laminas and Mezzio run of an application.
func (app *App) Calls(plugins.Project) calling.Rules {
	const none = calling.None
	each := func(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }
	return calling.Rules{
		Own: strings.Fields(ownNamespaces),
		Conventions: []calling.Convention{
			{Kind: calling.Route, Base: classAbstractController, Methods: each(actionMethods)},
			{Kind: calling.Middleware, Base: classMiddle, Methods: each(middlewareRuns)},
			{Kind: calling.Route, Base: classHandler, Methods: each(middlewareRuns)},
		},
		Registering: []calling.Registering{
			{Kind: calling.Event, Classes: []string{classEvents}, Functions: []string{attachCall}, Handler: 1, Methods: calling.Methods{First: []string{token.TextInvoke}}},
			{Kind: calling.Event, Classes: []string{classShared}, Functions: []string{attachCall}, On: 1, Handler: sharedHandlerAt, Methods: calling.Methods{First: []string{token.TextInvoke}}},
			{Kind: calling.Route, Classes: []string{classMezzio, classCollector}, Functions: strings.Fields(routeCalls), On: none, Handler: 1, Methods: each(middlewareRuns)},
			{Kind: calling.Middleware, Classes: []string{classMezzio}, Functions: []string{pipeCall}, On: none, Methods: each(middlewareRuns)},
			{Kind: calling.Middleware, Classes: []string{classMezzio}, Functions: []string{pipeCall}, On: none, Handler: 1, Methods: each(middlewareRuns)},
		},
		Triggering: []calling.Triggering{{Kind: calling.Event, Classes: []string{classEvents}, Functions: strings.Fields(triggerCalls), Of: none}},
		Code: []calling.Code{{In: func(_, src string) bool {
			return strings.Contains(src, moduleName[1:]) || strings.Contains(src, providerName[1:])
		}, Read: modules}},
	}
}

// modules finds the methods of the classes that a module manager asks for configuration.
func modules(in calling.Reading, found *calling.Found) {
	for class := range in.Scan.Classes() {
		methods := token.TextInvoke
		switch {
		case strings.HasSuffix(class.Name(), moduleName):
			methods = moduleConfigs
		case !strings.HasSuffix(class.Name(), providerName):
			continue
		}
		k, ok := in.Class(class.Name())
		if !ok {
			continue
		}
		for _, method := range (calling.Methods{Each: strings.Fields(methods)}).Of(k) {
			found.Run(calling.Call{Kind: calling.Setup, Runs: calling.Target{Class: k.Name(), Method: method}, At: class.NameSpan(), Itself: true})
		}
	}
}
