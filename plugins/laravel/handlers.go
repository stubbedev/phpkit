package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	withMiddlewareMethod = "withMiddleware"
	aliasesOfMiddleware  = "middlewareAliases routeMiddleware middlewareGroups"
	middlewareNamers     = "aliasMiddleware middlewareGroup pushMiddlewareToGroup prependMiddlewareToGroup prependToMiddlewareGroup appendToMiddlewareGroup"
	middlewareGroupers   = "group appendToGroup prependToGroup"
	middlewareMentions   = withMiddlewareMethod + " " + aliasesOfMiddleware + " " + middlewareNamers
	aliasMethod          = "alias"
	octaneFactory        = `Laravel\Octane\ApplicationFactory`
	octaneServices       = "octane."

	frameworkMiddleware  = "src/Illuminate/Foundation/Configuration/Middleware.php"
	frameworkApplication = "src/Illuminate/Foundation/Application.php"
	defaultAliases       = "defaultAliases"
	defaultGroups        = "getMiddlewareGroups"

	gateFacade        = "Gate"
	classGateFacade   = `Illuminate\Support\Facades\Gate`
	abilityMentions   = gateFacade + " " + policyEnd + " Policies"
	magicPrefix       = "__"
	abilitiesAt       = 2
	serviceMentions   = containerNeedle + " " + helperNeedle + " " + appVariable + " App" + token.TextDoubleColon + " " + bindingsNeedle + " " + singletonsNeedle
	appVariable       = "$app"
	argumentsMark     = ":"
	argumentMark      = ","
	guardMiddleware   = "auth"
	guestMiddleware   = "guest"
	abilityMiddleware = "can"
)

func namesMiddleware(_, src string) bool { return nameread.Mentions(src, list(middlewareMentions)) }

// middlewareNames finds the aliases and groups of middleware that a file gives: a kernel in its
// properties, bootstrap/app.php in withMiddleware(), and a provider on the router.
func middlewareNames(f *phpfile.File, to saying) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindPropertyItem:
			item := ast.Narrow[ast.PropertyItem](n)
			if slices.Contains(list(aliasesOfMiddleware), f.Variable(item.Var())) && !item.Default().IsNil() {
				to.named(f, item.Default())
			}
		case ast.KindAssign:
			assign := ast.Narrow[ast.Assign](n)
			target, below := assign.Target(), ast.Expr{}
			if at, ok := ast.As[ast.ArrayDimFetch](target); ok {
				target, below = at.Array(), at.Dim()
			}
			held, ok := ast.As[ast.PropertyFetch](target)
			if !ok || !slices.Contains(list(aliasesOfMiddleware), f.Identifier(held.Name())) {
				break
			}
			if below.IsNil() {
				to.named(f, assign.Value())
			} else {
				to.Name(nameread.In(f, below), below.Span())
			}
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			if f.Is(call.Name(), withMiddlewareMethod) {
				to.configured(f, call.Args())
			}
			to.first(f, call.Name(), call.Args(), middlewareNamers)
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			to.first(f, call.Name(), call.Args(), middlewareNamers)
		}
		return true
	})
}

// first adds what one of some methods is given first.
func (s saying) first(f *phpfile.File, method ast.Expr, args ast.ArgList, methods string) {
	given := args.Args()
	if given.Len() < 2 || !slices.ContainsFunc(list(methods), func(m string) bool { return f.Is(method, m) }) {
		return
	}
	if x := given.At(0).Value(); !x.IsNil() {
		s.Names(nameread.All(f, x), x.Span())
	}
}

// named adds the keys of an array.
func (s saying) named(f *phpfile.File, x ast.Expr) {
	array, ok := ast.As[ast.Array](x)
	if !ok {
		items, known := nameread.Items(f, x)
		if !known {
			s.Open(naming.Pattern{})
		}
		for _, item := range items {
			s.Name(item.Key, x.Span())
		}
		return
	}
	for _, item := range array.Items().All() {
		if item.Key().IsNil() {
			s.Open(naming.Pattern{})
			continue
		}
		s.Names(nameread.All(f, item.Key()), item.Key().Span())
	}
}

