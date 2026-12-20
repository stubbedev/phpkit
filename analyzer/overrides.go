package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type scannedMethod struct {
	method  ast.Method
	name    string
	trait   codex.Class
	file    *codex.File
	at      int
	writes  []string
	assigns []string
	calls   []scannedCall
	unknown bool
	rank    int
}

const (
	unranked = -1
	ranking  = -2
)

type scannedCall struct {
	name  string
	exact bool
}

type classScan struct {
	methods          []scannedMethod
	closures         scannedMethod
	nonPlain         []string
	handedOut        []scannedCall
	handsOutClosures bool
	thisEscapes      bool
	overrides        []overrideWrite
}

type overrideWrite struct {
	property string
	writers  []string
	unseen   bool
}

type assignment struct {
	property string
	typ      types.Type
}

type bodyScan struct {
	class     *classScan
	at        int
	src       codex.Source
	contained []ast.NodeID
}

func (c *classScan) add(m scannedMethod, src codex.Source, bodies bool) {
	c.methods = append(c.methods, m)
	if bodies {
		b := bodyScan{class: c, at: len(c.methods) - 1, src: src}
		b.walk(m.method.Body().Node(), false)
	}
}

func (c *classScan) declaredMethod(member codex.Member) (*scannedMethod, bool) {
	i := slices.IndexFunc(c.methods, func(m scannedMethod) bool { return m.file == member.File() && m.method.Span() == member.Span() })
	if i < 0 {
		return nil, false
	}
	return &c.methods[i], true
}

func (c *classScan) walkedBefore(m *scannedMethod, current string) bool {
	walking, ok := c.method(current)
	switch {
	case !ok:
		return false
	case m.trait == (codex.Class{}):
		return m.rank < walking.rank
	}
	return m.at < walking.at
}

func (b *bodyScan) scanned() *scannedMethod { return &b.class.methods[b.at] }

func (c *classScan) index(name string) int {
	return slices.IndexFunc(c.methods, func(m scannedMethod) bool { return strings.EqualFold(m.name, name) })
}

func (c *classScan) method(name string) (*scannedMethod, bool) {
	i := c.index(name)
	if i < 0 {
		return nil, false
	}
	return &c.methods[i], true
}

func addName(names []string, name string) []string {
	if slices.ContainsFunc(names, func(n string) bool { return n == name }) {
		return names
	}
	return append(names, name)
}

func (b *bodyScan) walk(root ast.Node, closure bool) {
	ast.Walk(root, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFunctionDecl:
			return false
		case ast.KindClosure:
			if n.ID() != root.ID() {
				b.class.handsOutClosures = true
				b.walk(ast.Narrow[ast.Closure](n).Body().Node(), true)
				return false
			}
		case ast.KindArrowFunction:
			if n.ID() != root.ID() {
				b.class.handsOutClosures = true
				b.walk(ast.Narrow[ast.ArrowFunction](n).Body().Node(), true)
				return false
			}
		}
		b.enter(n, closure)
		return true
	})
}

