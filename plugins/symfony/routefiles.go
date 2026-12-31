package symfony

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/servicecalls"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	packagesDir    = "packages"
	bundlesFile    = "bundles.php"
	keyResource    = "resource"
	keyNamePrefix  = "name_prefix"
	attrNamePrefix = "name-prefix"
	elemRoute      = "route"
	elemImport     = "import"
	bundleMark     = "@"
	globMarks      = "*?{["

	typeAttribute     = "attribute"
	taggedControllers = "routing.controllers"
	// readTypes are the types of what an import loads that are read here. Any other is loaded by code of
	// the project or of a package.
	readTypes = typeAttribute + " annotation directory glob yaml xml php"

	routingConfigurator = `Symfony\Component\Routing\Loader\Configurator\RoutingConfigurator`
	configuratorWord    = "RoutingConfigurator"
	routesConfigClass   = `Symfony\Component\Routing\Loader\Configurator\Routes`
	routers             = `Symfony\Component\Routing\RouterInterface Symfony\Component\Routing\Generator\UrlGeneratorInterface Symfony\Component\Routing\Router Symfony\Bundle\FrameworkBundle\Routing\Router`
	routerMentions      = `RouterInterface UrlGeneratorInterface Routing\Router`
	keyFramework        = "framework"
	keyRouter           = "router"
	methodImport        = "import"
	methodCollection    = "collection"
	methodNamePrefix    = "namePrefix"
	importTypeAt        = 1
	pathAt              = 1
	keyPrefix           = "prefix"
	attrLocale          = "locale"
)

var (
	routerClasses = strings.Fields(routers)
	routerWords   = strings.Fields(routerMentions)
	loadedTypes   = strings.Fields(readTypes)
	localizedKeys = [...]string{keyPath, keyPrefix}
)

// routeFiles reads the files that configure routes.
type routeFiles struct {
	fsys      fs.FS
	config    string
	autoload  *composer.Autoload
	functions consteval.Functions
}

func routeFilesOf(p plugins.Project) routeFiles {
	return routeFiles{fsys: p.Host.FS, config: filepath.Join(p.Autoload.Dir(), configDir), autoload: p.Autoload, functions: consteval.Builtins(p.Evaluation(), p.Version)}
}

func isYAML(path string) bool {
	return strings.HasSuffix(path, yamlExtension) || strings.HasSuffix(path, ymlExtension)
}

// list gives the files that configure the routes of the application, and those that they import, but for
// the code of the project itself.
func (r routeFiles) list() ([]string, error) {
	found, err := naming.Listing(r.fsys, r.config, yamlExtension, ymlExtension, xmlExtension, token.TextSourceExtension)()
	if err != nil {
		return nil, err
	}
	found = slices.DeleteFunc(found, func(path string) bool { return !r.configures(path) && !r.configuresPackage(path) })
	if found, err = nameread.Reader(r.read).Including(r.fsys, found); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(found, func(path string) bool {
		return strings.HasSuffix(path, token.TextSourceExtension) && !r.autoload.Vendored(path)
	}), nil
}

// configures tells whether a file has routes that the application loads by itself.
func (r routeFiles) configures(path string) bool {
	rest, in := hostfs.Within(r.config, path)
	return in && strings.HasPrefix(rest, routesName)
}

// configuresPackage tells whether a file configures a package, which may have the framework load other routes.
func (r routeFiles) configuresPackage(path string) bool {
	_, in := hostfs.Within(filepath.Join(r.config, packagesDir), path)
	return in
}

func (r routeFiles) read(path string, text naming.Text, to *nameread.Said) error {
	if r.configuresPackage(path) {
		return r.otherRoutes(path, text, to)
	}
	if strings.HasSuffix(path, token.TextSourceExtension) {
		return nameread.InPHP(path, text, func(f *phpfile.File) { r.php(f, to) })
	}
	src, err := text()
	if err != nil {
		return err
	}
	if isYAML(path) {
		yaml.Read(src, func(doc yaml.Node) { r.yaml(path, doc, to) })
	} else {
		r.xml(path, src, to)
	}
	return nil
}

