package config

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// bootstrap is what bootstrap/app.php says of the providers and the configuration.
type bootstrap struct {
	app *source
	// with are the lists that it registers itself, and list the file that has the others, if it is
	// listed.
	with            []ast.Expr
	list            string
	listed          bool
	mergesFramework bool
}

func (r *reader) bootstrap() (bootstrap, error) {
	b := bootstrap{mergesFramework: true, list: filepath.Join(r.env.Root, filepath.FromSlash(bootstrapList))}
	src, err := r.code.read(filepath.Join(r.env.Root, filepath.FromSlash(bootstrapApp)))
	if errors.Is(err, fs.ErrNotExist) {
		b.listed = true
		return b, nil
	}
	if err != nil {
		return b, err
	}
	b.app = src
	f := r.enter(src, token.TextNone, token.TextNone, true)
	without := false
	ast.Walk(src.Tree.Program(), func(n ast.Node) bool {
		if call, ok := ast.As[ast.StaticCall](n); ok {
			b.listed = b.listed || src.Is(call.Name(), configureMethod)
		}
		call, ok := ast.As[ast.MethodCall](n)
		if !ok {
			return true
		}
		if src.Is(call.Name(), dontMergeMethod) {
			b.mergesFramework = false
		}
		if src.Is(call.Name(), withProvidersMethod) {
			if x, ok := call.Args().Find(0, providersParam, src.Src); ok {
				b.with = append(b.with, x)
			}
			if x, ok := call.Args().Find(1, withListParam, src.Src); ok {
				with, known := f.in.Eval(x).BoolCast()
				without = without || known && !with
			}
		}
		return true
	})
	b.listed = b.listed && !without
	return b, nil
}

// texts gives the texts in an array, and whether it holds nothing else.
func texts(v consteval.Value) (out []string, all bool) {
	for _, item := range v.Items().All() {
		if text, ok := item.Value.Text(); ok {
			out = append(out, text)
		}
	}
	return out, v.Kind() == consteval.Array && v.Complete() && len(out) == v.Items().Len()
}

// provide registers and boots the providers in the order of Application.
func (r *reader) provide() error {
	configured, err := r.configured()
	if err != nil {
		return err
	}
	discovered, err := r.installed.Providers()
	if err != nil {
		return err
	}
	first, rest := []string(nil), []string(nil)
	for _, class := range configured {
		if strings.HasPrefix(class, illuminate) {
			first = append(first, class)
		} else {
			rest = append(rest, class)
		}
	}
	all := slices.Concat(first, discovered, rest)
	for _, class := range all {
		if err := r.provides(class); err != nil {
			return err
		}
	}
	for _, class := range all {
		r.register(nil, ast.Node{}, class, true, false)
	}
	for len(r.registered) > 0 {
		next := r.registered[0]
		r.registered = r.registered[1:]
		r.boot(next, true, false)
	}
	if r.boots.app != nil {
		f := r.enter(r.boots.app, token.TextNone, token.TextNone, true)
		r.waiting = append(r.waiting, func() { r.stmts(f, r.boots.app.Tree.Program().Stmts(), false) })
	}
	r.booted = true
	for _, run := range r.waiting {
		run()
	}
	return nil
}

// configured gives config('app.providers') as RegisterProviders leaves it.
func (r *reader) configured() ([]string, error) {
	key := split(appProviders)
	v, found := r.get(key)
	classes, all := texts(v)
	if !found || v.Kind() == consteval.Null {
		var err error
		if classes, err = r.installed.DefaultProviders(); err != nil {
			return nil, err
		}
		all = v.Kind() != consteval.Unknown
	}
	if r.cached {
		return classes, nil
	}
	unknown := !all
	add := func(added []string, all bool, at Place) {
		classes, unknown = append(classes, added...), unknown || !all
		made := consteval.UnknownValue()
		if !unknown {
			made = r.classes(classes)
		}
		r.set(key, made)
		r.origins = append(r.origins, origin{key: key, value: consteval.UnknownValue(), at: at})
		if !all {
			r.open = append(r.open, Open{Place: at, Use: analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownClass, Method: registerMethod}})
		}
	}
	if !all {
		at := Place{}
		if places := r.Places(appProviders); len(places) > 0 {
			at = places[0]
		}
		r.open = append(r.open, Open{Place: at, Use: analyzer.Use{Kind: analyzer.UseCall, Why: analyzer.UnknownClass, Method: registerMethod}})
	}
	for _, x := range r.boots.with {
		added, all := texts(r.enter(r.boots.app, token.TextNone, token.TextNone, true).eval(x))
		add(added, all, placeOf(r.boots.app, x.Node()))
	}
	if r.boots.listed && r.exists(r.boots.list) {
		v, s, err := r.value(r.boots.list)
		if err != nil {
			return nil, err
		}
		listed, all := texts(v)
		add(slices.DeleteFunc(listed, func(class string) bool {
			_, ok := r.code.codebase.Class(class)
			return !ok
		}), all, returned(s))
	}
	return classes, nil
}

// registers is of $app->register($provider).
func (r *reader) registers(c call) {
	x, v, ok := c.arg(0, providerParam)
	class, known := v.Text()
	if ok && !known {
		if t := r.inspected(c.frame).TypeOf(x.ID()); !t.IsNil() && t.NumAtoms() == 1 {
			class, known = t.Atom(0).Class(), t.Atom(0).Class() != token.TextNone
		}
	}
	if !known || strings.EqualFold(class, classProvider) {
		r.opens(c.frame, c.node, token.TextNone, analyzer.Use{Class: classProvider, Why: analyzer.UnknownClass, Method: registerMethod})
		return
	}
	r.register(c.frame, c.node, class, c.sure, c.later)
}

