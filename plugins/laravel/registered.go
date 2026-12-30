package laravel

import (
	"bytes"
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/token"
)

// registrationKind tells what an application names.
type registrationKind uint8

const (
	// registersComponent is of the class or the template of one component.
	registersComponent registrationKind = iota
	// registersClasses is of a namespace with the classes of components.
	registersClasses
	// registersDirectory is of a directory of templates below those of the application, and
	// registersPath of any other: components both.
	registersDirectory
	registersPath
	// registersTemplates is of a directory with the templates of a package.
	registersTemplates
	// registersLocation is of a directory with templates of the application itself.
	registersLocation
)

const (
	methodComponent            = "component"
	methodComponents           = "components"
	methodComponentNamespace   = "componentNamespace"
	methodAnonymousNamespace   = "anonymousComponentNamespace"
	methodAnonymousPath        = "anonymousComponentPath"
	methodLoadViews            = "loadViewsFrom"
	methodLoadComponents       = "loadViewComponentsAs"
	methodAddNamespace         = "addNamespace"
	methodPrependNamespace     = "prependNamespace"
	methodReplaceNamespace     = "replaceNamespace"
	paramClass                 = "class"
	paramAlias                 = "alias"
	paramPrefix                = "prefix"
	paramComponents            = "components"
	paramNamespace             = "namespace"
	paramDirectory             = "directory"
	paramPath                  = "path"
	paramHints                 = "hints"
	componentSeparator         = "-"
	componentBelow             = ":"
	relativeRoot               = "."
	dottedEnds                 = keySeparator + " "
	loadsViews                 = "loadView"
	componentsInNamespace      = token.TextNamespaceSeparator + componentClasses
	positionPrefixOfComponents = 1
	positionPrefixOfComponent  = 2
)

// registration is a name that an application gives to a component, or that components or templates
// begin with, and what it is of.
type registration struct {
	kind     registrationKind
	name, of string
}

// registered finds what a call names. Paths that are not absolute are those from the root of the
// application, which is not known here.
func (found *Findings) registered(f *phpfile.File, around, class string, own bool, method ast.Expr, args ast.ArgList) {
	r, asked := registrar{found: found, f: f, args: args, member: found.asks}, found.asked
	found.asked = false
	defer func() { found.asked = found.asked || asked }()
	if !strings.HasPrefix(around, ownNamespace) {
		r.located(f.Identifier(method))
	}
	switch {
	case own:
		r.own(method)
	case strings.EqualFold(class, classBladeFacade), strings.EqualFold(class, classBladeCompiler):
		switch {
		case f.Is(method, methodComponent):
			r.component()
		case f.Is(method, methodComponents):
			r.components(0, paramComponents, positionPrefixOfComponents, paramPrefix, true)
		case f.Is(method, methodComponentNamespace):
			r.named(registersClasses, 1, paramPrefix, 0, paramNamespace)
		case f.Is(method, methodAnonymousNamespace):
			r.named(registersDirectory, 1, paramPrefix, 0, paramDirectory)
		case f.Is(method, methodAnonymousPath):
			r.named(registersPath, 1, paramPrefix, 0, paramPath)
		}
	case strings.EqualFold(class, classViewFactory), strings.EqualFold(class, classViewContract), strings.EqualFold(class, classViewFacade):
		if f.Is(method, methodAddNamespace) || f.Is(method, methodPrependNamespace) || f.Is(method, methodReplaceNamespace) {
			r.named(registersTemplates, 0, paramNamespace, 1, paramHints)
		}
	}
}

// own finds what a provider names with a call of one of its own methods.
func (r registrar) own(method ast.Expr) {
	switch {
	case r.f.Is(method, methodLoadViews):
		r.named(registersTemplates, 1, paramNamespace, 0, paramPath)
	case r.f.Is(method, methodLoadComponents):
		r.components(1, paramComponents, 0, paramPrefix, false)
	}
}

func mentionsRegistrations(src []byte) bool {
	return bytes.Contains(src, []byte(loadsViews)) || bytes.Contains(src, []byte(methodAddNamespace)) || bytes.Contains(src, []byte(methodPrependNamespace)) ||
		bytes.Contains(src, []byte(methodReplaceNamespace)) || bytes.Contains(src, []byte(methodAddLocation)) || bytes.Contains(src, []byte(methodPrependLocation)) ||
		bytes.Contains(src, []byte(methodSetFinder)) || bytes.Contains(src, []byte(viewFinder))
}