// otherRoutes tells of routes that the configuration of the framework loads in place of those of the
// kernel.
func (r routeFiles) otherRoutes(path string, text naming.Text, to *nameread.Said) error {
	src, err := text()
	if err != nil {
		return err
	}
	other := false
	if isYAML(path) {
		yaml.Read(src, func(doc yaml.Node) {
			inEnvironments(doc, func(n yaml.Node) {
				framework, _ := n.Get(keyFramework)
				router, _ := framework.Get(keyRouter)
				if _, given := router.Get(keyResource); given {
					other = true
				}
			})
		})
	} else {
		other = strings.Contains(src, keyRouter) && strings.Contains(src, keyResource)
	}
	if other {
		to.Open(naming.Pattern{})
	}
	return nil
}

func (r routeFiles) yaml(path string, doc yaml.Node, to *nameread.Said) {
	inEnvironments(doc, func(n yaml.Node) {
		for _, it := range n.Items {
			_, routed := it.Value.Get(keyPath)
			_, alias := it.Value.Get(extension.ServiceAliasKey)
			for _, key := range localizedKeys {
				paths, _ := it.Value.Get(key)
				for _, one := range paths.Items {
					inLocale(strings.Clone(one.Key), to)
				}
			}
			if routed || alias {
				to.Add(strings.Clone(it.Key), servicecalls.KeySpan(it))
			}
			resource, imports := it.Value.Get(keyResource)
			if !imports {
				continue
			}
			kind, _ := it.Value.Get(attrType)
			prefix, _ := it.Value.Get(keyNamePrefix)
			if of, below := resource.Get(keyPath); below {
				resource = of
			}
			r.imported(importedRoutes{by: path, resource: nameread.Whole(strings.Clone(resource.Text)), kind: strings.Clone(kind.Text), prefix: nameread.Whole(strings.Clone(prefix.Text))}, to)
		}
	})
}

func (r routeFiles) xml(path, src string, to *nameread.Said) {
	s := xmlScanner{src: src}
	for t := s.next(); t.kind != xmlEOF; t = s.next() {
		if t.kind != xmlStart {
			continue
		}
		if locale, ok := attr(t.attrs, attrLocale); ok {
			inLocale(strings.Clone(locale), to)
		}
		switch t.name {
		case elemRoute:
			if id, ok := attr(t.attrs, attrID); ok {
				to.Add(strings.Clone(id), ast.Span{Start: uint32(t.at), End: uint32(s.at)})
			}
		case elemImport:
			resource, _ := attr(t.attrs, keyResource)
			kind, _ := attr(t.attrs, attrType)
			prefix, _ := attr(t.attrs, attrNamePrefix)
			r.imported(importedRoutes{by: path, resource: nameread.Whole(resource), kind: kind, prefix: nameread.Whole(prefix)}, to)
		}
	}
}

// inLocale tells of the routes for one locale, which have it behind their name.
func inLocale(locale string, to *nameread.Said) {
	to.Open(naming.Pattern{Ends: keySeparator + locale})
}

// localized tells of the locales of a path or a prefix that is an array of one for each.
func localized(f *phpfile.File, x ast.Expr, to *nameread.Said) {
	array, ok := ast.As[ast.Array](x)
	if !ok {
		return
	}
	for _, item := range array.Items().All() {
		if !item.IsNil() && !item.Key().IsNil() {
			to.Open(nameread.Written{Computed: true}.Then(nameread.Whole(keySeparator)).Then(nameread.In(f, item.Key())).Pattern)
		}
	}
}

// importedRoutes is what a file imports, with what its names begin with then.
type importedRoutes struct {
	by, kind         string
	resource, prefix nameread.Written
}

