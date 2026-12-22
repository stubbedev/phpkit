package analyzer

import (
	"math"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

var untypedLambdaCodes = codes(MissingClosureParameterType, MissingClosureReturnType, MixedArrayOffset)

const msgArrayKeyCoercion = "the key %s may not be one that %s holds"

type handing uint8

const (
	notHanded handing = iota
	handedOver
	handedInArray
	handedBack
)

type lambdaPlace struct {
	hinted   uint32
	assigned uint32
}

type lambdaHead struct {
	hinted uint32
	doc    ast.Span
}

func (a *Analyzer) argumentPlace(d declared, i int, args []argument) lambdaPlace {
	if !a.reports(untypedLambdaCodes) {
		return lambdaPlace{}
	}
	c, ok := a.expectingCallee(d, args)
	if !ok {
		return lambdaPlace{hinted: math.MaxUint32}
	}
	j, ok := c.paramIndex(i, args[i].name)
	if !ok {
		return lambdaPlace{}
	}
	return a.typedPlace(c.params[j].typ, !d.ok || d.member.File().Path() != builtins.Path)
}

func (a *Analyzer) returnedPlace(value ast.Expr) lambdaPlace {
	if value.Kind() != ast.KindClosure && value.Kind() != ast.KindArrowFunction || a.fn.returns.IsNil() || !a.reports(untypedLambdaCodes) {
		return lambdaPlace{}
	}
	return a.typedPlace(a.declaredReturn(), true)
}

func (a *Analyzer) typedPlace(t types.Type, complete bool) lambdaPlace {
	if signature, ok := signatureOf(t); ok {
		return lambdaPlace{hinted: uint32(signature.Len())}
	}
	if complete && a.anyOf(t, isCallable) {
		return lambdaPlace{}
	}
	return lambdaPlace{hinted: math.MaxUint32}
}

func isCallable(t types.Type) bool { return t.Kind() == types.KindCallable }

func (a *Analyzer) lambdaHead(lambda ast.Expr) lambdaHead {
	place := a.closurePlace
	a.closurePlace = lambdaPlace{}
	if !a.reports(untypedLambdaCodes) {
		return lambdaHead{}
	}
	head := lambdaHead{hinted: place.hinted}
	if a.handed == handedInArray {
		head.hinted = math.MaxUint32
	}
	doc, ok := a.tree.DocBefore(lambda.Span().Start)
	if !ok {
		doc, _ = a.tree.DocBefore(place.assigned)
	}
	head.doc = doc
	return head
}

func (a *Analyzer) untypedLambdaParam(p ast.Param, head lambdaHead, i int) {
	if uint32(i) < head.hinted || !p.Type().IsNil() || !a.enabled.has(MissingClosureParameterType) {
		return
	}
	if name := ast.VariableName(a.src.Text, p.Var()); !a.documents(head.doc, token.TextVariablePrefix+name) {
		a.report(named(MissingClosureParameterType, p.Span(), name))
	}
}

func (a *Analyzer) untypedLambdaReturn(declared ast.Type, head lambdaHead, inferred types.Type, at ast.Span) {
	if declared.IsNil() && (a.handed == notHanded || a.handed == handedBack && a.flow.mixedResult) && a.enabled.has(MissingClosureReturnType) && !a.documents(head.doc, phpdoc.TagReturn.String()) {
		a.report(named(MissingClosureReturnType, at, inferred.Describe()))
	}
}

func (a *Analyzer) documents(doc ast.Span, text string) bool {
	return strings.Contains(doc.Text(a.src.Text), text)
}

func (a *Analyzer) mixedKey(array types.Type, d ast.ArrayDimFetch, s *scope) {
	if d.Dim().IsNil() || !a.reports(codes(MixedArrayOffset)) || !isUnknown(array) && !a.allOf(array, isArray) || !a.restsOnUntyped(d.Dim(), s) {
		return
	}
	a.report(named(MixedArrayOffset, d.Span(), d.Array().Span().Text(a.src.Text)))
}

func (a *Analyzer) coercedKey(array, key types.Type, d ast.ArrayDimFetch) {
	if a.quiet > 0 || !a.enabled.has(ArrayKeyCoercion) || !a.anyOf(key, func(k types.Type) bool { return k.Kind() == types.KindArrayKey }) {
		return
	}
	if v, ok := ast.As[ast.Variable](d.Dim()); a.allOf(array, holdsNarrowKeys) && (!ok || !a.provenOffset(ast.VariableName(a.src.Text, v))) {
		a.breach(ArrayKeyCoercion, d.Span(), msgArrayKeyCoercion, key, array)
	}
}

func holdsNarrowKeys(array types.Type) bool {
	if array.Kind() != types.KindArray {
		return array.Kind() == types.KindList
	}
	accepted := array.Key().Kind()
	return accepted == types.KindString || accepted == types.KindInt
}

func (a *Analyzer) restsOnUntyped(e ast.Expr, s *scope) bool {
	switch e.Kind() {
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		return arithmeticOperators[b.Op()] && (a.restsOnUntyped(b.Left(), s) || a.restsOnUntyped(b.Right(), s))
	case ast.KindVariable:
		name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e))
		held, ok := s.get(name)
		return ok && isUnknown(held.typ) && a.keepsArgument(name)
	}
	return false
}

func (a *Analyzer) keepsArgument(name string) bool {
	return (a.takesParameter(name) || a.captures(name)) && !a.provenOffset(name)
}

