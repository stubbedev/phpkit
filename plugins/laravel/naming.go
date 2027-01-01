package laravel

import (
	"encoding/json/jsontext"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	configDir       = "config"
	langDir         = "lang"
	resourcesDir    = "resources"
	viewsDir        = "views"
	langVendorDir   = "vendor"
	frameworkLang   = "src/Illuminate/Translation/lang"
	addLinesMethod  = "addLines"
	packagedNames   = "laravel packaged names"
	frameworkSource = "src/Illuminate"
	providerFile    = "ServiceProvider" + token.TextSourceExtension
	envExample      = ".env.example"

	jsonExtension = ".json"
	htmlExtension = ".html"
	cssExtension  = ".css"

	slash              = "/"
	keySeparator       = "."
	namespaceSeparator = token.TextDoubleColon

	classConfig            = `Illuminate\Config\Repository`
	classConfigContract    = `Illuminate\Contracts\Config\Repository`
	classConfigFacade      = `Illuminate\Support\Facades\Config`
	classRouter            = `Illuminate\Routing\Router`
	classRouteFacade       = `Illuminate\Support\Facades\Route`
	classRedirector        = `Illuminate\Routing\Redirector`
	classRedirectFacade    = `Illuminate\Support\Facades\Redirect`
	classURLGenerator      = `Illuminate\Routing\UrlGenerator`
	classURLContract       = `Illuminate\Contracts\Routing\UrlGenerator`
	classURLFacade         = `Illuminate\Support\Facades\URL`
	classViewFactory       = `Illuminate\View\Factory`
	classViewContract      = `Illuminate\Contracts\View\Factory`
	classViewFacade        = `Illuminate\Support\Facades\View`
	classResponseFactory   = `Illuminate\Routing\ResponseFactory`
	classResponseContract  = `Illuminate\Contracts\Routing\ResponseFactory`
	classResponseFacade    = `Illuminate\Support\Facades\Response`
	classMailable          = `Illuminate\Mail\Mailable`
	classMailContent       = `Illuminate\Mail\Mailables\Content`
	classMailMessage       = `Illuminate\Notifications\Messages\MailMessage`
	classTranslator        = `Illuminate\Translation\Translator`
	classTranslatorContr   = `Illuminate\Contracts\Translation\Translator`
	classTranslatorFacade  = `Illuminate\Support\Facades\Lang`
	functionConfig         = "config"
	functionRoute          = "route"
	functionAction         = "action"
	functionToRoute        = "to_route"
	functionView           = "view"
	functionTranslate      = "__"
	functionTrans          = "trans"
	functionTransChoice    = "trans_choice"
	functionEnv            = "env"
	methodGet              = "get"
	methodHas              = "has"
	methodSet              = "set"
	methodString           = "string"
	methodInteger          = "integer"
	methodFloat            = "float"
	methodBoolean          = "boolean"
	methodArray            = "array"
	methodCollection       = "collection"
	methodPrepend          = "prepend"
	methodPush             = "push"
	methodRoute            = "route"
	methodSignedRoute      = "signedRoute"
	methodTemporarySigned  = "temporarySignedRoute"
	methodMake             = "make"
	methodExists           = "exists"
	methodView             = "view"
	methodMarkdown         = "markdown"
	methodText             = "text"
	methodChoice           = "choice"
	methodHasForLocale     = "hasForLocale"
	methodCurrentRouteName = "currentRouteNamed"

	methodUser             = "user"
	methodAuthorizeForUser = "authorizeForUser"

	namesGuards          = "guard shouldUse"
	namesDisks           = "disk drive"
	namesStores          = "store"
	namesConnections     = "connection"
	namesMailers         = "mailer"
	namesChannels        = "channel stack"
	containerNames       = containerMakes + " bound has"
	classesOfDisks       = `Illuminate\Support\Facades\Storage Illuminate\Contracts\Filesystem\Factory`
	classesOfStores      = `Illuminate\Support\Facades\Cache Illuminate\Contracts\Cache\Factory`
	classesOfQueues      = `Illuminate\Support\Facades\Queue Illuminate\Contracts\Queue\Factory`
	classesOfDatabases   = `Illuminate\Support\Facades\DB Illuminate\Support\Facades\Schema Illuminate\Database\ConnectionResolverInterface`
	classesOfMailers     = `Illuminate\Support\Facades\Mail Illuminate\Contracts\Mail\Factory`
	classesOfLogs        = `Illuminate\Support\Facades\Log Illuminate\Log\LogManager`
	attributesOfInjected = `Illuminate\Container\Attributes\`
	attributeAuth        = attributesOfInjected + "Auth"
	attributeStorage     = attributesOfInjected + "Storage"
	attributeCache       = attributesOfInjected + "Cache"
	attributeDatabase    = attributesOfInjected + "Database"
	attributeDB          = attributesOfInjected + "DB"
	attributeLog         = attributesOfInjected + "Log"
	attributeConfig      = attributesOfInjected + "Config"

	middlewareOnRoutes      = `Illuminate\Support\Facades\Route Illuminate\Routing\Router Illuminate\Routing\RouteRegistrar Illuminate\Routing\Route Illuminate\Routing\PendingResourceRegistration Illuminate\Routing\PendingSingletonResourceRegistration`
	middlewareOnControllers = `Illuminate\Routing\Controller`
	middlewareAttributes    = `Illuminate\Routing\Controllers\Middleware Illuminate\Routing\Attributes\Controllers\Middleware Illuminate\Routing\Attributes\Controllers\WithoutMiddleware`
	classAuthorizeAttribute = `Illuminate\Routing\Attributes\Controllers\Authorize`

	directiveInclude         = "@include"
	directiveIncludeIf       = "@includeIf"
	directiveIncludeIsolated = "@includeIsolated"
	directiveExtends         = "@extends"
	directiveComponent       = "@component"
	directiveEach            = "@each"
	directiveIncludeWhen     = "@includeWhen"
	directiveIncludeUnless   = "@includeUnless"
	directiveLang            = "@lang"
	directiveChoice          = "@choice"
)

var viewExtensions = [...]string{blade.Extension, token.TextSourceExtension, htmlExtension, cssExtension}

var takings = [...]naming.Taking{
	{Kind: naming.Config, Classes: []string{token.TextNone}, Functions: []string{functionConfig}},
	{Kind: naming.Config, Classes: []string{classConfig, classConfigContract, classConfigFacade}, Functions: []string{methodGet, methodHas, methodSet, methodString, methodInteger, methodFloat, methodBoolean, methodArray, methodCollection, methodPrepend, methodPush}},
	{Kind: naming.Route, Classes: []string{token.TextNone}, Functions: []string{functionRoute, functionToRoute}},
	{Kind: naming.Route, Classes: []string{classURLGenerator, classURLContract, classURLFacade, classRedirector, classRedirectFacade}, Functions: []string{methodRoute, methodSignedRoute, methodTemporarySigned}},
	{Kind: naming.Route, Classes: []string{classRouter, classRouteFacade}, Functions: []string{methodHas, methodCurrentRouteName}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{functionView}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{classViewFactory, classViewContract, classViewFacade}, Functions: []string{methodMake}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{classViewFactory, classViewContract, classViewFacade}, Functions: []string{methodExists}},
	{Kind: naming.View, Classes: []string{classResponseFactory, classResponseContract, classResponseFacade}, Functions: []string{methodView}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{classMailable, classMailMessage}, Functions: []string{methodView, methodMarkdown, methodText}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{classMailContent}, Functions: []string{token.TextConstructor}, Rendering: naming.Rendering{Renders: true, Variables: 4}},
	{Kind: naming.View, Parameter: 2, Classes: []string{classMailContent}, Functions: []string{token.TextConstructor}, Rendering: naming.Rendering{Renders: true, Variables: 4}},
	{Kind: naming.View, Parameter: 3, Classes: []string{classMailContent}, Functions: []string{token.TextConstructor}, Rendering: naming.Rendering{Renders: true, Variables: 4}},
	{Kind: naming.View, Parameter: 1, Classes: []string{classRouter, classRouteFacade}, Functions: []string{methodView}, Rendering: naming.Rendering{Renders: true, Variables: 2}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{directiveInclude, directiveIncludeIf}, Rendering: naming.Rendering{Renders: true, Variables: 1, Scope: naming.ScopeOfCall}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{directiveExtends}, Rendering: naming.Rendering{Renders: true, Variables: 1, Scope: naming.ScopeOfEnd}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{directiveIncludeIsolated, directiveComponent}, Rendering: naming.Rendering{Renders: true, Variables: 1}},
	{Kind: naming.View, Classes: []string{token.TextNone}, Functions: []string{directiveEach}, Rendering: naming.Rendering{Renders: true}},
	{Kind: naming.View, Parameter: 1, Classes: []string{token.TextNone}, Functions: []string{directiveIncludeWhen, directiveIncludeUnless}, Rendering: naming.Rendering{Renders: true, Variables: 2, Scope: naming.ScopeOfCall}},
	{Kind: naming.Translation, Classes: []string{token.TextNone}, Functions: []string{directiveLang, directiveChoice}},
	{Kind: naming.Translation, Classes: []string{token.TextNone}, Functions: []string{functionTranslate, functionTrans, functionTransChoice}},
	{Kind: naming.Translation, Classes: []string{classTranslator, classTranslatorContr, classTranslatorFacade}, Functions: []string{methodGet, methodChoice, methodHas, methodHasForLocale}},
	{Kind: naming.Middleware, Classes: list(middlewareOnRoutes), Functions: list(middlewareCalls), Spread: naming.SpreadRest, Segments: inMiddleware},
	{Kind: naming.Middleware, Classes: list(middlewareOnControllers), Functions: list(middlewareCalls), Spread: naming.SpreadArray, Segments: inMiddleware},
	{Kind: naming.Middleware, Classes: list(middlewareAttributes), Functions: list(listConstructor), Spread: naming.SpreadArray, Segments: inMiddleware},
	{Kind: naming.Ability, Classes: append(list(gates), list(authorizes)...), Functions: list(gateAsks), Spread: naming.SpreadArray},
	{Kind: naming.Ability, Classes: append(list(authorizables), routeClass), Functions: list(userAsks), Spread: naming.SpreadArray},
	{Kind: naming.Ability, Classes: list(authorizes), Functions: []string{methodAuthorizeForUser}, Parameter: 1},
	{Kind: naming.Ability, Classes: []string{token.TextNone}, Functions: list(bladeAsks), Spread: naming.SpreadArray},
	{Kind: naming.Ability, Classes: []string{classAuthorizeAttribute}, Functions: list(listConstructor)},
	{Kind: naming.Service, Classes: append(list(containers), classContainer), Functions: list(containerNames)},
	{Kind: naming.Service, Classes: []string{token.TextNone}, Functions: list(containerAsks)},
	configured(aboveGuards, namesGuards, naming.SpreadNone, classAuthFacade, classAuthFactory),
	configured(aboveGuards, functionsOfGuards, naming.SpreadNone, token.TextNone),
	configured(aboveGuards, methodUser, naming.SpreadNone, classRequest),
	configured(aboveDisks, namesDisks, naming.SpreadNone, list(classesOfDisks)...),
	configured(aboveStores, namesStores, naming.SpreadNone, list(classesOfStores)...),
	configured(aboveQueues, namesConnections, naming.SpreadNone, list(classesOfQueues)...),
	configured(aboveConnections, namesConnections, naming.SpreadNone, list(classesOfDatabases)...),
	configured(aboveMailers, namesMailers, naming.SpreadNone, list(classesOfMailers)...),
	configured(aboveChannels, namesChannels, naming.SpreadArray, list(classesOfLogs)...),
	configured(aboveGuards, listConstructor, naming.SpreadNone, attributeAuth),
	configured(aboveDisks, listConstructor, naming.SpreadNone, attributeStorage),
	configured(aboveStores, listConstructor, naming.SpreadNone, attributeCache),
	configured(aboveConnections, listConstructor, naming.SpreadNone, attributeDatabase, attributeDB),
	configured(aboveChannels, listConstructor, naming.SpreadNone, attributeLog),
	{Kind: naming.Config, Classes: []string{attributeConfig}, Functions: list(listConstructor)},
	{Kind: naming.Environment, Classes: []string{token.TextNone}, Functions: []string{functionEnv}},
	{Kind: naming.Environment, Classes: []string{classEnv}, Functions: []string{methodGet}},
}

// names tells where the application gives the names that its code has in strings.
func (app *App) names(p plugins.Project, templates templateNames) (naming.Names, error) {
	fsys, routes := p.Host.FS, routeNames(EnvironmentOf(p), p.Autoload.Vendored)
	root := app.installed.Autoload.Dir()
	config := filepath.Join(root, configDir)
	langs := langDirs(root, app.installed)
	shipped := langs[len(langs)-1]
	named := naming.Names{Takers: naming.Takers(takings[:]), Adding: []string{withMethod}, Shared: []string{variableErrors, variableView, variableApp, variableLoop}, Tags: templates.tags(fsys, app.directives), Defaults: []string{directiveProps}, Setting: []string{directiveAware, directiveInject}, Owners: templates.owners()}
	inFramework := func(path string) func() ([]string, error) {
		return listed(filepath.Join(app.installed.Dir, filepath.FromSlash(path)))
	}
	keys := configKeys(func(path string) string {
		rest, _ := hostfs.Within(config, path)
		return dotted(strings.TrimSuffix(rest, token.TextSourceExtension))
	})
	shippedKeys := configKeys(func(path string) string { return strings.TrimSuffix(filepath.Base(path), token.TextSourceExtension) }).
		shared().Files(naming.Config, false, naming.Listing(fsys, filepath.Join(app.installed.Dir, configDir), token.TextSourceExtension))
	shippedKeys.Fallback = true
	if _, err := fs.Stat(fsys, hostfs.Name(filepath.Join(app.installed.Dir, filepath.FromSlash(frameworkApplication)))); err == nil {
		named.Checks = checks()
	}
	named.Code = []naming.Code{
		keys.shared().Code(naming.Config, func(path, _ string) bool { return isPHPIn(config, path) }),
		reading(configSet).shared().Code(naming.Config, setsConfig),
		{Kind: naming.Component, In: func(_, src string) bool { return templates.mayDeclare(src) }, Read: templates.inClasses},
		routes.shared().Code(naming.Route, namesRoutes),
		reading(middlewareNames).shared().Code(naming.Middleware, namesMiddleware),
		reading(abilityNames).shared().Code(naming.Ability, namesAbilities),
		reading(serviceNames).shared().Code(naming.Service, namesServices),
		reading(addedLines).shared().Code(naming.Translation, addsLines),
	}
	named.Files = []naming.Files{
		routes.shared().Files(naming.Route, true, inFramework(frameworkStorage)),
		reading(configSet).shared().Files(naming.Config, true, inFramework(frameworkHandlers)),
		reading(defaultMiddleware).shared().Files(naming.Middleware, true, inFramework(frameworkMiddleware)),
		reading(coreServices).shared().Files(naming.Service, true, inFramework(frameworkApplication)),
		reading(serviceNames).shared().Files(naming.Service, true, naming.Listing(fsys, filepath.Join(app.installed.Dir, filepath.FromSlash(frameworkSource)), providerFile)),
	}
	packaged, err := nameread.InPackages(p, packagedNames, app.installed.Dir,
		nameread.Packaged{Kind: naming.Route, Read: routes.shared(), May: packagesRoutes},
		nameread.Packaged{Kind: naming.Config, Read: reading(configSet).shared(), May: setsConfig},
		nameread.Packaged{Kind: naming.Middleware, Read: reading(middlewareNames).shared(), May: namesMiddleware},
		nameread.Packaged{Kind: naming.Ability, Read: reading(abilityNames).shared(), May: namesAbilities},
		nameread.Packaged{Kind: naming.Service, Read: reading(serviceNames).shared(), May: namesServices},
		nameread.Packaged{Kind: naming.Translation, Read: reading(addedLines).shared(), May: addsLines},
	)
	if err != nil {
		return naming.Names{}, err
	}
	named.Files = append(named.Files, packaged...)
	for _, dir := range langs[:len(langs)-1] {
		named.Code = append(named.Code, translations(dir).shared().Code(naming.Translation, func(path, _ string) bool { return isPHPIn(dir, path) }))
		named.Files = append(named.Files, naming.Files{Kind: naming.Translation, List: naming.Listing(fsys, dir, jsonExtension), Read: jsonKeys})
	}
	named.Files = append(named.Files,
		shippedKeys,
		translations(shipped).shared().Files(naming.Translation, false, naming.Listing(fsys, shipped, token.TextSourceExtension)),
		naming.Files{Kind: naming.Environment, List: listed(filepath.Join(root, plugins.EnvironmentFile), filepath.Join(root, envExample)), Read: naming.Variables},
		naming.Files{Kind: naming.Component, List: func() ([]string, error) { return templates.packaged(fsys, app.installed.Autoload) }, Read: func(path string, text naming.Text, to *naming.Said) error {
			return nameread.InPHP(path, text, func(f *phpfile.File) { templates.inClasses(f, to) })
		}},
	)
	named.Files = append(named.Files, templates.files(fsys)...)
	return named, nil
}

// saying is what a file says of names, with what is read of them in the ways of Laravel.
type saying struct{ *naming.Said }

// reading finds the names of a kind in a file of PHP.
type reading func(f *phpfile.File, to saying)

func (r reading) shared() nameread.Reading {
	return func(f *phpfile.File, to *naming.Said) { r(f, saying{to}) }
}

// langDirs are the directories with translations: those of the application, and last that of the
// framework.
func langDirs(root string, installed discovery.Installation) []string {
	return []string{filepath.Join(root, langDir), filepath.Join(root, resourcesDir, langDir), filepath.Join(installed.Dir, filepath.FromSlash(frameworkLang))}
}

func listed(paths ...string) func() ([]string, error) {
	return func() ([]string, error) { return paths, nil }
}

func isPHPIn(dir, path string) bool {
	_, in := hostfs.Within(dir, path)
	return in && strings.HasSuffix(path, token.TextSourceExtension)
}

func dotted(path string) string {
	return strings.ReplaceAll(filepath.ToSlash(path), slash, keySeparator)
}

// translations finds the keys of a file like en/cart.php, or vendor/shop/en/cart.php of a package.
func translations(dir string) reading {
	return func(f *phpfile.File, to saying) {
		rest, _ := hostfs.Within(dir, f.Name)
		parts := strings.Split(strings.TrimSuffix(filepath.ToSlash(rest), token.TextSourceExtension), slash)
		namespace := token.TextNone
		if len(parts) > 3 && parts[0] == langVendorDir {
			namespace, parts = parts[1]+namespaceSeparator, parts[2:]
		}
		if len(parts) < 2 {
			return
		}
		to.keys(f, namespace+strings.Join(parts[1:], slash))
	}
}

func addsLines(_, src string) bool { return strings.Contains(src, addLinesMethod) }

// addedLines tells that code may add any translation.
func addedLines(f *phpfile.File, to saying) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		var method ast.Expr
		switch n.Kind() {
		case ast.KindMethodCall:
			method = ast.Narrow[ast.MethodCall](n).Name()
		case ast.KindStaticCall:
			method = ast.Narrow[ast.StaticCall](n).Name()
		default:
			return true
		}
		if f.Is(method, addLinesMethod) {
			to.Open(naming.Pattern{})
		}
		return true
	})
}

// jsonKeys adds the keys of a file of translations, which are texts themselves. One that is being
// written has those before the place that is not JSON yet.
func jsonKeys(_ string, text naming.Text, to *naming.Said) error {
	src, err := text()
	if err != nil {
		return err
	}
	read := jsontext.NewDecoder(strings.NewReader(src))
	if start, err := read.ReadToken(); err != nil || start.Kind() != jsontext.KindBeginObject {
		return nil
	}
	for read.PeekKind() == jsontext.KindString {
		from := uint32(read.InputOffset())
		from += uint32(strings.IndexByte(src[from:], token.CharDoubleQuote))
		key, err := read.ReadToken()
		if err != nil {
			return nil
		}
		to.Add(key.String(), ast.Span{Start: from, End: uint32(read.InputOffset())})
		if read.SkipValue() != nil {
			return nil
		}
	}
	return nil
}