// imported has the names of what a file imports below the prefix. Where that cannot be read, there may
// be any below it.
func (r routeFiles) imported(of importedRoutes, to *nameread.Said) {
	resource, any := of.resource.Begins, naming.Pattern{Begins: of.prefix.Begins}
	prefixed := of.prefix.Computed || of.prefix.Begins != token.TextNone
	switch {
	case resource == token.TextNone || of.kind != token.TextNone && !slices.Contains(loadedTypes, of.kind):
		to.Open(any)
		return
	case resource == taggedControllers || strings.Contains(resource, token.TextNamespaceSeparator):
		if prefixed {
			to.Open(any)
		}
		return
	}
	if name, below, named := strings.Cut(strings.TrimPrefix(resource, bundleMark), slash); strings.HasPrefix(resource, bundleMark) {
		dir, known := r.bundle(name, below)
		if !named || !known {
			to.Open(any)
			return
		}
		resource = filepath.Join(dir, filepath.FromSlash(below))
	} else if resource = filepath.FromSlash(resource); symbols.PathBaseOf(resource) != symbols.Absolute {
		resource = filepath.Join(filepath.Dir(of.by), resource)
	} else {
		resource = filepath.Clean(resource)
	}
	if at := strings.IndexAny(resource, globMarks); at >= 0 || of.resource.Computed {
		if at >= 0 {
			resource = filepath.Dir(resource[:at] + slash)
		}
		if _, own := hostfs.Within(r.autoload.Dir(), resource); prefixed || !own || r.autoload.Vendored(resource) || !r.reads(resource, of.kind) {
			to.Open(any)
		}
		return
	}
	info, err := fs.Stat(r.fsys, hostfs.Name(resource))
	switch {
	case err != nil:
		to.Open(any)
	case info.IsDir():
		to.Include(resource, of.prefix)
		if r.autoload.Vendored(resource) || !r.reads(resource, of.kind) {
			to.Open(any)
		}
	default:
		to.Include(resource, of.prefix)
		if r.unread(resource, of.kind) {
			to.Open(any)
		}
		if code := strings.HasSuffix(of.by, token.TextSourceExtension) && !r.configures(of.by); code && (r.autoload.Vendored(resource) || !strings.HasSuffix(resource, token.TextSourceExtension)) && !r.autoload.Vendored(of.by) {
			to.Open(any)
		}
	}
}

// unread tells whether a file of the project has routes in a way that is not known from its text: an array
// that is not in the configuration.
func (r routeFiles) unread(path, kind string) bool {
	if kind == typeAttribute || !strings.HasSuffix(path, token.TextSourceExtension) || r.isPHPConfig(path) {
		return false
	}
	src, err := hostfs.ReadString(r.fsys, path)
	return err != nil || !strings.Contains(src, configuratorWord)
}

// reads tells whether the files of a directory with routes are read: those of the configuration, and
// code of the project.
func (r routeFiles) reads(dir, kind string) bool {
	_, within := hostfs.Within(r.config, dir)
	return within || hostfs.Same(r.config, dir) || kind != token.TextNone && kind != typeDirectory && kind != typeGlob
}

const (
	typeDirectory = "directory"
	typeGlob      = "glob"
	slash         = token.TextPathSeparator
)

// bundle gives the directory of a bundle that has a file, by the short name of its class. That is the one
// of the class, or for newer bundles the one above.
func (r routeFiles) bundle(name, file string) (string, bool) {
	f, err := phpfile.Open(r.fsys, filepath.Join(r.config, bundlesFile))
	if err != nil {
		return token.TextNone, false
	}
	bundles, err := f.Returned()
	var classes []string
	if err == nil {
		for _, item := range bundles.Items().All() {
			if class, ok := f.Text(item.Key()); ok && class[strings.LastIndex(class, token.TextNamespaceSeparator)+1:] == name {
				classes = append(classes, strings.Clone(class))
			}
		}
	}
	if f.Close() != nil {
		return token.TextNone, false
	}
	for _, class := range classes {
		for path := range r.autoload.Candidates(class) {
			for _, dir := range []string{filepath.Dir(path), filepath.Dir(filepath.Dir(path))} {
				if _, err := fs.Stat(r.fsys, hostfs.Name(filepath.Join(dir, filepath.FromSlash(file)))); err == nil {
					return dir, true
				}
			}
		}
	}
	return token.TextNone, false
}

