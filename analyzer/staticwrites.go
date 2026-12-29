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

// staticWrite is a static property that code writes, of the class that declares it.
type staticWrite struct {
	declaring codex.Class
	property  string
}

// spread is a part of a list that many share.
type spread struct{ from, to int32 }

func (r spread) empty() bool { return r.from == r.to }

// staticReach is what code is found to do to static properties. One that is unknown calls a value
// that may stand for any code.
type staticReach struct {
	writes  spread
	unknown bool
}

func (r staticReach) none() bool { return r.writes.empty() && !r.unknown }

// staticKey names a body: that of a function or a method, or that of a lambda of the file.
type staticKey struct {
	calleeKey
	lambda ast.NodeID
}

// staticBody is what a body does to static properties, itself and by what it calls. It is read
// once it is asked for.
type staticBody struct {
	class          codex.Class
	member         codex.Member
	look           codex.Lookup
	kind           CallKind
	writes, calls  spread
	reached        staticReach
	seen           int32
	unknown        bool
	read, followed bool
}

// staticUses are the bodies that have been asked for the static properties they write, with
// what they write and call in lists that all of them share.
type staticUses struct {
	places  map[staticKey]int32
	bodies  []staticBody
	writes  []staticWrite
	calls   []int32
	pending []int32
	targets []declared
	round   int32
}

func (u *staticUses) reset() {
	clear(u.places)
	clear(u.bodies)
	clear(u.writes)
	u.bodies, u.writes, u.calls, u.round = u.bodies[:0], u.writes[:0], u.calls[:0], 0
}

// staticPlace gives the place of a body, and none for one that is known to write nothing.
func (a *Analyzer) staticPlace(d declared) (int32, bool) {
	if a.cb.Builtin(d.member.File()) || d.member.Body(a).OnlyReadsAlone() {
		return 0, false
	}
	a.readsTwin(d.member.File())
	u := &a.staticUses
	at, _ := u.place(staticKey{class: className(d.class), member: d.member}, staticBody{class: d.class, member: d.member, look: d.look, kind: d.kind})
	return at, true
}

func (u *staticUses) place(key staticKey, body staticBody) (at int32, known bool) {
	if at, known = u.places[key]; !known {
		at = int32(len(u.bodies))
		u.places[key] = at
		u.bodies = append(u.bodies, body)
	}
	return at, known
}

// staticBodyRead reads what a body writes and calls.
func (a *Analyzer) staticBodyRead(at int32) {
	u := &a.staticUses
	if u.bodies[at].read {
		return
	}
	b := u.bodies[at]
	site, ok := a.siteOf(declared{class: b.class, member: b.member, look: b.look, kind: b.kind})
	if !ok {
		u.bodies[at].read = true
		return
	}
	a.staticSiteRead(at, site, a.siteTargets)
}

// staticSiteRead reads what the code at a site writes and calls.
func (a *Analyzer) staticSiteRead(at int32, site bodySite, targetsOf func(bodySite, ast.Node, []declared) ([]declared, bool)) {
	u := &a.staticUses
	writes, calls, unknown := int32(len(u.writes)), int32(len(u.calls)), false
	write := func(target ast.Expr) { a.staticTarget(site, target) }
	buffer := u.targets[:0]
	u.targets = nil
	codex.WalkOwnCode(site.body, func(n ast.Node) bool {
		codex.WriteTargets(n, write)
		if targets, resolved := targetsOf(site, n, buffer[:0]); resolved {
			if len(targets) > 0 {
				buffer = targets
			}
			for _, target := range targets {
				a.staticCallee(target)
			}
		} else if call, ok := ast.As[ast.Call](n); ok {
			unknown = unknown || callsUnknown(site, call)
		}
		if made, ok := ast.As[ast.New](n); ok {
			if k, known := a.siteCreated(site, made); known {
				if look, ok := k.Method(token.TextDestructor); ok {
					a.staticCallee(declaredOf(k, look))
				}
			}
		}
		return true
	})
	clear(buffer[:cap(buffer)])
	u.targets = buffer
	b := &u.bodies[at]
	b.read, b.unknown, b.writes, b.calls = true, unknown, spread{writes, int32(len(u.writes))}, spread{calls, int32(len(u.calls))}
}

