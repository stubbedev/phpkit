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
	class     codex.Class
	declaring codex.Class
	member    codex.Member
	body      ast.Node
	src       codex.Source
}

type calleeWrites struct {
	lent     []string
	unnamed  bool
	ancestor bool
}

func (c calleeWrites) unknown() bool { return c.unnamed || c.ancestor }

func (c calleeWrites) writes(property string) bool {
	return c.unknown() || slices.Contains(c.lent, property)
}

func (a *Analyzer) calleeWritesOf(k codex.Class, look codex.Lookup) calleeWrites {
	m := look.Member()
	if !m.LendsProperties() && m.Body()&codex.CallsNamedClass == 0 {
		return calleeWrites{}
	}
	a.readsTwin(m.File())
	key := calleeKey{class: k.Name(), member: m}
	if c, ok := a.calleeWrites[key]; ok {
		return c
	}
	c := a.walkCallees(k, look)
	a.calleeWrites[key] = c
	return c
}

// calleeWritesHere leaves a method of another file unread.
func (a *Analyzer) calleeWritesHere(k codex.Class, look codex.Lookup) calleeWrites {
	if look.Member().File() != a.file {
		return calleeWrites{unnamed: true}
	}
	return a.calleeWritesOf(k, look)
}

func (a *Analyzer) calleeWritesAnalysed(k codex.Class, look codex.Lookup) calleeWrites {
	if !a.analysed(look.Member().File().Path()) {
		return calleeWrites{unnamed: true}
	}
	return a.calleeWritesOf(k, look)
}

func (a *Analyzer) walkCallees(k codex.Class, look codex.Lookup) calleeWrites {
	m := look.Member()
	declaring, ok := a.cb.Class(look.Declaring().Name())
	if !ok || !a.readable(m.File()) {
		return calleeWrites{unnamed: true}
	}
	in := a.fileInput(m.File())
	src := codex.Source{Text: in.Src, Names: in.Names, In: declaring.Decl().Enclosing()}
	site := bodySite{class: k, declaring: declaring, member: m, body: declarationAt[ast.Method](in.Tree, m.Span()).Body().Node(), src: src}
	var c calleeWrites
	codex.WalkOwnCode(site.body, func(n ast.Node) bool {
		if call, ok := ast.As[ast.StaticCall](n); ok && a.callsAncestorMethod(site, call) {
			c.ancestor = true
		}
		if !c.unnamed && m.LendsProperties() {
			c.unnamed = !a.lentToCall(site, n, func(property string) { c.lent = addName(c.lent, property) })
		}
		return !c.unnamed
	})
	return c
}

