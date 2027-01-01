package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type calleeKey struct {
	class  string
	member codex.Member
}

type bodySite struct {
	// ownedBy is empty for a function and for a lambda: owner tells whether there is one.
	ownedBy siteOwner
	member  codex.Member
	body    ast.Node
	src     codex.Source
}

// siteOwner has the class of the object that a method runs on, and the one that declares it.
type siteOwner struct{ class, declaring codex.Class }

// owner gives the classes of a method. The body of a function has none.
func (site bodySite) owner() (siteOwner, bool) {
	return site.ownedBy, site.ownedBy != siteOwner{}
}

type calleeWrites struct {
	lent     []string
	unnamed  bool
	ancestor bool
	named    []string
}

func (c calleeWrites) unknown() bool { return c.unnamed || c.ancestor }

func (c calleeWrites) writes(property string) bool {
	return c.unknown() || slices.Contains(c.lent, property)
}

func (a *Analyzer) calleeWritesOf(k codex.Class, look codex.Lookup, body codex.Body) calleeWrites {
	m := look.Member()
	if !body.LendsProperties() && !m.CallsNamedClass(a) {
		return calleeWrites{}
	}
	a.readsTwin(m.File())
	key := calleeKey{class: k.Name(), member: m}
	if c, ok := a.calleeWrites[key]; ok {
		return c
	}
	c := a.walkCallees(k, look, body)
	a.calleeWrites[key] = c
	return c
}

func (a *Analyzer) calleeWritesAnalysed(k codex.Class, look codex.Lookup, body codex.Body) calleeWrites {
	if !a.followable(look.Member().File()) {
		return calleeWrites{unnamed: true}
	}
	return a.calleeWritesOf(k, look, body)
}

func (a *Analyzer) walkCallees(k codex.Class, look codex.Lookup, body codex.Body) calleeWrites {
	names, owner, ok := a.namedIn(k, look, AskClassCalls)
	if !ok {
		return calleeWrites{unnamed: true}
	}
	var c calleeWrites
	for _, call := range names.calls {
		if a.callsAncestorMethod(owner, call) {
			c.ancestor = true
		} else if a.callsOwnMethod(owner, call) {
			c.named = addName(c.named, call.method)
		}
	}
	if !body.LendsProperties() {
		return c
	}
	site, _ := a.methodSite(k, look)
	ast.WalkOwnCode(site.body, func(n ast.Node) bool {
		c.unnamed = !a.lentToCall(site, n, func(property string) { c.lent = addName(c.lent, property) })
		return !c.unnamed
	})
	return c
}

func (a *Analyzer) methodSite(k codex.Class, look codex.Lookup) (bodySite, bool) {
	return a.methodSiteFor(k, look, AskBody)
}

func (a *Analyzer) methodSiteFor(k codex.Class, look codex.Lookup, ask Ask) (bodySite, bool) {
	declaring, ok := a.cb.Class(look.Declaring().Name())
	if !ok {
		return bodySite{}, false
	}
	site, tree, ok := a.siteIn(k, declaring, ask)
	if ok {
		site.ofMethod(tree, look.Member())
	}
	return site, ok
}

func (site *bodySite) ofMethod(tree *ast.File, m codex.Member) {
	site.member, site.body = m, declarationAt[ast.Method](tree, m.Span()).Body().Node()
}

// siteIn gives what the code of a class, or of a trait of it, is read with, and its file, for who reads that of one member
// or of all.
func (a *Analyzer) siteIn(k, declaring codex.Class, ask Ask) (site bodySite, tree *ast.File, ok bool) {
	file := declaring.Decl().File()
	if !a.readable(file) {
		return bodySite{}, nil, false
	}
	a.ask(file, ask)
	in := a.inferredInput(file)
	src := codex.Source{Path: in.Scan.Path(), Text: in.Src, Names: in.Names, In: declaring.Decl().Enclosing()}
	return bodySite{ownedBy: siteOwner{class: k, declaring: declaring}, src: src}, in.Tree, true
}