func (a *Analyzer) captures(name string) bool {
	for _, use := range a.fn.head.uses.All() {
		if ast.VariableName(a.src.Text, use.Var()) == name {
			return true
		}
	}
	return false
}

func (a *Analyzer) takesParameter(name string) bool {
	for i, p := range a.fn.head.params.All() {
		if uint32(i) >= a.fn.head.hinted && ast.VariableName(a.src.Text, p.Var()) == name {
			return true
		}
	}
	return false
}

func (a *Analyzer) provenOffset(name string) bool {
	proven := false
	names := func(n ast.Node) bool {
		v, ok := ast.As[ast.Variable](n)
		proven = proven || ok && ast.VariableName(a.src.Text, v) == name
		return !proven
	}
	ast.Walk(a.fn.body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindIsset:
			ast.Walk(n, names)
		case ast.KindAssign:
			names(ast.Narrow[ast.Assign](n).Target().Node())
		case ast.KindBinary:
			if b := ast.Narrow[ast.Binary](n); b.Op() == token.Coalesce {
				ast.Walk(b.Left(), names)
			}
		}
		return !proven
	})
	return proven
}

func (a *Analyzer) riskyOperand(e ast.Expr, t types.Type) {
	if !t.IsUnion() || !a.reports(codes(RiskyTruthyFalsyComparison)) || !a.insideKnownClass() || a.holdsEveryScalar(t) || t.Benevolent() || e.Kind() == ast.KindTernary || a.untypedCall(e) {
		return
	}
	var decided, open, decidedInt, openInt bool
	for atom := range t.Atoms() {
		if isUnknown(atom) || unresolved(atom) || atom.Kind() == types.KindTemplate {
			return
		}
		clear := isBoolean(atom) || atom.Kind() == types.KindClassString || a.truthOf(atom) != types.MaybeTruthy
		if isInt(atom) {
			decidedInt, openInt = decidedInt || clear, openInt || !clear
			continue
		}
		decided, open = decided || clear, open || !clear
	}
	if (open || openInt) && (decided || decidedInt && !openInt) && !a.assignedFrom(e, a.callsRebound) {
		a.report(named(RiskyTruthyFalsyComparison, e.Span(), t.Describe()))
	}
}

func (a *Analyzer) assignedFrom(e ast.Expr, source func(ast.Expr) bool) bool {
	v, ok := ast.As[ast.Variable](e)
	if !ok || a.fn.body.IsNil() {
		return false
	}
	names, found := []string{ast.VariableName(a.src.Text, v)}, false
	ast.Walk(a.fn.body.Node(), func(n ast.Node) bool {
		if n.Kind() == ast.KindAssign {
			as := ast.Narrow[ast.Assign](n)
			found = found || source(as.Value()) && a.mentions(as.Target(), names)
		}
		return !found
	})
	return found
}

func (a *Analyzer) callsRebound(e ast.Expr) bool {
	call, ok := ast.As[ast.Call](e)
	if !ok {
		return false
	}
	var name ast.Expr
	rebinding := methodBind
	switch callee := call.Callee(); callee.Kind() {
	case ast.KindStaticCall:
		name = ast.Narrow[ast.StaticCall](callee).Name()
	case ast.KindMethodCall:
		name, rebinding = ast.Narrow[ast.MethodCall](callee).Name(), methodBindTo
	default:
		return false
	}
	written, ok := codex.MemberName(name, a.src.Text)
	return ok && strings.EqualFold(written, rebinding)
}

func (a *Analyzer) insideKnownClass() bool {
	if a.fn.class == (codex.Class{}) {
		return true
	}
	at := a.fn.class.Decl().Span()
	for c := range a.fn.class.Decl().File().Classes() {
		if c.Span().Start > at.Start || c.Span().End < at.End || c.Parent() == token.TextNone {
			continue
		}
		if _, ok := a.classNamed(c.Parent()); !ok {
			return false
		}
	}
	return true
}

func (a *Analyzer) untypedCall(e ast.Expr) bool {
	name, _, ok := a.calledFunction(e)
	if !ok {
		return false
	}
	fn, ok := a.cb.Function(name)
	return ok && fn.Type().IsNil()
}

func (a *Analyzer) holdsEveryScalar(t types.Type) bool {
	return a.anyOf(t, isString) && a.anyOf(t, isInt) && a.anyOf(t, isFloat) && a.anyOf(t, isBoolean)
}

func (a *Analyzer) overrideNames(o *overriding) {
	if !a.enabled.has(ParameterNameMismatch) || strings.HasPrefix(o.look.Name(), magicPrefix) {
		return
	}
	child, parent := o.look.Member(), o.prototype.Member()
	if parent.Flags()&symbols.Positional != 0 || strings.EqualFold(o.inherited, token.TextArrayAccess) {
		return
	}
	for i := range min(child.NumParams(), parent.NumParams()) {
		c, p := child.Param(i), parent.Param(i)
		if c.Name() == p.Name() || c.Flags()&symbols.Variadic != 0 || a.inheritsParamName(o.k, o.look.Name(), i, c.Name()) {
			continue
		}
		a.reportFormatted(ParameterNameMismatch, c.Span(), []any{subject{class: o.look.Declaring().Name(), name: o.look.Name()}, c.Name(), p.Name()})
	}
}

func (a *Analyzer) inheritsParamName(k codex.Class, method string, i int, name string) bool {
	for anc := range k.Ancestors() {
		if _, look, ok := a.ancestorMethod(anc, method); ok && i < look.Member().NumParams() && look.Member().Param(i).Name() == name {
			return true
		}
	}
	return false
}
