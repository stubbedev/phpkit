package twig

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/yaml"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	packageComponents = "symfony/ux-twig-component"

	classAsComponent         = `Symfony\UX\TwigComponent\Attribute\AsTwigComponent`
	classAsLiveComponent     = `Symfony\UX\LiveComponent\Attribute\AsLiveComponent`
	classExpose              = `Symfony\UX\TwigComponent\Attribute\ExposeInTemplate`
	classAnonymousComponent  = `Symfony\UX\TwigComponent\AnonymousComponent`
	classComponentAttributes = `Symfony\UX\TwigComponent\ComponentAttributes`
	classFromMethod          = `Symfony\UX\TwigComponent\Attribute\FromMethod`
	classComponentRuntime    = `Symfony\UX\TwigComponent\Twig\ComponentRuntime`

	wordComponent = "AsTwigComponent"

	componentsFile   = "config/packages/twig_component.yaml"
	keyComponents    = "twig_component"
	keyAnonymousDir  = "anonymous_template_directory"
	keyDefaults      = "defaults"
	keyTemplateDir   = "template_directory"
	keyNamePrefix    = "name_prefix"
	componentsDir    = "components"
	componentSuffix  = ".html" + syntax.Extension
	componentIndex   = token.TextPathSeparator + "index"
	namePartsBetween = ":"

	templateAt         = 1
	getterAt           = 1
	destructAt         = 2
	paramTemplate      = "template"
	paramMethod        = "method"
	paramExposesPublic = "exposePublicProps"
	paramAttributesVar = "attributesVar"
	paramGetter        = "getter"
	paramDestruct      = "destruct"
	getterCall         = "()"

	functionComponent = "component"
	functionProps     = "props"

	variableAttributes = "attributes"
	variableComputed   = "computed"
	variableOuterScope = "outerScope"
	variableThis       = "this"
)

// component is a class that a tag stands for. Name and templates are none unless the attribute gives them.
type component struct {
	class, name string
	// templates are more than one if a method decides.
	templates []string
	// attributes is the variable that has what is given and is no property.
	attributes string
	// hides tells that public properties are no variables, and elsewhere that the template is computed.
	hides, elsewhere bool
}

// componentDefaults are of the classes below a namespace.
type componentDefaults struct{ namespace, dir, prefix string }

// components are those of an application, and how it names them.
type components struct {
	classes []component
	// anonymous is the directory with the templates that have no class, below that of the templates.
	anonymous string
	// configured tells that the names follow from the namespaces, and else from the class alone.
	configured bool
	defaults   []componentDefaults
}

// readComponents reads how the components are named, for an application that may have some.
func (app *App) readComponents(fsys fs.FS) error {
	src, err := hostfs.ReadString(fsys, filepath.Join(app.autoload.Dir(), filepath.FromSlash(componentsFile)))
	if err != nil && !isAbsent(err) {
		return hostfs.ReadError(componentsFile, err)
	}
	c := &app.components
	c.anonymous = componentsDir
	yaml.Read(src, func(doc yaml.Node) {
		config, _ := doc.Get(keyComponents)
		if dir, ok := config.Get(keyAnonymousDir); ok {
			c.anonymous = strings.Clone(strings.TrimRight(dir.Text, token.TextPathSeparator))
		}
		defaults, configured := config.Get(keyDefaults)
		c.configured = c.configured || configured
		for _, it := range defaults.Items {
			one := componentDefaults{namespace: strings.Clone(it.Key), dir: it.Value.Text}
			if dir, ok := it.Value.Get(keyTemplateDir); ok {
				one.dir = dir.Text
			}
			if prefix, ok := it.Value.Get(keyNamePrefix); ok {
				one.prefix = strings.Clone(prefix.Text)
			}
			if one.dir == token.TextNone {
				one.dir = componentsDir
			}
			one.dir = strings.Clone(strings.TrimRight(one.dir, token.TextPathSeparator))
			c.defaults = append(c.defaults, one)
		}
	})
	app.callables = slices.DeleteFunc(app.callables, func(r registered) bool { return strings.EqualFold(r.callee.Class, classComponentRuntime) })
	app.additions.Components = c.views
	return nil
}

