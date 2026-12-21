package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const functionGetObjectVars = "get_object_vars"

var propertyUseCodes = codes(UnreadProperty, UnwrittenProperty)

type usedProperty struct {
	name     string
	at       ast.Span
	array    bool
	promoted bool
	readable bool
	writable bool
	read     bool
	written  bool
}

type ownHook struct {
	property string
	set      bool
}

type propertyUses struct {
	a          *Analyzer
	class      codex.Class
	properties []usedProperty
	written    []ast.NodeID
	hook       ownHook
	untracked  bool
}

func (a *Analyzer) unreadProperties(k codex.Class, decl symbols.ClassDecl) {
	if !a.reports(propertyUseCodes) || k.Decl().Kind() != symbols.Class {
		return
	}
	uses := propertyUses{a: a, class: k}
	shapes := propertyShapes(decl.Members, a.src.Text)
	for m := range k.Decl().Members() {
		if m.Kind() != symbols.Property || m.Origin() != codex.Declared || m.Visibility() != symbols.Private {
			continue
		}
		look, ok := k.Property(m.Name())
		if !ok || look.Member() != m {
			continue
		}
		shape := shapes[m.Name()]
		readable, writable := shape.access(a.src.Text, m.Name(), m.Flags()&symbols.Static != 0)
		array := a.allOf(a.expand(look.Type(a.arena)), func(atom types.Type) bool { return isArray(atom) || isNull(atom) })
		promoted := m.Flags()&symbols.Promoted != 0
		uses.properties = append(uses.properties, usedProperty{
			name: m.Name(), at: memberHead(m), array: array, promoted: promoted, readable: readable, writable: writable,
			read: !readable, written: !writable || shape.defaulted || promoted,
		})
	}
	if !uses.open() {
		return
	}
	for _, m := range decl.Members.All() {
		if m.Kind() == ast.KindTraitUse {
			if !a.traitsFollowed(k) {
				return
			}
			continue
		}
		uses.member(m)
	}
	for name := range k.Decl().Traits() {
		uses.trait(name)
	}
	if uses.untracked {
		return
	}
	for _, p := range uses.properties {
		if code, ok := p.unused(); ok {
			a.report(member(code, p.at, k.Name(), p.name))
		}
	}
}

func (p usedProperty) unused() (Code, bool) {
	switch {
	case !p.read:
		return UnreadProperty, true
	case !p.written:
		return UnwrittenProperty, true
	}
	return 0, false
}

type propertyShape struct {
	defaulted bool
	hooks     ast.Nodes[ast.PropertyHook]
}

func propertyShapes(members ast.Nodes[ast.Member], src string) map[string]propertyShape {
	shapes := map[string]propertyShape{}
	for _, m := range members.All() {
		switch m.Kind() {
		case ast.KindProperty:
			p := ast.Narrow[ast.Property](m)
			for _, item := range p.Items().All() {
				shapes[ast.VariableName(src, item.Var())] = propertyShape{defaulted: !item.Default().IsNil(), hooks: p.Hooks()}
			}
		case ast.KindMethod:
			method := ast.Narrow[ast.Method](m)
			if !strings.EqualFold(method.Name().Span().Text(src), token.TextConstructor) {
				continue
			}
			for _, p := range method.Params().All() {
				shapes[ast.VariableName(src, p.Var())] = propertyShape{hooks: p.Hooks()}
			}
		}
	}
	return shapes
}

func (s propertyShape) access(src, name string, static bool) (readable, writable bool) {
	if static || s.hooks.Len() == 0 || s.backed(src, name) {
		return true, true
	}
	for _, h := range s.hooks.All() {
		switch strings.ToLower(h.Name().Span().Text(src)) {
		case token.TextHookGet:
			readable = true
		case token.TextHookSet:
			writable = true
		}
	}
	return readable, writable
}

func (s propertyShape) backed(src, name string) bool {
	for _, h := range s.hooks.All() {
		body := h.Body()
		if body.IsNil() {
			continue
		}
		if body.Kind() != ast.KindBlock && strings.EqualFold(h.Name().Span().Text(src), token.TextHookSet) {
			return true
		}
		fetched := false
		ast.Walk(body, func(n ast.Node) bool {
			if f, ok := ast.As[ast.PropertyFetch](n); ok && codex.IsThis(f.Object(), src) {
				fetchedName, named := memberName(f.Name(), src)
				fetched = fetched || named && fetchedName == name
			}
			return !fetched
		})
		if fetched {
			return true
		}
	}
	return false
}