// mayConfigure tells whether code may give names of routes in another way than by attributes.
func (r routeFiles) mayConfigure(path, src string) bool {
	return strings.Contains(src, configuratorWord) || r.isPHPConfig(path) || mentionsRouter(path, src)
}

// php finds the routes that code configures: with the object that a closure or a method is given for that,
// or as an array that a file returns.
func (r routeFiles) php(f *phpfile.File, to *nameread.Said) {
	if array, ok := returnedConfig(f, routesConfigClass); ok && r.isPHPConfig(f.Name) {
		r.array(f, array, to)
	}
	ownRouters(f, to)
	configurators := map[string]bool{}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if param, ok := ast.As[ast.Param](n); ok {
			if class, ok := f.TypeName(param.Type()); ok && strings.EqualFold(class, routingConfigurator) {
				configurators[f.Variable(param.Var())] = true
			}
		}
		return true
	})
	if len(configurators) == 0 {
		return
	}
	reader := configuredRoutes{File: f, routeFiles: r, to: to, configurators: configurators}
	ast.Walk(f.Tree.Program().Node(), reader.node)
}

// isPHPConfig tells whether a file is one that is loaded for its routes, and not any that returns an
// array.
func (r routeFiles) isPHPConfig(path string) bool {
	_, in := hostfs.Within(r.config, path)
	return in || r.autoload.Vendored(path)
}

func mentionsRouter(_, src string) bool { return nameread.Mentions(src, routerWords) }

// ownRouters tells of classes that find routes in their own way.
func ownRouters(f *phpfile.File, to *nameread.Said) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, ok := symbols.ClassDeclOf(n); ok && ownRouter(f, decl) {
			to.Open(naming.Pattern{})
		}
		return true
	})
}

// ownRouter tells whether a class finds routes in its own way.
func ownRouter(f *phpfile.File, decl symbols.ClassDecl) bool {
	if !decl.Parent.IsNil() && isRouter(f, decl.Parent) {
		return true
	}
	for _, name := range decl.Implements.All() {
		if isRouter(f, name) {
			return true
		}
	}
	return false
}

func isRouter(f *phpfile.File, name ast.Name) bool {
	r, ok := f.Names.Lookup(name.ID())
	return ok && slices.ContainsFunc(routerClasses, func(router string) bool { return strings.EqualFold(r.Name, router) })
}

func (r routeFiles) array(f *phpfile.File, array ast.Array, to *nameread.Said) {
	for _, item := range array.Items().All() {
		if item.IsNil() {
			continue
		}
		value, ok := ast.As[ast.Array](item.Value())
		if item.Key().IsNil() || !ok {
			if r.configures(f.Name) {
				to.Open(naming.Pattern{})
			}
			continue
		}
		name := nameread.In(f, item.Key())
		if strings.HasPrefix(name.Begins, environmentKey) {
			r.array(f, value, to)
			continue
		}
		for _, key := range localizedKeys {
			if paths, ok := f.Item(value, key); ok {
				localized(f, paths, to)
			}
		}
		resource, imports := f.Item(value, keyResource)
		if !imports {
			_, routed := f.Item(value, keyPath)
			if _, alias := f.Item(value, extension.ServiceAliasKey); routed || alias {
				to.Name(name, item.Key().Span())
			}
			continue
		}
		if of, ok := ast.As[ast.Array](resource); ok {
			resource, _ = f.Item(of, keyPath)
		}
		kind, _ := f.TextItem(value, attrType)
		prefix := nameread.Whole(token.TextNone)
		if x, ok := f.Item(value, keyNamePrefix); ok {
			prefix = nameread.In(f, x)
		}
		r.imported(importedRoutes{by: f.Name, resource: r.path(f, resource), kind: kind, prefix: prefix}, to)
	}
}