// component reads a class for whether it is one.
func (r scanner) component(class string, decl symbols.ClassDecl) {
	if one, ok := componentOf(r.f, class, decl); ok {
		r.app.components.classes = append(r.app.components.classes, one)
	}
}

// componentAttributes are those that make a class a component, with where they take what differs.
var componentAttributes = [...]struct {
	class                   string
	exposesAt, attributesAt int
}{{classAsComponent, 2, 3}, {classAsLiveComponent, 3, 4}}

func componentOf(f *phpfile.File, class string, decl symbols.ClassDecl) (component, bool) {
	for _, group := range decl.Attrs.All() {
		for _, a := range group.Attrs().All() {
			of, ok := f.Names.Lookup(a.Name().ID())
			if !ok {
				continue
			}
			for _, known := range componentAttributes {
				if strings.EqualFold(of.Name, known.class) {
					one := componentBy(f, class, a.Args(), known.exposesAt, known.attributesAt)
					one.templates, one.elsewhere = templatesOf(f, decl, a.Args())
					return one, true
				}
			}
		}
	}
	return component{}, false
}

func componentBy(f *phpfile.File, class string, args ast.ArgList, exposesAt, attributesAt int) component {
	one := component{class: strings.Clone(class), attributes: variableAttributes}
	if x, given := args.Find(0, paramName, f.Src); given {
		name, _ := f.Literal(x)
		one.name = strings.Clone(name)
	}
	if x, given := args.Find(exposesAt, paramExposesPublic, f.Src); given {
		v, _ := f.Eval(x)
		exposes, known := v.Bool()
		one.hides = known && !exposes
	}
	if x, given := args.Find(attributesAt, paramAttributesVar, f.Src); given {
		if text, known := f.Literal(x); known {
			one.attributes = strings.Clone(text)
		}
	}
	return one
}

// templatesOf gives the templates that the attribute of a component names, or that the method returns that
// it names, and whether they are computed.
func templatesOf(f *phpfile.File, decl symbols.ClassDecl, args ast.ArgList) (templates []string, computed bool) {
	x, given := args.Find(templateAt, paramTemplate, f.Src)
	if !given {
		return nil, false
	}
	if v, known := f.Eval(x); known {
		text, written := v.Text()
		if !written {
			return nil, v.Kind() != consteval.Null
		}
		return []string{strings.Clone(text)}, false
	}
	from, ok := ast.As[ast.New](x)
	if !ok || !strings.EqualFold(f.ClassName(from.Class()), classFromMethod) {
		return nil, true
	}
	named, _ := from.Args().Find(0, paramMethod, f.Src)
	method, _ := f.Literal(named)
	for _, member := range decl.Members.All() {
		if m, ok := ast.As[ast.Method](member); ok && strings.EqualFold(m.Name().Span().Text(f.Src), method) {
			ast.Walk(m.Node(), func(n ast.Node) bool {
				if returned, ok := ast.As[ast.Return](n); ok {
					text, known := f.Literal(returned.Value())
					templates, computed = append(templates, strings.Clone(text)), computed || !known
				}
				return n.Kind() != ast.KindClosure && n.Kind() != ast.KindArrowFunction && n.Kind() != ast.KindClassDecl
			})
		}
	}
	if computed || len(templates) == 0 {
		return nil, true
	}
	return templates, false
}

