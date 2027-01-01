package laravel

import (
	"bytes"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	classServiceProvider = `Illuminate\Support\ServiceProvider`
	classPackage         = `Spatie\LaravelPackageTools\Package`
	providerExtends      = "Provider extends"
	providersDir         = "Providers"
	packageViews         = "resources/views"
	packageNamePrefix    = "laravel-"
	methodPackageName    = "name"
	methodHasViews       = "hasViews"
	methodHasComponent   = "hasViewComponent"
	methodHasComponents  = "hasViewComponents"
	hasView              = "hasView"
)

// provider is a class that may register something in what it inherits, or by what its own methods
// give.
type provider struct{ class, parent string }

// alone tells whether nothing but its own file says what the provider registers.
func (p provider) alone() bool { return strings.EqualFold(p.parent, classServiceProvider) }

// asks notes that something is registered with what the class around it has.
func (found *findings) asks(consteval.Member) (consteval.Value, bool) {
	found.asked = true
	return consteval.Value{}, false
}

func mentionsProviders(src []byte) bool {
	return bytes.Contains(src, []byte(providerExtends)) || bytes.Contains(src, []byte(hasView))
}

// provider finds a class that an application can have for a provider.
func (found *findings) provider(f *phpfile.File, class string, decl symbols.ClassDecl) {
	if decl.Kind != symbols.Class || decl.Parent.IsNil() || !strings.Contains(f.Src, providerExtends) && !strings.Contains(f.Src, loadsViews) || f.Modified(decl.Modifiers, token.TextAbstract) {
		return
	}
	if parent, ok := f.Names.Lookup(decl.Parent.ID()); ok {
		found.providers = append(found.providers, provider{strings.Clone(class), strings.Clone(parent.Name)})
	}
}

// lineage is a provider with the classes above it, itself first.
type lineage struct {
	found *findings
	of    []declaredProvider
	given map[askedMember]givenMember
}

// askedMember is a method, or the value of a constant or property, of one of the classes of a lineage.
type askedMember struct {
	at int
	id ast.NodeID
}

type givenMember struct {
	value consteval.Value
	known bool
}

// once gives what a member gives, which is found out once. One that asks for itself gives nothing.
func (l *lineage) once(at int, of ast.Node, give func() (consteval.Value, bool)) (consteval.Value, bool) {
	key := askedMember{at, of.ID()}
	given, asked := l.given[key]
	if !asked {
		l.given[key] = givenMember{}
		given.value, given.known = give()
		l.given[key] = given
	}
	return given.value, given.known
}

func (l *lineage) has(class string) bool {
	return slices.ContainsFunc(l.of, func(in declaredProvider) bool { return strings.EqualFold(in.name, class) })
}

type declaredProvider struct {
	f    *phpfile.File
	decl symbols.ClassDecl
	name string
}

// provided adds what providers register with values that their own methods, constants or properties
// give, each as the class that it is.
func (app *App) provided(fsys fs.FS, autoload *composer.Autoload) error {
	files := map[string]*phpfile.File{}
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()
	open := func(class string) (*phpfile.File, error) {
		key := strings.ToLower(class)
		if f, ok := files[key]; ok {
			return f, nil
		}
		f, err := phpfile.OpenClass(fsys, autoload, class)
		if err == nil {
			files[key] = f
		}
		return f, err
	}
	for _, p := range app.providers {
		line := lineage{found: &findings{version: app.version}, given: map[askedMember]givenMember{}}
		for class := p.class; class != token.TextNone && !strings.EqualFold(class, classServiceProvider) && !line.has(class); {
			f, err := open(class)
			if errors.Is(err, fs.ErrNotExist) {
				break
			}
			if err != nil {
				return err
			}
			declared, ok := declarationIn(f, class)
			if !ok {
				break
			}
			line.of = append(line.of, declared)
			parent, _ := f.Names.Lookup(declared.decl.Parent.ID())
			class = parent.Name
		}
		for at := range line.of {
			line.registers(at)
		}
		app.registrations = append(app.registrations, line.found.registrations...)
	}
	return nil
}

func declarationIn(f *phpfile.File, class string) (found declaredProvider, ok bool) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		if decl, is := symbols.ClassDeclOf(n); is {
			if name, named := f.Declared(decl); named && strings.EqualFold(name, class) {
				found, ok = declaredProvider{f, decl, name}, true
			}
		}
		return !ok
	})
	return found, ok
}

