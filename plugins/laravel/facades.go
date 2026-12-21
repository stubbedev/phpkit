package laravel

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	appProperty        = "app"
	appFunction        = "app"
	bindingsProperty   = "bindings"
	singletonsProperty = "singletons"
	containerNeedle    = token.TextObjectOperator + appProperty + token.TextObjectOperator
	helperNeedle       = appFunction + token.TextLeftParen
	bindingsNeedle     = token.TextVariablePrefix + bindingsProperty
	singletonsNeedle   = token.TextVariablePrefix + singletonsProperty
	bindMethod         = "bind"
	bindIfMethod       = "bindIf"
	singletonMethod    = "singleton"
	singletonIfMethod  = "singletonIf"
	scopedMethod       = "scoped"
	scopedIfMethod     = "scopedIf"
	instanceMethod     = "instance"
)

var (
	bindingMethods    = [...]string{bindMethod, bindIfMethod, singletonMethod, singletonIfMethod, scopedMethod, scopedIfMethod, instanceMethod}
	bindingProperties = [...]string{bindingsProperty, singletonsProperty}
	facadeNeedles     = [...]string{facadeAccessor, containerNeedle, helperNeedle, bindingsNeedle, singletonsNeedle}
)

func (app *App) Facades() []string {
	return slices.Sorted(maps.Keys(app.facades))
}

func (app *App) FacadeRoot(facade codex.Class) (string, bool) {
	if root, ok := app.facades[facade.Name()]; ok {
		return root, true
	}
	for ancestor := range facade.Ancestors() {
		if root, ok := app.facades[ancestor.Name()]; ok {
			return root, true
		}
	}
	return token.TextNone, false
}

func mentionsFacades(src []byte) bool {
	return slices.ContainsFunc(facadeNeedles[:], func(needle string) bool { return bytes.Contains(src, []byte(needle)) })
}

func (app *App) binding(f *phpfile.File, call ast.MethodCall) {
	args := call.Args().Args()
	if args.Len() == 0 || !onContainer(f, call.Object()) || !slices.ContainsFunc(bindingMethods[:], func(m string) bool { return f.Is(call.Name(), m) }) {
		return
	}
	abstract, ok := f.Text(args.At(0).Value())
	if !ok {
		return
	}
	concrete := abstract
	if args.Len() > 1 {
		if concrete, ok = concreteOf(f, args.At(1).Value()); !ok {
			return
		}
	}
	app.bound[strings.Clone(abstract)] = strings.Clone(concrete)
}

func onContainer(f *phpfile.File, x ast.Expr) bool {
	if fetch, ok := ast.As[ast.PropertyFetch](x); ok {
		return f.IsThis(fetch.Object()) && f.Is(fetch.Name(), appProperty)
	}
	call, ok := ast.As[ast.Call](x)
	if !ok || call.Args().Args().Len() != 0 {
		return false
	}
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	return ok && f.Function(fetch) == appFunction
}

func concreteOf(f *phpfile.File, x ast.Expr) (string, bool) {
	switch x.Kind() {
	case ast.KindNew:
		class := f.ClassName(ast.Narrow[ast.New](x).Class())
		return class, class != token.TextNone
	case ast.KindArrowFunction:
		fn := ast.Narrow[ast.ArrowFunction](x)
		if class, ok := concreteOf(f, fn.Body()); ok {
			return class, true
		}
		return f.TypeName(fn.ReturnType())
	case ast.KindClosure:
		fn := ast.Narrow[ast.Closure](x)
		if returned, ok := onlyReturn(fn.Body()); ok {
			if class, ok := concreteOf(f, returned); ok {
				return class, true
			}
		}
		return f.TypeName(fn.ReturnType())
	}
	return f.Text(x)
}

func onlyReturn(body ast.Block) (ast.Expr, bool) {
	stmts := body.Stmts()
	if stmts.Len() != 1 {
		return ast.Expr{}, false
	}
	ret, ok := ast.As[ast.Return](stmts.At(0))
	if !ok || ret.Value().IsNil() {
		return ast.Expr{}, false
	}
	return ret.Value(), true
}

func (app *App) containerDecl(f *phpfile.File, class string, decl symbols.ClassDecl) {
	for _, member := range decl.Members.All() {
		switch member.Kind() {
		case ast.KindMethod:
			m := ast.Narrow[ast.Method](member)
			if !strings.EqualFold(m.Name().Span().Text(f.Src), facadeAccessor) {
				continue
			}
			if accessor, ok := accessorOf(f, m); ok {
				app.accessors[strings.Clone(class)] = accessor
			}
		case ast.KindProperty:
			app.boundProperty(f, ast.Narrow[ast.Property](member))
		}
	}
}

func (app *App) boundProperty(f *phpfile.File, p ast.Property) {
	for _, item := range p.Items().All() {
		bindings, ok := ast.As[ast.Array](item.Default())
		if !ok || !slices.Contains(bindingProperties[:], f.Variable(item.Var())) {
			continue
		}
		for _, entry := range bindings.Items().All() {
			abstract, okAbstract := f.Text(entry.Key())
			concrete, okConcrete := f.Text(entry.Value())
			if okAbstract && okConcrete {
				app.bound[strings.Clone(abstract)] = strings.Clone(concrete)
			}
		}
	}
}

func accessorOf(f *phpfile.File, m ast.Method) (string, bool) {
	if m.Body().IsNil() {
		return token.TextNone, false
	}
	for _, s := range m.Body().Stmts().All() {
		if ret, ok := ast.As[ast.Return](s); ok {
			accessor, ok := f.Text(ret.Value())
			return strings.Clone(accessor), ok
		}
	}
	return token.TextNone, false
}

func (app *App) resolveFacades(fsys fs.FS, autoload *composer.Autoload) error {
	read := map[string]bool{}
	for _, m := range app.macros {
		if _, scanned := app.accessors[m.class]; scanned || read[m.class] {
			continue
		}
		read[m.class] = true
		accessor, ok, err := facadeAccessorOf(fsys, autoload, m.class)
		if err != nil {
			return err
		}
		if ok {
			app.accessors[m.class] = accessor
		}
	}
	for facade, accessor := range app.accessors {
		if root, ok := app.root(accessor); ok {
			app.facades[facade] = root
		}
	}
	for i, m := range app.macros {
		if root, ok := app.facades[m.class]; ok {
			app.macros[i].class = root
		}
	}
	return nil
}

func (app *App) root(accessor string) (string, bool) {
	if concrete, ok := app.bound[accessor]; ok {
		return concrete, true
	}
	if aliased := app.bindings[accessor]; len(aliased) > 0 {
		return aliased[0], true
	}
	return accessor, strings.Contains(accessor, token.TextNamespaceSeparator)
}

func facadeAccessorOf(fsys fs.FS, autoload *composer.Autoload, class string) (accessor string, ok bool, err error) {
	f, err := phpfile.OpenClass(fsys, autoload, class)
	if errors.Is(err, fs.ErrNotExist) {
		return token.TextNone, false, nil
	}
	if err != nil {
		return token.TextNone, false, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	m, found := f.Method(facadeAccessor)
	if !found {
		return token.TextNone, false, nil
	}
	accessor, ok = accessorOf(f, m)
	return accessor, ok, nil
}