// named gives a class the name and the template that follow from it if it says none, as
// TwigComponentPass does. It has no name if the application has none for its namespace.
func (c *components) named(one component) component {
	below := componentDefaults{dir: componentsDir}
	at := slices.IndexFunc(c.defaults, func(d componentDefaults) bool { return strings.HasPrefix(one.class, d.namespace) })
	if at >= 0 {
		below = c.defaults[at]
	}
	switch {
	case one.name != token.TextNone:
	case !c.configured:
		one.name = lexer.LastSegment(one.class)
	case at >= 0:
		one.name = strings.ReplaceAll(one.class[len(below.namespace):], token.TextNamespaceSeparator, namePartsBetween)
		if below.prefix != token.TextNone {
			one.name = below.prefix + namePartsBetween + one.name
		}
	}
	if len(one.templates) == 0 && !one.elsewhere {
		name := one.name
		if below.prefix != token.TextNone {
			name = strings.TrimPrefix(name, below.prefix+namePartsBetween)
		}
		one.templates = []string{below.dir + token.TextPathSeparator + strings.ReplaceAll(name, namePartsBetween, token.TextPathSeparator) + componentSuffix}
	}
	return one
}

// classOf gives the class that is the component of a name.
func (c *components) classOf(name string) (component, bool) {
	for _, one := range c.classes {
		if one = c.named(one); one.name == name && name != token.TextNone {
			return one, true
		}
	}
	return component{}, false
}

// views gives those that may be the template of a component, as ComponentTemplateFinder looks for them.
func (c *components) views(name string) []string {
	if name == token.TextNone {
		return nil
	}
	if one, ok := c.classOf(name); ok {
		return one.templates
	}
	path := strings.ReplaceAll(name, namePartsBetween, token.TextPathSeparator)
	base := c.anonymous + token.TextPathSeparator + path
	views := []string{base + componentSuffix, base + componentIndex + componentSuffix}
	if first, below, ok := strings.Cut(path, token.TextPathSeparator); ok {
		base = namespaceMark + first + token.TextPathSeparator + componentsDir + token.TextPathSeparator + below
		views = append(views, base+componentSuffix, base+componentIndex+componentSuffix)
	}
	return views
}

// anonymousOf gives the name of the component without a class that a view is.
func (c *components) anonymousOf(view string) (string, bool) {
	prefix := token.TextNone
	below, ok := strings.CutPrefix(view, c.anonymous+token.TextPathSeparator)
	if namespaced, is := strings.CutPrefix(view, namespaceMark); is {
		if prefix, below, ok = strings.Cut(namespaced, token.TextPathSeparator+componentsDir+token.TextPathSeparator); ok {
			prefix += namePartsBetween
		}
	}
	name, is := strings.CutSuffix(below, componentSuffix)
	if !ok || !is {
		return token.TextNone, false
	}
	name = prefix + strings.ReplaceAll(strings.TrimSuffix(name, componentIndex), token.TextPathSeparator, namePartsBetween)
	_, taken := c.classOf(name)
	return name, !taken
}

// addComponents adds the names of the components to those of the application.
func (app *App) addComponents(fsys fs.FS, named *naming.Names) {
	c := &app.components
	named.Defaults = append(named.Defaults, functionProps)
	named.Takers = append(named.Takers, naming.Taker{Kind: naming.Component, Function: namespaceFunction + functionComponent, Rendering: naming.Rendering{Renders: true, Variables: variablesAt}})
	named.Tags = app.componentTags
	named.Code = append(named.Code, naming.Code{Kind: naming.Component, In: func(_, src string) bool {
		return strings.Contains(src, wordComponent) || strings.Contains(src, wordLive)
	}, Read: func(f *phpfile.File, add naming.Add) {
		ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
			if decl, ok := symbols.ClassDeclOf(n); ok {
				if class, declared := f.Declared(decl); declared {
					if one, ok := componentOf(f, class, decl); ok && c.named(one).name != token.TextNone {
						add(c.named(one).name, decl.Name.Span())
					}
				}
			}
			return true
		})
	}})
	for _, root := range app.roots {
		if root.isOverridden() {
			continue
		}
		dir := c.anonymous
		if root.namespace != token.TextNone {
			dir = componentsDir
		}
		named.Files = append(named.Files, naming.Files{Kind: naming.Component, Templates: true, List: naming.Listing(fsys, filepath.Join(root.dir, filepath.FromSlash(dir)), componentSuffix), Read: func(path string, _ naming.Text, add naming.Add) error {
			if view, ok := root.nameOf(path); ok {
				if name, ok := c.anonymousOf(view); ok {
					add(name, ast.Span{})
				}
			}
			return nil
		}})
	}
}

