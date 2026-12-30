package laravel

import (
	"encoding/json/jsontext"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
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
	envFile       = ".env"
	envExample    = ".env.example"
	envExport     = "export "
	envComment    = "#"
	envAssign     = "="

	phpExtension   = ".php"
	jsonExtension  = ".json"
	bladeExtension = ".blade.php"
	htmlExtension  = ".html"
	cssExtension   = ".css"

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
)

var viewExtensions = [...]string{bladeExtension, phpExtension, htmlExtension, cssExtension}

// taking are the methods of some classes that take a name of a kind as the parameter at a position.
type taking struct {
	kind      naming.Kind
	parameter int
	classes   []string
	methods   []string
}

var takings = [...]taking{
	{naming.Config, 0, []string{token.TextNone}, []string{functionConfig}},
	{naming.Config, 0, []string{classConfig, classConfigContract, classConfigFacade}, []string{methodGet, methodHas, methodSet, methodString, methodInteger, methodFloat, methodBoolean, methodArray, methodCollection, methodPrepend, methodPush}},
	{naming.Route, 0, []string{token.TextNone}, []string{functionRoute, functionToRoute}},
	{naming.Route, 0, []string{classURLGenerator, classURLContract, classURLFacade, classRedirector, classRedirectFacade}, []string{methodRoute, methodSignedRoute, methodTemporarySigned}},
	{naming.Route, 0, []string{classRouter, classRouteFacade}, []string{methodHas, methodCurrentRouteName}},
	{naming.View, 0, []string{token.TextNone}, []string{functionView}},
	{naming.View, 0, []string{classViewFactory, classViewContract, classViewFacade}, []string{methodMake, methodExists}},
	{naming.View, 0, []string{classResponseFactory, classResponseContract, classResponseFacade}, []string{methodView}},
	{naming.View, 0, []string{classMailable, classMailMessage}, []string{methodView, methodMarkdown, methodText}},
	{naming.View, 0, []string{classMailContent}, []string{token.TextConstructor}},
	{naming.View, 2, []string{classMailContent}, []string{token.TextConstructor}},
	{naming.View, 3, []string{classMailContent}, []string{token.TextConstructor}},
	{naming.View, 1, []string{classRouter, classRouteFacade}, []string{methodView}},
	{naming.Translation, 0, []string{token.TextNone}, []string{functionTranslate, functionTrans, functionTransChoice}},
	{naming.Translation, 0, []string{classTranslator, classTranslatorContr, classTranslatorFacade}, []string{methodGet, methodChoice, methodHas, methodHasForLocale}},
	{naming.Environment, 0, []string{token.TextNone}, []string{functionEnv}},
	{naming.Environment, 0, []string{classEnv}, []string{methodGet}},
}

func takers() (all []naming.Taker) {
	for _, t := range takings {
		for _, class := range t.classes {
			for _, method := range t.methods {
				all = append(all, naming.Taker{Kind: t.kind, Class: class, Function: method, Parameter: t.parameter})
			}
		}
	}
	return all
}