func (a *Analyzer) siteOf(d declared) (bodySite, bool) { return a.siteFor(d, AskBody) }

// siteFor is siteOf for who gets an answer from the body.
func (a *Analyzer) siteFor(d declared, ask Ask) (bodySite, bool) {
	m := d.member
	if !a.followable(m.File()) {
		return bodySite{}, false
	}
	if d.kind != FunctionCall {
		site, ok := a.methodSiteFor(d.class, d.look, ask)
		return site, ok && !site.body.IsNil()
	}
	a.ask(m.File(), ask)
	in := a.inferredInput(m.File())
	site := bodySite{member: m, body: declarationAt[ast.FunctionDecl](in.Tree, m.Span()).Body().Node(), src: codex.Source{Path: in.Scan.Path(), Text: in.Src, Names: in.Names}}
	return site, !site.body.IsNil()
}

func (a *Analyzer) lentToCall(site bodySite, n ast.Node, lend func(property string)) bool {
	args := handedArgs(n)
	if !lendsOwnState(args, site.src.Text) {
		return true
	}
	var few [fewTargets]declared
	targets, resolved := a.siteTargets(site, n, few[:0])
	unpacked := false
	for i, arg := range args.All() {
		unpacked = unpacked || arg.Unpack()
		property, written := codex.LentState(arg.Value(), site.src.Text)
		if written == 0 || resolved && !unpacked && !takesByRef(targets, i, arg, site.src.Text) {
			continue
		}
		if written != codex.WritesThis {
			return false
		}
		lend(property)
	}
	return true
}

func lendsOwnState(args ast.Nodes[ast.Arg], src string) bool {
	for _, arg := range args.All() {
		if _, written := codex.LentState(arg.Value(), src); written != 0 {
			return true
		}
	}
	return false
}

func takesByRef(targets []declared, i int, arg ast.Arg, src string) bool {
	name := argumentName(arg, src)
	for _, target := range targets {
		if p, ok := memberParam(target.member, i, name); ok && p.Flags()&symbols.ByRef != 0 {
			return true
		}
	}
	return false
}

func handedArgs(n ast.Node) ast.Nodes[ast.Arg] {
	var args ast.ArgList
	switch n.Kind() {
	case ast.KindCall:
		args = ast.Narrow[ast.Call](n).Args()
	case ast.KindMethodCall:
		args = ast.Narrow[ast.MethodCall](n).Args()
	case ast.KindStaticCall:
		args = ast.Narrow[ast.StaticCall](n).Args()
	case ast.KindNew:
		args = codex.ConstructorArgs(ast.Narrow[ast.New](n))
	}
	return args.Args()
}

const fewTargets = 2

func (a *Analyzer) siteTargets(site bodySite, n ast.Node, targets []declared) ([]declared, bool) {
	switch n.Kind() {
	case ast.KindCall:
		fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee())
		if !ok {
			return nil, false
		}
		fn, _, found := a.functionIn(site.src, fetch.Name())
		return append(targets, declared{member: fn, kind: FunctionCall, ok: found}), found
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		var few [fewTargets]codex.Class
		classes, ok := a.siteReceivers(site, call.Object(), few[:0])
		if !ok {
			return nil, false
		}
		return methodsOn(site, classes, call.Name(), targets)
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](n)
		class, ok := a.siteClass(site, call.Class())
		if !ok {
			return nil, false
		}
		return methodsNamed([]codex.Class{class}, call.Name(), site.src.Text, targets)
	case ast.KindNew:
		class, ok := a.siteCreated(site, ast.Narrow[ast.New](n))
		if !ok {
			return nil, false
		}
		constructor, found := class.Method(token.TextConstructor)
		if !found {
			return nil, true
		}
		return append(targets, declaredOf(class, constructor)), true
	}
	return nil, false
}

