package config

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// call is one call that a body makes.
type call struct {
	*frame
	node ast.Node
	list ast.ArgList
	args arguments
	// class is the one that the method is called on, and none for a function.
	class, name string
	sure        bool
}

// arg gives an argument by its place or its name.
func (c call) arg(at int, name string) (ast.Expr, consteval.Value, bool) {
	x, ok := c.list.Find(at, name, c.src.Src)
	if !ok {
		return ast.Expr{}, consteval.UnknownValue(), false
	}
	return x, c.eval(x), true
}

func (c call) use() analyzer.Use { return analyzer.Use{Class: c.class, Name: c.name} }

func (r *reader) call(f *frame, n ast.Node, sure bool) {
	c := call{frame: f, node: n, list: ast.ArgsOf(n), sure: sure}
	c.args = f.arguments(c.list)
	r.handed(c)
	if r.onItself(c) {
		return
	}
	uses := r.called(f, n)
	if len(uses) == 0 && r.inTrait(f) {
		r.opens(f, n, token.TextNone, analyzer.Use{Class: f.self, Why: analyzer.UnknownBody})
	}
	c.sure = sure && len(uses) == 1
	for _, use := range uses {
		if use.Closure != 0 {
			continue
		}
		if !use.Known() {
			r.opens(f, n, token.TextNone, use)
			continue
		}
		to, ok := use.Declared(r.code.codebase)
		if !ok {
			r.opens(f, n, token.TextNone, use)
			continue
		}
		c.class, c.name = use.Class, to.Member.Name()
		r.invoke(c, declaring(to), to.Member, use.Class)
	}
}

func (r *reader) called(f *frame, n ast.Node) []analyzer.Use {
	return slices.DeleteFunc(r.inspected(f).Uses(n.ID()), func(u analyzer.Use) bool { return u.Kind != analyzer.UseCall })
}

// named runs a callable that a call is given, by itself or by PHP, for the name of what it
// calls.
func (r *reader) named(c call, use analyzer.Use) {
	if use.Closure != 0 || !use.Known() {
		return
	}
	to, ok := use.Declared(r.code.codebase)
	if !ok {
		return
	}
	later := *c.frame
	later.later = true
	given := call{frame: &later, node: c.node, args: arguments{partly: true}, class: use.Class, name: to.Member.Name()}
	r.lately(func() { r.invoke(given, declaring(to), to.Member, use.Class) })
}

// inTrait tells whether the code is of a trait, of which the analyzer sees only what a class
// that it analyses uses.
func (r *reader) inTrait(f *frame) bool {
	k, ok := r.code.codebase.Class(f.self)
	return ok && k.Decl().Kind() == symbols.Trait
}

// onItself follows a call of a method of $this, self, static or parent in the class that the
// object is of.
func (r *reader) onItself(c call) bool {
	var class string
	var name ast.Expr
	switch c.node.Kind() {
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](c.node)
		if !c.src.IsThis(m.Object()) {
			return false
		}
		class, name = c.object, m.Name()
	case ast.KindStaticCall:
		m := ast.Narrow[ast.StaticCall](c.node)
		name = m.Name()
		switch word := m.Class().Span().Text(c.src.Src); {
		case strings.EqualFold(word, token.TextStatic):
			class = c.object
		case strings.EqualFold(word, token.TextSelf):
			class = c.self
		case strings.EqualFold(word, token.TextParent):
			k, _ := r.code.codebase.Class(c.self)
			class = k.Decl().Parent()
		default:
			return false
		}
	default:
		return false
	}
	k, ok := r.code.codebase.Class(class)
	method := c.src.Identifier(name)
	if !ok || method == token.TextNone {
		return false
	}
	look, ok := k.Method(method)
	if !ok || c.bound && !slices.ContainsFunc(r.called(c.frame, c.node), func(u analyzer.Use) bool { return k.Extends(u.Class) }) {
		return false
	}
	c.class, c.name = look.Declaring().Name(), look.Member().Name()
	r.invoke(c, look.Declaring().Name(), look.Member(), c.object)
	return true
}

// declaring gives the class that declares what is used, and none for a function.
func declaring(to analyzer.Declared) string {
	if to.Class == (codex.ClassLike{}) {
		return token.TextNone
	}
	return to.Class.Name()
}

// selfOf gives the class that self is in a method that a class or one of its traits declares.
func (r *reader) selfOf(k codex.Class, declaring codex.ClassLike) string {
	if declaring.Kind() != symbols.Trait {
		return declaring.Name()
	}
	for {
		if r.usesTrait(k.Decl(), declaring.Name()) {
			return k.Name()
		}
		above, ok := r.code.codebase.Class(k.Decl().Parent())
		if !ok {
			return declaring.Name()
		}
		k = above
	}
}

