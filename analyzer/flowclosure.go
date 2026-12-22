package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type closureSite struct {
	name      string
	at        uint32
	depth     int
	arity     int
	recursive bool
	reached   bool
	resolved  bool
	span      ast.Span
	params    []types.Type
	prev      []types.Type
}

type heldVariable struct {
	name    string
	calls   int
	sends   int
	assigns int
	array   bool
	written bool
	escapes bool
	rebound bool
	merges  bool
	unknown bool
}

type closureSites struct {
	a         *Analyzer
	variables []heldVariable
	sites     []closureSite
}

func (a *Analyzer) closureSites(body ast.Block) []closureSite {
	if a.features&FeatureClosureSignaturesFromUsages == 0 {
		return nil
	}
	c := closureSites{a: a}
	ast.Walk(body.Node(), c.visit)
	sites := c.sites[:0]
	for _, site := range c.sites {
		if c.variable(site.name).followed() {
			sites = append(sites, site)
		}
	}
	if len(sites) == 0 {
		return nil
	}
	u := variableUses{a: a}
	ast.Walk(body.Node(), u.visit)
	if u.opaque {
		return nil
	}
	return sites
}

func (v *heldVariable) followed() bool {
	return !v.escapes && v.assigns <= 1 && v.calls+v.sends > 0 && (v.calls == 0 || !v.array) && !(v.merges && v.unknown)
}

func (c *closureSites) variable(name string) *heldVariable {
	for i := range c.variables {
		if c.variables[i].name == name {
			return &c.variables[i]
		}
	}
	c.variables = append(c.variables, heldVariable{name: name})
	return &c.variables[len(c.variables)-1]
}

func (c *closureSites) named(v ast.Variable) *heldVariable {
	return c.variable(ast.VariableName(c.a.src.Text, v))
}

func (c *closureSites) visit(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindExprStmt:
		if as, ok := ast.As[ast.Assign](ast.Narrow[ast.ExprStmt](n).Expr()); ok {
			c.assign(as)
			return false
		}
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		c.assign(as)
		if v, ok := ast.As[ast.Variable](as.Target()); ok {
			c.named(v).escapes = true
		}
		return false
	case ast.KindCall:
		c.call(ast.Narrow[ast.Call](n))
		return false
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](n)
		c.walk(m.Object())
		c.walk(m.Name())
		c.sentArguments(m.Args())
		return false
	case ast.KindStaticCall:
		m := ast.Narrow[ast.StaticCall](n)
		c.walk(m.Class())
		c.walk(m.Name())
		c.sentArguments(m.Args())
		return false
	case ast.KindReturn:
		c.send(ast.Narrow[ast.Return](n).Value())
		return false
	case ast.KindYield:
		y := ast.Narrow[ast.Yield](n)
		c.walk(y.Key())
		c.send(y.Value())
		return false
	case ast.KindIsset:
		for _, e := range ast.Narrow[ast.Isset](n).Vars().All() {
			c.probe(e)
		}
		return false
	case ast.KindEmpty:
		c.probe(ast.Narrow[ast.Empty](n).Operand())
		return false
	case ast.KindVariable:
		c.named(ast.Narrow[ast.Variable](n)).escapes = true
	case ast.KindClosure:
		c.captured(ast.Narrow[ast.Closure](n), token.TextNone)
		return false
	case ast.KindFunctionDecl:
		return false
	}
	return !isDeclaration(n)
}

func (c *closureSites) walk(e ast.Expr) { ast.Walk(e.Node(), c.visit) }

func (c *closureSites) assign(as ast.Assign) {
	value, plain := as.Value(), as.Op() == token.Equals && !as.ByRef()
	if plain && isPropertyFetch(as.Target()) {
		c.walk(as.Target())
		c.send(value)
		return
	}
	base, depth := offsetBase(as.Target())
	v, ok := ast.As[ast.Variable](base)
	switch {
	case !ok:
		c.walk(as.Target())
		c.walk(value)
	case depth > 0:
		c.assignOffset(as, v, depth, plain)
	default:
		c.assignVariable(value, v, plain)
	}
}