// methodsOn gives the methods that a call at a site runs on objects of some classes.
func methodsOn(site bodySite, classes []codex.Class, name ast.Expr, targets []declared) ([]declared, bool) {
	if method, named := codex.MemberName(name, site.src.Text); named {
		if owner, owned := site.owner(); owned {
			for i, k := range classes {
				classes[i] = reachedFrom(owner.declaring, k, method, codex.Class.Method)
			}
		}
	}
	return methodsNamed(classes, name, site.src.Text, targets)
}

func declaredOf(k codex.Class, look codex.Lookup) declared {
	return declared{member: look.Member(), look: look, class: k, kind: MethodCall, ok: true}
}

func methodsNamed(classes []codex.Class, name ast.Expr, src string, targets []declared) ([]declared, bool) {
	id, ok := ast.As[ast.IdentifierExpr](name)
	if !ok {
		return nil, false
	}
	for _, k := range classes {
		look, found := k.Method(id.Span().Text(src))
		if !found {
			return nil, false
		}
		targets = append(targets, declaredOf(k, look))
	}
	return targets, true
}

func (a *Analyzer) siteClass(site bodySite, e ast.Expr) (codex.Class, bool) {
	owner, owned := site.owner()
	m := classMentioned(e, site.src)
	if !owned {
		if !m.known {
			return codex.Class{}, false
		}
		return a.cb.Class(m.name)
	}
	return a.classIn(owner, m)
}

// classIn gives the class that stands before a double colon in the code of a method: that of the object where it names the one
// that has the code.
func (a *Analyzer) classIn(owner siteOwner, m classMention) (codex.Class, bool) {
	if owner.ownMention(m) {
		return owner.class, true
	}
	if !m.known {
		return codex.Class{}, false
	}
	return a.cb.Class(m.name)
}

func (a *Analyzer) siteCreated(site bodySite, created ast.New) (codex.Class, bool) {
	if !created.Anonymous().IsNil() {
		return codex.Class{}, false
	}
	return a.siteClass(site, created.Class())
}

func (a *Analyzer) siteReceivers(site bodySite, object ast.Expr, classes []codex.Class) ([]codex.Class, bool) {
	owner, owned := site.owner()
	if codex.IsThis(object, site.src.Text) {
		return append(classes, owner.class), owned
	}
	var declared types.Type
	switch object.Kind() {
	case ast.KindVariable:
		name := ast.VariableName(site.src.Text, ast.Narrow[ast.Variable](object))
		uses, kept := a.receiverUses(site, name)
		if !kept || site.member == (codex.Member{}) {
			return nil, false
		}
		param, isParam := parameterNamed(site.member, name)
		switch {
		case !isParam && uses.assignments == 1:
			return a.siteReceivers(site, uses.value, classes)
		case isParam && uses.assignments == 0 && param.Flags()&(symbols.ByRef|symbols.Variadic) == 0:
			declared = param.Type()
		}
	case ast.KindNew:
		class, ok := a.siteCreated(site, ast.Narrow[ast.New](object))
		return append(classes, class), ok
	case ast.KindPropertyFetch:
		fetch := ast.Narrow[ast.PropertyFetch](object)
		name, named := ast.As[ast.IdentifierExpr](fetch.Name())
		if !named || !owned || !codex.IsThis(fetch.Object(), site.src.Text) {
			return nil, false
		}
		look, ok := owner.class.Property(name.Span().Text(site.src.Text))
		if !ok {
			return nil, false
		}
		declared = look.Member().Type()
	}
	return a.classesOf(declared, classes)
}

// resultsKept keeps the classes of what the calls of the body return that is read, so that a chain
// of calls is followed once and not again for each call in it.
type resultsKept struct {
	calls   map[ast.NodeID]resultClasses
	classes []codex.Class
	chain   []ast.Expr
}

type resultClasses struct {
	spread
	known bool
}

func (r *resultsKept) reset() {
	clear(r.calls)
	clear(r.classes)
	clear(r.chain)
	r.classes, r.chain = r.classes[:0], r.chain[:0]
}