// configured reads the closure that withMiddleware() is given. Anything else that gets its object may
// name what it likes.
func (s saying) configured(f *phpfile.File, args ast.ArgList) {
	if args.Args().Len() == 0 {
		return
	}
	var params ast.Nodes[ast.Param]
	var body ast.Node
	switch x := args.Args().At(0).Value(); x.Kind() {
	case ast.KindClosure:
		fn := ast.Narrow[ast.Closure](x)
		params, body = fn.Params(), fn.Body().Node()
	case ast.KindArrowFunction:
		fn := ast.Narrow[ast.ArrowFunction](x)
		params, body = fn.Params(), fn.Body().Node()
	}
	if params.Len() == 0 {
		s.Open(naming.Pattern{})
		return
	}
	configurator := f.Variable(params.At(0).Var())
	ast.Walk(body, func(n ast.Node) bool {
		if call, ok := ast.As[ast.MethodCall](n); ok {
			if f.Is(call.Name(), aliasMethod) && call.Args().Args().Len() > 0 {
				s.named(f, call.Args().Args().At(0).Value())
			}
			s.first(f, call.Name(), call.Args(), middlewareGroupers)
		}
		for _, arg := range ast.ArgsOf(n).Args().All() {
			if v, ok := ast.As[ast.Variable](arg.Value()); ok && f.Variable(v) == configurator {
				s.Open(naming.Pattern{})
			}
		}
		return true
	})
}

// defaultMiddleware finds what the framework itself gives: the keys of the arrays in the methods for
// that.
func defaultMiddleware(f *phpfile.File, to saying) {
	for _, method := range []string{defaultAliases, defaultGroups} {
		m, ok := f.Method(method)
		if !ok {
			to.Open(naming.Pattern{})
			continue
		}
		for _, statement := range m.Body().Stmts().All() {
			ast.Walk(statement.Node(), func(n ast.Node) bool {
				assign, ok := ast.As[ast.Assign](n)
				if !ok {
					return true
				}
				if at, ok := ast.As[ast.ArrayDimFetch](assign.Target()); ok {
					if key, ok := f.Text(at.Dim()); ok {
						to.Add(key, at.Dim().Span())
					}
				} else if _, listed := ast.As[ast.Array](assign.Value()); listed {
					to.named(f, assign.Value())
				}
				return false
			})
		}
	}
}

// inMiddleware gives the names in what a route is given: throttle in throttle:60,1, and update as an
// ability in can:update,post.
func inMiddleware(text string) []naming.Segment {
	name, arguments, more := strings.Cut(text, argumentsMark)
	all := []naming.Segment{{Kind: naming.Middleware, At: ast.Span{End: uint32(len(name))}}}
	if !more {
		return all
	}
	at := uint32(len(name) + len(argumentsMark))
	switch name {
	case abilityMiddleware:
		ability, _, _ := strings.Cut(arguments, argumentMark)
		return append(all, naming.Segment{Kind: naming.Ability, At: ast.Span{Start: at, End: at + uint32(len(ability))}})
	case guardMiddleware, guestMiddleware:
		for guard := range strings.SplitSeq(arguments, argumentMark) {
			all = append(all, naming.Segment{Kind: naming.Config, At: ast.Span{Start: at, End: at + uint32(len(guard))}, Above: aboveGuards})
			at += uint32(len(guard) + len(argumentMark))
		}
	}
	return all
}

func namesAbilities(_, src string) bool { return nameread.Mentions(src, list(abilityMentions)) }

// abilityNames finds what a gate defines, and the methods of policies.
func abilityNames(f *phpfile.File, to saying) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, ok := symbols.ClassDeclOf(n); ok {
			if class, ok := f.Declared(decl); ok && (strings.HasSuffix(class, policyEnd) || strings.Contains(class, policiesPart)) {
				to.policy(f, decl)
				return false
			}
			return true
		}
		switch n.Kind() {
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			if class := f.ClassName(call.Class()); strings.EqualFold(class, classGateFacade) || strings.EqualFold(class, gateFacade) {
				to.gate(f, call.Name(), call.Args())
			}
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			if v, ok := ast.As[ast.Variable](call.Object()); ok && strings.EqualFold(f.Variable(v), gateFacade) {
				to.gate(f, call.Name(), call.Args())
			}
		}
		return true
	})
}

func (s saying) policy(f *phpfile.File, decl symbols.ClassDecl) {
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member.Node())
		if !ok {
			continue
		}
		name := m.Name().Span().Text(f.Src)
		hidden := f.Modified(m.Modifiers(), token.TextPrivate) || f.Modified(m.Modifiers(), token.TextProtected)
		if !hidden && !strings.HasPrefix(name, magicPrefix) && name != beforeMethod {
			s.Add(name, m.Name().Span())
		}
	}
}

