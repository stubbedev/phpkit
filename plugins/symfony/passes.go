package symfony

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/internal/nameread"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	classDefinition     = `Symfony\Component\DependencyInjection\Definition`
	getDefinitionMethod = "getDefinition"
	classedServices     = "register autowire"
	serviceClassAt      = 1
)

// builtService is what code registers under all ids of a pattern, or under the one that it begins with if the id is not
// computed. The class is empty where the code does not tell it.
type builtService struct {
	ids      naming.Pattern
	computed bool
	class    string
}

// builds takes the service that a call registers with the builder of the container.
func (found *findings) builds(f *phpfile.File, call ast.MethodCall) {
	args, method := call.Args().Args(), f.Identifier(call.Name())
	defines := strings.EqualFold(method, setDefinitionMethod)
	if args.Len() <= serviceClassAt || !defines && !isOneOf(method, classedServices) || !isContainer(f, call.Object()) {
		return
	}
	id, by := args.At(0).Value(), args.At(serviceClassAt).Value()
	if id.IsNil() || by.IsNil() {
		return
	}
	class, _ := f.Text(by)
	if defines {
		class = definedClass(f, id, by)
	}
	class = strings.Clone(class)
	for _, name := range nameread.All(f, id) {
		if name.Class || name.Pattern == (naming.Pattern{}) {
			continue
		}
		found.built = append(found.built, builtService{
			ids: naming.Pattern{Begins: strings.Clone(name.Begins), Ends: strings.Clone(name.Ends)}, computed: name.Computed, class: class,
		})
	}
}

// names gives a service that code registers its class, unless the configuration has one of that id. It has none where code
// registers several.
func (app *App) names(id, class string) {
	was, coded := app.coded[id]
	if _, known := app.services[id]; known && !coded {
		return
	}
	if coded && !strings.EqualFold(was, class) {
		class = token.TextNone
	}
	app.coded[id], app.services[id] = class, class
}

// definedClass gives the class of a definition: of the one that is made in place, or of all that its variable is set to. One
// that the container has under the same id already is no other.
func definedClass(f *phpfile.File, id, definition ast.Expr) (class string) {
	made := []ast.Expr{definition}
	if v, ok := ast.As[ast.Variable](definition); ok {
		var more bool
		if made, _, more = nameread.Sources(f, v); more {
			return token.TextNone
		}
	}
	for _, x := range made {
		if fetchesDefinition(f, id, x) {
			continue
		}
		of := newDefinition(f, x)
		if of == token.TextNone || class != token.TextNone && !strings.EqualFold(class, of) {
			return token.TextNone
		}
		class = of
	}
	return class
}

func newDefinition(f *phpfile.File, x ast.Expr) string {
	n, ok := ast.As[ast.New](x)
	if !ok || !strings.EqualFold(f.ClassName(n.Class()), classDefinition) || n.Args().Args().Len() == 0 {
		return token.TextNone
	}
	class, _ := f.Text(n.Args().Args().At(0).Value())
	return class
}

func fetchesDefinition(f *phpfile.File, id, x ast.Expr) bool {
	call, ok := ast.As[ast.MethodCall](x)
	if !ok || !f.Is(call.Name(), getDefinitionMethod) || !isContainer(f, call.Object()) || call.Args().Args().Len() == 0 {
		return false
	}
	return call.Args().Args().At(0).Value().Span().Text(f.Src) == id.Span().Text(f.Src)
}

// builtClass gives the class of a service whose id is computed where it is registered: that of the pattern which says the
// most of the id, as long as all code that registers such ids agrees.
func (app *App) builtClass(id string) string {
	class, most := token.TextNone, 0
	for _, built := range app.built {
		says := len(built.ids.Begins) + len(built.ids.Ends)
		switch {
		case says < most || !built.ids.Has(id):
		case says > most:
			class, most = built.class, says
		case !strings.EqualFold(class, built.class):
			class = token.TextNone
		}
	}
	return class
}