func (r *reader) usesTrait(k codex.ClassLike, trait string) bool {
	for name := range k.Traits() {
		if strings.EqualFold(name, trait) {
			return true
		}
		if used, ok := r.code.codebase.Class(name); ok && r.usesTrait(used.Decl(), trait) {
			return true
		}
	}
	return false
}

// invoke runs a function, or a method that the class self declares.
func (r *reader) invoke(c call, self string, m codex.Member, object string) {
	if k, ok := r.code.codebase.Class(self); ok && k.Decl().Kind() == symbols.Trait {
		if of, ok := r.code.codebase.Class(object); ok {
			self = r.selfOf(of, k.Decl())
		}
	}
	path := m.File().Path()
	switch {
	case r.framework(path), token.HasPrefixFold(self, toolsNamespace):
		r.shipped(c)
	case r.code.codebase.Builtin(m.File()), !r.knowsConfig(path):
	default:
		r.run(c.frame, c.node, m, self, object, c.args, c.sure)
	}
}

// handed goes through the callables that a call is given and that name a method or function.
func (r *reader) handed(c call) {
	found := r.inspected(c.frame)
	for _, use := range found.Uses(c.node.ID()) {
		switch {
		case use.Kind != analyzer.UseImplicitCall:
		case use.Why == analyzer.UnknownCallable:
			r.opens(c.frame, c.node, token.TextNone, use)
		default:
			r.named(c, use)
		}
	}
	for _, arg := range c.list.Args().All() {
		for _, use := range found.Uses(arg.Value().ID()) {
			if use.Kind == analyzer.UseCallable {
				r.named(c, use)
			}
		}
	}
}

func (r *reader) isConfig(f *frame, x ast.Expr) bool {
	return r.isObject(r.inspected(f).TypeOf(x.ID()), configClasses)
}

func (r *reader) isObject(t types.Type, of []string) bool {
	if t.IsNil() || t.NumAtoms() != 1 {
		return false
	}
	atom := t.Atom(0)
	return atom.Kind() == types.KindNamed && isClass(atom.Class(), of)
}

// shipped does what a method or function of the framework, or of the package tools, does to the
// configuration.
func (r *reader) shipped(c call) {
	switch {
	case isClass(c.class, configClasses):
		r.onConfig(c)
	case c.class == token.TextNone && c.name == configHelper:
		r.helper(c)
	case isClass(c.class, applicationClasses) && strings.EqualFold(c.name, registerMethod):
		r.registers(c)
	case isClass(c.class, []string{classProvider}) && strings.EqualFold(c.name, mergeMethod):
		r.merges(c, (*state).merged)
	case isClass(c.class, []string{classProvider}) && strings.EqualFold(c.name, replaceMethod):
		r.merges(c, (*state).replaced)
	case strings.EqualFold(c.class, toolsPackage):
		r.describes(c)
	case c.object != token.TextNone && isClass(c.class, []string{classAggregate, classRoutes, toolsProvider}):
		r.inherited(c)
	default:
		r.sets(c)
		r.makes(c)
		r.loads(c)
	}
}

func (r *reader) onConfig(c call) {
	switch {
	case strings.EqualFold(c.name, setMethod), strings.EqualFold(c.name, offsetSet):
		key, keys, ok := c.arg(dimKey, keyParam)
		if !ok {
			r.opens(c.frame, c.node, token.TextNone, c.use())
			return
		}
		if keys.Kind() == consteval.Array || key.Kind() == ast.KindArray {
			r.writeAll(c.frame, key, keys, c.use(), c.sure)
			return
		}
		value, v, given := c.arg(valueAt, valueParam)
		if !given {
			value, v = key, consteval.Value{}
		}
		if keys.Kind() == consteval.Unknown && !given {
			r.opens(c.frame, c.node, token.TextNone, c.use())
			return
		}
		r.setKey(c.frame, key, value, v, c.sure)
	case strings.EqualFold(c.name, pushMethod), strings.EqualFold(c.name, prependMethod):
		key, _, _ := c.arg(dimKey, keyParam)
		value, v, ok := c.arg(valueAt, valueParam)
		if !ok {
			r.opens(c.frame, c.node, token.TextNone, c.use())
			return
		}
		text, ok := c.eval(key).StringCast()
		if !ok {
			r.opens(c.frame, c.node, c.prefix(key), c.use())
			return
		}
		r.write(split(text), r.pushed(text, v, strings.EqualFold(c.name, prependMethod)), placeOf(c.src, value.Node()), c.sure)
	}
}

func (r *reader) pushed(key string, v consteval.Value, first bool) consteval.Value {
	list, found := r.get(split(key))
	if !found && list.Kind() != consteval.Unknown {
		list = r.empty()
	}
	if list.Kind() != consteval.Array || !list.Complete() {
		return consteval.UnknownValue()
	}
	b := consteval.NewArrayBuilderFrom(list, r.rule)
	if first {
		b = consteval.NewArrayBuilder(list.Items().Len()+1, r.rule)
		b.Push(v)
		b.Merge(list)
		return b.Value()
	}
	b.Push(v)
	return b.Value()
}