// callsUnknown tells whether a call at a site is that of a value which may stand for any code. A
// lambda of the body is read together with it, and what a parameter stands for is followed where
// it is given.
func callsUnknown(site bodySite, call ast.Call) bool {
	callee := call.Callee()
	if v, ok := ast.As[ast.Variable](callee); ok {
		name := ast.VariableName(site.src.Text, v)
		if site.member != (codex.Member{}) {
			if _, given := parameterNamed(site.member, name); given {
				return false
			}
		}
		return !givenLambdas(site, name)
	}
	return callee.Kind() != ast.KindConstFetch && !isLambda(callee)
}

// givenLambdas tells whether a body gives a variable nothing but lambdas.
func givenLambdas(site bodySite, variable string) bool {
	given, others := false, false
	ast.Walk(site.body, func(n ast.Node) bool {
		codex.WriteTargets(n, func(target ast.Expr) {
			v, ok := ast.As[ast.Variable](target)
			if !ok || ast.VariableName(site.src.Text, v) != variable {
				return
			}
			as, assigned := ast.As[ast.Assign](n)
			lambda := assigned && (as.Value().Kind() == ast.KindClosure || as.Value().Kind() == ast.KindArrowFunction)
			given, others = given || lambda, others || !lambda
		})
		return !others
	})
	return given && !others
}

// lambdaStatics gives what a lambda of the file does to static properties when it is called.
func (a *Analyzer) lambdaStatics(lambda ast.Expr) staticReach {
	var body ast.Node
	var params ast.Nodes[ast.Param]
	switch lambda.Kind() {
	case ast.KindClosure:
		c := ast.Narrow[ast.Closure](lambda)
		body, params = c.Body().Node(), c.Params()
	case ast.KindArrowFunction:
		f := ast.Narrow[ast.ArrowFunction](lambda)
		body, params = f.Body().Node(), f.Params()
	}
	site := a.lambdaSite(body)
	at, known := a.staticUses.place(staticKey{class: className(site.ownedBy.class), lambda: lambda.ID()}, staticBody{})
	if !known {
		a.staticSiteRead(at, site, func(site bodySite, n ast.Node, targets []declared) ([]declared, bool) {
			if call, ok := ast.As[ast.MethodCall](n); ok {
				if classes, resolved := a.lambdaReceivers(site, params, call.Object()); resolved {
					return methodsNamed(classes, call.Name(), site.src.Text, targets)
				}
			}
			return a.siteTargets(site, n, targets)
		})
	}
	return a.staticsReached(at)
}

// lambdaReceivers gives the classes of what a variable of a lambda holds that it declares or
// assigns itself.
func (a *Analyzer) lambdaReceivers(site bodySite, params ast.Nodes[ast.Param], object ast.Expr) ([]codex.Class, bool) {
	v, ok := ast.As[ast.Variable](object)
	if !ok {
		return nil, false
	}
	name := ast.VariableName(site.src.Text, v)
	for _, p := range params.All() {
		if ast.VariableName(site.src.Text, p.Var()) == name {
			return a.classesOf(a.native(p.Type()))
		}
	}
	uses, kept := a.receiverUses(site, name)
	if !kept || uses.assignments != 1 {
		return nil, false
	}
	return a.siteReceivers(site, uses.value)
}

func (a *Analyzer) staticCallee(d declared) {
	if at, writes := a.staticPlace(d); writes {
		a.staticUses.calls = append(a.staticUses.calls, at)
	}
}

func (a *Analyzer) staticTarget(site bodySite, target ast.Expr) {
	p, ok := ast.As[ast.StaticPropertyFetch](offsetBase(target))
	if !ok {
		return
	}
	name, named := ast.As[ast.Variable](p.Name())
	k, known := a.siteClass(site, p.Class())
	if !named || !known {
		return
	}
	property := ast.VariableName(site.src.Text, name)
	if declaring, ok := a.staticDeclaring(k, property); ok {
		a.staticUses.writes = append(a.staticUses.writes, staticWrite{declaring: declaring, property: property})
	}
}

// staticDeclaring gives the class that has the static property which a class names.
func (a *Analyzer) staticDeclaring(k codex.Class, property string) (codex.Class, bool) {
	look, ok := k.Property(property)
	if !ok || look.Member().Flags()&symbols.Static == 0 {
		return codex.Class{}, false
	}
	if declaring, ok := a.cb.Class(look.Declaring().Name()); ok {
		return declaring, true
	}
	return k, true
}

