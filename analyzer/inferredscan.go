package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// scan finds the bodies to read and the places in them that write the
// properties and call the methods, and opens the members that code may change or
// call without being seen to.
func (r *classReader) scan(inputs []Input) {
	a := r.a
	for i := range r.members {
		if a.cb.MovedCodeReaches(r.class.Name(), r.members[i].Name()) {
			r.openSite(i)
		}
	}
	decl := r.class.Decl()
	r.scanCode(inputs[0], decl)
	at := 1
	for name := range decl.Traits() {
		trait, _ := a.cb.Class(name)
		r.scanCode(inputs[at], trait.Decl())
		at++
	}
}

func (r *classReader) scanCode(in Input, decl codex.ClassLike) {
	a := r.a
	a.begin(in)
	a.src.In, a.declaring = r.class.Decl().Enclosing(), r.class
	for _, m := range classDeclAt(a.tree, decl.Span()).Members.All() {
		if method, ok := ast.As[ast.Method](m); ok {
			r.scanMethod(in, method)
			continue
		}
		if p, ok := ast.As[ast.Property](m); ok {
			r.defaults(p)
		}
		r.touched, r.refers = nil, true
		codex.WalkOwnCode(m.Node(), r.visit)
		if len(r.touched) > 0 {
			r.openEverything()
		}
	}
}

func (r *classReader) defaults(p ast.Property) {
	for _, item := range p.Items().All() {
		if at := r.propertyNamed(ast.VariableName(r.a.src.Text, item.Var())); at != missing && r.members[r.slots[at].member].File() == r.a.file {
			held := certain(r.a.arena.Null())
			if !item.Default().IsNil() {
				held = r.constant(item.Default())
			}
			r.join(at, r.a.ofAnyObject(held))
		}
	}
}

func (r *classReader) constant(e ast.Expr) valued {
	var held valued
	r.a.outsideBodies(token.TextNone, func(s *scope) { held = r.a.quietly(e, s) })
	return held
}

func (r *classReader) scanMethod(in Input, m ast.Method) {
	a := r.a
	look, ok := r.class.Method(m.Name().Span().Text(a.src.Text))
	if !ok || m.Body().IsNil() || look.Member().File() != a.file || look.Member().Span() != m.Span() {
		return
	}
	number, returns := r.numberOf(look.Member()), false
	if number != missing {
		returns = takesInferred(look) && !r.slots[r.members[number].first].open
	}
	if number != missing && r.members[number].takes {
		for i, p := range m.Params().All() {
			if at := r.members[number].first + firstParamSlot + i; !p.Default().IsNil() && !r.slots[at].open {
				r.join(at, a.ofAnyObject(r.constant(p.Default())))
			}
		}
	}
	r.touched, r.refers = nil, m.ByRef() || refersWithin(m.Body())
	codex.WalkOwnCode(m.Node(), r.visit)
	if number != missing {
		r.members[number].body = len(r.bodies)
	}
	r.bodies = append(r.bodies, classBody{in: in, look: look, member: number, wanted: returns || len(r.touched) > 0, returns: returns, sites: r.touched})
}

// refersWithin tells whether a function in the body returns references.
func refersWithin(body ast.Block) bool {
	found := false
	codex.WalkOwnCode(body.Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure:
			found = found || ast.Narrow[ast.Closure](n).ByRef()
		case ast.KindArrowFunction:
			found = found || ast.Narrow[ast.ArrowFunction](n).ByRef()
		}
		return !found
	})
	return found
}

