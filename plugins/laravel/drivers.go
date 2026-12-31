package laravel

import (
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	driversOfDisks       = `Illuminate\Support\Facades\Storage Illuminate\Contracts\Filesystem\Factory Illuminate\Filesystem\FilesystemManager`
	driversOfLogs        = `Illuminate\Support\Facades\Log Illuminate\Log\LogManager Psr\Log\LoggerInterface`
	driversOfCaches      = `Illuminate\Support\Facades\Cache Illuminate\Contracts\Cache\Factory Illuminate\Cache\CacheManager Illuminate\Contracts\Cache\Repository`
	driversOfDatabases   = `Illuminate\Support\Facades\DB Illuminate\Database\ConnectionResolverInterface Illuminate\Database\DatabaseManager`
	driversOfRedis       = `Illuminate\Support\Facades\Redis Illuminate\Contracts\Redis\Factory Illuminate\Redis\RedisManager`
	driversOfQueues      = `Illuminate\Support\Facades\Queue Illuminate\Contracts\Queue\Factory Illuminate\Queue\QueueManager`
	driversOfGuards      = `Illuminate\Support\Facades\Auth Illuminate\Contracts\Auth\Factory Illuminate\Auth\AuthManager Illuminate\Contracts\Auth\Guard`
	driversOfBroadcasts  = `Illuminate\Support\Facades\Broadcast Illuminate\Contracts\Broadcasting\Factory Illuminate\Broadcasting\BroadcastManager`
	driversOfMail        = `Illuminate\Support\Facades\Mail Illuminate\Contracts\Mail\Factory Illuminate\Mail\MailManager`
	driversOfSessions    = `Illuminate\Support\Facades\Session Illuminate\Session\SessionManager Illuminate\Contracts\Session\Session`
	driversOfHashes      = `Illuminate\Support\Facades\Hash Illuminate\Hashing\HashManager Illuminate\Contracts\Hashing\Hasher`
	driversOfNotices     = `Illuminate\Support\Facades\Notification Illuminate\Contracts\Notifications\Factory Illuminate\Notifications\ChannelManager`
	driversOfOwn         = `Illuminate\Support\Manager Illuminate\Support\MultipleInstanceManager`
	redisManager         = `Illuminate\Support\Facades\Redis`
	driverRegisters      = "extend addConnector provider viaRequest"
	driverPicks          = "driver"
	configDisks          = "filesystems.disks"
	configDefaultDisk    = "filesystems.default"
	configChannels       = "logging.channels"
	configDefaultLog     = "logging.default"
	configStores         = "cache.stores"
	configDefaultStore   = "cache.default"
	configConnections    = "database.connections"
	configDefaultDB      = "database.default"
	configQueues         = "queue.connections"
	configDefaultQueue   = "queue.default"
	configGuards         = "auth.guards"
	configDefaultGuard   = "auth.defaults.guard"
	configUserProviders  = "auth.providers"
	configBroadcasts     = "broadcasting.connections"
	configDefaultCasting = "broadcasting.default"
	configMailers        = "mail.mailers"
	configDefaultMailer  = "mail.default"
	configTransport      = "transport"
	logVia               = "via"
	logTap               = "tap"
	cloudDisk            = "cloud"
	configCloudDisk      = "filesystems.cloud"
	onQueueConnection    = "onConnection allOnConnection"
	shouldQueue          = `Illuminate\Contracts\Queue\ShouldQueue`
	pickDisk             = "disk drive"
	pickChannel          = "channel driver"
	pickStore            = "store driver memo"
	pickConnection       = "connection driver"
	pickGuard            = "guard shouldUse"
	pickMailer           = "mailer driver"
	functionsOfLogs      = "logger info"
	functionsOfCaches    = "cache"
	functionsOfGuards    = "auth"
	functionsOfCasting   = "broadcast"
	functionsOfSessions  = "session"
	functionsOfHashes    = "bcrypt"
)

// drivers are the implementations that one manager of Laravel picks from by a name in the
// configuration, as the disks of Storage.
type drivers struct {
	classes []string
	// functions have the manager run without naming it, as cache().
	functions string
	// picks are the methods that take the name of an entry of the configuration.
	picks string
	// entries and byDefault are the keys of these and of the one that all other methods use.
	entries, byDefault string
	// kind is the key of an entry that names its driver.
	kind string
}