// registers reads the methods of one of the classes that run in the provider.
func (l *lineage) registers(at int) {
	in := l.of[at]
	for _, member := range in.decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok || m.Body().IsNil() || l.replaced(at, m.Name().Span().Text(in.f.Src)) {
			continue
		}
		ast.Walk(m.Body().Node(), func(n ast.Node) bool {
			if call, ok := ast.As[ast.MethodCall](n); ok && in.f.IsThis(call.Object()) {
				l.registered(at, call)
			}
			return true
		})
	}
}

// registered adds what a call names, if it takes to know the provider for that.
func (l *lineage) registered(at int, call ast.MethodCall) {
	before, asked := len(l.found.registrations), false
	r := registrar{found: l.found, f: l.of[at].f, args: call.Args(), member: func(m consteval.Member) (consteval.Value, bool) {
		asked = true
		return l.member(at, m)
	}}
	r.own(call.Name())
	if !asked {
		l.found.registrations = l.found.registrations[:before]
	}
}

// replaced tells whether a class further down has a method in place of this one, that does not call
// it.
func (l *lineage) replaced(at int, method string) bool {
	for _, below := range l.of[:at] {
		if m, ok := below.method(method); ok && !callsParent(below.f, m, method) {
			return true
		}
	}
	return false
}

func callsParent(f *phpfile.File, m ast.Method, method string) (calls bool) {
	ast.Walk(m.Node(), func(n ast.Node) bool {
		if call, ok := ast.As[ast.StaticCall](n); ok && f.Is(call.Name(), method) && strings.EqualFold(call.Class().Span().Text(f.Src), token.TextParent) {
			calls = true
		}
		return !calls
	})
	return calls
}

func (d declaredProvider) method(name string) (ast.Method, bool) {
	for _, member := range d.decl.Members.All() {
		if m, ok := ast.As[ast.Method](member); ok && strings.EqualFold(m.Name().Span().Text(d.f.Src), name) {
			return m, true
		}
	}
	return ast.Method{}, false
}

// member gives what the provider has under a name that the code of one of its classes asks for.
func (l *lineage) member(from int, m consteval.Member) (consteval.Value, bool) {
	switch {
	case strings.EqualFold(m.Class, token.TextParent):
		from++
	case !strings.EqualFold(m.Class, token.TextSelf):
		if m.Class != token.TextNone && !token.IsClassFetchWord(m.Class) {
			return consteval.Value{}, false
		}
		from = 0
	}
	for at := from; at < len(l.of); at++ {
		in := l.of[at]
		switch m.Kind {
		case consteval.MemberMethod, consteval.MemberStaticMethod:
			if method, ok := in.method(m.Name); ok {
				return l.once(at, method.Node(), func() (consteval.Value, bool) { return l.returned(at, method) })
			}
		case consteval.MemberConstant:
			if x, ok := in.constant(m.Name); ok {
				return l.once(at, x.Node(), func() (consteval.Value, bool) { return l.eval(at, x) })
			}
		case consteval.MemberProperty, consteval.MemberStaticProperty:
			if x, ok := in.property(m.Name); ok {
				return l.once(at, x.Node(), func() (consteval.Value, bool) {
					if l.writes(m.Name) {
						return consteval.Value{}, false
					}
					return l.eval(at, x)
				})
			}
		}
	}
	return consteval.Value{}, false
}

func (l *lineage) evaluator(at int) consteval.Evaluator {
	in := l.of[at]
	return l.found.evaluator(in.f, func(m consteval.Member) (consteval.Value, bool) { return l.member(at, m) })
}

func (l *lineage) eval(at int, x ast.Expr) (consteval.Value, bool) {
	in := l.evaluator(at)
	v := in.Eval(x)
	return v, v.Known()
}

