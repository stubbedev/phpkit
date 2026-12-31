package symfony

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	classRoute           = `Symfony\Component\Routing\Attribute\Route`
	classRouteAnnotation = `Symfony\Component\Routing\Annotation\Route`
	routeWord            = "Route"
	routeNameAt          = 1
	paramRouteName       = "name"
	nameJoint            = "_"
	doubleJoint          = nameJoint + nameJoint
	numberedRoute        = "%s_%d"
	kindOfClass          = `(bundle|controller)_`
	endingAction         = `action(_\d+)?$`
	keptNumber           = "$1"
	actionSuffix         = "Action"
	oldActionSuffix      = "_action"
)

var (
	kindOfClassPattern  = regexp.MustCompile(kindOfClass)
	endingActionPattern = regexp.MustCompile(endingAction)
)

func attributesRoutes(_, src string) bool {
	return strings.Contains(src, token.TextAttribute) && strings.Contains(src, routeWord)
}

// attributeRoute is a route that an attribute makes, with the action that it runs. Name is none
// where it is not known.
type attributeRoute struct {
	name, path string
	// known is what the name begins with where that is all that is known of it.
	known         string
	verbs         []string
	class, method string
	at, nameAt    ast.Span
}

// attributes finds the names of the routes that the attributes of a file make, those without one as
// the framework names them. A class has the routes of the methods that it inherits too, below its own
// prefix, so that those of an abstract class and of what a class extends leave names open.
func (r routeFiles) attributes(f *phpfile.File, to *nameread.Said) {
	eachRoute(f, func(route attributeRoute) {
		if route.name != token.TextNone {
			to.Add(route.name, route.nameAt)
		} else {
			to.Open(naming.Pattern{Begins: route.known})
		}
	})
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if attribute, ok := ast.As[ast.Attribute](n); ok {
			of, _ := f.Names.Lookup(attribute.Name().ID())
			if path, given := attribute.Args().Find(0, paramPath, f.Src); given && isRoute(of.Name) {
				localized(f, path, to)
			}
		}
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		class, named := f.Declared(decl)
		if !named {
			return true
		}
		if decl.Kind != symbols.Class && decl.Kind != symbols.Trait || abstract(decl) {
			for _, member := range decl.Members.All() {
				if m, ok := ast.As[ast.Method](member); ok {
					for _, route := range routesOf(f, m.Attrs()) {
						ends := nameJoint + strings.ToLower(m.Name().Span().Text(f.Src))
						if x, given := route.Args().Find(routeNameAt, paramRouteName, f.Src); given {
							ends = nameread.Written{Computed: true}.Then(nameread.In(f, x)).Ends
						}
						to.Open(naming.Pattern{Ends: ends})
					}
				}
			}
			return true
		}
		own, packaged := r.inherits(f, decl)
		prefix := prefixOf(f, routesOf(f, decl.Attrs))
		if own || packaged {
			to.Open(naming.Pattern{Begins: defaultRouteName(class, token.TextNone, 0)})
		}
		if packaged || own && (prefix.unnamed || prefix.name != token.TextNone) {
			to.Open(naming.Pattern{Begins: prefix.name})
		}
		return true
	})
}

// inherits tells whether a class may have methods of another one of the project or of a package. The
// classes of Symfony itself have no routes to inherit.
func (r routeFiles) inherits(f *phpfile.File, decl symbols.ClassDecl) (own, packaged bool) {
	from := func(name ast.Name) {
		of, ok := f.Names.Lookup(name.ID())
		if !ok || token.HasPrefixFold(of.Name, namespaceSymfony) {
			return
		}
		own = true
		for path := range r.autoload.Candidates(of.Name) {
			packaged = packaged || r.autoload.Vendored(path)
		}
	}
	if !decl.Parent.IsNil() {
		from(decl.Parent)
	}
	for _, member := range decl.Members.All() {
		if use, ok := ast.As[ast.TraitUse](member); ok {
			for _, name := range use.Traits().All() {
				from(name)
			}
		}
	}
	return own, packaged
}

func eachRoute(f *phpfile.File, use func(attributeRoute)) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok && decl.Kind == symbols.Class && !abstract(decl) {
			controllerRoutes(f, class, decl, use)
		}
		return true
	})
}

