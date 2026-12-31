package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	configProperty       = "config"
	configClass          = "Config"
	configClasses        = `Illuminate\Config\Repository Illuminate\Contracts\Config\Repository`
	configType           = "repository"
	anyTypes             = "mixed object"
	packageTools         = `Spatie\LaravelPackageTools\`
	mergeConfigFrom      = "mergeConfigFrom"
	replaceConfigFrom    = "replaceConfigRecursivelyFrom"
	hasConfigFile        = "hasConfigFile"
	packagePrefix        = "laravel-"
	frameworkHandlers    = "src/Illuminate/Foundation/Bootstrap/HandleExceptions.php"
	configMentions       = configProperty + token.TextLeftParen + " " + configClass + token.TextDoubleColon + " ['" + configProperty + "'] $" + configProperty + token.TextObjectOperator + " " + mergeConfigFrom + " " + replaceConfigFrom + " " + hasConfigFile + " " + fakeMethod + " " + connectUsingMethod
	fakeMethod           = "fake"
	persistentFakeMethod = "persistentFake"
	connectUsingMethod   = "connectUsing"
	classStorageFacade   = `Illuminate\Support\Facades\Storage`

	aboveGuards      = "auth.guards."
	aboveDisks       = "filesystems.disks."
	aboveStores      = "cache.stores."
	aboveQueues      = "queue.connections."
	aboveChannels    = "logging.channels."
	aboveMailers     = "mail.mailers."
	aboveConnections = "database.connections."
	nullDriver       = "null"
)

func setsConfig(_, src string) bool { return nameread.Mentions(src, list(configMentions)) }

// configKeys finds the keys of a file of the configuration below its name.
func configKeys(name func(path string) string) reading {
	return func(f *phpfile.File, to saying) { to.keys(f, name(f.Name)) }
}

// keys adds those of the array that a file returns, below the name of the file.
func (s saying) keys(f *phpfile.File, name string) {
	s.Add(name, ast.Span{})
	if array, err := f.Returned(); err == nil {
		s.items(f, name, array)
	} else {
		s.Above(nameread.Whole(name))
	}
}

func (s saying) items(f *phpfile.File, above string, array ast.Array) {
	for _, item := range array.Items().All() {
		if item.IsNil() {
			continue
		}
		key, ok := token.TextNone, false
		if !item.Key().IsNil() {
			key, ok = f.Text(item.Key())
		}
		if !ok {
			s.Above(nameread.Whole(above))
			continue
		}
		name := above + keySeparator + key
		s.Add(name, item.Key().Span())
		s.below(f, name, item.Value())
	}
}

// below reads what a key has: the keys of an array, or anything where it is computed.
func (s saying) below(f *phpfile.File, name string, value ast.Expr) {
	if array, ok := ast.As[ast.Array](value); ok {
		s.items(f, name, array)
	} else if !scalar(f, value) {
		s.Above(nameread.Whole(name))
	}
}

// scalar tells whether an expression is no array for sure.
func scalar(f *phpfile.File, x ast.Expr) bool {
	switch x.Kind() {
	case ast.KindInterpolatedString:
		return true
	case ast.KindBinary:
		return ast.Narrow[ast.Binary](x).Op() == token.Dot
	case ast.KindCall:
		callee, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](x).Callee())
		return ok && f.Function(callee) == functionEnv
	}
	if _, ok := f.Text(x); ok {
		return true
	}
	v, ok := f.Eval(x)
	return ok && v.Kind() != consteval.Array && v.Kind() != consteval.Unknown
}

// configSet finds the keys that code sets while the application runs.
func configSet(f *phpfile.File, to saying) {
	// alone are the calls whose value nothing takes. config() gives none where it sets keys, so any other
	// asks for one.
	alone := map[ast.NodeID]bool{}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindExprStmt:
			alone[ast.Narrow[ast.ExprStmt](n).Expr().ID()] = true
		case ast.KindArrowFunction:
			alone[ast.Narrow[ast.ArrowFunction](n).Body().ID()] = true
		case ast.KindCall:
			call := ast.Narrow[ast.Call](n)
			if callee, ok := ast.As[ast.ConstFetch](call.Callee()); ok && f.Function(callee) == functionConfig && call.Args().Args().Len() == 1 {
				if x := call.Args().Args().At(0).Value(); x.Kind() == ast.KindArray || alone[n.ID()] {
					to.sets(f, x)
				}
			}
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			to.provides(f, call)
			if isConfig(f, call.Object()) {
				to.changes(f, call.Name(), call.Args())
			}
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			switch class := f.ClassName(call.Class()); {
			case strings.EqualFold(class, classConfigFacade), strings.EqualFold(class, configClass):
				to.changes(f, call.Name(), call.Args())
			case strings.EqualFold(class, classStorageFacade) && (f.Is(call.Name(), fakeMethod) || f.Is(call.Name(), persistentFakeMethod) || f.Is(call.Name(), methodSet)):
				to.adds(f, aboveDisks, call.Args())
			case strings.EqualFold(class, classDBFacade) && f.Is(call.Name(), connectUsingMethod):
				to.adds(f, aboveConnections, call.Args())
			}
		case ast.KindAssign:
			if at, ok := ast.As[ast.ArrayDimFetch](ast.Narrow[ast.Assign](n).Target()); ok && isConfig(f, at.Array()) {
				to.set(f, at.Dim(), ast.Narrow[ast.Assign](n).Value())
			}
		}
		return true
	})
}

// isConfig tells whether an expression is the configuration by how it is written: config(),
// $app['config'], $this->config or $config.
func isConfig(f *phpfile.File, x ast.Expr) bool {
	switch x.Kind() {
	case ast.KindVariable:
		v := ast.Narrow[ast.Variable](x)
		set, types, more := nameread.Sources(f, v)
		return isRepository(f, set, types, more, f.Variable(v) == configProperty)
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](x)
		if !f.Is(p.Name(), configProperty) {
			return false
		}
		if !f.IsThis(p.Object()) {
			return true
		}
		types := propertyTypes(f, configProperty)
		return isRepository(f, nil, types, len(types) == 0, true)
	case ast.KindArrayDimFetch:
		at := ast.Narrow[ast.ArrayDimFetch](x)
		key, ok := f.Text(at.Dim())
		return ok && key == configProperty && !isArray(f, at.Array())
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		callee, ok := ast.As[ast.ConstFetch](call.Callee())
		if ok && f.Function(callee) == functionConfig {
			return call.Args().Args().Len() == 0
		}
		return isService(f, call.Args(), configProperty)
	case ast.KindMethodCall:
		return isService(f, ast.Narrow[ast.MethodCall](x).Args(), configProperty)
	}
	return false
}

// isRepository tells whether what is set to some values, or is a parameter of some types, is the
// configuration. Named tells that it is called so, which is enough where the rest does not tell.
func isRepository(f *phpfile.File, set []ast.Expr, types []ast.Type, more, named bool) bool {
	unsure := more
	for _, t := range types {
		class, _ := f.TypeName(t)
		written := strings.ToLower(t.Span().Text(f.Src))
		switch {
		case isConfigClass(class) || strings.Contains(written, configType):
			return true
		case t.IsNil() || slices.Contains(list(anyTypes), written):
			unsure = true
		}
	}
	for _, x := range set {
		switch x.Kind() {
		case ast.KindArray:
		case ast.KindNew:
			if isConfigClass(f.ClassName(ast.Narrow[ast.New](x).Class())) {
				return true
			}
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](x)
			if isService(f, call.Args(), configProperty) || strings.EqualFold(f.ClassName(call.Class()), classConfigFacade) {
				return true
			}
		case ast.KindVariable:
			unsure = true
		default:
			if isConfig(f, x) {
				return true
			}
			unsure = unsure || !scalar(f, x)
		}
	}
	return named && unsure
}

func isConfigClass(class string) bool {
	return slices.ContainsFunc(list(configClasses), func(c string) bool { return strings.EqualFold(c, class) })
}

// propertyTypes gives the types that a property is declared with, or the parameter that is one.
func propertyTypes(f *phpfile.File, name string) (types []ast.Type) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if p, ok := ast.As[ast.Property](n); ok {
			for _, item := range p.Items().All() {
				if f.Variable(item.Var()) == name {
					types = append(types, p.Type())
				}
			}
		}
		if p, ok := ast.As[ast.Param](n); ok && p.Modifiers().Len() > 0 && f.Variable(p.Var()) == name {
			types = append(types, p.Type())
		}
		return true
	})
	return types
}

// isArray tells whether an expression is an array and not the application, which has its services by keys
// too.
func isArray(f *phpfile.File, x ast.Expr) bool {
	v, ok := ast.As[ast.Variable](x)
	if !ok {
		return false
	}
	set, types, more := nameread.Sources(f, v)
	for _, t := range types {
		if strings.EqualFold(t.Span().Text(f.Src), token.TextArray) {
			return true
		}
	}
	return !more && len(set) > 0 && !slices.ContainsFunc(set, func(x ast.Expr) bool { return x.Kind() != ast.KindArray })
}

// isService tells whether what is asked for by a call is a service of the container.
func isService(f *phpfile.File, args ast.ArgList, service string) bool {
	key, ok := firstText(f, args)
	return ok && key == service
}

func (s saying) changes(f *phpfile.File, method ast.Expr, args ast.ArgList) {
	if given := args.Args(); given.Len() > 0 && (f.Is(method, methodSet) || f.Is(method, methodPush) || f.Is(method, methodPrepend)) {
		if given.Len() == 1 {
			s.sets(f, given.At(0).Value())
		} else {
			s.set(f, given.At(0).Value(), given.At(1).Value())
		}
	}
}

// sets reads an array of keys with their values. A text is a key that is asked for, and a variable may be either.
func (s saying) sets(f *phpfile.File, x ast.Expr) {
	if x.IsNil() {
		return
	}
	array, ok := ast.As[ast.Array](x)
	if !ok {
		items, known := nameread.Items(f, x)
		if !known && !scalar(f, x) {
			s.Open(naming.Pattern{})
		}
		for _, item := range items {
			s.Name(item.Key, x.Span())
			s.Open(naming.Pattern{Begins: item.Key.Begins})
		}
		return
	}
	for _, item := range array.Items().All() {
		if item.Key().IsNil() {
			s.Open(naming.Pattern{})
		} else {
			s.set(f, item.Key(), item.Value())
		}
	}
}

func (s saying) set(f *phpfile.File, key, value ast.Expr) {
	if key.IsNil() {
		s.Open(naming.Pattern{})
		return
	}
	for _, name := range nameread.All(f, key) {
		if name.Computed {
			s.Open(naming.Pattern{Begins: name.Begins})
			continue
		}
		s.Add(name.Begins, key.Span())
		s.below(f, name.Begins, value)
	}
}

func (s saying) adds(f *phpfile.File, above string, args ast.ArgList) {
	name := nameread.Written{Computed: true}
	if given := args.Args(); given.Len() > 0 && !given.At(0).Value().IsNil() {
		name = nameread.In(f, given.At(0).Value())
	}
	name = nameread.Whole(above).Then(name)
	s.Open(naming.Pattern{Begins: name.Begins})
}

// provides reads the call with which a package merges a file of its own into the configuration. For those
// that use the tools of Spatie, hasConfigFile() has said which.
func (s saying) provides(f *phpfile.File, call ast.MethodCall) {
	args := call.Args().Args()
	switch {
	case (f.Is(call.Name(), mergeConfigFrom) || f.Is(call.Name(), replaceConfigFrom)) && args.Len() > 1:
		if slices.ContainsFunc(f.Classes(), func(name string) bool { return token.HasPrefixFold(name, packageTools) }) {
			return
		}
		for _, name := range nameread.All(f, args.At(1).Value()) {
			if !name.Computed {
				s.Add(name.Begins, args.At(1).Value().Span())
			}
			s.Above(name)
		}
	case f.Is(call.Name(), hasConfigFile) && args.Len() > 0:
		for _, name := range (routeReader{File: f}).textsIn(args.At(0).Value()) {
			s.Above(nameread.Whole(name))
		}
		if _, listed := ast.As[ast.Array](args.At(0).Value()); !listed && nameread.In(f, args.At(0).Value()).Computed {
			s.Open(naming.Pattern{})
		}
	case f.Is(call.Name(), hasConfigFile):
		s.Above(packageName(f, call.Object()))
	}
}

// packageName gives what $package->name('laravel-shop') has as the name of its file.
func packageName(f *phpfile.File, x ast.Expr) nameread.Written {
	for {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return nameread.Written{Computed: true}
		}
		if f.Is(call.Name(), routeName) && call.Args().Args().Len() == 1 {
			name := nameread.In(f, call.Args().Args().At(0).Value())
			if _, short, prefixed := strings.Cut(name.Begins, packagePrefix); prefixed {
				name.Begins = short
			}
			return name
		}
		x = call.Object()
	}
}

// configured gives a taking of the names of what the configuration has below a key, as of guards. One
// may have more behind a mark.
func configured(above, functions string, spread naming.Spread, classes ...string) naming.Taking {
	return naming.Taking{Kind: naming.Config, Classes: classes, Functions: list(functions), Spread: spread, Segments: func(text string) []naming.Segment {
		name, _, _ := strings.Cut(text, namespaceSeparator)
		if name == token.TextNone || name == nullDriver && above != aboveGuards {
			return nil
		}
		return []naming.Segment{{Kind: naming.Config, At: ast.Span{End: uint32(len(name))}, Above: above}}
	}}
}
