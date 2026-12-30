package symfony

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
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
	name, path    string
	verbs         []string
	class, method string
	at, nameAt    ast.Span
}

// attributeRoutes adds the names of the routes that the attributes of a file make, those without
// one as the framework names them. A prefix that the configuration gives an imported folder is not
// known, nor are the routes of methods that a class inherits.
func attributeRoutes(f *phpfile.File, add naming.Add) {
	eachRoute(f, func(r attributeRoute) {
		if r.name != token.TextNone {
			add(r.name, r.nameAt)
		}
	})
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

func controllerRoutes(f *phpfile.File, class string, decl symbols.ClassDecl, use func(attributeRoute)) {
	own := routesOf(f, decl.Attrs)
	var prefix controllerPrefix
	if len(own) > 0 {
		args := own[0].Args()
		if x, given := args.Find(routeNameAt, paramRouteName, f.Src); given {
			name, known := f.Text(x)
			prefix.name, prefix.unnamed = name, !known
		}
		prefix.path = pathOf(f, own[0])
		if x, given := args.Find(routeMethodsAt, paramMethods, f.Src); given {
			prefix.verbs = verbsIn(f, x)
		}
	}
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
		} else if name, ok := f.Text(x); ok {
			r.name, r.nameAt = name, x.Span()
		}
		if prefix.unnamed {
			r.name = token.TextNone
		}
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