func (c *closureSites) assignOffset(as ast.Assign, v ast.Variable, depth int, plain bool) {
	held := c.named(v)
	if !plain || !held.array || held.rebound {
		c.walk(as.Target())
		c.walk(as.Value())
		return
	}
	held.written = true
	held.merges = held.merges || !fixedOffsets(as.Target())
	c.walkOffsets(as.Target())
	c.hold(held.name, as.Value(), depth, token.TextNone)
}

func (c *closureSites) assignVariable(value ast.Expr, v ast.Variable, plain bool) {
	held := c.named(v)
	name, array, isArray := held.name, ast.Array{}, false
	if plain {
		array, isArray = ast.As[ast.Array](value)
	}
	switch {
	case plain && !isLambda(value) && (held.assigns > 0 || held.written):
		held.rebound = true
		c.walk(value)
		return
	case isArray && array.Items().Len() == 0:
		held.array = true
		return
	case !plain || !isArray && !isLambda(value):
		held.assigns++
		held.escapes = true
		c.walk(value)
		return
	}
	held.assigns++
	held.escapes = held.escapes || held.written
	held.array = held.array || isArray
	c.hold(name, value, 0, name)
}

func (c *closureSites) hold(name string, value ast.Expr, depth int, self string) {
	switch value.Kind() {
	case ast.KindClosure, ast.KindArrowFunction:
		c.site(name, value, depth, self)
	case ast.KindArray:
		if unpacks(ast.Narrow[ast.Array](value)) {
			held := c.variable(name)
			held.merges, held.unknown = true, true
		}
		c.items(value, func(item ast.ArrayItem) {
			if !fixedKey(item.Key()) {
				c.variable(name).merges = true
			}
			c.hold(name, item.Value(), depth+1, token.TextNone)
		})
	case ast.KindTernary:
		c.variable(name).merges = true
		c.branches(value, func(branch ast.Expr) { c.hold(name, branch, depth, token.TextNone) })
	case ast.KindLiteral, ast.KindConstFetch:
	default:
		c.variable(name).unknown = true
		c.walk(value)
	}
}

func unpacks(array ast.Array) bool {
	for _, item := range array.Items().All() {
		if !item.IsNil() && item.Unpack() {
			return true
		}
	}
	return false
}

func (c *closureSites) site(name string, value ast.Expr, depth int, self string) {
	params, generator, _ := lambdaParams(value)
	recursive := false
	if closure, ok := ast.As[ast.Closure](value); ok {
		recursive = c.captured(closure, self)
	} else {
		c.walk(value)
	}
	site := closureSite{name: name, at: value.Span().Start, span: value.Span(), depth: depth, recursive: recursive}
	for _, p := range params.All() {
		if generator || p.ByRef() || p.Variadic() {
			return
		}
		if p.Type().IsNil() {
			site.arity = params.Len()
		}
	}
	if site.arity > 0 {
		c.sites = append(c.sites, site)
	}
}

func (c *closureSites) send(value ast.Expr) {
	switch value.Kind() {
	case ast.KindVariable:
		c.used(ast.Narrow[ast.Variable](value)).sends++
	case ast.KindArray:
		c.items(value, func(item ast.ArrayItem) { c.send(item.Value()) })
	case ast.KindTernary:
		c.branches(value, c.send)
	default:
		c.walk(value)
	}
}

func (c *closureSites) items(array ast.Expr, item func(ast.ArrayItem)) {
	for _, it := range ast.Narrow[ast.Array](array).Items().All() {
		switch {
		case it.IsNil():
		case it.Unpack() || it.ByRef():
			ast.Walk(it.Node(), c.visit)
		default:
			c.walk(it.Key())
			item(it)
		}
	}
}

func (c *closureSites) branches(ternary ast.Expr, branch func(ast.Expr)) {
	t := ast.Narrow[ast.Ternary](ternary)
	c.walk(t.Cond())
	if !t.Then().IsNil() {
		branch(t.Then())
	}
	branch(t.Else())
}

func (c *closureSites) probe(e ast.Expr) {
	base, depth := offsetBase(e)
	if v, ok := ast.As[ast.Variable](base); ok && depth > 0 && c.named(v).array {
		c.walkOffsets(e)
		return
	}
	c.walk(e)
}

func (c *closureSites) walkOffsets(e ast.Expr) {
	for e.Kind() == ast.KindArrayDimFetch {
		d := ast.Narrow[ast.ArrayDimFetch](e)
		c.walk(d.Dim())
		e = d.Array()
	}
}

