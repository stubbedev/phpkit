package laravel

import (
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
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindCall:
			call := ast.Narrow[ast.Call](n)
			if callee, ok := ast.As[ast.ConstFetch](call.Callee()); ok && f.Function(callee) == functionConfig && call.Args().Args().Len() == 1 {
				to.sets(f, call.Args().Args().At(0).Value())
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
		return f.Variable(ast.Narrow[ast.Variable](x)) == configProperty
	case ast.KindPropertyFetch:
		return f.Is(ast.Narrow[ast.PropertyFetch](x).Name(), configProperty)
	case ast.KindArrayDimFetch:
		key, ok := f.Text(ast.Narrow[ast.ArrayDimFetch](x).Dim())
		return ok && key == configProperty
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
		if !scalar(f, x) {
			s.Open(naming.Pattern{})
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
	name := nameread.In(f, key)
	if name.Computed {
		s.Open(name.Pattern)
		s.Open(naming.Pattern{Begins: name.Begins})
		return
	}
	s.Add(name.Begins, key.Span())
	s.below(f, name.Begins, value)
}

func (s saying) adds(f *phpfile.File, above string, args ast.ArgList) {
	name := nameread.Written{Computed: true}
	if given := args.Args(); given.Len() > 0 && !given.At(0).Value().IsNil() {
		name = nameread.In(f, given.At(0).Value())
	}
	name = nameread.Whole(above).Then(name)
	s.Open(naming.Pattern{Begins: name.Begins})
}

// provides reads the call with which a package merges a file of its own into the configuration.
func (s saying) provides(f *phpfile.File, call ast.MethodCall) {
	args := call.Args().Args()
	switch {
	case (f.Is(call.Name(), mergeConfigFrom) || f.Is(call.Name(), replaceConfigFrom)) && args.Len() > 1:
		name := nameread.In(f, args.At(1).Value())
		if !name.Computed {
			s.Add(name.Begins, args.At(1).Value().Span())
		}
		s.Above(name)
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