func (r *classReader) visit(n ast.Node) bool {
	src := r.a.src.Text
	switch n.Kind() {
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		refers := codex.AssignTargets(as.Target(), r.write)
		if as.ByRef() {
			r.lends(as.Target())
			r.lends(as.Value())
		}
		if refers {
			r.lendsParts(as.Value())
		}
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](n)
		if !loop.Key().IsNil() {
			codex.AssignTargets(loop.Key(), r.write)
		}
		refers := codex.AssignTargets(loop.Value(), r.write)
		if loop.ByRef() {
			r.lends(loop.Value())
		}
		if loop.ByRef() || refers {
			r.lendsParts(loop.Subject())
			r.sweeps(loop.Subject(), loop.Span())
		}
	case ast.KindArray:
		r.callable(ast.Narrow[ast.Array](n))
	case ast.KindArrayItem:
		if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
			r.lends(item.Value())
		}
	case ast.KindPostfix:
		r.write(ast.Narrow[ast.Postfix](n).Operand())
	case ast.KindUnary:
		if u := ast.Narrow[ast.Unary](n); u.Op() == token.Increment || u.Op() == token.Decrement {
			r.write(u.Operand())
		}
	case ast.KindUnset:
		for _, v := range ast.Narrow[ast.Unset](n).Vars().All() {
			if v.Kind() == ast.KindArrayDimFetch {
				r.write(v)
			} else {
				r.lends(v)
			}
		}
	case ast.KindReturn:
		if value := ast.Narrow[ast.Return](n).Value(); r.refers && !value.IsNil() {
			r.lends(value)
		}
	case ast.KindYield:
		if value := ast.Narrow[ast.Yield](n).Value(); r.refers && !value.IsNil() {
			r.lends(value)
		}
	case ast.KindArrowFunction:
		if f := ast.Narrow[ast.ArrowFunction](n); f.ByRef() {
			r.lends(f.Body())
		}
	case ast.KindInclude, ast.KindEval:
		r.openEverything()
	case ast.KindClone:
		if !ast.Narrow[ast.Clone](n).Args().IsNil() {
			r.openAll(symbols.Property)
		}
	case ast.KindLiteral:
		if text, ok := ast.StringValue(ast.Narrow[ast.Expr](n), src); ok {
			r.named(text)
		}
	case ast.KindStaticPropertyFetch:
		r.staticFetch(ast.Narrow[ast.StaticPropertyFetch](n))
	case ast.KindCall:
		r.call(ast.Narrow[ast.Call](n))
	case ast.KindMethodCall:
		c := ast.Narrow[ast.MethodCall](n)
		r.calls(c.Name(), c.Args(), n)
	case ast.KindStaticCall:
		r.staticCall(ast.Narrow[ast.StaticCall](n))
	case ast.KindNew:
		r.created(ast.Narrow[ast.New](n))
	}
	return true
}

func (r *classReader) write(target ast.Expr) {
	root := codex.OffsetsRemoved(target)
	if at := r.propertyAt(root); at != missing {
		r.site(r.slots[at].member, target.Span())
		return
	}
	r.unnamed(root)
}

func (r *classReader) site(member int, at ast.Span) {
	r.sites[memberSite{member, r.a.file, at}] = false
	if len(r.touched) == 0 || r.touched[len(r.touched)-1] != member {
		r.touched = append(r.touched, member)
	}
}

func (r *classReader) unnamed(fetch ast.Expr) {
	if _, named := fetchedName(fetch, r.a.src.Text); !named && (fetch.Kind() == ast.KindPropertyFetch || fetch.Kind() == ast.KindStaticPropertyFetch) {
		r.openAll(symbols.Property)
	}
}

// lends gives up a property that something else may write from now on.
func (r *classReader) lends(target ast.Expr) {
	root := codex.OffsetsRemoved(target)
	if at := r.propertyAt(root); at != missing {
		r.opens(at)
		return
	}
	r.unnamed(root)
}

// lendsParts notes that something else may write the items of what a property
// holds from now on. It cannot replace the value itself, which PHP makes an array
// when it was nothing.
func (r *classReader) lendsParts(target ast.Expr) {
	root := codex.OffsetsRemoved(target)
	if at := r.propertyAt(root); at != missing {
		r.join(at, valued{typ: r.a.arena.MixedArray(types.MaybeEmpty)})
		return
	}
	r.unnamed(root)
}