func (b *bodyScan) enter(n ast.Node, closure bool) {
	e := ast.Narrow[ast.Expr](n)
	switch n.Kind() {
	case ast.KindVariable:
		if isThis(e, b.src.Text) && !slices.Contains(b.contained, n.ID()) {
			b.unknown(closure)
			b.class.thisEscapes = true
		}
	case ast.KindPropertyFetch:
		b.contain(ast.Narrow[ast.PropertyFetch](e).Object())
	case ast.KindInstanceOf:
		b.contain(ast.Narrow[ast.InstanceOf](e).Operand())
	case ast.KindBinary:
		bin := ast.Narrow[ast.Binary](e)
		switch bin.Op() {
		case token.IsIdentical, token.IsNotIdentical, token.IsEqual, token.IsNotEqual:
			b.contain(bin.Left())
			b.contain(bin.Right())
		}
	case ast.KindClassConstFetch:
		b.contain(ast.Narrow[ast.ClassConstFetch](e).Class())
	case ast.KindStaticPropertyFetch:
		b.contain(ast.Narrow[ast.StaticPropertyFetch](e).Class())
	case ast.KindMethodCall:
		b.methodCall(ast.Narrow[ast.MethodCall](e), closure)
	case ast.KindStaticCall:
		b.staticCall(ast.Narrow[ast.StaticCall](e), closure)
	case ast.KindCall:
		for _, arg := range ast.Narrow[ast.Call](e).Args().Args().All() {
			if !arg.Unpack() && isThis(arg.Value(), b.src.Text) {
				b.contain(arg.Value())
				b.class.thisEscapes = true
			}
		}
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](e)
		if as.Target().Kind() == ast.KindStaticPropertyFetch && isThis(as.Value(), b.src.Text) {
			b.contain(as.Value())
			b.class.thisEscapes = true
		}
		b.write(as.Target(), !as.ByRef() && as.Target().Kind() == ast.KindPropertyFetch, closure)
		if as.ByRef() {
			b.write(as.Value(), false, closure)
		}
	case ast.KindPostfix:
		b.write(ast.Narrow[ast.Postfix](e).Operand(), false, closure)
	case ast.KindUnary:
		if u := ast.Narrow[ast.Unary](e); u.Op() == token.Increment || u.Op() == token.Decrement {
			b.write(u.Operand(), false, closure)
		}
	case ast.KindUnset:
		for _, v := range ast.Narrow[ast.Unset](n).Vars().All() {
			b.write(v, false, closure)
		}
	case ast.KindForeach:
		f := ast.Narrow[ast.Foreach](n)
		b.write(f.Key(), false, closure)
		b.write(f.Value(), false, closure)
		if f.ByRef() {
			b.write(f.Subject(), false, closure)
		}
	case ast.KindArrayItem:
		if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
			b.write(item.Value(), false, closure)
		}
	case ast.KindInclude, ast.KindEval:
		b.unknown(closure)
	}
}

func (b *bodyScan) unknown(closure bool) {
	b.scanned().unknown = true
	if closure {
		b.class.closures.unknown = true
	}
}

func (b *bodyScan) contain(e ast.Expr) {
	if isThis(e, b.src.Text) {
		b.contained = append(b.contained, e.ID())
	}
}

func (b *bodyScan) methodCall(m ast.MethodCall, closure bool) {
	if !isThis(m.Object(), b.src.Text) {
		return
	}
	b.contain(m.Object())
	name, ok := memberName(m.Name(), b.src.Text)
	if !ok {
		b.unknown(closure)
		return
	}
	b.called(scannedCall{name: name}, m.Args().RestPlaceholder(), closure)
}

func (b *bodyScan) staticCall(c ast.StaticCall, closure bool) {
	class := c.Class()
	late, self := codex.SelfNamed(class, b.src)
	exact := false
	switch {
	case isThis(class, b.src.Text):
		b.contain(class)
	case self:
		exact = late == types.Exact
	case class.Kind() == ast.KindConstFetch:
		return
	default:
		b.unknown(closure)
		return
	}
	name, ok := memberName(c.Name(), b.src.Text)
	if !ok {
		b.unknown(closure)
		return
	}
	b.called(scannedCall{name: name, exact: exact}, c.Args().RestPlaceholder(), closure)
}

func (b *bodyScan) called(call scannedCall, firstClass, closure bool) {
	if firstClass {
		b.class.handedOut = append(b.class.handedOut, call)
		return
	}
	b.scanned().calls = append(b.scanned().calls, call)
	if closure {
		b.class.closures.calls = append(b.class.closures.calls, call)
	}
}

func (b *bodyScan) write(target ast.Expr, plain, closure bool) {
	if target.IsNil() {
		return
	}
	if target.Kind() == ast.KindArray || target.Kind() == ast.KindList {
		for _, item := range arrayItems(target).All() {
			if !item.IsNil() {
				b.write(item.Value(), false, closure)
			}
		}
		return
	}
	for target.Kind() == ast.KindArrayDimFetch {
		target = ast.Narrow[ast.ArrayDimFetch](target).Array()
	}
	if target.Kind() != ast.KindPropertyFetch {
		return
	}
	name, ok := memberName(ast.Narrow[ast.PropertyFetch](target).Name(), b.src.Text)
	if !ok {
		b.unknown(closure)
		return
	}
	m := b.scanned()
	m.writes = addName(m.writes, name)
	switch {
	case plain && !closure:
		m.assigns = addName(m.assigns, name)
	case closure:
		b.class.closures.writes = addName(b.class.closures.writes, name)
		fallthrough
	default:
		b.class.nonPlain = addName(b.class.nonPlain, name)
	}
}