// registrar reads the arguments of a call that registers something.
type registrar struct {
	found *Findings
	f     *phpfile.File
	args  ast.ArgList
	// member gives what the class around the call has, if that is known.
	member func(consteval.Member) (consteval.Value, bool)
}

// argument gives the value of a parameter, null if nothing is passed for it.
func (r registrar) argument(position int, name string) consteval.Value {
	x, ok := r.args.Find(position, name, r.f.Src)
	if !ok {
		return consteval.Value{}
	}
	return r.value(x)
}

func (r registrar) value(x ast.Expr) consteval.Value {
	in := r.found.evaluator(r.f, r.member)
	return in.Eval(x)
}

// evaluator reads values in a file. Paths that are not absolute are those from the root of the
// application.
func (found *Findings) evaluator(f *phpfile.File, member func(consteval.Member) (consteval.Value, bool)) consteval.Evaluator {
	environment := discovery.Environment{
		Root: relativeRoot, Env: func(string) (string, bool) { return token.TextNone, false }, Version: found.version,
		Host: consteval.Host{Realpath: func(path string) (string, error) { return filepath.Clean(path), nil }},
	}
	options := environment.Options(f.Name)
	options.Member = member
	return consteval.New(f.Src, f.Names, options)
}

func (r registrar) add(kind registrationKind, name, of string) {
	r.found.registrations = append(r.found.registrations, registration{kind, strings.Clone(name), strings.Clone(of)})
}

// named adds the name that a call gives to one thing or to several. Without a name, a directory
// has its own.
func (r registrar) named(kind registrationKind, nameAt int, name string, ofAt int, of string) {
	given, to := r.argument(nameAt, name), r.argument(ofAt, of)
	text, ok := given.Text()
	if kind == registersTemplates && !r.found.asked && (!ok || !to.Known()) {
		r.add(kind, text, token.TextNone)
	}
	if !ok && given.Kind() != consteval.Null {
		return
	}
	add := func(v consteval.Value) {
		if one, isText := v.Text(); isText && kind == registersDirectory && !ok {
			r.add(kind, one, one)
		} else if isText && (ok || kind == registersPath) {
			r.add(kind, text, one)
		}
	}
	add(to)
	for _, item := range to.Items().All() {
		add(item.Value)
	}
}

func (r registrar) component() {
	class, isText := r.argument(0, paramClass).Text()
	alias, prefix := r.argument(1, paramAlias), r.argument(positionPrefixOfComponent, paramPrefix)
	if isText && (alias.Kind() == consteval.Null || alias.Kind() == consteval.String) {
		r.alias(class, alias, prefix)
	}
}

// components adds those of an array with classes, whose keys are the names, or the other way
// around.
func (r registrar) components(at int, name string, prefixAt int, prefix string, classKeys bool) {
	before := r.argument(prefixAt, prefix)
	for _, item := range r.argument(at, name).Items().All() {
		class, alias := item.Value, item.Key
		if item.Key.Kind() != consteval.String {
			alias = consteval.Value{}
		} else if classKeys {
			class, alias = alias, class
		}
		if of, ok := class.Text(); ok {
			r.alias(of, alias, before)
		}
	}
}

// alias does what BladeCompiler::component() does.
func (r registrar) alias(class string, alias, prefix consteval.Value) {
	name, _ := alias.Text()
	before, known := prefix.Text()
	if !known && prefix.Kind() != consteval.Null {
		return
	}
	switch {
	case strings.Contains(name, token.TextNamespaceSeparator):
		class, name = name, class
	case alias.Kind() == consteval.Null:
		name = componentName(class[strings.LastIndex(class, token.TextNamespaceSeparator)+1:], componentBelow)
		if _, below, ok := strings.Cut(class, componentsInNamespace); ok {
			name = componentName(below, componentBelow)
		}
	}
	if before != token.TextNone {
		name = before + componentSeparator + name
	}
	r.add(registersComponent, name, class)
}

// componentName gives the name that the component of a class has, by its name below a namespace.
func componentName(class, separator string) string {
	pieces := strings.Split(class, token.TextNamespaceSeparator)
	for i, piece := range pieces {
		pieces[i] = discovery.Snake(piece, componentSeparator)
	}
	return strings.Join(pieces, separator)
}