// path evaluates that of a resource, with the directory of the file.
func (r routeFiles) path(f *phpfile.File, x ast.Expr) nameread.Written {
	if x.IsNil() {
		return nameread.Written{Computed: true}
	}
	in := consteval.New(f.Src, f.Names, consteval.Options{File: consteval.StringValue(filepath.ToSlash(f.Name)), Functions: r.functions})
	if path, ok := in.Eval(x).Text(); ok {
		return nameread.Whole(path)
	}
	return nameread.In(f, x)
}

// returnedConfig gives the array that a file returns, by itself or in a call of config() of a class.
func returnedConfig(f *phpfile.File, class string) (ast.Array, bool) {
	if array, err := f.Returned(); err == nil {
		return array, true
	}
	var found ast.Array
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		call, ok := ast.As[ast.StaticCall](n)
		if ok && strings.EqualFold(f.ClassName(call.Class()), class) && call.Args().Args().Len() > 0 {
			found, _ = ast.As[ast.Array](call.Args().Args().At(0).Value())
		}
		return found.IsNil()
	})
	return found, !found.IsNil()
}

// configuredRoutes reads the calls on a RoutingConfigurator.
type configuredRoutes struct {
	*phpfile.File
	routeFiles
	to            *nameread.Said
	configurators map[string]bool
}

type configuring struct {
	method string
	args   ast.Nodes[ast.Arg]
}

// chain gives the calls on a configurator in the order in which they run.
func (r configuredRoutes) chain(n ast.Node) (calls []configuring, ok bool) {
	for {
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			calls = append(calls, configuring{r.Identifier(call.Name()), call.Args().Args()})
			n = call.Object().Node()
		case ast.KindCall:
			call := ast.Narrow[ast.Call](n)
			calls = append(calls, configuring{methodAdd, call.Args().Args()})
			n = call.Callee().Node()
		case ast.KindVariable:
			slices.Reverse(calls)
			return calls, len(calls) > 0 && r.configurators[r.Variable(ast.Narrow[ast.Variable](n))]
		default:
			return nil, false
		}
	}
}

func (r configuredRoutes) node(n ast.Node) bool {
	for _, arg := range ast.ArgsOf(n).Args().All() {
		if v, ok := ast.As[ast.Variable](arg.Value()); ok && r.configurators[r.Variable(v)] {
			r.to.Open(naming.Pattern{})
		}
	}
	calls, ok := r.chain(n)
	if !ok {
		return true
	}
	prefix := nameread.Whole(token.TextNone)
	var imports *importedRoutes
	for _, call := range calls {
		if call.args.Len() == 0 {
			continue
		}
		first := call.args.At(0).Value()
		if call.args.Len() > pathAt {
			localized(r.File, call.args.At(pathAt).Value(), r.to)
		}
		if strings.EqualFold(call.method, keyPrefix) {
			localized(r.File, first, r.to)
		}
		switch {
		case strings.EqualFold(call.method, methodCollection):
			prefix = nameread.In(r.File, first)
		case strings.EqualFold(call.method, methodAdd):
			r.to.Name(prefix.Then(nameread.In(r.File, first)), first.Span())
		case strings.EqualFold(call.method, attrAlias):
			r.to.Name(nameread.In(r.File, first), first.Span())
		case strings.EqualFold(call.method, methodImport):
			imports = &importedRoutes{by: r.Name, resource: r.resource(first), prefix: nameread.Whole(token.TextNone)}
			if call.args.Len() > importTypeAt {
				imports.kind, _ = r.Text(call.args.At(importTypeAt).Value())
			}
		case imports != nil && strings.EqualFold(call.method, methodNamePrefix):
			imports.prefix = nameread.In(r.File, first)
		}
	}
	if imports != nil {
		r.imported(*imports, r.to)
	}
	return false
}

func (r configuredRoutes) resource(x ast.Expr) nameread.Written {
	if array, ok := ast.As[ast.Array](x); ok {
		x, _ = r.Item(array, keyPath)
	}
	return r.path(r.File, x)
}