// names tells where the application gives the names that its code has in strings.
func (app *App) names(fsys fs.FS) naming.Names {
	root := app.installed.Autoload.Dir()
	config := filepath.Join(root, configDir)
	langs := []string{filepath.Join(root, langDir), filepath.Join(root, resourcesDir, langDir)}
	shipped := filepath.Join(app.installed.Dir, filepath.FromSlash(frameworkLang))
	views := filepath.Join(root, resourcesDir, viewsDir)
	named := naming.Names{Takers: takers()}
	named.Code = []naming.Code{
		{Kind: naming.Config, In: func(path, _ string) bool { return isPHPIn(config, path) }, Read: func(f *phpfile.File, add naming.Add) {
			rest, _ := hostfs.Within(config, f.Name)
			addKeys(f, dotted(strings.TrimSuffix(rest, phpExtension)), add)
		}},
		{Kind: naming.Route, In: func(_, src string) bool { return strings.Contains(src, routeCall) }, Read: routeNames},
	}
	for _, dir := range langs {
		named.Code = append(named.Code, naming.Code{Kind: naming.Translation, In: func(path, _ string) bool { return isPHPIn(dir, path) }, Read: func(f *phpfile.File, add naming.Add) {
			translations(f, dir, add)
		}})
		named.Files = append(named.Files, naming.Files{Kind: naming.Translation, List: listing(fsys, dir, jsonExtension), Read: jsonKeys})
	}
	named.Files = append(named.Files,
		naming.Files{Kind: naming.Config, List: listing(fsys, filepath.Join(app.installed.Dir, configDir), phpExtension), Read: func(path string, text func() (string, error), add naming.Add) error {
			if _, own := fs.Stat(fsys, hostfs.Name(filepath.Join(config, filepath.Base(path)))); own == nil {
				return nil
			}
			return inPHP(path, text, func(f *phpfile.File) { addKeys(f, strings.TrimSuffix(filepath.Base(path), phpExtension), add) })
		}},
		naming.Files{Kind: naming.Translation, List: listing(fsys, shipped, phpExtension), Read: func(path string, text func() (string, error), add naming.Add) error {
			return inPHP(path, text, func(f *phpfile.File) { translations(f, shipped, add) })
		}},
		naming.Files{Kind: naming.View, List: listing(fsys, views, viewExtensions[:]...), Read: func(path string, _ func() (string, error), add naming.Add) error {
			add(viewName(views, path), ast.Span{})
			return nil
		}},
		naming.Files{Kind: naming.Environment, List: func() ([]string, error) {
			return []string{filepath.Join(root, envFile), filepath.Join(root, envExample)}, nil
		}, Read: envKeys},
	)
	return named
}

func isPHPIn(dir, path string) bool {
	_, in := hostfs.Within(dir, path)
	return in && strings.HasSuffix(path, phpExtension)
}

func dotted(path string) string {
	return strings.ReplaceAll(filepath.ToSlash(path), slash, keySeparator)
}

// listing gives the files with one of some extensions below a directory, of which there are none
// if it is not there.
func listing(fsys fs.FS, dir string, extensions ...string) func() ([]string, error) {
	return func() (found []string, err error) {
		if !hostfs.IsDir(fsys, dir) {
			return nil, nil
		}
		err = hostfs.Walk(fsys, dir, func(path string, isDir bool) bool {
			for _, extension := range extensions {
				if !isDir && strings.HasSuffix(path, extension) {
					found = append(found, strings.Clone(path))
					break
				}
			}
			return true
		})
		return found, err
	}
}

func inPHP(path string, text func() (string, error), use func(*phpfile.File)) error {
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
	parts := strings.Split(strings.TrimSuffix(filepath.ToSlash(rest), phpExtension), slash)
	namespace := token.TextNone
	if len(parts) > 3 && parts[0] == langVendorDir {
		namespace, parts = parts[1]+namespaceSeparator, parts[2:]
	}
	if len(parts) < 2 {
		return
	}
	addKeys(f, namespace+strings.Join(parts[1:], slash), add)
}

func viewName(dir, path string) string {
	rest, _ := hostfs.Within(dir, path)
	for _, extension := range viewExtensions {
		if name, ok := strings.CutSuffix(rest, extension); ok {
			return dotted(name)
		}
	}
	return dotted(rest)
}

// jsonKeys adds the keys of a file of translations, which are texts themselves. One that is being
// written has those before the place that is not JSON yet.
func jsonKeys(_ string, text func() (string, error), add naming.Add) error {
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

// envKeys adds the variables that a .env file sets.
func envKeys(_ string, text func() (string, error), add naming.Add) error {
	src, err := text()
	if err != nil {
		return err
	}
	at := uint32(0)
	for line := range strings.Lines(src) {
		key, _, sets := strings.Cut(line, envAssign)
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(key), envExport))
		if sets && name != token.TextNone && !strings.HasPrefix(name, envComment) {
			start := at + uint32(strings.Index(line, name))
			add(name, ast.Span{Start: start, End: start + uint32(len(name))})
		}
		at += uint32(len(line))
	}
	return nil
}
