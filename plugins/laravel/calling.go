package laravel

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Lists of names, with spaces between them.
const (
	listInvoke      = "__invoke"
	listHandle      = "handle __invoke"
	listConstructor = token.TextConstructor

	gates         = `Illuminate\Support\Facades\Gate Illuminate\Contracts\Auth\Access\Gate`
	authorizables = `Illuminate\Contracts\Auth\Access\Authorizable Illuminate\Foundation\Auth\Access\Authorizable`
	authorizes    = `Illuminate\Foundation\Auth\Access\AuthorizesRequests`
	gateAsks      = "allows denies check any none authorize inspect raw"
	userAsks      = "can canAny cant cannot"
	gateDefines   = "define"
	gateAround    = "before after"
	gatePolicy    = "policy"
	bladeAsks     = "@can @cannot @canany @elsecan @elsecannot @elsecanany"
	abilitiesOf   = "authorize authorizeForUser"

	dispatchers       = `Illuminate\Support\Facades\Event Illuminate\Contracts\Events\Dispatcher`
	eventListens      = "listen"
	eventSubscribes   = "subscribe"
	eventDispatches   = "dispatch dispatchIf dispatchUnless until fire push flush"
	eventFunctions    = "event broadcast broadcast_if broadcast_unless"
	eventTrait        = `Illuminate\Foundation\Events\Dispatchable`
	eventStatics      = "dispatch dispatchIf dispatchUnless broadcast"
	eventProviderName = "EventServiceProvider"
	eventProvider     = `Illuminate\Foundation\Support\Providers\EventServiceProvider`
	propertyListen    = "listen"
	propertySubs      = "subscribe"
	propertyObserver  = "observers"
	propertyPolicies  = "policies"
	appDir            = "app"
	handleStart       = "handle" + calling.Any
	listenersDir      = "Listeners"
	policiesPart      = `\Policies\`
	policyEnd         = "Policy"
	modelsPart        = `\Models\`
	beforeMethod      = "before"

	jobBases      = `Illuminate\Contracts\Queue\ShouldQueue Illuminate\Foundation\Bus\Dispatchable`
	jobDispatches = "dispatch dispatchIf dispatchUnless dispatchSync dispatchAfterResponse dispatchNow withChain"
	jobHooks      = "middleware displayName tries maxExceptions backoff timeout retryUntil tags failed uniqueId uniqueFor uniqueVia viaQueue viaConnection withDelay shouldQueue prepareForDispatch expireAfter queue messageGroup deduplicationId debounceId"
	jobTakers     = "dispatch dispatchSync dispatchNow dispatchToQueue dispatchAfterResponse later push pushOn bulk chain batch job laterOn"
	jobFunctions  = "dispatch dispatch_sync dispatch_now"
	jobMiddleware = "through"
	memberMiddle  = "middleware"
	pendingJobs   = `Illuminate\Foundation\Bus\PendingDispatch Illuminate\Foundation\Bus\PendingChain Illuminate\Bus\Queueable`
	buses         = `Illuminate\Support\Facades\Bus Illuminate\Contracts\Bus\Dispatcher Illuminate\Bus\Dispatcher Illuminate\Contracts\Queue\Queue Illuminate\Contracts\Queue\Factory Illuminate\Support\Facades\Queue Illuminate\Foundation\Bus\DispatchesJobs`

	schedules     = `Illuminate\Support\Facades\Schedule Illuminate\Console\Scheduling\Schedule`
	scheduleCalls = "call"
	scheduleJobs  = "job"

	commandClass   = `Illuminate\Console\Command`
	commandHooks   = "initialize interact isHidden configure getArguments getOptions isolatableId isolationLockExpiresAt promptForMissingArgumentsUsing afterPromptingForMissingArguments"
	commandTakers  = `Illuminate\Support\Facades\Artisan Illuminate\Contracts\Console\Kernel Illuminate\Support\Facades\Schedule Illuminate\Console\Scheduling\Schedule Illuminate\Console\Command Illuminate\Foundation\Testing\Concerns\InteractsWithConsole Illuminate\Foundation\Testing\TestCase`
	commandCalls   = "call callSilent callSilently queue command artisan"
	commandDefines = "command"
	commandDefiner = `Illuminate\Support\Facades\Artisan Illuminate\Contracts\Console\Kernel`
	signatureName  = "signature"
	commandNamed   = "name"

	mailHooks         = "build envelope content attachments headers middleware backoff failed retryUntil"
	notificationClass = `Illuminate\Notifications\Notification`
	notificationHooks = "via to* shouldSend viaQueues viaConnections databaseType broadcastType broadcastOn broadcastAs withDelay middleware failed retryUntil"
	notifiable        = `Illuminate\Notifications\RoutesNotifications Illuminate\Notifications\Notifiable`
	notifies          = "notify notifyNow"
	notifiableHooks   = "routeNotificationFor* preferredLocale receivesBroadcastNotificationsOn"
	senders           = `Illuminate\Support\Facades\Notification Illuminate\Contracts\Notifications\Dispatcher Illuminate\Contracts\Notifications\Factory`
	sends             = "send sendNow"
	mailers           = `Illuminate\Support\Facades\Mail Illuminate\Contracts\Mail\Mailer Illuminate\Contracts\Mail\Factory Illuminate\Mail\Mailable Illuminate\Mail\PendingMail`
	mailsTo           = "to cc bcc"

	shouldBroadcast = `Illuminate\Contracts\Broadcasting\ShouldBroadcast`
	broadcastHooks  = "broadcastOn broadcastAs broadcastWith broadcastWhen broadcastQueue broadcastConnection broadcastVia dontBroadcastToCurrentUser uniqueId uniqueFor uniqueVia tags middleware failed tries backoff timeout retryUntil"
	broadcastAny    = "broadcast*"
	broadcastTrait  = `Illuminate\Database\Eloquent\BroadcastsEvents`
	broadcasters    = `Illuminate\Support\Facades\Broadcast Illuminate\Contracts\Broadcasting\Factory Illuminate\Contracts\Broadcasting\Broadcaster`
	channelDefines  = "channel"
	channelMethods  = "join"

	routers         = `Illuminate\Support\Facades\Route Illuminate\Contracts\Routing\Registrar Illuminate\Routing\Router Illuminate\Routing\RouteRegistrar`
	routeVerbs      = "get post put patch delete options any addRoute"
	routeMatches    = "match"
	routeFallback   = "fallback"
	routeResources  = "resource apiResource singleton apiSingleton"
	routeManyOf     = "resources apiResources singletons apiSingletons"
	routeAction     = "index create store show edit update destroy"
	routeUses       = "uses"
	routeMissing    = "missing"
	routeBinds      = "bind model"
	routeClass      = `Illuminate\Routing\Route`
	routeActions    = "uses action"
	middlewareTaker = `Illuminate\Routing\Route Illuminate\Routing\Router Illuminate\Contracts\Routing\Registrar Illuminate\Support\Facades\Route Illuminate\Routing\RouteRegistrar Illuminate\Routing\PendingResourceRegistration Illuminate\Routing\Controller Illuminate\Foundation\Http\Kernel`
	middlewareCalls = "middleware pushMiddleware prependMiddleware appendMiddlewareToGroup"
	middlewareSets  = `Illuminate\Foundation\Configuration\Middleware`
	middlewareLists = "append prepend use priority"
	groupLists      = "web api"
	groupSets       = "group appendToGroup prependToGroup"
	middlewareAlias = "alias aliasMiddleware middlewareGroup"
	middlewareRuns  = "handle terminate __invoke"
	kernelClass     = `Illuminate\Foundation\Http\Kernel`
	kernelGlobal    = "middleware middlewarePriority"
	kernelGroups    = "middlewareGroups routeMiddleware middlewareAliases"
	middlewareClass = `Illuminate\Routing\Controllers\Middleware`

	formRequest     = `Illuminate\Foundation\Http\FormRequest`
	requestHooks    = "authorize rules messages attributes prepareForValidation withValidator passedValidation failedValidation failedAuthorization validationData after getValidatorInstance validator validateResolved"
	resolvedWhen    = `Illuminate\Contracts\Validation\ValidatesWhenResolved`
	resolvedHook    = "validateResolved"
	ruleBases       = `Illuminate\Contracts\Validation\ValidationRule Illuminate\Contracts\Validation\Rule Illuminate\Contracts\Validation\InvokableRule`
	ruleHooks       = "validate passes message __invoke setData setValidator"
	validators      = `Illuminate\Support\Facades\Validator Illuminate\Contracts\Validation\Factory`
	validatorAdds   = "extend extendImplicit extendDependent"
	validatorSays   = "replacer"
	validatorText   = "replace"
	validatorMethod = "validate"
	validatorAfter  = "after sometimes"
	validatorClass  = `Illuminate\Validation\Validator Illuminate\Contracts\Validation\Validator`

	providerClass  = `Illuminate\Support\ServiceProvider`
	providerHooks  = "register boot provides when"
	containers     = `Illuminate\Contracts\Container\Container Illuminate\Support\Facades\App`
	containerBinds = "bind bindIf singleton singletonIf scoped scopedIf extend instance"
	containerMakes = "make makeWith resolve build get"
	containerCalls = "call"
	containerAsks  = "app resolve"
	containerHooks = "resolving afterResolving beforeResolving"
	providerCalls  = "booted booting registered register terminating"

	modelBoots      = "boot booted boot* initialize*"
	modelEvents     = "retrieved saving saved updating updated creating created replicating deleting deleted trashed softDeleted restoring restored forceDeleting forceDeleted"
	modelObserves   = "observe"
	modelHooks      = "newEloquentBuilder newCollection casts serializeDate getRouteKeyName getMorphClass"
	eventsOnSave    = "saving saved creating created updating updated"
	eventsOnCreate  = "saving saved creating created"
	eventsOnUpdate  = "saving saved updating updated"
	eventsOnDelete  = "deleting deleted trashed softDeleted forceDeleting forceDeleted"
	eventsOnRestore = "restoring restored saving saved updating updated"
	eventsOnRead    = "retrieved"
	eventsOnCopy    = "replicating"
	callsSave       = "save saveOrFail push pushQuietly touch"
	callsCreate     = "create createOrFirst firstOrCreate forceCreate createMany saveMany"
	callsUpdateOr   = "updateOrCreate"
	callsUpdate     = "update updateOrFail increment decrement"
	callsDelete     = "delete deleteOrFail forceDelete destroy forceDestroy"
	callsRestore    = "restore"
	callsRead       = "find findOrFail findMany first firstOrFail get all sole paginate simplePaginate cursorPaginate cursor lazy chunk each fresh refresh firstOr firstWhere"
	callsCopy       = "replicate"
	globalScopes    = "addGlobalScope addGlobalScopes"
	scopeInterface  = `Illuminate\Database\Eloquent\Scope`
	scopeHooks      = "apply"
	observedBy      = `Illuminate\Database\Eloquent\Attributes\ObservedBy`
	scopedBy        = `Illuminate\Database\Eloquent\Attributes\ScopedBy`
	prunables       = `Illuminate\Database\Eloquent\Prunable Illuminate\Database\Eloquent\MassPrunable`
	pruneHooks      = "prunable pruning"
	pruneCalls      = "prune pruneAll"
	castReads       = "get"
	serializes      = "toArray toJson jsonSerialize attributesToArray only append setAppends getAttributes"
	fills           = "fill forceFill create forceCreate make update firstOrCreate firstOrNew updateOrCreate createOrFirst setAttribute setRawAttributes"
	relationDefines = "hasOne hasMany belongsTo belongsToMany morphOne morphMany morphToMany morphedByMany hasOneThrough hasManyThrough"
	usePolicy       = `Illuminate\Database\Eloquent\Attributes\UsePolicy`
	castWrites      = "set"
	factoryHooks    = "definition configure"
	factoryStarts   = "make create new raw count state createOne makeOne createMany createQuietly times"

	viewers         = `Illuminate\Support\Facades\View Illuminate\Contracts\View\Factory`
	viewComposers   = "composer creator"
	composerMethods = "compose create"
	bladeDirectives = "directive if"
	componentHooks  = "render resolveView data shouldRender withAttributes"

	resourceClass  = `Illuminate\Http\Resources\Json\JsonResource`
	resourceHooks  = "toArray with withResponse additional jsonOptions toAttributes toRelationships toLinks toMeta toId toType"
	resourceStarts = "make collection"
	responds       = `Illuminate\Contracts\Support\Responsable` //nolint:misspell // it is the name of an interface
	responseHook   = "toResponse"

	handlerClass   = `Illuminate\Foundation\Exceptions\Handler Illuminate\Contracts\Debug\ExceptionHandler`
	handlerHooks   = "register"
	exceptionSets  = `Illuminate\Foundation\Configuration\Exceptions Illuminate\Foundation\Exceptions\Handler`
	exceptionCalls = "report reportable render renderable map context respond"
	handlesErrors  = "report render unauthenticated shouldReport context"
	throwsIf       = "throw_if throw_unless"
	throwing       = "report rescue"
	exceptionHooks = "render report context"
	throwable      = token.TextThrowable

	migrationClass = `Illuminate\Database\Migrations\Migration`
	migrationHooks = "up down shouldRun getConnection"
	seederClass    = `Illuminate\Database\Seeder`
	seederRuns     = "run"
	seederCalls    = "call callWith callSilent callOnce seed"
	seederTakers   = `Illuminate\Database\Seeder Illuminate\Foundation\Testing\Concerns\InteractsWithDatabase`

	accessorStart = "get"
	mutatorStart  = "set"
	attributeEnd  = "Attribute"
	scopeStart    = "scope"
	parameterMark = ":"
	abilityMark   = ","

	controllersPart = `\Controllers\`
	filledMethods   = "handle __invoke boot rules authorize mount render run register"

	macroTakes       = `Illuminate\Support\Traits\Macroable Illuminate\Support\Facades\Facade Illuminate\Database\Eloquent\Builder Carbon\CarbonInterface`
	macroCall        = "macro"
	mixinCall        = "mixin"
	gateResource     = "resource"
	authorizeAll     = "authorizeResource"
	resourceAbility  = "viewAny view create update delete"
	callsQuery       = "count exists doesntExist sum avg average min max pluck value insert insertGetId upsert"
	eventQueried     = "queried"
	factoryGives     = "configure"
	noRelations      = "without"
	serializers      = "json_encode"
	responses        = "json jsonp make"
	responder        = "response"
	jsonResponseName = "JsonResponse"
	pipelines        = `Illuminate\Pipeline\Pipeline Illuminate\Contracts\Pipeline\Pipeline Illuminate\Support\Facades\Pipeline Illuminate\Contracts\Bus\Dispatcher Illuminate\Bus\Dispatcher Illuminate\Support\Facades\Bus`
	pipelineTakes    = "through pipe pipeThrough"
	pipeRuns         = "handle __invoke"
	pipelineVia      = "via"
	busMap           = "map"
	mcpFacade        = `Laravel\Mcp\Facades\Mcp Laravel\Mcp\Server\Registrar`
	mcpDefines       = "web local"
	mcpServer        = `Laravel\Mcp\Server`
	mcpServerHooks   = "boot"
	mcpHeld          = "tools resources prompts"
	mcpPrimitive     = `Laravel\Mcp\Server\Primitive`
	mcpHooks         = "handle schema outputSchema arguments shouldRegister uriTemplate"
	dataClass        = `Spatie\LaravelData\Contracts\BaseData`
	dataStarts       = "from collect optional validate validateAndCreate factory"
	dataGives        = "toArray toJson toResponse jsonSerialize transform all include exclude only except additional"
	dataGiven        = "with include* allowedRequest* exclude* only* except*"
	dataCasts        = "cast dataCastUsing"
	dataTransforms   = "transform"
	dataPicks        = "from*"
	dataCollects     = "collect"
	dataRequested    = "fromRequest"
	dataHooks        = "__construct prepareForPipeline rules authorize messages attributes withValidator stopOnFirstFailure redirect redirectRoute errorBag pipeline"
	factoryHas       = "has"
	factoryFor       = "for"
	aborts           = "abort abort_if abort_unless"
	ruleTakers       = "validate validateWithBag make validator sometimes"
	rulesMethod      = "rules"
	ruleWordMark     = "_"
	ruleMark         = "|"
	answersWith      = "toResponse render toArray jsonSerialize __toString"
	serializeCasts   = "get serialize castUsing"
	prunablePart     = "Prunable"
	pruneCommand     = "model:prune"
	relationCalls    = "with without load loadMissing loadCount loadExists loadSum loadMax loadMin loadAvg withCount withExists withSum withMax withMin withAvg withWhereHas has orHas doesntHave whereHas orWhereHas whereDoesntHave whereRelation orWhereRelation loadMorph setRelation relationLoaded getRelation"
	canMiddleware    = "can:"
	space            = " "
	illuminate       = `Illuminate\`
)

func list(names string) []string { return strings.Fields(names) }

func first(names string) calling.Methods { return calling.Methods{First: strings.Fields(names)} }

func each(names string) calling.Methods { return calling.Methods{Each: strings.Fields(names)} }

func firstWithEach(first, each string) calling.Methods {
	return calling.Methods{First: strings.Fields(first), Each: strings.Fields(each)}
}

// beforeColon gives the name of a middleware without what is passed to it.
func beforeColon(name string) string {
	name, _, _ = strings.Cut(name, parameterMark)
	return name
}

// commandWord gives the name of a command without its arguments.
func commandWord(line string) string {
	name, _, _ := strings.Cut(strings.TrimSpace(line), space)
	return name
}

// ability gives the name of the method that decides on an ability. That of before() decides on any.
func ability(name string) string {
	if name == beforeMethod {
		return calling.Any
	}
	return camel(name)
}

// directiveName gives the name of a directive as a template writes it, as @money.
func directiveName(name string) string { return directiveMark + name }

func onModel(names string, runs string) calling.Triggering {
	return calling.Triggering{Kind: calling.Model, Classes: []string{classModel, classEloquentBuilder, classRelation, classFactory}, Functions: list(names), On: calling.None, Of: calling.None, By: calling.OfReceiver, Names: list(runs)}
}

// calls tells what Laravel runs of an application.
func (app *App) calls() calling.Rules {
	return calling.Rules{
		Registering: registering(),
		Triggering:  triggering(),
		Conventions: conventions(append([]string{filepath.Join(app.installed.Autoload.Dir(), appDir, listenersDir)}, app.listeners()...)),
		Holding:     held(),
		Marking:     []calling.Marking{{Kind: calling.Event, Attribute: livewireOn, On: calling.Parameter{Name: eventArgument}}},
		Hidden:      []calling.Hidden{app.hidden()},
		Own:         []string{illuminate},
		Code: []calling.Code{
			{In: func(_, src string) bool {
				return strings.Contains(src, signatureName) || strings.Contains(src, commandNamed) || strings.Contains(src, prunablePart)
			}, Read: commandNames},
			{In: func(_, src string) bool { return strings.Contains(src, policyEnd) }, Read: guessedPolicies},
			{In: func(_, src string) bool { return strings.Contains(src, canMiddleware) }, Read: middlewareAbilities},
			{In: func(string, string) bool { return true }, Read: app.implied},
			{In: assignsEvents, Read: listensAssigned},
			{In: mayWait, Read: providersAwaiting},
			{In: isEventCache, Read: cachedListeners},
			{In: mayWire, Read: readWired},
			{In: mayRoute, Read: readRoutes},
			{In: mayNameModelEvents, Read: modelEventsNamed},
		},
		Container: calling.Container{
			Makes: func(abstract string) (string, bool) {
				class, _, ok := app.resolve(abstract)
				return class, ok
			},
			Fills: isFilled,
		},
		Behind: func(of codex.Class) []string {
			if of.Extends(classModel) {
				return []string{classEloquentBuilder, classQueryBuilder}
			}
			if of.Extends(classEloquentBuilder) || of.Extends(classRelation) {
				return []string{classQueryBuilder, classEloquentBuilder}
			}
			if root, ok := app.facades[of.Name()]; ok {
				return []string{root}
			}
			return nil
		},
	}
}

// isFilled tells whether the container calls a method.
func isFilled(k codex.Class, method string) bool {
	if token.EqualFoldASCII(method, token.TextConstructor) {
		return !k.Extends(classModel) && !k.Extends(dataClass)
	}
	look, ok := k.Method(method)
	if !ok || look.Visibility() != symbols.Public {
		return false
	}
	if strings.Contains(k.Name(), controllersPart) {
		return true
	}
	return slices.ContainsFunc(list(filledMethods), func(name string) bool { return token.EqualFoldASCII(name, method) })
}

func registering() []calling.Registering {
	const none = calling.None
	return []calling.Registering{
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeVerbs), On: none, Handler: 1, Methods: first(listInvoke)},
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeMatches), On: none, Handler: 2, Methods: first(listInvoke)},
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeFallback), On: none, Methods: first(listInvoke)},
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeResources), On: none, Handler: 1, Methods: each(routeAction)},
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeManyOf), On: none, Methods: each(routeAction)},
		{Kind: calling.Route, Classes: list(routers), Functions: list(routeBinds), On: none, Handler: 1, Methods: first(routeBinds)},
		{Kind: calling.Route, Classes: []string{routeClass}, Functions: list(routeActions), On: none, Methods: first(listInvoke)},
		{Kind: calling.Middleware, Classes: list(middlewareTaker), Functions: list(middlewareCalls), On: none, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareSets), Functions: list(middlewareLists), On: none, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareSets), Functions: list(groupLists), On: none, By: calling.OfItsName, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareSets), Functions: list(groupLists), On: none, Handler: 1, By: calling.OfItsName, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareSets), Functions: list(groupSets), Handler: 1, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareSets), Functions: list(middlewareLists), On: none, Handler: 1, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: append(list(middlewareSets), list(middlewareTaker)...), Functions: list(middlewareAlias), On: none, Keys: calling.IsSubject, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareTaker), Functions: list(middlewareAlias), Handler: 1, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Classes: list(middlewareClass), Functions: list(listConstructor), On: none, Methods: each(middlewareRuns), Named: beforeColon},

		{Kind: calling.Command, Classes: list(commandTakers), Functions: list(commandCalls), On: none, Methods: firstWithEach(listHandle, commandHooks), Named: commandWord},
		{Kind: calling.Command, Classes: list(commandDefiner), Functions: list(commandDefines), Handler: 1, Named: commandWord},
		{Kind: calling.Schedule, Classes: list(schedules), Functions: list(scheduleCalls), On: none, Methods: first(listInvoke)},
		{Kind: calling.Job, Classes: list(schedules), Functions: list(scheduleJobs), On: none, Methods: firstWithEach(listHandle, jobHooks)},

		{Kind: calling.Event, Classes: list(dispatchers), Functions: list(eventListens), Handler: 1, Methods: firstWithEach(listHandle, jobHooks)},
		{Kind: calling.Event, Classes: list(dispatchers), Functions: list(eventSubscribes), On: none, Methods: first(eventSubscribes)},
		{Kind: calling.Job, Classes: list(buses), Functions: list(jobTakers), On: none, Methods: firstWithEach(listHandle, jobHooks)},
		{Kind: calling.Job, Classes: list(buses), Functions: list(jobTakers), On: none, Handler: 1, Methods: firstWithEach(listHandle, jobHooks)},
		{Kind: calling.Job, Functions: list(jobFunctions), On: none, Methods: firstWithEach(listHandle, jobHooks)},
		{Kind: calling.Job, Classes: list(buses), Functions: list(busMap), On: none, Keys: calling.IsSubject, Methods: first(listHandle)},
		{Kind: calling.Middleware, Classes: list(pipelines), Functions: list(pipelineTakes), On: none, Methods: first(pipeRuns), Named: beforeColon},
		{Kind: calling.Route, Classes: list(mcpFacade), Functions: list(mcpDefines), On: none, Handler: 1, Methods: each(mcpServerHooks)},
		{Kind: calling.Job, Classes: list(pendingJobs), Functions: list(jobMiddleware), On: none, Methods: first(listHandle)},

		{Kind: calling.Policy, Classes: list(gates), Functions: list(gateDefines), Handler: 1, Methods: firstWithEach(listInvoke, beforeMethod), Named: ability},
		{Kind: calling.Policy, Classes: list(gates), Functions: list(gateAround), On: none, By: calling.OfAll, Methods: first(listInvoke)},
		{Kind: calling.Policy, Classes: list(gates), Functions: list(gatePolicy), Handler: 1, By: calling.OfHandler, Methods: each(calling.Any), Named: ability},

		{Kind: calling.Policy, Classes: list(gates), Functions: list(gateResource), Handler: 1, By: calling.OfHandler, Methods: each(resourceAbility)},

		{Kind: calling.Extension, Classes: list(macroTakes), Functions: list(macroCall), Handler: 1, By: calling.OfBoth, Methods: first(listInvoke)},
		{Kind: calling.Extension, Classes: list(macroTakes), Functions: list(mixinCall), On: none, By: calling.OfHandler, Methods: each(calling.Any)},

		{Kind: calling.Notification, Classes: list(senders), Functions: list(sends), On: none, Methods: each(notifiableHooks)},
		{Kind: calling.Mail, Classes: list(mailers), Functions: list(mailsTo), On: none, Methods: each(notifiableHooks)},
		{Kind: calling.Broadcast, Classes: list(broadcasters), Functions: list(channelDefines), On: none, Handler: 1, Methods: first(channelMethods)},

		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(modelObserves), On: none, By: calling.OfHandler, Methods: each(modelEvents)},
		{Kind: calling.Model, Classes: list(observedBy), Functions: list(listConstructor), On: none, By: calling.OfHandler, Methods: each(modelEvents)},
		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(modelEvents), On: none, By: calling.OfFunction, Methods: first(listHandle)},
		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(globalScopes), On: none, By: calling.OfReceiver, Methods: each(scopeHooks)},
		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(globalScopes), On: none, Handler: 1, By: calling.OfReceiver, Methods: each(scopeHooks)},
		{Kind: calling.Model, Classes: list(scopedBy), Functions: list(listConstructor), On: none, By: calling.OfReceiver, Methods: each(scopeHooks)},

		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(relationDefines), On: none, Methods: each(modelBoots)},
		{Kind: calling.Policy, Classes: list(usePolicy), Functions: list(listConstructor), On: none, By: calling.OfHandler, Methods: each(calling.Any), Named: ability},

		{Kind: calling.Validation, Classes: list(validators), Functions: list(validatorAdds), Handler: 1, Methods: first(validatorMethod), Named: ruleName},
		{Kind: calling.Validation, Classes: list(validators), Functions: list(validatorSays), Handler: 1, Methods: first(validatorText), Named: ruleName},
		{Kind: calling.Validation, Classes: list(validatorClass), Functions: list(validatorAfter), On: none, Methods: first(listInvoke)},

		{Kind: calling.Service, Classes: list(containers), Functions: list(containerBinds), Handler: 1},
		{Kind: calling.Service, Classes: list(containers), Functions: list(containerMakes), On: none},
		{Kind: calling.Service, Classes: list(containers), Functions: list(containerCalls), On: none, Methods: first(listInvoke)},
		{Kind: calling.Service, Classes: list(containers), Functions: list(containerHooks), Handler: 1, Methods: first(listInvoke)},
		{Kind: calling.Service, Functions: list(containerAsks), On: none},
		{Kind: calling.Setup, Classes: append(list(containers), providerClass), Functions: list(providerCalls), On: none, Methods: each(providerHooks)},

		{Kind: calling.Template, Classes: list(viewers), Functions: list(viewComposers), Handler: 1, Methods: first(composerMethods)},
		{Kind: calling.Template, Classes: []string{classBladeFacade, classBladeCompiler}, Functions: list(bladeDirectives), Handler: 1, Methods: first(listInvoke), Named: directiveName},

		{Kind: calling.Error, Classes: list(exceptionSets), Functions: list(exceptionCalls), On: none, By: calling.OfParameter, Methods: first(listInvoke)},
		{Kind: calling.Error, Functions: list(throwsIf), On: none, Handler: 1, Methods: each(exceptionHooks)},
		{Kind: calling.Migration, Classes: list(seederTakers), Functions: list(seederCalls), On: none, Methods: first(seederRuns)},
	}
}

func triggering() []calling.Triggering {
	const none = calling.None
	return []calling.Triggering{
		{Kind: calling.Policy, Classes: list(gates), Functions: list(gateAsks), Of: 1, Named: ability},
		{Kind: calling.Policy, Classes: list(authorizables), Functions: list(userAsks), Of: 1, Named: ability},
		{Kind: calling.Policy, Classes: list(authorizes), Functions: list(abilitiesOf), Of: 1, Named: ability},
		{Kind: calling.Policy, Functions: list(bladeAsks), Of: 1, Named: ability},
		{Kind: calling.Policy, Classes: []string{routeClass}, Functions: list(userAsks), Of: 1, Named: ability},
		{Kind: calling.Policy, Classes: list(authorizes), Functions: list(authorizeAll), Of: none, Names: list(resourceAbility)},
		{Kind: calling.Event, Classes: list(dispatchers), Functions: list(eventDispatches), Of: none},
		{Kind: calling.Event, Functions: list(eventFunctions), Of: none},
		{Kind: calling.Service, Classes: list(containers), Functions: list(containerMakes), Of: none},
		{Kind: calling.Service, Functions: list(containerAsks), Of: none},
		{Kind: calling.Event, Classes: []string{livewire}, Functions: list(livewireEvents), Of: none},
		{Kind: calling.Event, Classes: []string{livewire}, Functions: list(livewireEventsTo), On: 1, Of: none},
		{Kind: calling.Error, Functions: list(throwsIf), On: 1, Of: none},
		{Kind: calling.Error, Functions: list(throwing), Of: none},
		{Kind: calling.Event, Classes: list(eventTrait), Functions: list(eventStatics), On: none, Of: none, By: calling.OfReceiver},
		{Kind: calling.Model, Classes: []string{classModel}, Functions: list(relationDefines), Of: none, Names: list(eventQueried + space + eventsOnRead)},
		onModel(callsSave, eventsOnSave), onModel(callsCreate, eventsOnCreate), onModel(callsUpdateOr, eventsOnSave), onModel(callsUpdate, eventsOnUpdate),
		onModel(callsDelete, eventsOnDelete), onModel(callsRestore, eventsOnRestore), onModel(callsRead, eventsOnRead), onModel(callsCopy, eventsOnCopy), onModel(callsQuery, eventQueried),
	}
}

func conventions(listeners []string) (all []calling.Convention) {
	add := func(kind calling.Kind, bases string, start calling.Start, methods calling.Methods, starters string, except ...string) {
		for _, base := range list(bases) {
			all = append(all, calling.Convention{Kind: kind, Base: base, Start: start, Methods: methods, Starters: list(starters), Except: except})
		}
	}
	add(calling.Job, jobBases, calling.ByMaking, firstWithEach(listHandle, jobHooks), jobDispatches, classMailable, notificationClass)
	add(calling.Mail, classMailable, calling.ByMaking, each(mailHooks), token.TextNone)
	add(calling.Notification, notificationClass, calling.ByMaking, each(notificationHooks), token.TextNone)
	add(calling.Notification, notifiable, calling.ByStarter, each(notifiableHooks), notifies)
	add(calling.Broadcast, shouldBroadcast, calling.ByMaking, each(broadcastHooks), eventStatics)
	add(calling.Broadcast, broadcastTrait, calling.ByStarter, each(broadcastAny), callsSave+space+callsCreate+space+callsUpdate+space+callsDelete+space+callsRestore)
	add(calling.Command, commandClass, calling.ByItself, firstWithEach(listHandle, commandHooks), token.TextNone)
	add(calling.Validation, formRequest, calling.ByContainer, each(requestHooks), token.TextNone)
	add(calling.Validation, resolvedWhen, calling.ByContainer, each(resolvedHook), token.TextNone, formRequest)
	add(calling.Validation, ruleBases, calling.ByMaking, each(ruleHooks), token.TextNone)
	add(calling.Setup, providerClass, calling.ByItself, each(providerHooks), token.TextNone)
	add(calling.Model, classModel, calling.ByMaking, each(modelBoots+space+modelHooks), calling.Any)
	add(calling.Model, prunables, calling.ByStarter, each(pruneHooks), pruneCalls)
	add(calling.Model, classFactory, calling.ByStarter, each(factoryHooks), factoryStarts)
	add(calling.Model, classFactory, calling.ByGiving, each(factoryGives), token.TextNone)
	add(calling.Route, livewire, calling.ByItself, each(livewireHooks), token.TextNone)
	add(calling.Route, mcpServer, calling.ByItself, each(mcpServerHooks), token.TextNone)
	add(calling.Route, mcpPrimitive, calling.ByItself, each(mcpHooks), token.TextNone)
	add(calling.Validation, dataClass, calling.ByContainer, each(dataHooks+space+dataRequested), token.TextNone)
	add(calling.Response, resourceClass, calling.ByMaking, each(resourceHooks), resourceStarts)
	add(calling.Response, responds, calling.ByMaking, each(responseHook), token.TextNone, resourceClass)
	add(calling.Error, handlerClass, calling.ByItself, each(handlerHooks), token.TextNone)
	for _, base := range list(handlerClass) {
		all = append(all, calling.Convention{Kind: calling.Error, Base: base, On: calling.Subject{Class: throwable}, Methods: each(handlesErrors)})
	}
	add(calling.Error, throwable, calling.ByMaking, each(exceptionHooks), token.TextNone)
	add(calling.Migration, migrationClass, calling.ByItself, each(migrationHooks), token.TextNone)
	add(calling.Migration, seederClass, calling.ByItself, first(seederRuns), token.TextNone)
	for _, dir := range listeners {
		all = append(all, calling.Convention{Kind: calling.Event, Within: dir, Start: calling.ByParameter, Methods: calling.Methods{Each: []string{handleStart, listInvoke}}})
	}
	return all
}

func held() []calling.Holding {
	return []calling.Holding{
		{Kind: calling.Event, Base: eventProvider, Members: list(propertyListen), On: calling.IsSubject, Methods: firstWithEach(listHandle, jobHooks)},
		{Kind: calling.Event, Base: eventProvider, Members: list(propertySubs), Methods: first(eventSubscribes)},
		{Kind: calling.Event, Members: list(eventSubscribes), On: calling.IsSubject, Own: true},
		{Kind: calling.Model, Base: eventProvider, Members: list(propertyObserver), On: calling.IsClassOfHandler, Methods: each(modelEvents)},
		{Kind: calling.Policy, Base: providerClass, Members: list(propertyPolicies), On: calling.IsClassOfHandler, Methods: each(calling.Any), Named: ability},
		{Kind: calling.Middleware, Base: kernelClass, Members: list(kernelGlobal), Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Middleware, Base: kernelClass, Members: list(kernelGroups), On: calling.IsSubject, Methods: each(middlewareRuns), Named: beforeColon},
		{Kind: calling.Event, Base: livewire, Members: list(livewireListeners), On: calling.IsSubject, Own: true},
		{Kind: calling.Route, Base: mcpServer, Members: list(mcpHeld), Methods: each(mcpHooks)},
		{Kind: calling.Job, Members: list(memberMiddle), Methods: first(listHandle), Named: beforeColon},
	}
}

// hidden tells of the members of a model that others stand for.
func (app *App) hidden() calling.Hidden {
	return calling.Hidden{
		Kind: calling.Model, Base: classModel,
		Reads: func(name string) []string {
			return []string{accessorStart + recased(camel(name), token.UpperASCII) + attributeEnd, camel(name), name}
		},
		Writes: func(name string) []string {
			return []string{mutatorStart + recased(camel(name), token.UpperASCII) + attributeEnd, camel(name)}
		},
		Calls: func(name string) []string { return []string{scopeStart + name, name} },
		Is:    isStoodFor,
		Held: func(class codex.Class, property string) (calling.Holder, bool) {
			cast, ok := app.castOf(class, property)
			return calling.Holder{Class: beforeColon(cast), Reads: each(castReads), Writes: each(castWrites)}, ok
		},
	}
}

// isStoodFor tells whether a method that has the name of an attribute gives that, or is a scope.
func isStoodFor(look codex.Lookup) bool {
	for a := range look.Member().Attributes() {
		if a.Name() == classScope {
			return true
		}
	}
	for atom := range look.Member().Type().Atoms() {
		if atom.Kind() == types.KindNamed {
			return true
		}
	}
	return look.Member().Type().IsNil() || look.Member().Type().Kind() == types.KindMixed
}

// commandNames registers the commands of a file by the first word of what they are written as.
func commandNames(in calling.Reading, found *calling.Found) {
	for class := range in.Scan.Classes() {
		k, ok := in.Class(class.Name())
		if !ok {
			continue
		}
		for _, method := range each(pruneHooks).Of(k) {
			if slices.ContainsFunc(list(prunables), k.Extends) {
				found.Run(calling.Call{Kind: calling.Command, On: calling.Subject{Name: pruneCommand}, Runs: calling.Target{Class: k.Name(), Method: method}, At: class.NameSpan(), Itself: true})
			}
		}
		if !k.Extends(commandClass) {
			continue
		}
		for _, property := range list(signatureName + space + commandNamed) {
			look, ok := k.Property(property)
			if !ok {
				continue
			}
			text, ok := look.Member().Value().StringValue()
			if !ok {
				continue
			}
			for _, method := range firstWithEach(listHandle, commandHooks).Of(k) {
				found.Run(calling.Call{Kind: calling.Command, On: calling.Subject{Name: commandWord(text)}, Runs: calling.Target{Class: k.Name(), Method: method}, At: class.NameSpan(), Itself: true})
			}
			break
		}
	}
}

// guessedPolicies registers a policy for the model that Laravel finds it by the name of.
func guessedPolicies(in calling.Reading, found *calling.Found) {
	for class := range in.Scan.Classes() {
		stem, named := strings.CutSuffix(class.Name(), policyEnd)
		if !named || !strings.Contains(stem, policiesPart) {
			continue
		}
		k, ok := in.Class(class.Name())
		if !ok {
			continue
		}
		for _, part := range [...]string{modelsPart, token.TextNamespaceSeparator} {
			model, ok := in.Class(strings.Replace(stem, policiesPart, part, 1))
			if !ok {
				continue
			}
			for _, method := range each(calling.Any).Of(k) {
				found.Run(calling.Call{Kind: calling.Policy, On: calling.Subject{Class: model.Name(), Name: ability(method)}, Runs: calling.Target{Class: k.Name(), Method: method}, At: class.NameSpan(), Itself: true})
			}
			break
		}
	}
}

// castOf gives the class that casts an attribute of a model.
func (app *App) castOf(k codex.Class, attribute string) (string, bool) {
	for _, name := range append([]string{k.Name()}, ancestors(k)...) {
		m, ok := app.models[strings.ToLower(name)]
		if !ok {
			continue
		}
		for _, casts := range [...]map[string]string{m.MethodCasts.Casts, m.FirstReturnedCasts.Casts, m.Casts} {
			if cast, ok := casts[attribute]; ok {
				return cast, true
			}
		}
	}
	return token.TextNone, false
}

func ancestors(k codex.Class) (names []string) {
	for class := range k.Ancestors() {
		names = append(names, class.Name())
	}
	return names
}

// middlewareAbilities finds the checks that the middleware "can:update,post" does.
func middlewareAbilities(in calling.Reading, found *calling.Found) {
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		arg, ok := ast.As[ast.Literal](n)
		if !ok {
			return true
		}
		text, ok := ast.StringValue(arg.Expr(), in.Src)
		if !ok {
			return true
		}
		if rest, ok := strings.CutPrefix(text, canMiddleware); ok {
			name, of, _ := strings.Cut(rest, abilityMark)
			on := in.SubjectOf(of)
			found.Trigger(calling.Trigger{Kind: calling.Policy, On: calling.Subject{Class: on.Class, Name: ability(name), Open: on.Class == token.TextNone}, At: n.Span()})
		}
		return true
	})
}
