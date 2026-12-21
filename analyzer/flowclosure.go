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
	signature, ok := signatureOf(param())
	a.observed(variable, func(j int) types.Type {
		if ok && j < signature.Len() {
			return signature.At(j).ParamType()
		}
		return types.Type{}
	})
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

func (a *Analyzer) usageParams(lambda ast.Expr) {
	for _, site := range a.fn.closures {
		switch {
		case site.at != lambda.Span().Start:
		case site.resolved:
			a.closureParams = site.params
		case site.recursive:
			a.closureParams = site.prev
		}
	}
}