func fixedOffsets(e ast.Expr) bool {
	for e.Kind() == ast.KindArrayDimFetch {
		d := ast.Narrow[ast.ArrayDimFetch](e)
		if d.Dim().IsNil() || !fixedKey(d.Dim()) {
			return false
		}
		e = d.Array()
	}
	return true
}

func offsetBase(e ast.Expr) (ast.Expr, int) {
	depth := 0
	for e.Kind() == ast.KindArrayDimFetch {
		e = ast.Narrow[ast.ArrayDimFetch](e).Array()
		depth++
	}
	return e, depth
}

func (c *closureSites) captured(closure ast.Closure, self string) bool {
	recursive := false
	for _, use := range closure.Uses().All() {
		held := c.named(use.Var())
		if held.name == self && use.ByRef() {
			recursive = true
			continue
		}
		held.escapes = true
	}
	return recursive
}

func (c *closureSites) used(v ast.Variable) *heldVariable {
	held := c.named(v)
	if held.rebound {
		held.escapes = true
	}
	return held
}

func lambdaParams(e ast.Expr) (ast.Nodes[ast.Param], bool, bool) {
	generator := generates(e.Node()) == generatorYes
	switch e.Kind() {
	case ast.KindClosure:
		return ast.Narrow[ast.Closure](e).Params(), generator, true
	case ast.KindArrowFunction:
		return ast.Narrow[ast.ArrowFunction](e).Params(), generator, true
	}
	return ast.Nodes[ast.Param]{}, false, false
}

func (c *closureSites) sentArguments(args ast.ArgList) {
	for _, arg := range args.Args().All() {
		if v, ok := ast.As[ast.Variable](arg.Value()); ok && !arg.Unpack() {
			c.used(v).sends++
			continue
		}
		c.walk(arg.Value())
	}
}

func (c *closureSites) call(call ast.Call) {
	v, ok := ast.As[ast.Variable](call.Callee())
	if !ok {
		c.walk(call.Callee())
		c.sentArguments(call.Args())
		return
	}
	held := c.used(v)
	held.calls++
	if call.Args().RestPlaceholder() {
		held.escapes = true
	}
	for _, arg := range call.Args().Args().All() {
		if arg.Unpack() || !arg.Name().IsNil() {
			c.named(v).escapes = true
		}
		c.walk(arg.Value())
	}
}

func (a *Analyzer) inferClosures(body ast.Block, s *scope, sites []closureSite) []closureSite {
	defer a.observing()()
	for i := range sites {
		sites[i].params = make([]types.Type, sites[i].arity)
	}
	f, inferring := a.fn, a.inferring
	a.fn.closures, a.inferring = sites, sites
	for round := range maxPasses {
		pass := a.clone(s)
		a.walkBody(body, pass)
		a.release(pass)
		if !a.recurred(sites, round) {
			break
		}
	}
	a.fn, a.inferring = f, inferring
	for i := range sites {
		sites[i].resolved = true
	}
	return sites
}

func (a *Analyzer) recurred(sites []closureSite, round int) bool {
	changed := false
	for i := range sites {
		site := &sites[i]
		if !site.recursive {
			continue
		}
		if round >= widenAfter {
			for j := range site.params {
				site.params[j] = a.widened(site.prev[j], site.params[j])
			}
		}
		changed = changed || site.prev == nil || !slices.EqualFunc(site.prev, site.params, types.Equal)
	}
	if !changed || round == maxPasses-1 {
		return false
	}
	for i := range sites {
		if site := &sites[i]; site.recursive {
			site.prev, site.params = site.params, make([]types.Type, site.arity)
		}
	}
	return true
}

func (a *Analyzer) invoked(callee ast.Expr, args []argument) {
	v, ok := ast.As[ast.Variable](callee)
	if !ok {
		return
	}
	a.observed(ast.VariableName(a.src.Text, v), func(int) []types.Type {
		params := make([]types.Type, len(args))
		for i, arg := range args {
			params[i] = arg.typ
		}
		return params
	})
}

func (a *Analyzer) sent(variable string, param func() types.Type) {
	if !a.observes(variable) {
		return
	}
	a.observed(variable, func(depth int) []types.Type {
		target := param()
		for range depth {
			target = a.sentValue(target)
		}
		params, _ := a.sentSignature(target)
		return params
	})
}