// targetsBehind gives what a node calls once the results of the call behind it are kept.
func (a *Analyzer) targetsBehind(site bodySite, n ast.Node, targets []declared) ([]declared, bool) {
	from, behind := a.callBehind(site, n)
	if !behind {
		return a.siteTargets(site, n, targets)
	}
	kept := &a.resultsKept
	result := kept.calls[from.ID()]
	if !result.known {
		return nil, false
	}
	var few [fewTargets]codex.Class
	return methodsOn(site, append(few[:0], kept.classes[result.from:result.to]...), ast.Narrow[ast.MethodCall](n).Name(), targets)
}

// callBehind gives the call that the object of a method call comes from: itself, or the one that its
// variable is assigned before and nothing else.
func (a *Analyzer) callBehind(site bodySite, n ast.Node) (ast.Expr, bool) {
	if n.Kind() != ast.KindMethodCall {
		return ast.Expr{}, false
	}
	object := ast.Narrow[ast.MethodCall](n).Object()
	v, ok := ast.As[ast.Variable](object)
	if !ok {
		return object, isCall(object)
	}
	if site.member == (codex.Member{}) {
		return object, false
	}
	name := ast.VariableName(site.src.Text, v)
	if _, given := parameterNamed(site.member, name); given {
		return object, false
	}
	uses, kept := a.receiverUses(site, name)
	return uses.value, kept && uses.assignments == 1 && isCall(uses.value) && uses.value.Span().End <= object.Span().Start
}

// keepResults keeps the classes of what a call at a site is declared to return, the first call of a
// chain first.
func (a *Analyzer) keepResults(site bodySite, call ast.Expr) {
	kept := &a.resultsKept
	kept.chain = kept.chain[:0]
	for behind := true; behind; call, behind = a.callBehind(site, call.Node()) {
		if _, asked := kept.calls[call.ID()]; asked {
			break
		}
		kept.chain = append(kept.chain, call)
	}
	for _, call := range slices.Backward(kept.chain) {
		a.keepResult(site, call)
	}
}

func (a *Analyzer) keepResult(site bodySite, call ast.Expr) {
	a.returnsFollowed++
	kept := &a.resultsKept
	from := len(kept.classes)
	var few [fewTargets]declared
	targets, known := a.targetsBehind(site, call.Node(), few[:0])
	for i := 0; known && i < len(targets); i++ {
		var classes []codex.Class
		if classes, known = a.classesOf(a.expand(a.returnType(targets[i])), kept.classes); known {
			kept.classes = classes
		}
	}
	kept.calls[call.ID()] = resultClasses{spread{int32(from), int32(len(kept.classes))}, known}
}

type objectUses struct {
	value       ast.Expr
	assignments int
}

func parameterNamed(m codex.Member, name string) (codex.Param, bool) {
	for p := range m.Params() {
		if p.Name() == name {
			return p, true
		}
	}
	return codex.Param{}, false
}

func (a *Analyzer) callsAncestorMethod(owner siteOwner, call classCall) bool {
	class, ok := a.classIn(owner, call.class)
	if !ok || strings.EqualFold(class.Name(), owner.class.Name()) || !owner.class.Extends(class.Name()) {
		return false
	}
	return call.computed() || runsOnObject(class, call.method)
}

func runsOnObject(class codex.Class, method string) bool {
	look, declared := class.Method(method)
	return !declared || look.Member().Flags()&symbols.Static == 0
}

// callsOwnMethod tells whether a call that names a class calls a method of the object itself.
func (a *Analyzer) callsOwnMethod(owner siteOwner, call classCall) bool {
	class, ok := a.classIn(owner, call.class)
	return ok && !call.computed() && strings.EqualFold(class.Name(), owner.class.Name()) && runsOnObject(class, call.method)
}

func declarationAt[T ast.View[T]](tree *ast.File, at ast.Span) T {
	var found T
	ast.Covering(tree, at, func(n ast.Node) bool {
		if n.Span() == at {
			found, _ = ast.As[T](n)
		}
		return found.IsNil()
	})
	return found
}