func arrayItems(e ast.Expr) ast.Nodes[ast.ArrayItem] {
	if e.Kind() == ast.KindList {
		return ast.Narrow[ast.List](e).Items()
	}
	return ast.Narrow[ast.Array](e).Items()
}

func (a *Analyzer) classScan() *classScan {
	if a.walking.scan != nil {
		return a.walking.scan
	}
	c := &classScan{}
	a.walking.scan = c
	bodies := a.walking.class.Decl().Parent() != token.TextNone
	for i, m := range a.walking.members.All() {
		if method, ok := ast.As[ast.Method](m); ok && !method.Body().IsNil() {
			c.add(scannedMethod{method: method, name: method.Name().Span().Text(a.src.Text), file: a.file, at: i, rank: unranked}, a.src, bodies)
		}
	}
	for i, m := range a.walking.members.All() {
		if use, ok := ast.As[ast.TraitUse](m); ok {
			for _, name := range use.Traits().All() {
				a.scanTrait(c, names.NameOf(a.src.Names, name, a.src.Text), i, bodies)
			}
		}
	}
	if bodies {
		c.rankMethods()
		c.overrides = a.overrideWrites(c)
	}
	return c
}

func (a *Analyzer) scanTrait(c *classScan, name string, at int, bodies bool) {
	trait, _ := a.cb.Class(name)
	file := trait.Decl().File()
	in := a.fileInput(file)
	decl := classDeclAt(in.Tree, trait.Decl().Span())
	src := codex.Source{Text: in.Src, Names: in.Names, In: enclosing(trait)}
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		scanned := scannedMethod{method: method, name: method.Name().Span().Text(in.Src), trait: trait, file: file, at: at, rank: unranked}
		switch {
		case c.index(scanned.name) < 0:
			c.add(scanned, src, bodies)
		case bodies:
			c.add(scanned, src, bodies)
			c.methods = c.methods[:len(c.methods)-1]
		}
	}
}

func classDeclAt(tree *ast.File, at ast.Span) symbols.ClassDecl {
	var found symbols.ClassDecl
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if decl, ok := symbols.ClassDeclOf(n); ok && decl.Span == at {
			found = decl
			return false
		}
		span := n.Span()
		return found.Span != at && span.Start <= at.Start && at.End <= span.End
	})
	return found
}

func (c *classScan) rankMethods() {
	rank := 0
	for i, m := range c.methods {
		if m.trait == (codex.Class{}) && strings.EqualFold(m.name, token.TextConstructor) {
			c.rankMethod(i, &rank)
		}
	}
	for i, m := range c.methods {
		if m.trait == (codex.Class{}) {
			c.rankMethod(i, &rank)
		}
	}
}

func (c *classScan) rankMethod(i int, rank *int) {
	if c.methods[i].rank != unranked {
		return
	}
	c.methods[i].rank = ranking
	for _, call := range c.methods[i].calls {
		if j := c.index(call.name); j >= 0 && c.methods[j].trait == (codex.Class{}) {
			c.rankMethod(j, rank)
		}
	}
	c.methods[i].rank = *rank
	*rank++
}

func (a *Analyzer) overrideWrites(c *classScan) []overrideWrite {
	k := a.walking.class
	parent, hasParent := a.cb.Class(k.Decl().Parent())
	var out []overrideWrite
	for look := range k.Members() {
		if look.Member().Kind() != symbols.Method || look.Visibility() == symbols.Private || strings.EqualFold(look.Name(), token.TextConstructor) {
			continue
		}
		if _, ok := c.method(look.Name()); !ok {
			continue
		}
		if hasParent {
			overridden, ok := parent.Method(look.Name())
			if !ok || overridden.Visibility() == symbols.Private {
				continue
			}
		}
		out = a.overrideWritesOf(c, look.Name(), out)
	}
	return out
}

func (a *Analyzer) overrideWritesOf(c *classScan, root string, out []overrideWrite) []overrideWrite {
	k := a.walking.class
	written, escapes, known := a.collectWrites(c, root)
	for look := range k.Members() {
		property := look.Name()
		if look.Member().Kind() != symbols.Property || !ownCode(k, look) || look.Member().Flags()&symbols.Static != 0 || !ownWritten(k, look) {
			continue
		}
		if known && !slices.Contains(written, property) {
			continue
		}
		w := overrideWrite{property: property, unseen: !known || slices.Contains(c.nonPlain, property)}
		if !w.unseen {
			for _, name := range c.followedMethods(root, escapes) {
				if m, _ := c.method(name); slices.Contains(m.assigns, property) {
					w.writers = append(w.writers, m.name)
				}
			}
			if len(w.writers) == 0 {
				continue
			}
		}
		out = append(out, w)
	}
	return out
}