func (u *propertyUses) open() bool {
	return !u.untracked && slices.ContainsFunc(u.properties, func(p usedProperty) bool { return !p.read || !p.written })
}

func (u *propertyUses) trait(name string) {
	trait, ok := u.a.cb.Class(name)
	if !ok || !u.open() {
		return
	}
	defer u.a.enterFile(trait.Decl().File())()
	decl := classDeclAt(u.a.tree, trait.Decl().Span())
	for _, m := range decl.Members.All() {
		u.member(m)
	}
}

func (u *propertyUses) src() string { return u.a.src.Text }

func (u *propertyUses) member(m ast.Member) {
	if !u.open() {
		return
	}
	if method, ok := ast.As[ast.Method](m); ok && strings.EqualFold(method.Name().Span().Text(u.src()), token.TextConstructor) {
		ast.Walk(method.Body(), func(n ast.Node) bool {
			if n.Kind() == ast.KindVariable && !u.isWritten(n) {
				name := ast.VariableName(u.src(), ast.Narrow[ast.Variable](n))
				u.mark(func(p *usedProperty) bool { return p.promoted && p.name == name }, func(p *usedProperty) { p.read = true })
			}
			return u.enter(n)
		})
		for _, p := range method.Params().All() {
			u.hooks(ast.VariableName(u.src(), p.Var()), p.Hooks())
		}
		return
	}
	ast.Walk(m, u.enter)
}

func (u *propertyUses) mark(which func(*usedProperty) bool, use func(*usedProperty)) {
	for i := range u.properties {
		if which(&u.properties[i]) {
			use(&u.properties[i])
		}
	}
}

func (u *propertyUses) isWritten(n ast.Node) bool { return slices.Contains(u.written, n.ID()) }

func (u *propertyUses) enter(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		if as.Op() == token.Equals && !as.ByRef() {
			u.plainWrite(as.Target())
		}
		u.stores(as.Target())
		if as.ByRef() {
			u.stores(as.Value())
		}
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](n)
		u.plainWrite(loop.Key())
		if !loop.ByRef() {
			u.plainWrite(loop.Value())
		}
		u.stores(loop.Key())
		u.stores(loop.Value())
		if loop.ByRef() {
			u.stores(loop.Subject())
		}
	case ast.KindPostfix:
		u.stores(ast.Narrow[ast.Postfix](n).Operand())
	case ast.KindUnary:
		if op := ast.Narrow[ast.Unary](n); op.Op() == token.Increment || op.Op() == token.Decrement {
			u.stores(op.Operand())
		}
	case ast.KindArrayItem:
		if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
			u.stores(item.Value())
		}
	case ast.KindCall:
		u.call(ast.Narrow[ast.Call](n))
	case ast.KindMethodCall:
		u.passed(ast.Narrow[ast.MethodCall](n).Args(), nil)
	case ast.KindStaticCall:
		u.passed(ast.Narrow[ast.StaticCall](n).Args(), nil)
	case ast.KindNew:
		u.passed(ast.Narrow[ast.New](n).Args(), nil)
	case ast.KindPropertyFetch:
		f := ast.Narrow[ast.PropertyFetch](n)
		name, ok := memberName(f.Name(), u.src())
		u.fetched(n, name, ok, codex.IsThis(f.Object(), u.src()))
	case ast.KindStaticPropertyFetch:
		v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](n).Name())
		name := token.TextNone
		if ok {
			name = ast.VariableName(u.src(), v)
		}
		u.fetched(n, name, ok, false)
	case ast.KindProperty:
		p := ast.Narrow[ast.Property](n)
		for _, item := range p.Items().All() {
			u.hooks(ast.VariableName(u.src(), item.Var()), p.Hooks())
		}
		return false
	case ast.KindParam:
		p := ast.Narrow[ast.Param](n)
		u.hooks(ast.VariableName(u.src(), p.Var()), p.Hooks())
		return false
	}
	return u.open()
}

func (u *propertyUses) hooks(property string, hooks ast.Nodes[ast.PropertyHook]) {
	outer := u.hook
	defer func() { u.hook = outer }()
	for _, h := range hooks.All() {
		u.hook = ownHook{property: property, set: strings.EqualFold(h.Name().Span().Text(u.src()), token.TextHookSet)}
		ast.Walk(h.Body(), u.enter)
	}
}