// staticsWritten gives the static properties that a method or a function is found to write,
// itself or by what it calls.
func (a *Analyzer) staticsWritten(d declared) staticReach {
	root, writes := a.staticPlace(d)
	if !writes {
		return staticReach{}
	}
	return a.staticsReached(root)
}

func (a *Analyzer) staticsReached(root int32) staticReach {
	u := &a.staticUses
	if u.bodies[root].followed && !a.twin.analysed() {
		return u.bodies[root].reached
	}
	u.round++
	u.bodies[root].seen = u.round
	u.pending = append(u.pending[:0], root)
	for at := 0; at < len(u.pending); at++ {
		a.staticBodyRead(u.pending[at])
		calls := u.bodies[u.pending[at]].calls
		for _, called := range u.calls[calls.from:calls.to] {
			a.readsTwin(u.bodies[called].member.File())
			if u.bodies[called].seen != u.round {
				u.bodies[called].seen = u.round
				u.pending = append(u.pending, called)
			}
		}
	}
	from, unknown := int32(len(u.writes)), false
	for _, at := range u.pending {
		unknown = unknown || u.bodies[at].unknown
		own := u.bodies[at].writes
		for i := own.from; i < own.to; i++ {
			if w := u.writes[i]; !slices.Contains(u.writes[from:], w) {
				u.writes = append(u.writes, w)
			}
		}
	}
	b := &u.bodies[root]
	b.followed, b.reached = true, staticReach{writes: spread{from, int32(len(u.writes))}, unknown: unknown}
	return b.reached
}

// holdsStatics tells whether anything is known of a static property, or follows from what
// else is known.
func (s *scope) holdsStatics() bool {
	if slices.ContainsFunc(s.facts, func(f fact) bool { return f.path && readsStatic(f.variable) }) {
		return true
	}
	if s.vars.count(pathVariable) == 0 {
		return false
	}
	holds := false
	s.vars.ofClasses(func(_ int, v *variable) { holds = holds || !v.doubted && readsStatic(v.name) })
	return holds
}

// staticsForgotten forgets what is known of the static properties that other code wrote. What a
// method gave that is named like one is only doubted: most that write what they give fill it in
// once.
func (a *Analyzer) staticsForgotten(reach staticReach, s *scope) {
	if reach.unknown {
		a.staticsDoubted(s, func(string, string) bool { return true })
		s.forgetRelated(readsStatic)
	}
	writes := reach.writes
	if writes.empty() {
		return
	}
	written := func(owner, member string) bool {
		for _, w := range a.staticUses.writes[writes.from:writes.to] {
			if memberName(member) == w.property && a.mayNameStatic(owner, w) {
				return true
			}
		}
		return false
	}
	a.staticsDoubted(s, func(owner, member string) bool { return !namesProperty(member) && written(owner, member) })
	s.forgetStaticPaths(func(owner, member string) bool { return namesProperty(member) && written(owner, member) })
}

func (a *Analyzer) staticsDoubted(s *scope, doubted func(owner, member string) bool) {
	s.vars.ofClasses(func(at int, v *variable) {
		if !v.doubted && readsStaticWhere(v.name, doubted) {
			s.vars.doubt(at)
			a.flow.doubts = true
		}
	})
}

// valueCalled lets what a callable does change what it can reach.
func (a *Analyzer) valueCalled(from ast.Expr, callable types.Type, s *scope) {
	a.staticsCalled(from, callable, s)
	a.outsideCalled(callable, s)
}

// staticsCalled forgets the static properties that a callable writes once it is called.
func (a *Analyzer) staticsCalled(from ast.Expr, callable types.Type, s *scope) {
	if a.forgetsAliases() || !s.holdsStatics() {
		return
	}
	if lambda := a.lambdaCalled(from, s); lambda.Kind() == ast.KindClosure || lambda.Kind() == ast.KindArrowFunction {
		a.staticsForgotten(a.lambdaStatics(lambda), s)
		return
	}
	if callable.IsNil() {
		a.anyStaticWritten(s)
		return
	}
	for atom := range callable.Atoms() {
		_, named := atom.Origin()
		d, known := a.calleeOf(atom)
		switch {
		case pureCallable(atom), isNull(atom):
		case known && (named || !isCallable(atom) && !plainClosure(atom)):
			a.staticsForgotten(a.staticsWritten(d), s)
		default:
			a.anyStaticWritten(s)
		}
	}
}

