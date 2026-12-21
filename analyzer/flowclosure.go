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
	arity     int
	calls     int
	sends     int
	assigns   int
	escapes   bool
	rebound   bool
	recursive bool
	resolved  bool
	span      ast.Span
	params    []types.Type
	prev      []types.Type
}

type closureSites struct {
	a     *Analyzer
	sites []closureSite
}

func (a *Analyzer) closureSites(body ast.Block) []closureSite {
	if a.features&FeatureClosureSignaturesFromUsages == 0 {
		return nil
	}
	c := closureSites{a: a}
	ast.Walk(body.Node(), c.visit)
	sites := c.sites[:0]
	for _, site := range c.sites {
		if site.arity > 0 && site.assigns == 1 && site.calls+site.sends > 0 && !site.escapes {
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

func (c *closureSites) entry(name string) *closureSite {
	for i := range c.sites {
		if c.sites[i].name == name {
			return &c.sites[i]
		}
	}
	c.sites = append(c.sites, closureSite{name: name})
	return &c.sites[len(c.sites)-1]
}

func (c *closureSites) visit(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindAssign:
		return c.assign(ast.Narrow[ast.Assign](n))
	case ast.KindCall:
		return c.call(ast.Narrow[ast.Call](n))
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](n)
		ast.Walk(m.Object().Node(), c.visit)
		ast.Walk(m.Name().Node(), c.visit)
		c.sent(m.Args())
		return false
	case ast.KindStaticCall:
		m := ast.Narrow[ast.StaticCall](n)
		ast.Walk(m.Class().Node(), c.visit)
		ast.Walk(m.Name().Node(), c.visit)
		c.sent(m.Args())
		return false
	case ast.KindReturn:
		if v, ok := ast.As[ast.Variable](ast.Narrow[ast.Return](n).Value()); ok {
			c.used(ast.VariableName(c.a.src.Text, v)).sends++
			return false
		}
	case ast.KindVariable:
		c.entry(ast.VariableName(c.a.src.Text, ast.Narrow[ast.Variable](n))).escapes = true
	case ast.KindClosure:
		c.captured(ast.Narrow[ast.Closure](n), token.TextNone)
		return false
	case ast.KindFunctionDecl:
		return false
	}
	return !isDeclaration(n)
}

func (c *closureSites) assign(as ast.Assign) bool {
	v, ok := ast.As[ast.Variable](as.Target())
	if !ok {
		return true
	}
	name := ast.VariableName(c.a.src.Text, v)
	site := c.entry(name)
	value := as.Value()
	params, generator, ok := lambdaParams(value)
	plain := as.Op() == token.Equals && !as.ByRef()
	if plain && !ok && site.assigns > 0 {
		site.rebound = true
		ast.Walk(value.Node(), c.visit)
		return false
	}
	site.assigns++
	if !plain || !ok || generator {
		site.escapes = true
		return true
	}
	site.at, site.span = value.Span().Start, value.Span()
	for _, p := range params.All() {
		if p.ByRef() || p.Variadic() {
			site.escapes = true
		}
		if p.Type().IsNil() {
			site.arity = params.Len()
		}
	}
	if closure, ok := ast.As[ast.Closure](value); ok {
		site.recursive = c.captured(closure, name)
		return false
	}
	ast.Walk(value.Node(), c.visit)
	return false
}

func (c *closureSites) captured(closure ast.Closure, self string) bool {
	recursive := false
	for _, use := range closure.Uses().All() {
		name := ast.VariableName(c.a.src.Text, use.Var())
		if name == self && use.ByRef() {
			recursive = true
			continue
		}
		c.entry(name).escapes = true
	}
	return recursive
}

func (c *closureSites) used(name string) *closureSite {
	site := c.entry(name)
	if site.rebound {
		site.escapes = true
	}
	return site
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

func (c *closureSites) sent(args ast.ArgList) {
	for _, arg := range args.Args().All() {
		if v, ok := ast.As[ast.Variable](arg.Value()); ok && !arg.Unpack() {
			c.used(ast.VariableName(c.a.src.Text, v)).sends++
			continue
		}
		ast.Walk(arg.Value().Node(), c.visit)
	}
}

func (c *closureSites) call(call ast.Call) bool {
	v, ok := ast.As[ast.Variable](call.Callee())
	if !ok {
		ast.Walk(call.Callee().Node(), c.visit)
		c.sent(call.Args())
		return false
	}
	site := c.used(ast.VariableName(c.a.src.Text, v))
	site.calls++
	if call.Args().RestPlaceholder() {
		site.escapes = true
	}
	for _, arg := range call.Args().Args().All() {
		if arg.Unpack() || !arg.Name().IsNil() {
			site.escapes = true
		}
		ast.Walk(arg.Value().Node(), c.visit)
	}
	return false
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
	a.observed(ast.VariableName(a.src.Text, v), func(j int) types.Type {
		if j < len(args) {
			return args[j].typ
		}
		return types.Type{}
	})
}

func (a *Analyzer) sent(variable string, param func() types.Type) {
	if !a.observes(variable) {
		return
	}
	params, _ := a.sentSignature(param())
	a.observed(variable, func(j int) types.Type {
		if j < len(params) {
			return params[j]
		}
		return types.Type{}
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

func (a *Analyzer) observed(name string, param func(j int) types.Type) {
	for i := range a.fn.closures {
		if site := &a.fn.closures[i]; site.name == name && !site.resolved {
			a.observe(site, param)
		}
	}
	if !a.fn.closure {
		return
	}
	body := a.fn.body.Span()
	for i := range a.inferring {
		if site := &a.inferring[i]; site.name == name && site.recursive && site.prev != nil && site.span.Start <= body.Start && body.End <= site.span.End {
			a.observe(site, param)
		}
	}
}

func (a *Analyzer) observe(site *closureSite, param func(j int) types.Type) {
	for j := range site.arity {
		t := param(j)
		if t.IsNil() {
			t = a.arena.Mixed(types.MixedAny)
		}
		if !site.params[j].IsNil() {
			t = a.arena.Union(site.params[j], t)
		}
		site.params[j] = t
	}
}

func (a *Analyzer) usageParams(lambda ast.Expr, params ast.Nodes[ast.Param]) {
	if a.features&FeatureClosureSignaturesFromUsages == 0 {
		return
	}
	for _, site := range a.fn.closures {
		switch {
		case site.at != lambda.Span().Start:
		case site.resolved:
			a.closureParams = a.withDefaults(site.params, params)
		case site.recursive:
			a.closureParams = site.prev
		}
	}
	for _, sent := range a.sends {
		if sent.lambda == lambda.ID() {
			a.closureParams, a.closureReturn = a.withDefaults(sent.params, params), sent.returns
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
	case ast.KindClosure, ast.KindArrowFunction:
		params, returns := a.sentSignature(target())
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
	iterable := a.filter(container, a.iterable)
	if iterable.IsNil() || iterable.Kind() == types.KindNever {
		return types.Type{}
	}
	_, value := a.keyValue(iterable)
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