var (
	diskDrivers  = drivers{classes: list(driversOfDisks), picks: pickDisk, entries: configDisks, byDefault: configDefaultDisk, kind: driverPicks}
	queueDrivers = drivers{classes: list(driversOfQueues), picks: pickConnection, entries: configQueues, byDefault: configDefaultQueue, kind: driverPicks}
	logDrivers   = drivers{classes: list(driversOfLogs), functions: functionsOfLogs, picks: pickChannel, entries: configChannels, byDefault: configDefaultLog, kind: driverPicks}
	guardDrivers = drivers{classes: list(driversOfGuards), functions: functionsOfGuards, picks: pickGuard, entries: configGuards, byDefault: configDefaultGuard, kind: driverPicks}
	allDrivers   = []*drivers{
		&diskDrivers, &queueDrivers, &logDrivers, &guardDrivers,
		{classes: list(driversOfCaches), functions: functionsOfCaches, picks: pickStore, entries: configStores, byDefault: configDefaultStore, kind: driverPicks},
		{classes: list(driversOfDatabases), picks: pickConnection, entries: configConnections, byDefault: configDefaultDB, kind: driverPicks},
		{classes: list(driversOfRedis), picks: pickConnection},
		{classes: list(driversOfBroadcasts), functions: functionsOfCasting, picks: pickConnection, entries: configBroadcasts, byDefault: configDefaultCasting, kind: driverPicks},
		{classes: list(driversOfMail), picks: pickMailer, entries: configMailers, byDefault: configDefaultMailer, kind: configTransport},
		{classes: list(driversOfSessions), functions: functionsOfSessions, picks: driverPicks},
		{classes: list(driversOfHashes), functions: functionsOfHashes, picks: driverPicks},
		{classes: list(driversOfNotices), picks: pickChannel},
	}
)

// driversRun registers the drivers that a call adds to a manager, and runs those that one uses.
func (app *App) driversRun(in calling.Reading, c calling.Called, found *calling.Found) {
	if c.Kind() == ast.KindCall {
		for _, d := range allDrivers {
			if slices.Contains(list(d.functions), c.Name) {
				app.used(d, d.classes[0], in, c, found)
			}
		}
		return
	}
	if slices.Contains(list(onQueueConnection), c.Name) {
		app.picked(&queueDrivers, queueDrivers.classes[0], in, c, found)
		return
	}
	for _, class := range c.Classes {
		if slices.Contains(list(jobDispatches), c.Name) && in.Below(class, shouldQueue) {
			app.anyOf(&queueDrivers, queueDrivers.classes[0], c.At, found)
		}
		d, of, ok := driversOf(in, class)
		if !ok {
			continue
		}
		if slices.Contains(list(driverRegisters), c.Name) {
			addsDriver(of, in, c, found)
		} else {
			app.used(d, of, in, c, found)
		}
	}
}

// driversOf gives the manager that a class is, with the class that stands for it: that of the
// project where it has one of its own.
func driversOf(in calling.Reading, class string) (*drivers, string, bool) {
	for _, d := range allDrivers {
		if slices.ContainsFunc(d.classes, func(of string) bool { return in.Below(class, of) }) {
			return d, d.classes[0], true
		}
	}
	for _, of := range list(driversOfOwn) {
		if in.Below(class, of) {
			return &drivers{picks: driverPicks}, class, true
		}
	}
	return nil, token.TextNone, false
}

func addsDriver(manager string, in calling.Reading, c calling.Called, found *calling.Found) {
	on := calling.Subject{Class: manager}
	if x, ok := in.Argument(c, 0); ok {
		on.Name, ok = in.File.Text(x)
		on.Open = !ok
	}
	by, ok := in.Argument(c, 1)
	if !ok {
		return
	}
	for _, h := range in.Handlers(by) {
		call := calling.Call{Kind: calling.Service, On: on, Runs: h.Target, At: h.At, Certainty: h.Certainty}
		if h.Form == calling.IsClass {
			call.Runs.Method = listInvoke
		}
		if h.Form != calling.IsUnknown && h.Form != calling.IsName {
			found.Run(call)
		}
	}
}

// used runs the driver that a call names. All other methods use the default one, which the
// environment may change, so that any may run there.
func (app *App) used(d *drivers, manager string, in calling.Reading, c calling.Called, found *calling.Found) {
	switch {
	case slices.Contains(list(d.picks), c.Name) && c.Args.Args().Len() > 0:
		app.picked(d, manager, in, c, found)
	case d == &diskDrivers && c.Name == cloudDisk:
		app.entry(d, manager, app.configured(configCloudDisk), c.At, found)
	default:
		app.entry(d, manager, app.configured(d.byDefault), c.At, found)
		app.anyOf(d, manager, c.At, found)
	}
}

