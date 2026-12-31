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
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	configDir     = "config"
	langDir       = "lang"
	resourcesDir  = "resources"
	viewsDir      = "views"
	langVendorDir = "vendor"
	frameworkLang = "src/Illuminate/Translation/lang"
	envExample    = ".env.example"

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
	{Kind: naming.Environment, Classes: []string{token.TextNone}, Functions: []string{functionEnv}},
	{Kind: naming.Environment, Classes: []string{classEnv}, Functions: []string{methodGet}},
}

// names tells where the application gives the names that its code has in strings.
func (app *App) names(fsys fs.FS, templates templateNames) naming.Names {
	root := app.installed.Autoload.Dir()
	config := filepath.Join(root, configDir)
	langs := langDirs(root, app.installed)
	shipped := langs[len(langs)-1]
	named := naming.Names{Takers: naming.Takers(takings[:]), Adding: []string{withMethod}, Shared: []string{variableErrors, variableView, variableApp, variableLoop}, Tags: templates.tags(app.directives), Defaults: []string{directiveProps}, Setting: []string{directiveAware, directiveInject}, Owners: owners[:]}
	named.Code = []naming.Code{
		{Kind: naming.Config, In: func(path, _ string) bool { return isPHPIn(config, path) }, Read: func(f *phpfile.File, add naming.Add) {
			rest, _ := hostfs.Within(config, f.Name)
			addKeys(f, dotted(strings.TrimSuffix(rest, token.TextSourceExtension)), add)
		}},
		{Kind: naming.Component, In: func(_, src string) bool { return templates.mayDeclare(src) }, Read: templates.inClasses},
		{Kind: naming.Route, In: func(_, src string) bool { return strings.Contains(src, routeCall) }, Read: routeNames},
	}
	for _, dir := range langs[:len(langs)-1] {
		named.Code = append(named.Code, naming.Code{Kind: naming.Translation, In: func(path, _ string) bool { return isPHPIn(dir, path) }, Read: func(f *phpfile.File, add naming.Add) {
			translations(f, dir, add)
		}})
		named.Files = append(named.Files, naming.Files{Kind: naming.Translation, List: naming.Listing(fsys, dir, jsonExtension), Read: jsonKeys})
	}
	named.Files = append(named.Files,
		naming.Files{Kind: naming.Config, List: naming.Listing(fsys, filepath.Join(app.installed.Dir, configDir), token.TextSourceExtension), Read: func(path string, text naming.Text, add naming.Add) error {
			if _, own := fs.Stat(fsys, hostfs.Name(filepath.Join(config, filepath.Base(path)))); own == nil {
				return nil
			}
			return inPHP(path, text, func(f *phpfile.File) {
				addKeys(f, strings.TrimSuffix(filepath.Base(path), token.TextSourceExtension), add)
			})
		}},
		naming.Files{Kind: naming.Translation, List: naming.Listing(fsys, shipped, token.TextSourceExtension), Read: func(path string, text naming.Text, add naming.Add) error {
			return inPHP(path, text, func(f *phpfile.File) { translations(f, shipped, add) })
		}},
		naming.Files{Kind: naming.Environment, List: func() ([]string, error) {
			return []string{filepath.Join(root, plugins.EnvironmentFile), filepath.Join(root, envExample)}, nil
		}, Read: naming.Variables},
		naming.Files{Kind: naming.Component, List: func() ([]string, error) { return templates.packaged(fsys, app.installed.Autoload) }, Read: func(path string, text naming.Text, add naming.Add) error {
			return inPHP(path, text, func(f *phpfile.File) { templates.inClasses(f, add) })
		}},
	)
	named.Files = append(named.Files, templates.files(fsys)...)
	return named
}

// langDirs are the directories with translations: those of the application, and last that of the
// framework.
func langDirs(root string, installed discovery.Installation) []string {
	return []string{filepath.Join(root, langDir), filepath.Join(root, resourcesDir, langDir), filepath.Join(installed.Dir, filepath.FromSlash(frameworkLang))}
}

func isPHPIn(dir, path string) bool {
	_, in := hostfs.Within(dir, path)
	return in && strings.HasSuffix(path, token.TextSourceExtension)
}

func dotted(path string) string {
	return strings.ReplaceAll(filepath.ToSlash(path), slash, keySeparator)
}

func inPHP(path string, text naming.Text, use func(*phpfile.File)) error {
	src, err := text()
	if err != nil {
		return err
	}
	return phpfile.Inspect(path, src, use)
}

// addKeys adds the keys of the array that a file returns, below the name of the file. One that
// returns anything else has only that name.
func addKeys(f *phpfile.File, name string, add naming.Add) {
	add(name, ast.Span{})
	if array, err := f.Returned(); err == nil {
		addItems(f, name, array, add)
	}
}

func addItems(f *phpfile.File, above string, array ast.Array, add naming.Add) {
	for _, item := range array.Items().All() {
		if item.Key().IsNil() {
			continue
		}
		key, ok := f.Text(item.Key())
		if !ok {
			continue
		}
		name := above + keySeparator + key
		add(name, item.Key().Span())
		if below, ok := ast.As[ast.Array](item.Value()); ok {
			addItems(f, name, below, add)
		}
	}
}

// translations adds the keys of a file like en/cart.php, or vendor/shop/en/cart.php of a package.
func translations(f *phpfile.File, dir string, add naming.Add) {
	rest, _ := hostfs.Within(dir, f.Name)
	parts := strings.Split(strings.TrimSuffix(filepath.ToSlash(rest), token.TextSourceExtension), slash)
	namespace := token.TextNone
	if len(parts) > 3 && parts[0] == langVendorDir {
		namespace, parts = parts[1]+namespaceSeparator, parts[2:]
	}
	if len(parts) < 2 {
		return
	}
	addKeys(f, namespace+strings.Join(parts[1:], slash), add)
}

// jsonKeys adds the keys of a file of translations, which are texts themselves. One that is being
// written has those before the place that is not JSON yet.
func jsonKeys(_ string, text naming.Text, add naming.Add) error {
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
		add(key.String(), ast.Span{Start: from, End: uint32(read.InputOffset())})
		if read.SkipValue() != nil {
			return nil
		}
	}
	return nil
}