// sweeps notes code that takes a reference to each property of an object.
func (r *classReader) sweeps(object ast.Expr, at ast.Span) {
	if isThis(object, r.a.src.Text) {
		r.openAll(symbols.Property)
		return
	}
	r.site(missing, at)
}

// callable gives up the methods when an array names one that only running the
// code tells.
func (r *classReader) callable(array ast.Array) {
	items := array.Items()
	if items.Len() != codex.CallablePairItems || items.At(0).IsNil() || items.At(1).IsNil() || items.At(1).Value().Kind() == ast.KindLiteral || !r.ownObject(items.At(0).Value()) {
		return
	}
	r.openAll(symbols.Method)
}

func (r *classReader) ownObject(e ast.Expr) bool {
	fetch, ok := ast.As[ast.ClassConstFetch](e)
	if !ok {
		return isThis(e, r.a.src.Text)
	}
	ref, named := codex.ClassOf(fetch.Class(), r.a.src)
	return !named || r.mayBe(ref.Name)
}

// named gives up a method that a string may be the name of.
func (r *classReader) named(text string) {
	if i := strings.LastIndex(text, token.TextDoubleColon); i >= 0 {
		text = text[i+len(token.TextDoubleColon):]
	}
	if m := r.methodCalled(text); m != missing {
		r.openParams(m)
	}
}

func (r *classReader) staticFetch(p ast.StaticPropertyFetch) {
	at := r.propertyAt(p.Expr())
	if at == missing {
		return
	}
	ref, named := codex.ClassOf(p.Class(), r.a.src)
	if !named || ref.Late != types.Exact && !r.a.cb.Final(r.class.Name()) {
		r.opens(at)
	}
}

func (r *classReader) calls(name ast.Expr, args ast.ArgList, call ast.Node) {
	text, named := codex.MemberName(name, r.a.src.Text)
	if !named {
		r.openAll(symbols.Method)
	}
	if !named || r.a.cb.TakesReferences(text) {
		r.passes(args)
	}
	m := r.methodCalled(text)
	switch {
	case !named || m == missing:
	case args.RestPlaceholder():
		r.openParams(m)
	default:
		r.site(m, call.Span())
	}
}

func (r *classReader) staticCall(c ast.StaticCall) {
	ref, named := codex.ClassOf(c.Class(), r.a.src)
	if named && ref.Late == types.Exact {
		if k, ok := r.a.classNamed(ref.Name); ok && !k.Extends(r.class.Name()) {
			if text, ok := codex.MemberName(c.Name(), r.a.src.Text); !ok || r.a.cb.TakesReferences(text) {
				r.passes(c.Args())
			}
			return
		}
	}
	r.calls(c.Name(), c.Args(), c.Node())
}

func (r *classReader) passes(args ast.ArgList) {
	for _, arg := range args.Args().All() {
		r.lends(arg.Value())
	}
}

func (r *classReader) created(n ast.New) {
	ref, named := codex.ClassOf(n.Class(), r.a.src)
	if named {
		if k, ok := r.a.classNamed(ref.Name); ok {
			look, ok := k.Method(token.TextConstructor)
			if !ok || !takesReference(look.Member()) {
				return
			}
		}
	}
	r.passes(codex.ConstructorArgs(n))
}

func (r *classReader) call(c ast.Call) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		r.passes(c.Args())
		return
	}
	fn, _, found := r.a.function(fetch.Name())
	switch {
	case !found:
		r.passes(c.Args())
		return
	case !takesReference(fn):
		return
	}
	for i, arg := range c.Args().Args().All() {
		switch {
		case arg.Unpack() || !arg.Name().IsNil():
			r.lends(arg.Value())
		case !byRefParam(fn, i):
			continue
		case r.a.cb.Builtin(fn.File()):
			r.write(arg.Value())
		default:
			r.lends(arg.Value())
		}
		if walksProperties(fn) {
			r.sweeps(arg.Value(), arg.Span())
		}
	}
}