func (r *reader) setKey(f *frame, key, value ast.Expr, v consteval.Value, sure bool) {
	text, ok := f.eval(key).StringCast()
	if !ok {
		r.opens(f, key.Node(), f.prefix(key), analyzer.Use{Class: classRepository, Name: setMethod})
		return
	}
	r.write(split(text), v, placeOf(f.src, value.Node()), sure)
}

// helper is of config(), which sets what an array has and only reads otherwise.
func (r *reader) helper(c call) {
	x, v, ok := c.arg(dimKey, keyParam)
	switch {
	case !ok && !c.args.partly:
	case v.Kind() == consteval.Array:
		r.writeAll(c.frame, x, v, c.use(), c.sure)
	case v.Kind() == consteval.Unknown && (!ok || r.mayBeArray(c.frame, x)):
		r.opens(c.frame, c.node, token.TextNone, c.use())
	}
}

var notArrays = []types.Kind{types.KindString, types.KindStringLit, types.KindClassString, types.KindClassStringLit, types.KindNull}

func (r *reader) mayBeArray(f *frame, x ast.Expr) bool {
	t := r.inspected(f).TypeOf(x.ID())
	if t.IsNil() {
		return true
	}
	for atom := range t.Atoms() {
		if !slices.Contains(notArrays, atom.Kind()) {
			return true
		}
	}
	return false
}

func (r *reader) merges(c call, by combine) {
	if r.cached {
		return
	}
	x, path, _ := c.arg(dimKey, pathParam)
	key, _, ok := c.arg(valueAt, keyParam)
	if !ok {
		r.opens(c.frame, c.node, token.TextNone, c.use())
		return
	}
	text, ok := c.eval(key).StringCast()
	if !ok {
		r.opens(c.frame, c.node, c.prefix(key), c.use())
		return
	}
	file, ok := path.Text()
	if !ok || !r.exists(r.absolute(file)) {
		r.write(split(text), consteval.UnknownValue(), placeOf(c.src, x.Node()), c.sure)
		return
	}
	r.merge(r.absolute(file), split(text), by, c.sure)
}

func (r *reader) merge(file string, key []string, by combine, sure bool) {
	r.did++
	v, s, err := r.value(file)
	if err != nil {
		r.fail(err)
		return
	}
	if sure {
		r.add(key, v, by)
	} else {
		r.mayAdd(key, v, by)
	}
	r.origins = append(r.origins, origin{key: key, value: v, at: returned(s)})
}

func (r *reader) absolute(path string) string {
	if !filepath.IsAbs(path) {
		return filepath.Join(r.env.Root, path)
	}
	return filepath.Clean(path)
}

func (r *reader) sets(c call) {
	for _, w := range writers {
		if !strings.EqualFold(c.name, w.method) || !isClass(c.class, w.classes) {
			continue
		}
		x, v, ok := c.arg(dimKey, w.param)
		if !ok {
			x = ast.Expr{}
		}
		at := c.node
		if !x.IsNil() {
			at = x.Node()
		}
		for _, key := range w.keys {
			r.write(split(key), v, placeOf(c.src, at), c.sure && !w.one)
		}
		return
	}
}

// makes runs the constructor of a class that the container is asked for.
func (r *reader) makes(c call) {
	if !slices.ContainsFunc(makers, func(m string) bool { return strings.EqualFold(m, c.name) }) || len(c.args.values) == 0 {
		return
	}
	if class, ok := c.args.values[0].Text(); ok {
		r.construct(c.frame, c.node, class, c.sure)
	}
}

func (r *reader) construct(f *frame, at ast.Node, class string, sure bool) {
	k, ok := r.code.codebase.Class(class)
	if !ok {
		return
	}
	look, ok := k.Method(token.TextConstructor)
	if !ok {
		return
	}
	c := call{frame: f, node: at, args: arguments{partly: true}, class: look.Declaring().Name(), name: token.TextConstructor, sure: sure}
	if path := look.Member().File().Path(); r.framework(path) {
		return
	}
	r.invoke(c, look.Declaring().Name(), look.Member(), k.Name())
}

// loads runs the files that a method of the framework is given the paths of.
func (r *reader) loads(c call) {
	values := slices.Clone(c.args.values)
	for _, arg := range c.list.Args().All() {
		if !arg.Name().IsNil() {
			values = append(values, c.args.named[arg.Name().Span().Text(c.src.Src)])
		}
	}
	for _, v := range values {
		path, ok := v.Text()
		if !ok || filepath.Ext(path) != phpExtension {
			continue
		}
		later := *c.frame
		later.later = true
		r.lately(func() { r.file(&later, r.absolute(path), false) })
	}
}