func (app *App) picked(d *drivers, manager string, in calling.Reading, c calling.Called, found *calling.Found) {
	x, ok := in.Argument(c, 0)
	if !ok {
		return
	}
	name, ok := in.File.Text(x)
	if !ok {
		app.anyOf(d, manager, c.At, found)
		return
	}
	app.entry(d, manager, name, c.At, found)
}

// entry runs the driver of an entry of the configuration. What the configuration does not say
// may be any.
func (app *App) entry(d *drivers, manager, name string, at ast.Span, found *calling.Found) {
	if name == token.TextNone {
		app.anyOf(d, manager, at, found)
		return
	}
	run := func(driver string) {
		found.Trigger(calling.Trigger{Kind: calling.Service, On: calling.Subject{Class: manager, Name: driver}, At: at})
	}
	run(name)
	if d.entries == token.TextNone {
		if manager == redisManager {
			app.anyOf(d, manager, at, found)
		}
		return
	}
	of := d.entries + keySeparator + name + keySeparator
	driver := app.configured(of + d.kind)
	if driver == token.TextNone {
		app.anyOf(d, manager, at, found)
		return
	}
	run(driver)
	switch d {
	case &guardDrivers:
		if users := app.configured(of + providerKey); users != token.TextNone {
			run(app.configured(configUserProviders + keySeparator + users + keySeparator + driverKey))
		}
	case &logDrivers:
		app.channel(app.config(d.entries+keySeparator+name), calling.Certain, at, found)
	}
}

// anyOf runs each driver that a manager has, where nothing tells which one it is.
func (app *App) anyOf(d *drivers, manager string, at ast.Span, found *calling.Found) {
	found.Trigger(calling.Trigger{Kind: calling.Service, On: calling.Subject{Class: manager, Open: true}, At: at, Certainty: calling.Possible})
	if d == &logDrivers {
		for _, channel := range app.config(configChannels).Items().All() {
			app.channel(channel.Value, calling.Possible, at, found)
		}
	}
}

// channel runs what makes a channel of the log, and what is given its logger.
func (app *App) channel(v consteval.Value, certainty calling.Certainty, at ast.Span, found *calling.Found) {
	run := func(v consteval.Value) {
		if class, ok := v.Text(); ok {
			found.Run(calling.Call{Kind: calling.Service, Runs: calling.Target{Class: beforeColon(class), Method: listInvoke, IfAny: true}, At: at, Certainty: certainty})
		}
	}
	if via, ok := v.Lookup(logVia); ok {
		run(via)
	}
	if taps, ok := v.Lookup(logTap); ok {
		for _, tap := range taps.Items().All() {
			run(tap.Value)
		}
	}
}

// configured gives the text that the configuration has for a key, or none where that is not known.
func (app *App) configured(key string) string {
	text, _ := app.config(key).Text()
	return text
}

// configOf looks keys up in the files of the configuration, each of which is read once somebody asks
// what runs. What a file computes, as with env(), is not known, and nothing is of one that cannot be read.
func (app *App) configOf(fsys fs.FS) func(key string) consteval.Value {
	var lock sync.Mutex
	files := map[string]consteval.Value{}
	return func(key string) consteval.Value {
		lock.Lock()
		defer lock.Unlock()
		name, rest, _ := strings.Cut(key, keySeparator)
		v, read := files[name]
		if !read {
			v = app.configFile(fsys, name)
			files[name] = v
		}
		for part := range strings.SplitSeq(rest, keySeparator) {
			if part == token.TextNone {
				return consteval.Value{}
			}
			v, _ = v.Lookup(part)
		}
		return v
	}
}

func (app *App) configFile(fsys fs.FS, name string) consteval.Value {
	for _, path := range app.installed.ConfigPaths(name + token.TextSourceExtension) {
		f, err := phpfile.Open(fsys, path)
		if err != nil {
			continue
		}
		root, err := f.Returned()
		v := consteval.Value{}
		if err == nil {
			v, _ = f.Eval(root.Expr())
		}
		if f.Close() == nil && v.Kind() == consteval.Array {
			return v
		}
	}
	return consteval.Value{}
}