func abstract(decl symbols.ClassDecl) bool {
	_, _, flags := symbols.Modifiers(decl.Modifiers)
	return flags&symbols.Abstract != 0
}

// controllerPrefix is what the attribute of a class gives the routes of its methods.
type controllerPrefix struct {
	name, path string
	verbs      []string
	// unnamed tells that the prefix of the names is not known.
	unnamed bool
}

func prefixOf(f *phpfile.File, own []ast.Attribute) (prefix controllerPrefix) {
	if len(own) == 0 {
		return prefix
	}
	args := own[0].Args()
	if x, given := args.Find(routeNameAt, paramRouteName, f.Src); given {
		name := nameread.In(f, x)
		prefix.name, prefix.unnamed = name.Begins, name.Computed
	}
	prefix.path = pathOf(f, own[0])
	if x, given := args.Find(routeMethodsAt, paramMethods, f.Src); given {
		prefix.verbs = verbsIn(f, x)
	}
	return prefix
}

func controllerRoutes(f *phpfile.File, class string, decl symbols.ClassDecl, use func(attributeRoute)) {
	own := routesOf(f, decl.Attrs)
	prefix := prefixOf(f, own)
	found, invoked := false, ast.Method{}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok {
			continue
		}
		method := m.Name().Span().Text(f.Src)
		if strings.EqualFold(method, token.TextInvoke) {
			invoked = m
		}
		routes := routesOf(f, m.Attrs())
		found = found || len(routes) > 0
		useRoutes(f, prefix, class, method, routes, use)
	}
	if !found && !invoked.IsNil() {
		useRoutes(f, controllerPrefix{}, class, invoked.Name().Span().Text(f.Src), own, use)
	}
}

// pathOf gives the path of a route, or one that stands for any where it is computed or there is one
// for each language.
func pathOf(f *phpfile.File, route ast.Attribute) string {
	x, given := route.Args().Find(0, paramPath, f.Src)
	if !given {
		return token.TextNone
	}
	if path, ok := f.Text(x); ok {
		return path
	}
	return calling.Any
}

func useRoutes(f *phpfile.File, prefix controllerPrefix, class, method string, routes []ast.Attribute, use func(attributeRoute)) {
	unnamed := 0
	for _, route := range routes {
		r := attributeRoute{class: class, method: method, at: route.Span(), nameAt: route.Span(), verbs: prefix.verbs, path: prefix.path + pathOf(f, route)}
		if x, given := route.Args().Find(routeMethodsAt, paramMethods, f.Src); given {
			r.verbs = append(verbsIn(f, x), prefix.verbs...)
		}
		if x, given := route.Args().Find(routeNameAt, paramRouteName, f.Src); !given {
			r.name = defaultRouteName(class, method, unnamed)
			unnamed++
		} else if name := nameread.In(f, x); name.Computed {
			r.known = name.Begins
		} else {
			r.name, r.nameAt = name.Begins, x.Span()
		}
		if prefix.unnamed {
			r.name, r.known = token.TextNone, token.TextNone
		}
		r.known = prefix.name + r.known
		if r.name != token.TextNone {
			r.name = prefix.name + r.name
		}
		use(r)
	}
}

func routesOf(f *phpfile.File, groups ast.Nodes[ast.AttributeGroup]) (found []ast.Attribute) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			if r, ok := f.Names.Lookup(a.Name().ID()); ok && isRoute(r.Name) {
				found = append(found, a)
			}
		}
	}
	return found
}

// defaultRouteName names a route as AttributeRouteControllerLoader of the framework does. It is
// the same for the routes of a method up to the number of those before it.
func defaultRouteName(class, method string, before int) string {
	name := strings.ToLower(strings.ReplaceAll(class, token.TextNamespaceSeparator, nameJoint) + nameJoint + method)
	if before > 0 {
		name = fmt.Sprintf(numberedRoute, name, before)
	}
	name = kindOfClassPattern.ReplaceAllLiteralString(name, nameJoint)
	if strings.HasSuffix(method, actionSuffix) || strings.HasSuffix(method, oldActionSuffix) {
		name = endingActionPattern.ReplaceAllString(name, keptNumber)
	}
	return strings.ReplaceAll(name, doubleJoint, nameJoint)
}