// returned gives what a method gives that does nothing before it returns but to assign variables.
func (l *lineage) returned(at int, m ast.Method) (consteval.Value, bool) {
	if m.Body().IsNil() {
		return consteval.Value{}, false
	}
	in := l.evaluator(at)
	for _, s := range m.Body().Stmts().All() {
		if ret, ok := ast.As[ast.Return](s); ok {
			if ret.Value().IsNil() {
				return consteval.Value{}, false
			}
			v := in.Eval(ret.Value())
			return v, v.Known()
		}
		if s.Kind() != ast.KindExprStmt {
			return consteval.Value{}, false
		}
		in.Exec(s)
	}
	return consteval.Value{}, false
}

func (d declaredProvider) constant(name string) (ast.Expr, bool) {
	for _, member := range d.decl.Members.All() {
		if of, ok := ast.As[ast.ClassConst](member); ok {
			for _, c := range of.Items().All() {
				if c.Name().Span().Text(d.f.Src) == name {
					return c.Value(), true
				}
			}
		}
	}
	return ast.Expr{}, false
}

func (d declaredProvider) property(name string) (ast.Expr, bool) {
	for _, member := range d.decl.Members.All() {
		if of, ok := ast.As[ast.Property](member); ok {
			for _, p := range of.Items().All() {
				if d.f.Variable(p.Var()) == name && !p.Default().IsNil() {
					return p.Default(), true
				}
			}
		}
	}
	return ast.Expr{}, false
}

// writes tells whether a class of the provider assigns to a property, which then may have another
// value than it is declared with.
func (l *lineage) writes(property string) (writes bool) {
	for _, in := range l.of {
		ast.Walk(in.f.Tree.Program().Node(), func(n ast.Node) bool {
			if assign, ok := ast.As[ast.Assign](n); ok {
				switch to := assign.Target(); to.Kind() {
				case ast.KindPropertyFetch:
					writes = writes || in.f.Is(ast.Narrow[ast.PropertyFetch](to).Name(), property)
				case ast.KindStaticPropertyFetch:
					v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](to).Name())
					writes = writes || ok && in.f.Variable(v) == property
				}
			}
			return !writes
		})
	}
	return writes
}

// packaged finds what a method tells the package that it is given, as those do that use
// spatie/laravel-package-tools.
func (found *findings) packaged(f *phpfile.File, m ast.Method) {
	if !strings.Contains(f.Src, hasView) || m.Body().IsNil() {
		return
	}
	of := token.TextNone
	for variable, class := range paramClasses(f, m.Params()) {
		if strings.EqualFold(class, classPackage) {
			of = variable
		}
	}
	if of == token.TextNone {
		return
	}
	name, views, viewsAs := consteval.UnknownValue(), false, consteval.Value{}
	ast.Walk(m.Body().Node(), func(n ast.Node) bool {
		call, ok := ast.As[ast.MethodCall](n)
		if !ok || !begins(f, call.Object(), of) {
			return true
		}
		r := registrar{found: found, f: f, args: call.Args()}
		switch {
		case f.Is(call.Name(), methodPackageName):
			name = r.argument(0, paramName)
		case f.Is(call.Name(), methodHasViews):
			views, viewsAs = true, r.argument(0, paramNamespace)
		case f.Is(call.Name(), methodHasComponent), f.Is(call.Name(), methodHasComponents):
			for i, arg := range call.Args().Args().All() {
				if i > 0 && !arg.Placeholder() && arg.Name().IsNil() {
					if class, ok := r.value(arg.Value()).Text(); ok {
						r.alias(class, consteval.Value{}, r.argument(0, paramPrefix))
					}
				}
			}
		}
		return true
	})
	as, known := viewsAs.Text()
	if viewsAs.Kind() == consteval.Null {
		as, known = name.Text()
		if _, after, ok := strings.Cut(as, packageNamePrefix); ok {
			as = after
		}
	}
	if !views || !known {
		return
	}
	dir := filepath.Dir(f.Name)
	if filepath.Base(dir) == providersDir {
		dir = filepath.Dir(dir)
	}
	registrar{found: found}.add(registersTemplates, as, filepath.Join(filepath.Dir(dir), filepath.FromSlash(packageViews)))
}

// begins tells whether a chain of calls begins with a variable.
func begins(f *phpfile.File, x ast.Expr, variable string) bool {
	for x.Kind() == ast.KindMethodCall {
		x = ast.Narrow[ast.MethodCall](x).Object()
	}
	v, ok := ast.As[ast.Variable](x)
	return ok && f.Variable(v) == variable
}