func (s saying) gate(f *phpfile.File, method ast.Expr, args ast.ArgList) {
	given := args.Args()
	s.first(f, method, args, gateDefines)
	if !f.Is(method, resourceMethod) || given.Len() < 2 {
		return
	}
	base := nameread.In(f, given.At(0).Value()).Then(nameread.Whole(keySeparator))
	if given.Len() > abilitiesAt {
		if own, ok := ast.As[ast.Array](given.At(abilitiesAt).Value()); ok {
			for _, item := range own.Items().All() {
				if !item.Key().IsNil() {
					s.Name(base.Then(nameread.In(f, item.Key())), item.Key().Span())
				}
			}
			return
		}
	}
	for _, ability := range list(resourceAbility) {
		s.Name(base.Then(nameread.Whole(ability)), given.At(0).Value().Span())
	}
}

func namesServices(_, src string) bool { return nameread.Mentions(src, list(serviceMentions)) }

// serviceNames finds what is bound in the container by a name that is no class. What is bound to nothing
// else is made itself, so that it is one. Octane binds what its server hands to the application: classes,
// and names of its own.
func serviceNames(f *phpfile.File, to saying) {
	if slices.Contains(f.Classes(), octaneFactory) {
		to.Open(naming.Pattern{Begins: octaneServices})
		return
	}
	bind := func(method ast.Expr, args ast.ArgList) {
		given, at := args.Args(), 0
		switch {
		case f.Is(method, aliasMethod) && given.Len() > 1:
			at = 1
		case given.Len() == 1 && !given.At(0).Unpack():
			return
		case !slices.ContainsFunc(bindingMethods[:], func(m string) bool { return m != extendMethod && f.Is(method, m) }) || given.Len() == 0:
			return
		}
		to.service(f, given.At(at).Value())
	}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindPropertyItem:
			item := ast.Narrow[ast.PropertyItem](n)
			if array, ok := ast.As[ast.Array](item.Default()); ok && slices.Contains(bindingProperties[:], f.Variable(item.Var())) {
				for _, item := range array.Items().All() {
					to.service(f, item.Key())
				}
			}
		case ast.KindMethodCall:
			if call := ast.Narrow[ast.MethodCall](n); isContainer(f, call.Object()) {
				bind(call.Name(), call.Args())
			}
		case ast.KindStaticCall:
			call := ast.Narrow[ast.StaticCall](n)
			if class := f.ClassName(call.Class()); strings.EqualFold(class, classAppFacade) {
				bind(call.Name(), call.Args())
			}
		case ast.KindAssign:
			if at, ok := ast.As[ast.ArrayDimFetch](ast.Narrow[ast.Assign](n).Target()); ok && isContainer(f, at.Array()) {
				to.service(f, at.Dim())
			}
		}
		return true
	})
}

func (s saying) service(f *phpfile.File, x ast.Expr) {
	if x.IsNil() {
		return
	}
	for _, name := range nameread.All(f, x) {
		if name.Computed || !strings.Contains(name.Begins, token.TextNamespaceSeparator) {
			s.Name(name, x.Span())
		}
	}
}

// isContainer tells whether an expression is the application: $app, or what onContainer knows.
func isContainer(f *phpfile.File, x ast.Expr) bool {
	v, ok := ast.As[ast.Variable](x)
	return ok && f.Variable(v) == appProperty || onContainer(f, x)
}

// coreServices finds the names that the application binds itself.
func coreServices(f *phpfile.File, to saying) {
	m, ok := f.Method(coreAliases)
	if !ok {
		to.Open(naming.Pattern{})
		return
	}
	ast.Walk(m.Body().Node(), func(n ast.Node) bool {
		array, ok := ast.As[ast.Array](n)
		if ok {
			to.named(f, array.Expr())
		}
		return !ok
	})
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethodCall:
			if call := ast.Narrow[ast.MethodCall](n); f.IsThis(call.Object()) && f.Is(call.Name(), instanceMethod) {
				if name, ok := firstText(f, call.Args()); ok {
					to.Add(name, call.Args().Args().At(0).Value().Span())
				}
			}
		case ast.KindAssign:
			if at, ok := ast.As[ast.ArrayDimFetch](ast.Narrow[ast.Assign](n).Target()); ok && f.IsThis(at.Array()) {
				to.service(f, at.Dim())
			}
		}
		return true
	})
}