// componentTags gives the tags of a template that components stand for.
func (app *App) componentTags(src string) []naming.Tag {
	tags := syntax.Components(src, app.additions)
	for i := range tags {
		if one, ok := app.components.classOf(tags[i].At.Text(src)); ok {
			tags[i].Classes = []string{one.class}
		}
	}
	return tags
}

// variablesOf gives those that a template has of the component that it is of, if it is of one.
func (s *speaker) variablesOf(dst *types.Arena, path string, yield func(string, types.Type) bool) {
	c := &s.app.components
	for _, root := range s.app.roots {
		view, in := root.nameOf(path)
		if !in {
			continue
		}
		for _, one := range c.classes {
			if one = c.named(one); !slices.Contains(one.templates, view) {
				continue
			}
			if class, ok := s.cb.Class(one.class); ok {
				_ = s.exposed(dst, class, one, yield) && ofComponent(dst, one.class, one.attributes, yield)
			}
			return
		}
		if _, ok := c.anonymousOf(view); ok {
			ofComponent(dst, classAnonymousComponent, variableAttributes, yield)
			return
		}
	}
}

// ofComponent gives what each template of a component has. What is computed is read as the component is.
func ofComponent(dst *types.Arena, class, attributes string, yield func(string, types.Type) bool) bool {
	return yield(attributes, dst.Named(classComponentAttributes, types.Exact)) && yield(variableOuterScope, contextOf(dst)) && yield(variableThis, dst.Named(class, types.Exact)) && yield(variableComputed, dst.Named(class, types.Exact))
}

// exposed gives the variables that a class has for its template, as ComponentProperties does.
func (s *speaker) exposed(dst *types.Arena, class codex.Class, of component, yield func(string, types.Type) bool) bool {
	for member := range class.Members() {
		m := member.Member()
		isProperty := m.Kind() == symbols.Property && m.Flags()&symbols.Static == 0
		if !isProperty && m.Kind() != symbols.Method {
			continue
		}
		name, value := member.Name(), member
		attribute, exposed := codex.AttributeNamed(m.Attributes(), classExpose)
		if !exposed && (!isProperty || of.hides || member.Visibility() != symbols.Public) {
			continue
		}
		if exposed {
			if !isProperty {
				name = withoutGet(name)
			} else if getter, ok := textArg(attribute, getterAt, paramGetter); ok {
				if value, ok = class.Method(strings.TrimSuffix(getter, getterCall)); !ok {
					continue
				}
			}
			if given, ok := textArg(attribute, 0, paramName); ok {
				name = given
			}
			if destructs, ok := attribute.Arg(destructAt, paramDestruct); ok && destructs.Kind() != types.KindFalse {
				if !destructed(dst, value.Type(dst), yield) {
					return false
				}
				continue
			}
		}
		if !yield(name, value.Type(dst)) {
			return false
		}
	}
	return true
}

// destructed gives the items of an array as variables, but no more than those that it always has.
func destructed(dst *types.Arena, array types.Type, yield func(string, types.Type) bool) bool {
	if array.Kind() != types.KindShape {
		return true
	}
	for item := range array.Elems() {
		name, named := item.Key().StringValue()
		if named && !item.Optional() && !yield(name, item.Value()) {
			return false
		}
	}
	return true
}

func textArg(of codex.Attribute, index int, name string) (string, bool) {
	arg, given := of.Arg(index, name)
	if !given {
		return token.TextNone, false
	}
	return arg.StringValue()
}

// withoutGet gives the variable that a method is exposed as.
func withoutGet(method string) string {
	rest, ok := strings.CutPrefix(method, prefixGet)
	if !ok || rest == token.TextNone {
		return method
	}
	return string(token.LowerASCII(rest[0])) + rest[1:]
}