func (r *reader) register(f *frame, at ast.Node, class string, sure, later bool) {
	r.did++
	k, ok := r.code.codebase.Class(class)
	if !ok {
		o := Open{Use: analyzer.Use{Class: class, Why: analyzer.UnknownClass, Method: registerMethod}, Later: later}
		if f != nil {
			o.Place = placeOf(f.src, at)
		}
		if !r.seen[o] {
			r.seen[o] = true
			r.open = append(r.open, o)
		}
		return
	}
	if name := strings.ToLower(k.Name()); r.framework(k.Decl().File().Path()) || r.known[name] {
		return
	} else {
		r.known[name] = true
	}
	r.fail(r.provides(class))
	r.providers = append(r.providers, k.Name())
	if !sure || k.Extends(classDeferrable) && f == nil {
		r.lately(func() {
			r.begin(k, false, true)
			r.boot(k, false, true)
		})
		return
	}
	r.begin(k, true, later)
	r.registered = append(r.registered, k)
}

func (r *reader) boot(k codex.Class, sure, later bool) { r.start(k, bootMethod, sure, later) }

func (r *reader) begin(k codex.Class, sure, later bool) { r.start(k, registerMethod, sure, later) }

// start calls a method of a provider as the framework does, which makes the objects that it
// asks for.
func (r *reader) start(k codex.Class, method string, sure, later bool) {
	look, ok := k.Method(method)
	if !ok {
		return
	}
	src, err := r.code.read(k.Decl().File().Path())
	if err != nil {
		r.fail(err)
		return
	}
	f := r.enter(src, k.Name(), k.Name(), later)
	at := src.Tree.Program().Node()
	for i := range look.Member().NumParams() {
		if t := look.Member().Param(i).Native(); !t.IsNil() && t.NumAtoms() == 1 && t.Atom(0).Kind() == types.KindNamed {
			r.construct(f, at, t.Atom(0).Class(), sure)
		}
	}
	r.invoke(call{frame: f, node: at, args: arguments{partly: true}, class: look.Declaring().Name(), name: look.Member().Name(), sure: sure}, look.Declaring().Name(), look.Member(), k.Name())
}

// own calls a method of a provider if it has one that the framework or the tools do not.
func (r *reader) own(c call, method string) {
	k, ok := r.code.codebase.Class(c.object)
	if !ok {
		return
	}
	look, ok := k.Method(method)
	if !ok || r.framework(look.Member().File().Path()) || token.HasPrefixFold(look.Declaring().Name(), toolsNamespace) {
		return
	}
	c.class, c.name, c.args = look.Declaring().Name(), look.Member().Name(), arguments{partly: true}
	r.invoke(c, look.Declaring().Name(), look.Member(), c.object)
}

// inherited is of the methods of the providers that others extend.
func (r *reader) inherited(c call) {
	registering, booting := strings.EqualFold(c.name, registerMethod), strings.EqualFold(c.name, bootMethod)
	switch {
	case strings.EqualFold(c.class, classRoutes) && registering:
		later := c
		frame := *c.frame
		frame.later = true
		later.frame, later.sure = &frame, false
		r.lately(func() { r.own(later, mapMethod) })
	case strings.EqualFold(c.class, classAggregate) && registering:
		r.aggregate(c)
	case strings.EqualFold(c.class, toolsProvider) && registering:
		r.registersPackage(c)
	case strings.EqualFold(c.class, toolsProvider) && booting:
		r.own(c, bootingHook)
		r.own(c, bootedHook)
	}
}

func (r *reader) aggregate(c call) {
	v, _ := r.member(c.frame, consteval.Member{Kind: consteval.MemberProperty, Name: providersProp})
	classes, all := texts(v)
	if !all {
		r.opens(c.frame, c.node, token.TextNone, analyzer.Use{Class: c.object, Why: analyzer.UnknownClass, Method: registerMethod})
	}
	for _, class := range classes {
		r.register(c.frame, c.node, class, c.sure, c.later)
	}
}

// withProviders evaluates the list of providers of a configuration file that is made with
// ServiceProvider::defaultProviders().
func (r *reader) withProviders(s *source, v consteval.Value) consteval.Value {
	if made, found := v.Lookup(providersProp); !found || made.Kind() != consteval.Unknown {
		return v
	}
	array, ok := ast.As[ast.Array](s.Tree.Node(returned(s).node))
	if !ok {
		return v
	}
	x, ok := s.Item(array, providersProp)
	if !ok {
		return v
	}
	list := r.providerList(r.enter(s, token.TextNone, token.TextNone, false), x)
	if list.Kind() == consteval.Unknown {
		return v
	}
	return r.with(v, []string{providersProp}, list)
}

func (r *reader) providerList(f *frame, x ast.Expr) consteval.Value {
	if call, ok := ast.As[ast.StaticCall](x); ok && f.src.ClassName(call.Class()) == classProvider && f.src.Is(call.Name(), defaultProviders) {
		classes, err := r.installed.DefaultProviders()
		if err != nil {
			r.fail(err)
			return consteval.UnknownValue()
		}
		return r.classes(classes)
	}
	call, ok := ast.As[ast.MethodCall](x)
	if !ok {
		return consteval.UnknownValue()
	}
	on := r.providerList(f, call.Object())
	switch {
	case f.src.Is(call.Name(), toArrayMethod):
		return on
	case f.src.Is(call.Name(), listMergeMethod):
		if added, ok := call.Args().Find(0, providersParam, f.src.Src); ok {
			return r.merged(on, f.eval(added))
		}
	}
	return consteval.UnknownValue()
}

func (r *reader) classes(names []string) consteval.Value {
	b := consteval.NewArrayBuilder(len(names), r.rule)
	for _, name := range names {
		b.Push(consteval.StringValue(name))
	}
	return b.Value()
}