func (a *Analyzer) sentSignature(target types.Type) ([]types.Type, types.Type) {
	var params, returns []types.Type
	for atom := range target.Atoms() {
		if atom.Kind() != types.KindCallable {
			continue
		}
		if !atom.HasSignature() {
			return nil, types.Type{}
		}
		returns = append(returns, atom.Return())
		for j := range atom.Len() {
			param := atom.At(j).ParamType()
			if j < len(params) {
				params[j] = a.arena.Union(params[j], param)
				continue
			}
			params = append(params, param)
		}
	}
	return params, a.arena.Union(returns...)
}

func (a *Analyzer) observes(name string) bool {
	return slices.ContainsFunc(a.fn.closures, func(site closureSite) bool { return site.name == name && !site.resolved })
}

func (a *Analyzer) observed(name string, params func(depth int) []types.Type) {
	for i := range a.fn.closures {
		if site := &a.fn.closures[i]; site.name == name && site.reached && !site.resolved {
			a.observe(site, params(site.depth))
		}
	}
	if !a.fn.closure {
		return
	}
	body := a.fn.body.Span()
	for i := range a.inferring {
		if site := &a.inferring[i]; site.name == name && site.recursive && site.prev != nil && site.span.Start <= body.Start && body.End <= site.span.End {
			a.observe(site, params(site.depth))
		}
	}
}

func (a *Analyzer) observe(site *closureSite, params []types.Type) {
	for j := range site.arity {
		t := a.arena.Mixed(types.MixedAny)
		if j < len(params) {
			t = a.orMixed(params[j])
		}
		if !site.params[j].IsNil() {
			t = a.arena.Union(site.params[j], t)
		}
		site.params[j] = t
	}
}

func (a *Analyzer) usageParams(lambda ast.Expr, params ast.Nodes[ast.Param]) {
	for i := range a.fn.closures {
		site := &a.fn.closures[i]
		switch {
		case site.at != lambda.Span().Start:
		case site.resolved:
			a.closureParams = a.withDefaults(site.params, params)
		case site.recursive:
			site.reached = true
			a.closureParams = site.prev
		default:
			site.reached = true
		}
	}
	for _, sent := range a.sends {
		if sent.lambda == lambda.ID() {
			a.closureParams, a.closureReturn = sent.params, sent.returns
		}
	}
}

func (a *Analyzer) withDefaults(sent []types.Type, params ast.Nodes[ast.Param]) []types.Type {
	var joined []types.Type
	for i, p := range params.All() {
		if i >= len(sent) || p.Default().IsNil() || sent[i].IsNil() {
			continue
		}
		if joined == nil {
			joined = slices.Clone(sent)
		}
		empty := a.fresh()
		a.quiet++
		joined[i] = a.arena.Union(sent[i], a.orMixed(a.expr(p.Default(), empty)))
		a.quiet--
		a.release(empty)
	}
	if joined == nil {
		return sent
	}
	return joined
}

type lambdaSend struct {
	lambda  ast.NodeID
	params  []types.Type
	returns types.Type
}

func (a *Analyzer) sendExpr(value ast.Expr, s *scope, target func() types.Type) types.Type {
	if a.features&FeatureClosureSignaturesFromUsages == 0 {
		return a.expr(value, s)
	}
	mark := len(a.sends)
	a.send(value, target)
	t := a.expr(value, s)
	a.sends = a.sends[:mark]
	return t
}

func (a *Analyzer) send(value ast.Expr, target func() types.Type) {
	switch value.Kind() {
	case ast.KindVariable:
		a.sent(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](value)), target)
	case ast.KindClosure, ast.KindArrowFunction:
		params, returns := a.sentSignature(target())
		declared, _, _ := lambdaParams(value)
		params = a.withDefaults(params, declared)
		a.sends = append(a.sends, lambdaSend{value.ID(), params, returns})
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](value).Items().All() {
			if !item.IsNil() && !item.Unpack() {
				a.send(item.Value(), func() types.Type { return a.sentValue(target()) })
			}
		}
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](value)
		if !t.Then().IsNil() {
			a.send(t.Then(), target)
		}
		a.send(t.Else(), target)
	case ast.KindMatch:
		for _, arm := range ast.Narrow[ast.Match](value).Arms().All() {
			a.send(arm.Body(), target)
		}
	}
}