func ownWritten(k codex.Class, property codex.Lookup) bool {
	switch property.Visibility() {
	case symbols.Private:
		return true
	case symbols.Protected:
		return k.Decl().Flags()&symbols.Final != 0
	}
	return false
}

func (a *Analyzer) collectWrites(c *classScan, root string) ([]string, bool, bool) {
	k := a.walking.class
	handler, magic := k.Method(token.TextCall)
	magic = magic && ownCode(k, handler)
	var written, visited []string
	pending := []scannedCall{{name: root, exact: true}}
	escapes, followedOut, closures := false, false, false
	for {
		if len(pending) == 0 {
			if !escapes || followedOut {
				break
			}
			followedOut = true
			pending = append(pending, c.handedOut...)
			closures = c.handsOutClosures
			if c.thisEscapes {
				for _, m := range c.methods {
					if look, ok := k.Method(m.name); ok && look.Visibility() != symbols.Private && !strings.EqualFold(m.name, token.TextConstructor) {
						pending = append(pending, scannedCall{name: m.name, exact: true})
					}
				}
			}
			if !closures {
				continue
			}
			if c.closures.unknown {
				return nil, false, false
			}
			for _, name := range c.closures.writes {
				written = addName(written, name)
			}
			pending = append(pending, c.closures.calls...)
			continue
		}
		call := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		look, ok := k.Method(call.name)
		if !ok || !ownCode(k, look) {
			if magic {
				return nil, false, false
			}
			escapes = true
			continue
		}
		m := look.Member()
		scanned, ok := c.method(call.name)
		if !ok || m.Flags()&symbols.Abstract != 0 {
			escapes = true
			continue
		}
		if !call.exact && !runsExactly(declared{member: m, class: k}) {
			escapes = true
		}
		if slices.ContainsFunc(visited, func(v string) bool { return strings.EqualFold(v, call.name) }) {
			continue
		}
		visited = append(visited, call.name)
		if scanned.unknown || m.Body()&codex.WritesAnyProperty != 0 {
			return nil, false, false
		}
		escapes = escapes || m.Body()&codex.RunsOutside != 0
		for _, name := range scanned.writes {
			written = addName(written, name)
		}
		pending = append(pending, scanned.calls...)
	}
	if !escapes {
		escapes = slices.ContainsFunc(written, func(name string) bool {
			look, ok := k.Property(name)
			return !ok || !ownCode(k, look)
		})
	}
	return written, escapes, true
}

func (c *classScan) followedMethods(root string, escapes bool) []string {
	pending := []scannedCall{{name: root}}
	if escapes {
		pending = append(pending, c.handedOut...)
	}
	var visited []string
	for len(pending) > 0 {
		call := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		m, ok := c.method(call.name)
		if !ok || slices.Contains(visited, m.name) {
			continue
		}
		visited = append(visited, m.name)
		pending = append(pending, m.calls...)
	}
	return visited
}

func (a *Analyzer) overrideAssigned(property string) (types.Type, bool) {
	c := a.classScan()
	var union types.Type
	for _, w := range c.overrides {
		if w.property != property {
			continue
		}
		if w.unseen {
			return types.Type{}, false
		}
		for _, name := range w.writers {
			t, ok := a.walkedAssigned(c, name, property)
			if !ok {
				return types.Type{}, false
			}
			union = a.arena.Union(union, t)
		}
	}
	return union, true
}

func (a *Analyzer) walkedAssigned(c *classScan, writer, property string) (types.Type, bool) {
	m, _ := c.method(writer)
	if !c.walkedBefore(m, a.walking.current) {
		return types.Type{}, false
	}
	exit := a.walkOf(m)
	var union types.Type
	seen := false
	for _, as := range a.calledAssigned[exit.assignedFrom:exit.assignedTo] {
		if as.property != property {
			continue
		}
		if types.HasTemplate(as.typ) {
			return types.Type{}, false
		}
		union, seen = a.arena.Union(union, as.typ), true
	}
	return union, seen
}