func (a *Analyzer) lentToCall(site bodySite, n ast.Node, lend func(property string)) bool {
	args := handedArgs(n)
	if !lendsOwnState(args, site.src.Text) {
		return true
	}
	targets, resolved := a.siteTargets(site, n)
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

func takesByRef(targets []codex.Member, i int, arg ast.Arg, src string) bool {
	name := token.TextNone
	if !arg.Name().IsNil() {
		name = arg.Name().Span().Text(src)
	}
	for _, target := range targets {
		if p, ok := memberParam(target, i, name); ok && p.Flags()&symbols.ByRef != 0 {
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

func (a *Analyzer) siteTargets(site bodySite, n ast.Node) ([]codex.Member, bool) {
	switch n.Kind() {
	case ast.KindCall:
		fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee())
		if !ok {
			return nil, false
		}
		fn, _, found := a.functionIn(site.src, fetch.Name())
		return []codex.Member{fn}, found
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		classes, ok := a.siteReceivers(site, call.Object())
		if !ok {
			return nil, false
		}
		return methodsNamed(classes, call.Name(), site.src.Text)
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](n)
		class, ok := a.siteClass(site, call.Class())
		if !ok {
			return nil, false
		}
		return methodsNamed([]codex.Class{class}, call.Name(), site.src.Text)
	case ast.KindNew:
		class, ok := a.siteCreated(site, ast.Narrow[ast.New](n))
		if !ok {
			return nil, false
		}
		constructor, found := class.Method(token.TextConstructor)
		if !found {
			return nil, true
		}
		return []codex.Member{constructor.Member()}, true
	}
	return nil, false
}

func methodsNamed(classes []codex.Class, name ast.Expr, src string) ([]codex.Member, bool) {
	id, ok := ast.As[ast.IdentifierExpr](name)
	if !ok {
		return nil, false
	}
	targets := make([]codex.Member, 0, len(classes))
	for _, k := range classes {
		look, found := k.Method(id.Span().Text(src))
		if !found {
			return nil, false
		}
		targets = append(targets, look.Member())
	}
	return targets, true
}

func (a *Analyzer) siteClass(site bodySite, e ast.Expr) (codex.Class, bool) {
	if codex.IsThis(e, site.src.Text) {
		return site.class, true
	}
	ref, ok := codex.ClassOf(e, site.src)
	switch {
	case !ok:
		return codex.Class{}, false
	case strings.EqualFold(ref.Name, site.declaring.Name()):
		return site.class, true
	}
	return a.cb.Class(ref.Name)
}

func (a *Analyzer) siteCreated(site bodySite, created ast.New) (codex.Class, bool) {
	if !created.Anonymous().IsNil() {
		return codex.Class{}, false
	}
	return a.siteClass(site, created.Class())
}

func (a *Analyzer) siteReceivers(site bodySite, object ast.Expr) ([]codex.Class, bool) {
	if codex.IsThis(object, site.src.Text) {
		return []codex.Class{site.class}, true
	}
	var declared types.Type
	switch object.Kind() {
	case ast.KindVariable:
		name := ast.VariableName(site.src.Text, ast.Narrow[ast.Variable](object))
		uses, kept := site.receiverUses(name)
		param, isParam := parameterNamed(site.member, name)
		switch {
		case !kept:
			return nil, false
		case !isParam && uses.assignments == 1:
			return a.siteReceivers(site, uses.value)
		case isParam && uses.assignments == 0 && param.Flags()&(symbols.ByRef|symbols.Variadic) == 0:
			declared = param.Type()
		}
	case ast.KindNew:
		class, ok := a.siteCreated(site, ast.Narrow[ast.New](object))
		return []codex.Class{class}, ok
	case ast.KindPropertyFetch:
		fetch := ast.Narrow[ast.PropertyFetch](object)
		name, named := ast.As[ast.IdentifierExpr](fetch.Name())
		if !named || !codex.IsThis(fetch.Object(), site.src.Text) {
			return nil, false
		}
		look, ok := site.class.Property(name.Span().Text(site.src.Text))
		if !ok {
			return nil, false
		}
		declared = look.Member().Type()
	}
	if declared.IsNil() {
		return nil, false
	}
	classes := make([]codex.Class, 0, declared.NumAtoms())
	for atom := range declared.Atoms() {
		if atom.Kind() == types.KindNull {
			continue
		}
		if atom.Kind() != types.KindNamed {
			return nil, false
		}
		k, ok := a.cb.Class(atom.Class())
		if !ok {
			return nil, false
		}
		classes = append(classes, k)
	}
	return classes, true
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

func (site bodySite) receiverUses(variable string) (objectUses, bool) {
	var held []ast.NodeID
	var uses objectUses
	kept := true
	ast.Walk(site.body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindAssign:
			as := ast.Narrow[ast.Assign](n)
			if v, ok := ast.As[ast.Variable](as.Target()); ok && ast.VariableName(site.src.Text, v) == variable && as.Op() == token.Equals && !as.ByRef() {
				held = append(held, v.ID())
				uses = objectUses{value: as.Value(), assignments: uses.assignments + 1}
			}
		case ast.KindMethodCall:
			held = append(held, ast.Narrow[ast.MethodCall](n).Object().ID())
		case ast.KindPropertyFetch:
			held = append(held, ast.Narrow[ast.PropertyFetch](n).Object().ID())
		case ast.KindVariableVariable:
			kept = false
		case ast.KindVariable:
			kept = kept && (ast.VariableName(site.src.Text, ast.Narrow[ast.Variable](n)) != variable || slices.Contains(held, n.ID()))
		case ast.KindCall:
			callee := ast.Narrow[ast.Call](n).Callee().Span().Text(site.src.Text)
			kept = kept && !strings.EqualFold(callee[strings.LastIndexByte(callee, token.CharBackslash)+1:], token.TextExtract)
		}
		return kept
	})
	return uses, kept
}

func (a *Analyzer) callsAncestorMethod(site bodySite, call ast.StaticCall) bool {
	class, ok := a.siteClass(site, call.Class())
	if !ok || strings.EqualFold(class.Name(), site.class.Name()) || !site.class.Extends(class.Name()) {
		return false
	}
	targets, found := methodsNamed([]codex.Class{class}, call.Name(), site.src.Text)
	return !found || targets[0].Flags()&symbols.Static == 0
}

func declarationAt[T ast.View[T]](tree *ast.File, at ast.Span) T {
	var found T
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if decl, ok := ast.As[T](n); ok && decl.Span() == at {
			found = decl
		}
		span := n.Span()
		return found.IsNil() && span.Start <= at.Start && at.End <= span.End
	})
	return found
}