func (a *Analyzer) sentValue(container types.Type) types.Type {
	if container.IsNil() || !a.allOf(container, a.iterable) {
		return types.Type{}
	}
	_, value := a.keyValue(container)
	return value
}

func (a *Analyzer) returnTarget() types.Type {
	switch {
	case a.fn.closure:
		return a.fn.sentReturn
	case a.fn.returns.IsNil() || a.generator():
		return types.Type{}
	}
	return a.declaredReturn()
}

func (a *Analyzer) yieldTarget() types.Type {
	if a.fn.closure {
		return a.sentValue(a.fn.sentReturn)
	}
	return a.sentValue(a.expand(a.fn.returns))
}

func holdsLambda(e ast.Expr) bool {
	array, ok := ast.As[ast.Array](e)
	if !ok {
		return false
	}
	for _, item := range array.Items().All() {
		if !item.IsNil() && !item.Unpack() && (closureLiteral(item.Value()) || holdsLambda(item.Value())) {
			return true
		}
	}
	return false
}

func onlyLambdas(e ast.Expr) bool {
	array, ok := ast.As[ast.Array](e)
	if !ok || array.Items().Len() == 0 {
		return false
	}
	for _, item := range array.Items().All() {
		if item.IsNil() || item.Unpack() || item.ByRef() || !fixedKey(item.Key()) || !closureLiteral(item.Value()) && !onlyLambdas(item.Value()) {
			return false
		}
	}
	return true
}

func fixedKey(key ast.Expr) bool {
	return key.IsNil() || key.Kind() == ast.KindLiteral
}

func (a *Analyzer) lambdaLiteral(d declared, i int, args []argument, s *scope) {
	mark, params, reserved := len(a.sends), len(a.params), len(a.bindBuf)
	if c, j, binds, ok := a.expectation(d, i, args); ok {
		a.expectItems(args[i].value, a.expand(a.bind(c.params[j].typ, a.withUnbound(binds, c.params[j].typ, c), c)), s)
	}
	a.params, a.bindBuf = a.params[:params], a.bindBuf[:reserved]
	args[i].typ, args[i].lambda = a.expr(args[i].value, s), true
	a.sends = a.sends[:mark]
}

func (a *Analyzer) withUnbound(binds []bound, t types.Type, c callee) []bound {
	t.Walk(func(atom types.Type) bool {
		if atom.Kind() != types.KindTemplate || slices.ContainsFunc(binds, func(b bound) bool { return sameTemplate(b.template, atom) }) {
			return true
		}
		if _, ok := a.classArg(c, atom); !ok && c.owns(atom) && c.defaultOf(atom).IsNil() {
			unknown := a.arena.Mixed(types.MixedAny)
			binds = append(binds, bound{template: atom, value: unknown, raw: unknown})
		}
		return true
	})
	return binds
}

func (a *Analyzer) expectItems(literal ast.Expr, container types.Type, s *scope) {
	next := int64(0)
	for _, item := range ast.Narrow[ast.Array](literal).Items().All() {
		if item.IsNil() || item.Unpack() {
			return
		}
		key := a.arena.IntLit(next)
		if !item.Key().IsNil() {
			a.quiet++
			key = a.arena.CastKey(a.expr(item.Key(), s))
			a.quiet--
		}
		if key.Kind() == types.KindIntLit {
			next = max(next, key.IntValue()+1)
		}
		value := a.expectedItem(container, key)
		switch {
		case value.IsNil():
		case holdsLambda(item.Value()):
			a.expectItems(item.Value(), value, s)
		case closureLiteral(item.Value()):
			if signature, ok := signatureOf(value); ok {
				a.sends = append(a.sends, lambdaSend{lambda: item.Value().ID(), params: a.boundParams(signature, nil, callee{})})
			}
		}
	}
}

func (a *Analyzer) expectedItem(container, key types.Type) types.Type {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for atom := range container.Atoms() {
		if v, ok := a.arrayElement(atom, key); ok && a.iterable(atom) {
			a.typeBuf = append(a.typeBuf, v)
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}
