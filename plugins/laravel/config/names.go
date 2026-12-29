package config

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	separator       = "."
	configDir       = "config"
	bootstrapApp    = "bootstrap/app.php"
	bootstrapList   = "bootstrap/providers.php"
	illuminate      = `Illuminate\`
	laravelVendor   = "laravel/"
	illuminateNames = "illuminate/"

	appProviders  = "app.providers"
	configHelper  = "config"
	dimKey        = 0
	valueAt       = 1
	providersProp = "providers"

	classRepository     = `Illuminate\Config\Repository`
	classRepositoryAPI  = `Illuminate\Contracts\Config\Repository`
	classConfigFacade   = `Illuminate\Support\Facades\Config`
	aliasConfig         = "Config"
	classApplication    = `Illuminate\Foundation\Application`
	classApplicationAPI = `Illuminate\Contracts\Foundation\Application`
	classAppFacade      = `Illuminate\Support\Facades\App`
	classProvider       = `Illuminate\Support\ServiceProvider`
	classAggregate      = `Illuminate\Support\AggregateServiceProvider`
	classRoutes         = `Illuminate\Foundation\Support\Providers\RouteServiceProvider`
	classDeferrable     = `Illuminate\Contracts\Support\DeferrableProvider`

	registerMethod         = "register"
	bootMethod             = "boot"
	mapMethod              = "map"
	getMethod              = "get"
	setMethod              = "set"
	pushMethod             = "push"
	prependMethod          = "prepend"
	offsetSet              = "offsetSet"
	mergeMethod            = "mergeConfigFrom"
	replaceMethod          = "replaceConfigRecursivelyFrom"
	cachedMethod           = "configurationIsCached"
	configureMethod        = "configure"
	withProvidersMethod    = "withProviders"
	classLoadConfiguration = `Illuminate\Foundation\Bootstrap\LoadConfiguration`
	mergeableMethod        = "mergeableOptions"
	dontMergeMethod        = "dontMergeFrameworkConfiguration"
	defaultProviders       = "defaultProviders"
	toArrayMethod          = "toArray"
	listMergeMethod        = "merge"
	makeMethod             = "make"
	makeWithMethod         = "makeWith"
	resolveFunction        = "resolve"
	appFunction            = "app"

	keyParam         = "key"
	valueParam       = "value"
	pathParam        = "path"
	providerParam    = "provider"
	providersParam   = "providers"
	withListParam    = "withBootstrapProviders"
	toolsNamespace   = `Spatie\LaravelPackageTools\`
	toolsProvider    = toolsNamespace + "PackageServiceProvider"
	toolsPackage     = toolsNamespace + "Package"
	registeringHook  = "registeringPackage"
	configureHook    = "configurePackage"
	registeredHook   = "packageRegistered"
	bootingHook      = "bootingPackage"
	bootedHook       = "packageBooted"
	newPackageMethod = "newPackage"
	baseDirMethod    = "getPackageBaseDir"
	configsMethod    = "registerPackageConfigs"
	nameMethod       = "name"
	hasConfigMethod  = "hasConfigFile"
	nameParam        = "name"
	configNameParam  = "configFileName"
	packagePrefix    = "laravel-"
	packageProviders = "Providers"
	packageConfigDir = "../config"
	maxDepth         = 32
	maxRuns          = 1 << 14
	errReading       = "reading the configuration of %s: %w"
	errEvaluating    = "%s: %w"
	msgNoArray       = "does not return an array"
)

// writerTable has a line for each method of the framework that sets keys of the configuration to
// its argument: the method, the name of the parameter, the keys and the classes, which are below
// Illuminate. Of keys with a bar between them it sets one, whichever the configuration has.
const writerTable = `setLocale locale app.locale Foundation\Application Contracts\Foundation\Application Support\Facades\App
setFallbackLocale fallbackLocale app.fallback_locale Foundation\Application Support\Facades\App
setDefaultDriver name auth.defaults.guard Auth\AuthManager Support\Facades\Auth
shouldUse name auth.defaults.guard Auth\AuthManager Contracts\Auth\Factory Support\Facades\Auth
setDefaultDriver name auth.defaults.passwords Auth\Passwords\PasswordBrokerManager Support\Facades\Password
setDefaultDriver name broadcasting.default Broadcasting\BroadcastManager Support\Facades\Broadcast
setDefaultDriver name queue.default Queue\QueueManager Support\Facades\Queue
setDefaultDriver name logging.default Log\LogManager Support\Facades\Log
setDefaultDriver name cache.default Cache\CacheManager Support\Facades\Cache
setDefaultDriver name session.driver Session\SessionManager Support\Facades\Session
setDefaultDriver name mail.driver|mail.default Mail\MailManager Support\Facades\Mail
setDefaultInstance name concurrency.default,concurrency.driver Concurrency\ConcurrencyManager Support\Facades\Concurrency
setDefaultConnection name database.default Database\DatabaseManager Support\Facades\DB`

const (
	eitherKey = "|"
	bothKeys  = ","
)

// writer is a line of the writerTable, in which one tells that it sets one of the keys.
type writer struct {
	method, param string
	keys, classes []string
	one           bool
}

var writers = readWriters()

func readWriters() []writer {
	var out []writer
	for line := range strings.Lines(writerTable) {
		fields := strings.Fields(line)
		w := writer{method: fields[0], param: fields[1], one: strings.Contains(fields[2], eitherKey)}
		w.keys = strings.Split(strings.ReplaceAll(fields[2], eitherKey, bothKeys), bothKeys)
		for _, class := range fields[3:] {
			w.classes = append(w.classes, illuminate+class)
		}
		out = append(out, w)
	}
	return out
}

var configClasses = []string{classRepository, classRepositoryAPI, classConfigFacade, aliasConfig}

var applicationClasses = []string{classApplication, classApplicationAPI, classAppFacade}

// makers give an object of the class that they are asked for.
var makers = []string{makeMethod, makeWithMethod, resolveFunction, appFunction, getMethod}

const phpExtension = token.TextSourceExtension
