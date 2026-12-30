package symfony

import (
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/servicecalls"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceSymfony = `Symfony\`
	namespaceTwig    = `Twig\`
	namespacePsr     = `Psr\`

	classAsEventListener  = `Symfony\Component\EventDispatcher\Attribute\AsEventListener`
	classEventSubscriber  = `Symfony\Component\EventDispatcher\EventSubscriberInterface`
	classDispatcher       = `Symfony\Component\EventDispatcher\EventDispatcherInterface`
	classMessageBus       = `Symfony\Component\Messenger\MessageBusInterface`
	classMessageHandler   = `Symfony\Component\Messenger\Handler\MessageHandlerInterface`
	classOldSubscribes    = `Symfony\Component\Messenger\Handler\MessageSubscriberInterface`
	classAsCommand        = `Symfony\Component\Console\Attribute\AsCommand`
	classAsCronTask       = `Symfony\Component\Scheduler\Attribute\AsCronTask`
	classAsPeriodicTask   = `Symfony\Component\Scheduler\Attribute\AsPeriodicTask`
	classScheduleProvider = `Symfony\Component\Scheduler\ScheduleProviderInterface`
	classRecurring        = `Symfony\Component\Scheduler\RecurringMessage`
	classRequired         = `Symfony\Contracts\Service\Attribute\Required`
	classVoter            = `Symfony\Component\Security\Core\Authorization\Voter\VoterInterface`
	classAuthChecker      = `Symfony\Component\Security\Core\Authorization\AuthorizationCheckerInterface`
	classIsGranted        = `Symfony\Component\Security\Http\Attribute\IsGranted`
	classValidator        = `Symfony\Component\Validator\ConstraintValidatorInterface`
	classConstraint       = `Symfony\Component\Validator\Constraint`
	classCallback         = `Symfony\Component\Validator\Constraints\Callback`
	classNormalizer       = `Symfony\Component\Serializer\Normalizer\NormalizerInterface`
	classFormType         = `Symfony\Component\Form\FormTypeInterface`
	classFormExtension    = `Symfony\Component\Form\FormTypeExtensionInterface`
	classKernel           = `Symfony\Component\HttpKernel\KernelInterface`
	classBundle           = `Symfony\Component\HttpKernel\Bundle\BundleInterface`
	classExtension        = `Symfony\Component\DependencyInjection\Extension\ExtensionInterface`
	classConfiguration    = `Symfony\Component\Config\Definition\ConfigurationInterface`
	classCompilerStep     = `Symfony\Component\DependencyInjection\Compiler\CompilerPassInterface`
	classTwigExtension    = `Twig\Extension\ExtensionInterface`
	classRuntime          = `Twig\Extension\RuntimeExtensionInterface`
	classServiceConfig    = `Symfony\Component\DependencyInjection\Loader\Configurator\AbstractServiceConfigurator`
	classRouteConfig      = `Symfony\Component\Routing\Loader\Configurator\RouteConfigurator`
	classBrowser          = `Symfony\Component\BrowserKit\AbstractBrowser`
	classConsoleApp       = `Symfony\Component\Console\Application`

	methodGetSubscribed = "getSubscribedEvents"
	methodGetHandled    = "getHandledMessages"
	methodDispatch      = "dispatch"
	methodAddListener   = "addListener"
	methodAddSubscriber = "addSubscriber"
	methodForward       = "forward"
	methodController    = "controller"
	methodFactory       = "factory"
	methodConfigurator  = "configurator"
	methodRequest       = "request"
	methodXHR           = "xmlHttpRequest"
	methodFind          = "find"
	methodTrigger       = "trigger"
	methodAdd           = "add"
	methodTag           = "tag"
	methodValidatedBy   = "validatedBy"

	paramEvent       = "event"
	paramMethods     = "methods"
	paramPath        = "path"
	eventAt          = 0
	listenerMethodAt = 1
	taskMethodAt     = 5
	periodicMethodAt = 6
	routeMethodsAt   = 6

	everyMethod       = calling.Any
	voterMethods      = "supports voteOnAttribute vote supportsAttribute supportsType"
	validatorMethods  = "validate initialize"
	normalizerMethods = "normalize supportsNormalization getSupportedTypes denormalize supportsDenormalization"
	formMethods       = "buildForm configureOptions buildView finishView getParent getBlockPrefix getExtendedTypes"
	kernelMethods     = "registerBundles configureContainer configureRoutes build boot process"
	extensionMethods  = "load prepend getConfigTreeBuilder build boot loadExtension configure prependExtension registerBundles process"
	twigMethods       = "getFilters getFunctions getTests getTokenParsers getNodeVisitors getOperators getGlobals"
	scheduleMethods   = "getSchedule"
	grantCalls        = "isGranted denyAccessUnlessGranted"
	registerCalls     = "add addCommand"
	validatorEnd      = "Validator"
	controllerKey     = "_controller"
	keyDefaults       = "defaults"
	listSeparators    = ",| "
	xmlExtension      = ".xml"
	attrCommand       = "command"
	elemCall          = "call"
	elemService       = "service"
	elemFactory       = "factory"
	elemConfigurator  = "configurator"
)

func list(names string) []string { return strings.Fields(names) }

func each(names string) calling.Methods { return calling.Methods{Each: list(names)} }

func invoked() calling.Methods { return calling.Methods{First: []string{token.TextInvoke}} }

// calls tells what Symfony runs of an application.
func (app *App) calls(p plugins.Project) calling.Rules {
	const none = calling.None
	config := filepath.Join(p.Autoload.Dir(), configDir)
	event := calling.Parameter{At: eventAt, Name: paramEvent}
	convention := func(kind calling.Kind, base string, methods calling.Methods) calling.Convention {
		return calling.Convention{Kind: kind, Base: base, Methods: methods}
	}
	return calling.Rules{
		Own: []string{namespaceSymfony, namespaceTwig, namespacePsr},
		Marking: []calling.Marking{
			{Kind: calling.Event, Attribute: classAsEventListener, On: event, Taken: true, Method: calling.Parameter{At: listenerMethodAt, Name: paramMethod}, Methods: invoked(), Named: servicecalls.ListenerFor},
			{Kind: calling.Job, Attribute: classAsMessageHandler, On: calling.Parameter{At: handlerHandlesAt, Name: paramHandles}, Taken: true, Method: calling.Parameter{At: handlerMethodAt, Name: paramMethod}, Methods: invoked()},
			{Kind: calling.Command, Attribute: classAsCommand, On: calling.Parameter{Name: paramName}, Methods: each(servicecalls.CommandMethods), Subject: servicecalls.BeforeAliases},
			{Kind: calling.Schedule, Attribute: classAsCronTask, Method: calling.Parameter{At: taskMethodAt, Name: paramMethod}, Methods: invoked()},
			{Kind: calling.Schedule, Attribute: classAsPeriodicTask, Method: calling.Parameter{At: periodicMethodAt, Name: paramMethod}, Methods: invoked()},
			{Kind: calling.Service, Attribute: classRequired},
			{Kind: calling.Validation, Attribute: classCallback},
		},
		Conventions: []calling.Convention{
			convention(calling.Command, classCommand, each(servicecalls.CommandMethods)),
			convention(calling.Policy, classVoter, each(voterMethods)),
			{Kind: calling.Policy, Base: classVoter, Methods: each(voterMethods), On: calling.Subject{Name: calling.Any}},
			convention(calling.Validation, classValidator, each(validatorMethods)),
			convention(calling.Validation, classFormType, each(formMethods)),
			convention(calling.Validation, classFormExtension, each(formMethods)),
			convention(calling.Response, classNormalizer, each(normalizerMethods)),
			convention(calling.Response, classDenormalizer, each(normalizerMethods)),
			convention(calling.Setup, classKernel, each(kernelMethods)),
			convention(calling.Setup, classBundle, each(extensionMethods)),
			convention(calling.Setup, classExtension, each(extensionMethods)),
			convention(calling.Setup, classConfiguration, each(extensionMethods)),
			convention(calling.Setup, classCompilerStep, each(extensionMethods)),
			convention(calling.Template, classTwigExtension, each(twigMethods)),
			{Kind: calling.Template, Base: classRuntime, Methods: each(everyMethod), Certainty: calling.Possible},
			convention(calling.Schedule, classScheduleProvider, each(scheduleMethods)),
			{Kind: calling.Job, Base: classMessageHandler, Start: calling.ByParameter, Methods: invoked()},
		},
		Holding: []calling.Holding{
			{Kind: calling.Event, Base: classEventSubscriber, Members: []string{methodGetSubscribed}, On: calling.IsSubject, Own: true},
			{Kind: calling.Job, Base: classOldSubscribes, Members: []string{methodGetHandled}, On: calling.IsSubject, Own: true},
		},
		Registering: []calling.Registering{
			{Kind: calling.Event, Classes: []string{classDispatcher}, Functions: []string{methodAddListener}, Handler: 1, Methods: invoked()},
			{Kind: calling.Event, Classes: []string{classDispatcher}, Functions: []string{methodAddSubscriber}, On: none, Methods: each(methodGetSubscribed)},
			{Kind: calling.Route, Classes: []string{classAbstractController}, Functions: []string{methodForward}, On: none, Methods: invoked()},
			{Kind: calling.Route, Classes: []string{classRouteConfig}, Functions: []string{methodController}, On: none, Methods: invoked()},
			{Kind: calling.Service, Classes: []string{classServiceConfig}, Functions: []string{methodFactory, methodConfigurator}, On: none, Methods: invoked()},
			{Kind: calling.Validation, Classes: []string{classAbstractController, classFormFactory}, Functions: []string{createFormMethod, createMethod, createBuilderMethod, createNamedMethod, createNamedBuilderMethod}, On: none, Methods: each(formMethods)},
			{Kind: calling.Validation, Classes: []string{classFormBuilder, classForm}, Functions: []string{methodAdd}, On: none, Handler: 1, Methods: each(formMethods)},
			{Kind: calling.Command, Classes: []string{classConsoleApp}, Functions: list(registerCalls), On: none, Methods: each(servicecalls.CommandMethods)},
			{Kind: calling.Schedule, Classes: []string{classRecurring}, Functions: []string{methodTrigger}, On: none},
		},
		Triggering: []calling.Triggering{
			{Kind: calling.Event, Classes: []string{classEventDispatcher}, Functions: []string{methodDispatch}, Of: none},
			{Kind: calling.Event, Classes: []string{classEventDispatcher}, Functions: []string{methodDispatch}, On: 1, Of: none},
			{Kind: calling.Job, Classes: []string{classMessageBus, classHandleTrait}, Functions: []string{methodDispatch, handleMethod}, Of: none},
			{Kind: calling.Policy, Classes: []string{classAuthChecker, classAbstractController, classIsGranted}, Functions: append(list(grantCalls), token.TextConstructor), Of: none},
			{Kind: calling.Command, Classes: []string{classConsoleApp}, Functions: []string{methodFind, methodGet}, Of: none, Named: servicecalls.BeforeAliases},
		},
		Code: []calling.Code{
			{In: attributesRoutes, Read: runsRoutes},
			{In: func(_, src string) bool {
				return strings.Contains(src, methodRequest) || strings.Contains(src, methodXHR)
			}, Read: requests},
			{In: func(_, src string) bool { return strings.Contains(src, validatorEnd) }, Read: constraints},
			{In: func(_, src string) bool { return strings.Contains(src, elemCall) || strings.Contains(src, methodTag) }, Read: configured},
		},
		Files: []calling.Files{
			{List: naming.Listing(p.Host.FS, config, yamlExtension, ymlExtension), Read: func(path, src string, found *calling.Found) error {
				rest, _ := hostfs.Within(config, path)
				yaml.Read(src, func(doc yaml.Node) {
					inEnvironments(doc, func(n yaml.Node) {
						servicecalls.Read(n, app.classOf, found)
						if strings.HasPrefix(rest, routesName) {
							app.runsRoutesOf(n, found)
						}
					})
				})
				return nil
			}},
			{List: naming.Listing(p.Host.FS, config, xmlExtension), Read: func(_, src string, found *calling.Found) error {
				app.runsServicesXML(src, found)
				return nil
			}},
		},
		Container: calling.Container{
			Makes: func(abstract string) (string, bool) {
				class, ok := app.services[abstract]
				return class, ok && class != abstract
			},
			Fills: isFilled,
		},
	}
}

// isFilled tells whether the container or the resolvers of arguments give a method its objects.
func isFilled(k codex.Class, method string) bool {
	if token.EqualFoldASCII(method, token.TextConstructor) {
		return true
	}
	look, ok := k.Method(method)
	if !ok || look.Visibility() != symbols.Public {
		return false
	}
	for a := range look.Member().Attributes() {
		if isRoute(a.Name()) || token.EqualFoldASCII(a.Name(), classRequired) {
			return true
		}
	}
	return k.Extends(classAbstractController)
}

// runsRoutes registers the actions that the attributes of a file make routes to.
func runsRoutes(in calling.Reading, found *calling.Found) {
	eachRoute(in.File, func(r attributeRoute) {
		target := calling.Target{Class: r.class, Method: r.method}
		run(found, target, subjectsOf(r.verbs, r.path, r.name, target), r.at)
	})
}

// subjectsOf gives what a route is asked for by.
func subjectsOf(verbs []string, path, name string, target calling.Target) []calling.Subject {
	if len(verbs) == 0 {
		verbs = []string{calling.Any}
	}
	var all []calling.Subject
	for _, verb := range verbs {
		all = append(all, calling.Request(strings.ToUpper(verb), path))
	}
	if name != token.TextNone {
		all = append(all, calling.Subject{Name: name})
	}
	return append(all, calling.Subject{Class: target.Class, Name: target.Method})
}

func run(found *calling.Found, target calling.Target, subjects []calling.Subject, at ast.Span) {
	constructor := calling.Target{Class: target.Class, Method: token.TextConstructor}
	for _, on := range subjects {
		for _, one := range [...]calling.Target{target, constructor} {
			found.Run(calling.Call{Kind: calling.Route, On: on, Runs: one, At: at})
			if on.Class == token.TextNone {
				found.Run(calling.Call{Kind: calling.Route, On: on.Included(), Runs: one, At: at, Certainty: calling.Possible})
			}
		}
	}
}

// requests finds the routes that the browser of a test asks for.
func requests(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Name != methodRequest && c.Name != methodXHR {
			return true
		}
		c, _ = in.Call(n)
		certainty, ok := in.IsOf(c, []string{classBrowser})
		if !ok {
			return true
		}
		verb := calling.Any
		if x, ok := in.Argument(c, 0); ok {
			if text, ok := in.File.Text(x); ok {
				verb = strings.ToUpper(text)
			}
		}
		x, ok := in.Argument(c, 1)
		if !ok {
			return true
		}
		for _, on := range in.Requested(verb, x, func(c calling.Called) ([]calling.Subject, bool) {
			name, has := in.Argument(c, 0)
			if !has || c.Name != methodGenerate && c.Name != methodGenerateURL {
				return nil, false
			}
			return in.Subjects(name), true
		}) {
			found.Trigger(calling.Trigger{Kind: calling.Route, On: on, At: c.At, Certainty: certainty})
		}
		return true
	})
}

// constraints leads from what checks a constraint to that, which the constraint names or else
// has the name of.
func constraints(in calling.Reading, found *calling.Found) {
	for class := range in.Scan.Classes() {
		k, ok := in.Class(class.Name())
		if !ok || !k.Extends(classConstraint) {
			continue
		}
		validator, ok := in.Class(k.Name() + validatorEnd)
		if !ok {
			if look, has := k.Method(methodValidatedBy); has && strings.HasPrefix(look.Declaring().Name(), namespaceSymfony) {
				found.Miss(calling.Gap{Kind: calling.Validation, At: class.NameSpan(), Why: analyzer.UnknownClass})
			}
			continue
		}
		for _, method := range each(validatorMethods).Of(validator) {
			found.Run(calling.Call{Kind: calling.Validation, Runs: calling.Target{Class: validator.Name(), Method: method}, At: class.NameSpan()})
		}
	}
}

// configured finds the methods that a configuration written in PHP names, as in
// set(Mailer::class)->call('setLogger').
func configured(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		call, ok := ast.As[ast.MethodCall](n)
		if !ok {
			return true
		}
		name := in.Identifier(call.Name())
		if name != elemCall && name != methodTag {
			return true
		}
		c, _ := in.Call(n)
		certainty, ok := in.IsOf(c, []string{classServiceConfig})
		class, set := configures(in, call.Object())
		if !ok || !set {
			return true
		}
		if name == elemCall {
			if x, ok := in.Argument(c, 0); ok {
				if text, ok := in.File.Text(x); ok {
					found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: class, Method: text}, At: c.At, Certainty: certainty})
				}
			}
			return true
		}
		x, _ := in.Argument(c, 0)
		attributes, _ := in.Argument(c, 1)
		tag, _ := in.File.Text(x)
		options := map[string]string{}
		if array, ok := ast.As[ast.Array](attributes); ok {
			for _, key := range [...]string{paramEvent, attrMethod, attrHandles, attrCommand} {
				if text, ok := in.TextItem(array, key); ok {
					options[key] = text
				}
			}
		}
		servicecalls.Tagged(class, tag, func(key string) string { return options[key] }, c.At, found)
		return true
	})
}

// configures gives the class of the service that a chain of calls is about.
func configures(in calling.Reading, x ast.Expr) (string, bool) {
	for {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return token.TextNone, false
		}
		if name := in.Identifier(call.Name()); name == methodSet || name == methodGet {
			for _, arg := range call.Args().Args().All() {
				for _, h := range in.Handlers(arg.Value()) {
					if h.Form == calling.IsClass {
						return h.Target.Class, true
					}
				}
			}
			return token.TextNone, false
		}
		x = call.Object()
	}
}

// classOf gives the class of a service, by its id.
func (app *App) classOf(id string) string {
	id = strings.TrimPrefix(id, extension.ServiceReference)
	if class, ok := app.services[id]; ok {
		return class
	}
	return id
}

// runsRoutesOf reads the routes of a file of the configuration.
func (app *App) runsRoutesOf(doc yaml.Node, found *calling.Found) {
	for _, it := range doc.Items {
		controller, ok := it.Value.Get(methodController)
		if !ok {
			defaults, _ := it.Value.Get(keyDefaults)
			controller, ok = defaults.Get(controllerKey)
		}
		path, has := it.Value.Get(keyPath)
		if !ok || !has {
			continue
		}
		target, ok := calling.Method(controller.Text, token.TextInvoke)
		if !ok {
			found.Miss(calling.Gap{Kind: calling.Route, At: servicecalls.KeySpan(it), Why: analyzer.UnknownCallable})
			continue
		}
		target.Class = app.classOf(target.Class)
		methods, _ := it.Value.Get(paramMethods)
		verbs := strings.FieldsFunc(methods.Text, func(r rune) bool { return strings.ContainsRune(listSeparators, r) })
		for _, verb := range methods.Items {
			verbs = append(verbs, verb.Value.Text)
		}
		run(found, target, subjectsOf(verbs, path.Text, it.Key, target), servicecalls.KeySpan(it))
	}
}

// runsServicesXML reads what the container runs to make the services of a file of XML.
func (app *App) runsServicesXML(src string, found *calling.Found) {
	s := xmlScanner{src: src}
	class := token.TextNone
	for t := s.next(); t.kind != xmlEOF; t = s.next() {
		if t.kind != xmlStart {
			continue
		}
		at := ast.Span{Start: uint32(t.at), End: uint32(s.at)}
		option := func(name string) string { value, _ := attr(t.attrs, name); return value }
		switch t.name {
		case elemService:
			if class = option(attrClass); class == token.TextNone {
				class = option(attrID)
			}
			if class != token.TextNone && option(attrAlias) == token.TextNone {
				servicecalls.Makes(class, token.TextConstructor, at, found)
			}
		case elemCall:
			servicecalls.Makes(class, option(attrMethod), at, found)
		case elemFactory, elemConfigurator:
			by := class
			if of := option(attrClass); of != token.TextNone {
				by = of
			} else if id := option(elemService); id != token.TextNone {
				by = app.classOf(id)
			}
			method := option(attrMethod)
			if method == token.TextNone {
				method = token.TextInvoke
			}
			servicecalls.Makes(by, method, at, found)
		case elemTag:
			servicecalls.Tagged(class, option(attrName), option, at, found)
		}
	}
}

func isRoute(class string) bool {
	return token.EqualFoldASCII(class, classRoute) || token.EqualFoldASCII(class, classRouteAnnotation)
}

// verbsIn gives the methods that a route is for.
func verbsIn(f *phpfile.File, x ast.Expr) (verbs []string) {
	if text, ok := f.Text(x); ok {
		return []string{text}
	}
	if array, ok := ast.As[ast.Array](x); ok {
		for _, item := range array.Items().All() {
			if text, ok := f.Text(item.Value()); ok {
				verbs = append(verbs, text)
			}
		}
	}
	return verbs
}