func (u *propertyUses) call(c ast.Call) {
	callee := lexer.TrimLeadingSeparator(c.Callee().Span().Text(u.src()))
	if strings.EqualFold(callee, functionGetObjectVars) || strings.EqualFold(callee, functionArrayWalk) {
		u.untracked = true
		return
	}
	name, ok := ast.As[ast.Name](c.Callee())
	if !ok {
		u.passed(c.Args(), nil)
		return
	}
	fn, _, found := u.a.function(name)
	if !found {
		u.passed(c.Args(), nil)
		return
	}
	u.passed(c.Args(), &fn)
}

func (u *propertyUses) passed(args ast.ArgList, fn *codex.Member) {
	for i, arg := range args.Args().All() {
		if fn == nil || arg.Unpack() || !arg.Name().IsNil() || byRefParam(*fn, i) {
			u.stores(arg.Value())
		}
	}
}

func byRefParam(fn codex.Member, i int) bool {
	n := fn.NumParams()
	if n == 0 {
		return false
	}
	if i >= n {
		last := fn.Param(n - 1)
		return last.Flags()&symbols.Variadic != 0 && last.Flags()&symbols.ByRef != 0
	}
	return fn.Param(i).Flags()&symbols.ByRef != 0
}

func (u *propertyUses) fetched(n ast.Node, name string, named, onThis bool) {
	if !named {
		u.untracked = true
		return
	}
	if u.isWritten(n) || onThis && u.hook.property == name {
		return
	}
	u.mark(func(p *usedProperty) bool { return p.name == name }, func(p *usedProperty) { p.read = true })
}

func (u *propertyUses) stores(target ast.Expr) {
	switch target.Kind() {
	case ast.KindArray:
		u.storesItems(ast.Narrow[ast.Array](target).Items())
		return
	case ast.KindList:
		u.storesItems(ast.Narrow[ast.List](target).Items())
		return
	}
	for target.Kind() == ast.KindArrayDimFetch {
		target = ast.Narrow[ast.ArrayDimFetch](target).Array()
	}
	name, onThis := token.TextNone, false
	switch target.Kind() {
	case ast.KindPropertyFetch:
		f := ast.Narrow[ast.PropertyFetch](target)
		var named bool
		if name, named = memberName(f.Name(), u.src()); !named {
			u.untracked = true
			return
		}
		onThis = codex.IsThis(f.Object(), u.src())
	case ast.KindStaticPropertyFetch:
		v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](target).Name())
		if !ok {
			u.untracked = true
			return
		}
		name = ast.VariableName(u.src(), v)
	default:
		return
	}
	if onThis && u.hook.set && u.hook.property == name {
		return
	}
	u.mark(func(p *usedProperty) bool { return p.name == name }, func(p *usedProperty) { p.written = true })
}

func (u *propertyUses) storesItems(items ast.Nodes[ast.ArrayItem]) {
	for _, item := range items.All() {
		if !item.IsNil() {
			u.stores(item.Value())
		}
	}
}

func (u *propertyUses) plainWrite(target ast.Expr) {
	switch target.Kind() {
	case ast.KindArray:
		u.plainWriteItems(ast.Narrow[ast.Array](target).Items())
	case ast.KindList:
		u.plainWriteItems(ast.Narrow[ast.List](target).Items())
	case ast.KindArrayDimFetch:
		container := target
		for container.Kind() == ast.KindArrayDimFetch {
			container = ast.Narrow[ast.ArrayDimFetch](container).Array()
		}
		if u.holdsArray(container) {
			u.written = append(u.written, container.ID())
		}
	case ast.KindVariable, ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		u.written = append(u.written, target.ID())
	}
}

func (u *propertyUses) plainWriteItems(items ast.Nodes[ast.ArrayItem]) {
	for _, item := range items.All() {
		if !item.IsNil() && !item.ByRef() {
			u.plainWrite(item.Value())
		}
	}
}

func (u *propertyUses) holdsArray(container ast.Expr) bool {
	var name string
	switch container.Kind() {
	case ast.KindPropertyFetch:
		name, _ = memberName(ast.Narrow[ast.PropertyFetch](container).Name(), u.src())
	case ast.KindStaticPropertyFetch:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.StaticPropertyFetch](container).Name()); ok {
			name = ast.VariableName(u.src(), v)
		}
	}
	return slices.ContainsFunc(u.properties, func(p usedProperty) bool { return p.name == name && p.array })
}
