package symfony

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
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

// attributeRoutes adds the names of the routes that the attributes of a file make, those without
// one as the framework names them. A prefix that the configuration gives an imported folder is not
// known, nor are the routes of methods that a class inherits.
func attributeRoutes(f *phpfile.File, add naming.Add) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok && decl.Kind == symbols.Class && !abstract(decl) {
			controllerRoutes(f, class, decl, add)
		}
		return true
	})
}

func abstract(decl symbols.ClassDecl) bool {
	_, _, flags := symbols.Modifiers(decl.Modifiers)
	return flags&symbols.Abstract != 0
}

func controllerRoutes(f *phpfile.File, class string, decl symbols.ClassDecl, add naming.Add) {
	own := routesOf(f, decl.Attrs)
	prefix := token.TextNone
	if len(own) > 0 {
		if x, given := own[0].Args().Find(routeNameAt, paramRouteName, f.Src); given {
			known := false
			if prefix, known = f.Text(x); !known {
				return
			}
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
		addRoutes(f, prefix, class, method, routes, add)
	}
	if !found && !invoked.IsNil() {
		addRoutes(f, token.TextNone, class, invoked.Name().Span().Text(f.Src), own, add)
	}
}

func addRoutes(f *phpfile.File, prefix, class, method string, routes []ast.Attribute, add naming.Add) {
	unnamed := 0
	for _, route := range routes {
		x, given := route.Args().Find(routeNameAt, paramRouteName, f.Src)
		if !given {
			add(prefix+defaultRouteName(class, method, unnamed), route.Span())
			unnamed++
		} else if name, ok := f.Text(x); ok {
			add(prefix+name, x.Span())
		}
	}
}

func routesOf(f *phpfile.File, groups ast.Nodes[ast.AttributeGroup]) (found []ast.Attribute) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			if r, ok := f.Names.Lookup(a.Name().ID()); ok && (strings.EqualFold(r.Name, classRoute) || strings.EqualFold(r.Name, classRouteAnnotation)) {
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