// anyStaticWritten doubts what is known of static properties where code ran that is not known.
func (a *Analyzer) anyStaticWritten(s *scope) {
	if !a.forgetsAliases() && s.holdsStatics() {
		a.staticsForgotten(staticReach{unknown: true}, s)
	}
}

// generatorRan forgets the static properties that the generators write which an expression gives:
// their code runs where they are iterated.
func (a *Analyzer) generatorRan(e ast.Expr, t types.Type, s *scope) {
	if a.forgetsAliases() || !s.holdsStatics() || t.IsNil() || !a.anyOf(t, a.mayGenerate) {
		return
	}
	made := a.held(e, s)
	var few [fewTargets]declared
	targets, resolved := a.siteTargets(a.lambdaSite(a.functionRoot()), made.Node(), few[:0])
	if !resolved || slices.ContainsFunc(targets, a.givenCallable) {
		a.anyStaticWritten(s)
		return
	}
	for _, target := range targets {
		a.staticsForgotten(a.staticsWritten(target), s)
	}
}

// iterationRan lets the code change what it can reach that gives a loop its next item.
func (a *Analyzer) iterationRan(f ast.Foreach, iterated types.Type, s *scope) {
	a.anythingRan(s)
	if isUnknown(iterated) || a.anyOf(iterated, isTraversable) {
		a.anyStaticWritten(s)
		return
	}
	a.generatorRan(f.Subject(), iterated, s)
}

// generatorsGiven forgets what the generators write that a call is given, which it may iterate.
func (a *Analyzer) generatorsGiven(args []argument, s *scope) {
	for _, arg := range args {
		a.generatorRan(arg.value, arg.typ, s)
	}
}

func (a *Analyzer) givenCallable(d declared) bool {
	for p := range d.member.Params() {
		if a.takesCallable(p) {
			return true
		}
	}
	return false
}

// namesProperty tells whether what follows the class in a static access is a property.
func namesProperty(member string) bool { return strings.HasPrefix(member, token.TextVariablePrefix) }

func memberName(member string) string {
	return strings.TrimPrefix(propertyLabel(member), token.TextVariablePrefix)
}

// mayNameStatic tells whether a class, as it is written here, has the property that is written.
func (a *Analyzer) mayNameStatic(owner string, w staticWrite) bool {
	k, known := a.classNamedHere(owner)
	if !known {
		return true
	}
	declaring, ok := a.staticDeclaring(k, w.property)
	return ok && strings.EqualFold(declaring.Name(), w.declaring.Name())
}

// sameStatic tells whether a member that is read from one class, as it is written here, is a
// static property that another class has too.
func (a *Analyzer) sameStatic(owner, member string, k codex.Class) bool {
	property := memberName(member)
	declaring, ok := a.staticDeclaring(k, property)
	return ok && a.mayNameStatic(owner, staticWrite{declaring: declaring, property: property})
}

// classNamedHere gives the class that a name stands for where the file writes it, unless it stands
// for more than one.
func (a *Analyzer) classNamedHere(name string) (codex.Class, bool) {
	switch {
	case strings.EqualFold(name, token.TextSelf), strings.EqualFold(name, token.TextStatic):
		return a.classNamed(a.src.In.Self)
	case strings.EqualFold(name, token.TextParent):
		return a.classNamed(a.src.In.Parent)
	}
	stands, known := a.classesWritten[name]
	if !known {
		for id, resolved := range a.src.Names.All() {
			if resolved.Symbol != names.Class || strings.EqualFold(resolved.Name, stands) || a.tree.Node(id).Span().Text(a.src.Text) != name {
				continue
			}
			if stands != token.TextNone {
				stands = token.TextNone
				break
			}
			stands = resolved.Name
		}
		a.classesWritten[name] = stands
	}
	if stands == token.TextNone {
		return codex.Class{}, false
	}
	return a.classNamed(stands)
}
