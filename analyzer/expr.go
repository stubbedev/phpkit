package analyzer

import (
	"math"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

var compoundOps = [token.NumKinds]token.Kind{
	token.PlusEqual: token.Plus, token.MinusEqual: token.Minus, token.MulEqual: token.Asterisk, token.DivEqual: token.Slash,
	token.ConcatEqual: token.Dot, token.ModEqual: token.Percent, token.AndEqual: token.Ampersand, token.OrEqual: token.BitwiseOr,
	token.XorEqual: token.BitwiseXor, token.ShiftLeftEqual: token.ShiftLeft, token.ShiftRightEqual: token.ShiftRight,
	token.CoalesceEqual: token.Coalesce, token.PowEqual: token.Pow,
}

var casts = [token.NumKinds]func(*types.Arena) types.Type{
	token.ArrayCast: func(a *types.Arena) types.Type {
		return a.Array(a.ArrayKey(), a.Mixed(types.MixedAny), types.MaybeEmpty)
	},
	token.UnsetCast: (*types.Arena).Null,
	token.VoidCast:  (*types.Arena).Void,
}

func (a *Analyzer) objectCast(operand types.Type) types.Type {
	plain := a.arena.Named(token.TextStdClass, types.Exact)
	if isUnknown(operand) {
		return plain
	}
	return a.arena.Map(operand, func(atom types.Type) (types.Type, bool) {
		switch {
		case isObject(atom):
			return atom, true
		case atom.Kind() == types.KindShape && !atom.Unsealed() && namesProperties(atom):
			return a.arena.Intersection(a.arena.ObjectShape(slices.Collect(atom.Elems()), false), plain), true
		}
		return plain, true
	})
}

func namesProperties(shape types.Type) bool {
	for item := range shape.Elems() {
		if _, named := item.Key().StringValue(); !named {
			return false
		}
	}
	return shape.Len() > 0
}

func (a *Analyzer) arrayCast(operand types.Type) types.Type {
	if operand.Explicit() {
		return a.explicitMixedArray()
	}
	if isUnknown(operand) {
		return casts[token.ArrayCast](a.arena)
	}
	return a.arena.Map(operand, func(atom types.Type) (types.Type, bool) {
		switch {
		case isArray(atom):
			return atom, true
		case atom.Kind() == types.KindNull:
			return a.arena.Shape(types.ShapeSpec{}), true
		case isScalar(atom):
			return a.arena.Shape(types.ShapeSpec{Items: []types.Type{a.arena.ShapeItem(a.arena.IntLit(0), atom, false)}, List: true}), true
		}
		return casts[token.ArrayCast](a.arena), true
	})
}

func (a *Analyzer) explicitMixedArray() types.Type {
	return a.arena.Array(a.arena.ArrayKey(), a.arena.ExplicitMixed(), types.MaybeEmpty)
}

func (a *Analyzer) exprs(es ast.Nodes[ast.Expr], s *scope) {
	for _, e := range es.All() {
		a.expr(e, s)
	}
}

func (a *Analyzer) expr(e ast.Expr, s *scope) types.Type {
	if e.IsNil() {
		return types.Type{}
	}
	used := !slices.Contains(a.flow.unused[a.flow.unusedAt:], e.ID())
	t := a.settle(e, s)
	if a.rec != nil {
		a.rec.expr(e, t)
	}
	if used && a.enabled.has(VoidResultUsed) && a.anyOf(t, isVoid) && a.allOf(t, voidOrNull) {
		a.voidUsed(e, t, s)
	}
	return t
}

func isVoid(atom types.Type) bool { return atom.Kind() == types.KindVoid }

func voidOrNull(atom types.Type) bool { return isVoid(atom) || isNull(atom) }

func (a *Analyzer) voidUsed(e ast.Expr, t types.Type, s *scope) {
	var callee ast.Node
	var receiver ast.Expr
	nullsafe := false
	switch e.Kind() {
	case ast.KindCall:
		callee = ast.Narrow[ast.Call](e).Callee().Node()
		receiver = ast.Narrow[ast.Call](e).Callee()
	case ast.KindMethodCall:
		m := ast.Narrow[ast.MethodCall](e)
		callee, receiver, nullsafe = m.Name().Node(), m.Object(), m.Nullsafe()
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](e)
		callee, receiver = c.Name().Node(), c.Class()
	default:
		return
	}
	if !nullsafe {
		void, nullable := isVoid(t), a.nullable(receiver, s)
		if a.strict&StrictNulls != 0 && (nullable || !void) || !nullable && !void {
			return
		}
	}
	a.report(named(VoidResultUsed, e.Span(), callee.Span().Text(a.src.Text)))
}

func (a *Analyzer) nullable(receiver ast.Expr, s *scope) bool {
	if a.namedClass(receiver) {
		return false
	}
	a.quiet++
	defer func() { a.quiet-- }()
	return a.anyOf(a.expr(receiver, s), isNull)
}

func (a *Analyzer) magicConst(c ast.MagicConst) types.Type {
	a.magicContext(c, a.magicScope())
	src := a.src
	if a.traitScope() {
		src.In.Kind = symbols.Trait
	}
	return codex.MagicConstType(a.arena, c, src)
}

func (a *Analyzer) exprType(e ast.Expr, s *scope) types.Type {
	ar := a.arena
	switch e.Kind() {
	case ast.KindLiteral:
		return codex.LiteralType(ar, ast.Narrow[ast.Literal](e), a.src.Text)
	case ast.KindInterpolatedString:
		return a.interpolated(ast.Narrow[ast.InterpolatedString](e), s)
	case ast.KindMagicConst:
		return a.magicConst(ast.Narrow[ast.MagicConst](e))
	case ast.KindVariable:
		return a.variable(ast.Narrow[ast.Variable](e), s)
	case ast.KindVariableVariable:
		v := ast.Narrow[ast.VariableVariable](e)
		a.expr(v.Name(), s)
		if key, ok := a.dynamicKey(v); ok {
			held, _ := s.get(key)
			return held.typ
		}
	case ast.KindAssign:
		return a.assignExpr(ast.Narrow[ast.Assign](e), s)
	case ast.KindArray:
		return a.array(ast.Narrow[ast.Array](e), s)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		return a.binary(b.Op().Canonical(), b.Left(), b.Right(), s)
	case ast.KindUnary:
		return a.unary(ast.Narrow[ast.Unary](e), s)
	case ast.KindPostfix:
		p := ast.Narrow[ast.Postfix](e)
		operand := a.expr(p.Operand(), s)
		a.stepOperand(p.Op(), operand, p.Span())
		return operand
	case ast.KindTernary:
		return a.ternary(ast.Narrow[ast.Ternary](e), s)
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](e)
		operand := a.expr(c.Operand(), s)
		switch c.Token() {
		case token.StringCast:
			a.convertsToString(operand, conversionCast, c.Span())
			return ar.ToString(operand)
		case token.IntCast:
			a.convertsMixed(operand, conversionIntCast, c.Span())
			return ar.ToInt(operand)
		case token.FloatCast:
			a.convertsMixed(operand, conversionFloatCast, c.Span())
			return ar.ToFloat(operand)
		case token.BoolCast:
			return ar.ToBool(operand)
		case token.ArrayCast:
			return a.arrayCast(operand)
		case token.ObjectCast:
			return a.objectCast(operand)
		}
		if build := casts[c.Token()]; build != nil {
			return build(ar)
		}
	case ast.KindInstanceOf:
		i := ast.Narrow[ast.InstanceOf](e)
		a.expr(i.Operand(), s)
		target, _ := a.class(i.Class(), s)
		a.instanceTarget(i.Class(), target.source)
		return ar.Bool()
	case ast.KindIsset:
		outer := a.enterUndefinedRead(issetRead)
		vars := ast.Narrow[ast.Isset](e).Vars()
		a.exprs(vars, s)
		a.leaveUndefinedRead(outer)
		if a.reports(setCodes) {
			for _, v := range vars.All() {
				a.checkSet(v, issetCheck, s)
			}
		}
		return ar.Bool()
	case ast.KindEmpty:
		outer := a.enterUndefinedRead(issetRead)
		operand := ast.Narrow[ast.Empty](e).Operand()
		a.expr(operand, s)
		a.leaveUndefinedRead(outer)
		if a.reports(setCodes) {
			a.checkSet(operand, emptyCheck, s)
		}
		return ar.Bool()
	case ast.KindInclude:
		a.expr(ast.Narrow[ast.Include](e).Operand(), s)
	case ast.KindEval:
		a.expr(ast.Narrow[ast.Eval](e).Operand(), s)
	case ast.KindExit:
		a.args(ast.Narrow[ast.Exit](e).Args(), s)
		return ar.Never()
	case ast.KindPrint:
		p := ast.Narrow[ast.Print](e)
		a.convertsToString(a.expr(p.Operand(), s), token.Print.Text(), p.Span())
		return ar.IntLit(1)
	case ast.KindClone:
		c := ast.Narrow[ast.Clone](e)
		a.args(c.Args(), s)
		cloned := a.expr(c.Operand(), s)
		if cloned.IsNil() {
			return cloned
		}
		return a.check.Intersect(ar, cloned, ar.Object())
	case ast.KindThrow:
		operand := ast.Narrow[ast.Throw](e).Operand()
		outer := a.flow.throwing
		a.flow.throwing = operand.ID()
		a.thrown(a.expr(operand, s), operand.Span(), s)
		a.flow.throwing = outer
		return ar.Never()
	case ast.KindYield:
		y := ast.Narrow[ast.Yield](e)
		key := a.yieldedPart(y.Key(), a.expr(y.Key(), s), (*types.Arena).Int)
		value := a.yieldedPart(y.Value(), a.sendExpr(y.Value(), s, a.yieldTarget), (*types.Arena).Null)
		a.yielded(y, key, value)
		a.generate(key, value)
		return a.generatorPart(a.expand(a.fn.returns), generatorSend)
	case ast.KindYieldFrom:
		from := a.expr(ast.Narrow[ast.YieldFrom](e).Operand(), s)
		a.generate(a.keyValue(from))
		return a.generatorPart(from, generatorReturn)
	case ast.KindCall:
		return a.callEffect(e, a.written(a.call(ast.Narrow[ast.Call](e), s), s))
	case ast.KindNew:
		return a.callEffect(e, a.written(a.newExpr(ast.Narrow[ast.New](e), s), s))
	case ast.KindMethodCall:
		return a.callEffect(e, a.written(a.methodCall(ast.Narrow[ast.MethodCall](e), s), s))
	case ast.KindStaticCall:
		return a.callEffect(e, a.written(a.staticCall(ast.Narrow[ast.StaticCall](e), s), s))
	case ast.KindPropertyFetch:
		return a.propertyFetch(ast.Narrow[ast.PropertyFetch](e), s)
	case ast.KindStaticPropertyFetch:
		return a.staticPropertyFetch(ast.Narrow[ast.StaticPropertyFetch](e), s)
	case ast.KindClassConstFetch:
		return a.classConstFetch(ast.Narrow[ast.ClassConstFetch](e), s)
	case ast.KindConstFetch:
		return a.constFetch(ast.Narrow[ast.ConstFetch](e), s)
	case ast.KindArrayDimFetch:
		return a.dimFetch(ast.Narrow[ast.ArrayDimFetch](e), s)
	case ast.KindClosure:
		c := ast.Narrow[ast.Closure](e)
		a.usageParams(e, c.Params())
		a.implicitlyNullableParams(c.Params())
		return a.closure(c, s)
	case ast.KindArrowFunction:
		f := ast.Narrow[ast.ArrowFunction](e)
		a.usageParams(e, f.Params())
		a.implicitlyNullableParams(f.Params())
		return a.arrow(f, s)
	case ast.KindMatch:
		return a.match(ast.Narrow[ast.Match](e), s)
	}
	return types.Type{}
}

func (a *Analyzer) written(result types.Type, s *scope) types.Type {
	for _, w := range a.outs {
		s.set(w.variable, w.typ)
	}
	for _, w := range a.overwritten {
		s.setPath(w.variable, w.typ)
	}
	a.outs, a.overwritten = a.outs[:0], a.overwritten[:0]
	return result
}

func (a *Analyzer) global(name string) types.Type {
	for _, e := range a.hooks.globals {
		if t, ok := e.Global(a.arena, name); ok {
			return t
		}
	}
	return a.arena.Mixed(types.MixedAny)
}

func (a *Analyzer) variable(v ast.Variable, s *scope) types.Type {
	name := ast.VariableName(a.src.Text, v)
	got, ok := s.get(name)
	switch {
	case !ok && name == token.TextThis && a.fn.subject.name == token.TextNone && !a.fn.lambda:
		a.report(named(PossiblyUndefinedVariable, v.Span(), name))
		return types.Type{}
	case !ok && name == token.TextThis:
		a.report(named(UndefinedVariable, v.Span(), name))
		return types.Type{}
	case !ok && superglobals[name]:
		return a.explicitMixedArray()
	case !ok && s.extracted():
		return types.Type{}
	case !ok && v.ID() == a.createdRoot:
		return types.Type{}
	case !ok:
		a.report(named(UndefinedVariable, v.Span(), name))
		return types.Type{}
	case got.maybe && v.ID() != a.createdRoot:
		a.report(named(PossiblyUndefinedVariable, v.Span(), name))
	}
	return got.typ
}

func (a *Analyzer) assignExpr(as ast.Assign, s *scope) types.Type {
	op := as.Op()
	if op == token.Equals {
		branched := as.Target().Kind() == ast.KindVariable && as.Value().Kind() == ast.KindTernary
		if branched {
			a.branchTarget = as.Target()
		}
		a.newForProperty(as, s)
		var before *scope
		dynamic, perName := a.readsOwnName(as)
		if perName {
			before = a.clone(s)
		}
		outer := a.assigning
		a.assigning = a.assignmentOf(as)
		value := a.assignedValue(as, s)
		a.assigning = outer
		a.annotationOfAssigned(as, value, s)
		if perName {
			a.assignPerName(dynamic, dynamicValue{expr: as.Value(), typ: value, before: before}, s)
			a.release(before)
			return value
		}
		if !branched || !a.branchTarget.IsNil() {
			a.branchTarget = ast.Expr{}
			a.assignHeld(as, a.annotatedTarget(as.Target(), value), s)
		}
		a.rememberCondition(as, s)
		return value
	}
	if op == token.CoalesceEqual {
		outer := a.silence(silencedByIsset)
		current := a.expr(as.Target(), s)
		a.silent = outer
		a.checkSet(as.Target(), coalesceCheck, s)
		a.newForProperty(as, s)
		assigned := a.expr(as.Value(), s)
		a.checkCoalescedOffsetValue(as.Target(), assigned, s)
		value := a.arena.Union(a.without(current, types.KindNull), a.orMixed(assigned))
		values := a.silence(codes(InvalidOffsetValue))
		a.assignRead(as.Target(), value, s)
		a.silent = values
		return value
	}
	silenced := codes(InvalidOffsetWrite, InvalidArrayAccess)
	if a.compoundOffsetMaybeHeld(as.Target(), s) {
		silenced = codes(InvalidArrayAccess)
	}
	value := a.binary(compoundOps[op], as.Target(), as.Value(), s)
	outer := a.silence(silenced)
	a.assignRead(as.Target(), value, s)
	a.silent = outer
	return value
}

func (a *Analyzer) newForProperty(as ast.Assign, s *scope) {
	if as.Value().Kind() == ast.KindNew {
		a.newProperty = a.targetPropertyType(as.Target(), s)
	}
}

func (a *Analyzer) assignedValue(as ast.Assign, s *scope) types.Type {
	switch as.Target().Kind() {
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return a.sendExpr(as.Value(), s, func() types.Type { return a.targetPropertyType(as.Target(), s) })
	}
	return a.expr(as.Value(), s)
}

func (a *Analyzer) assignRead(target ast.Expr, value types.Type, s *scope) {
	if d, ok := ast.As[ast.ArrayDimFetch](target); ok {
		a.checkFailedContainers(d, s)
	}
	outer := a.silence(readTargetCodes)
	a.assign(target, value, s)
	a.silent = outer
}

func (a *Analyzer) assignVariableVariable(v ast.VariableVariable, s *scope, valueOf func(name string) types.Type) {
	a.quiet++
	name := a.expr(v.Name(), s)
	a.quiet--
	names, named := literalStrings(name)
	if !named {
		names = s.names()
	}
	for _, n := range names {
		switch {
		case n == token.TextThis:
		case named && len(names) == 1:
			s.set(n, a.annotated(n, valueOf(n)))
		default:
			a.assignPossibly(n, valueOf(n), s)
		}
	}
}

func (a *Analyzer) dynamicKey(v ast.VariableVariable) (string, bool) {
	variable, ok := ast.As[ast.Variable](v.Name())
	if !ok || a.fn.lambda {
		return token.TextNone, false
	}
	key := variable.Span().Text(a.src.Text)
	name, prefixed := strings.CutPrefix(key, token.TextVariablePrefix)
	return key, prefixed && name == ast.VariableName(a.src.Text, variable)
}

func (a *Analyzer) readsOwnName(as ast.Assign) (ast.VariableVariable, bool) {
	target, ok := ast.As[ast.VariableVariable](as.Target())
	if !ok || as.ByRef() {
		return target, false
	}
	own, ok := a.dynamicKey(target)
	reads := false
	if ok {
		ast.Walk(as.Value(), func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindClosure, ast.KindArrowFunction:
				return false
			case ast.KindVariableVariable:
				key, keyed := a.dynamicKey(ast.Narrow[ast.VariableVariable](n))
				reads = reads || keyed && key == own
			}
			return !reads && !isDeclaration(n)
		})
	}
	return target, reads
}

type dynamicValue struct {
	expr   ast.Expr
	typ    types.Type
	before *scope
}

func (a *Analyzer) assignPerName(target ast.VariableVariable, value dynamicValue, s *scope) {
	key, _ := a.dynamicKey(target)
	a.assignVariableVariable(target, s, func(name string) types.Type {
		held, ok := a.heldBefore(name, value.before, s)
		if !ok {
			return value.typ
		}
		own := a.evaluatedWith(variable{name: key, typ: held.typ, alias: held.alias, path: true}, value)
		current, defined := s.get(name)
		if defined && (isUnknown(own) || isUnknown(current.typ) || !a.check.Contains(current.typ, own)) {
			return value.typ
		}
		return own
	})
}

func (a *Analyzer) heldBefore(name string, before, after *scope) (variable, bool) {
	i := before.find(name)
	if i < 0 {
		return variable{typ: a.arena.Null()}, a.presenceOf(name, before) == absent && a.presenceOf(name, after) == absent
	}
	held := &before.vars[i]
	if held.alias == 0 {
		a.flow.aliases++
		held.alias = a.flow.aliases
	}
	if held.maybe {
		return variable{typ: a.either(held.typ, a.arena.Null()), alias: held.alias}, true
	}
	return *held, true
}

func (a *Analyzer) evaluatedWith(own variable, value dynamicValue) types.Type {
	defer a.observing()()
	fn, base, throws := a.fn, a.flow.base, a.openThrows()
	a.flow.base = len(a.flow.catches)
	s := a.clone(value.before)
	s.vars = append(s.vars, own)
	t := a.expr(value.expr, s)
	a.release(s)
	a.closeThrows(throws)
	a.fn, a.flow.base = fn, base
	return t
}

func literalStrings(t types.Type) ([]string, bool) {
	if t.IsNil() {
		return nil, false
	}
	names := make([]string, 0, t.NumAtoms())
	for atom := range t.Atoms() {
		if atom.Kind() != types.KindStringLit {
			return nil, false
		}
		names = append(names, atom.Literal())
	}
	return names, true
}

func (a *Analyzer) assignHeld(as ast.Assign, value types.Type, s *scope) {
	v, ok := ast.As[ast.Variable](as.Target())
	if !ok {
		a.assign(as.Target(), value, s)
		return
	}
	origin := a.held(as.Value(), s)
	a.assign(as.Target(), value, s)
	name := ast.VariableName(a.src.Text, v)
	a.linkObjectAlias(as.Target(), as.Value(), true, s)
	if object, ok := a.objectPath(cloned(as.Value())); ok && object != name {
		s.copyMethodGuards(s, object, name)
	}
	if isCall(origin) && !a.heldThrough(origin, name, s) {
		s.hold(name, origin)
	}
}

func cloned(e ast.Expr) ast.Expr {
	if c, ok := ast.As[ast.Clone](e); ok {
		return c.Operand()
	}
	return e
}

func (a *Analyzer) assignTarget(target ast.Expr, value types.Type, s *scope) {
	switch target.Kind() {
	case ast.KindVariable:
		name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](target))
		s.set(name, a.annotated(name, value))
	case ast.KindVariableVariable:
		a.assignVariableVariable(ast.Narrow[ast.VariableVariable](target), s, func(string) types.Type { return value })
	case ast.KindArray, ast.KindList:
		a.destructure(target, value, s)
	case ast.KindPropertyFetch:
		a.assignProperty(ast.Narrow[ast.PropertyFetch](target), value, s)
	case ast.KindStaticPropertyFetch:
		a.assignStaticProperty(ast.Narrow[ast.StaticPropertyFetch](target), value, s)
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](target)
		v, ok := ast.As[ast.Variable](d.Array())
		if !ok {
			inner, nested := ast.As[ast.ArrayDimFetch](d.Array())
			var before *scope
			if nested && !rewritable(inner) && dimRooted(inner) {
				before = a.clone(s)
			}
			outer := a.silence(missingOffsetCodes)
			container := a.createdBy(d.Array(), s)
			key := a.expr(d.Dim(), s)
			a.silent = outer
			a.offsetWrite(d, container, key, value, s)
			if a.rec != nil {
				a.rec.expr(target, value)
			}
			if nested && rewritable(inner) {
				held := a.heldForWrite(inner, container, s)
				a.writeBackOffset(offsetWritten{d, container, key, value}, held, s)
				a.rememberOffset(d, key, value, s)
				return
			}
			if before != nil {
				a.storeThrough(inner, a.stored(d, a.heldForWrite(inner, container, before), key, value), before, s)
				a.release(before)
				return
			}
			if p, ok := ast.As[ast.PropertyFetch](d.Array()); ok && !container.IsNil() {
				a.quiet++
				object := a.expr(p.Object(), s)
				a.quiet--
				if object.Kind() == types.KindNamed {
					if k, ok := a.classNamed(object.Class()); ok {
						name, _ := memberName(p.Name(), a.src.Text)
						a.offsetWrittenProperty(writtenProperty{p.Expr(), k, object, name}, offsetWritten{d, container, key, value}, s)
					}
				}
				if path, ok := a.pathOf(d.Array()); ok {
					a.rewriteOffset(dimWrite{container: path, array: container, key: a.arena.CastKey(key)}, s, func() {
						stored := a.stored(d, container, key, value)
						if !isUnknown(stored) {
							stored = a.storedProperty(object, p, stored)
						}
						s.writeObjectPath(path, stored, s.rewritePath)
					})
					a.rememberOffset(d, key, value, s)
				}
				a.rememberOffset(d, key, value, s)
				return
			}
			if p, ok := ast.As[ast.StaticPropertyFetch](d.Array()); ok && !container.IsNil() {
				target, known := a.class(p.Class(), s)
				if v, named := ast.As[ast.Variable](p.Name()); known && named {
					name := ast.VariableName(a.src.Text, v)
					a.offsetWrittenProperty(writtenProperty{p.Expr(), target.class, a.arena.Named(target.class.Name(), types.Exact), name}, offsetWritten{d, container, key, value}, s)
				}
			}
			if path, ok := a.pathOf(d.Array()); ok && !container.IsNil() {
				a.rewriteOffset(dimWrite{container: path, array: container, key: a.arena.CastKey(key)}, s, func() {
					s.forget(path)
					s.narrowPath(path, a.stored(d, container, key, value))
				})
				return
			}
			if r, ok := root(target); ok {
				s.mutateObject(ast.VariableName(a.src.Text, r), everyPath)
			}
			return
		}
		name := ast.VariableName(a.src.Text, v)
		current, found := s.get(name)
		if found && current.typ.IsNil() {
			a.expr(d.Dim(), s)
			return
		}
		if a.rec != nil {
			a.rec.expr(d.Array(), current.typ)
		}
		var key types.Type
		if !d.Dim().IsNil() {
			key = a.expr(d.Dim(), s)
		}
		_, tracked := a.pathType(target, s)
		a.offsetWrite(d, current.typ, key, value, s)
		a.rewriteOffset(dimWrite{container: name, array: current.typ, key: a.arena.CastKey(key)}, s, func() {
			if a.allOf(current.typ, isObject) && a.allOf(current.typ, a.offsetAccessible) {
				s.mutateObject(name, everyPath)
				return
			}
			if existing, ok := a.existingElement(current.typ, key, value); tracked && ok {
				s.set(name, existing)
				return
			}
			s.set(name, a.stored(d, current.typ, key, value))
		})
		if path, ok := a.pathOf(target); ok && !value.IsNil() {
			s.narrowPath(path, value)
		}
		a.rememberOffset(d, key, value, s)
	default:
		a.expr(target, s)
	}
}

func (a *Analyzer) createdBy(written ast.Expr, s *scope) types.Type {
	outer := a.createdRoot
	defer func() { a.createdRoot = outer }()
	if d, ok := ast.As[ast.ArrayDimFetch](written); ok && dimRooted(d) {
		v, _ := root(written)
		a.createdRoot = v.ID()
	}
	return a.expr(written, s)
}

func dimRooted(d ast.ArrayDimFetch) bool {
	switch inner := d.Array(); inner.Kind() {
	case ast.KindVariable:
		return true
	case ast.KindArrayDimFetch:
		return dimRooted(ast.Narrow[ast.ArrayDimFetch](inner))
	}
	return false
}

func (a *Analyzer) storeThrough(d ast.ArrayDimFetch, value types.Type, before, s *scope) {
	keys := a.clone(before)
	a.quiet++
	var key types.Type
	if !d.Dim().IsNil() {
		key = a.expr(d.Dim(), keys)
	}
	inner, nested := ast.As[ast.ArrayDimFetch](d.Array())
	var container types.Type
	if nested {
		container = a.heldForWrite(inner, a.expr(d.Array(), keys), keys)
	}
	a.quiet--
	a.release(keys)
	if nested {
		a.storeThrough(inner, a.stored(d, container, key, value), before, s)
		return
	}
	name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](d.Array()))
	current, _ := s.get(name)
	a.rewriteOffset(dimWrite{container: name, array: current.typ, key: a.arena.CastKey(key)}, s, func() {
		s.set(name, a.stored(d, current.typ, key, value))
	})
}

func rewritable(d ast.ArrayDimFetch) bool {
	if !d.Dim().IsNil() && !pure(d.Dim()) {
		return false
	}
	switch inner := d.Array(); inner.Kind() {
	case ast.KindVariable:
		return true
	case ast.KindArrayDimFetch:
		return rewritable(ast.Narrow[ast.ArrayDimFetch](inner))
	}
	return pathable(d.Array())
}

func pure(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindVariable, ast.KindLiteral, ast.KindConstFetch, ast.KindClassConstFetch:
		return true
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		return pure(b.Left()) && pure(b.Right())
	case ast.KindPropertyFetch:
		return pathable(e)
	}
	return false
}

func element(t types.Type) types.Type {
	if t.Kind() == types.KindNever {
		return types.Type{}
	}
	return t
}

func (a *Analyzer) stored(d ast.ArrayDimFetch, container, key, value types.Type) types.Type {
	if container.Kind() == types.KindMixed {
		return container
	}
	failed := a.arena.Mixed(types.MixedAny)
	if !container.IsNil() && container.Kind() != types.KindNever {
		if container = a.offsetReceiver(container); container.Kind() == types.KindNever {
			return failed
		}
	}
	if a.anyOf(container, stringLike) && (d.Dim().IsNil() || !a.integerKey(key)) {
		container = a.filter(container, func(atom types.Type) bool { return !stringLike(atom) })
		switch {
		case container.Kind() != types.KindNever:
		case !d.Dim().IsNil() && key.IsNil():
			return types.Type{}
		default:
			return failed
		}
	}
	if !a.allOf(container, isObject) && a.spoiledByWrite(d, container, key, value) {
		return failed
	}
	if d.Dim().IsNil() {
		return a.appended(container, value)
	}
	return a.withElement(container, a.arena.CastKey(key), value)
}

func (a *Analyzer) offsetReceiver(container types.Type) types.Type {
	accessible := func(atom types.Type) bool {
		return stringLike(atom) || atom.Kind() == types.KindIterable || !isScalar(atom) && a.offsetAccessible(atom)
	}
	receiver := a.filter(container, func(atom types.Type) bool { return accessible(atom) || a.maybeOffsetAccessible(atom) })
	if a.allOf(receiver, accessible) {
		return receiver
	}
	return a.arena.Map(receiver, func(atom types.Type) (types.Type, bool) {
		if accessible(atom) {
			return atom, true
		}
		return a.arena.Intersection(atom, a.arena.Named(token.TextArrayAccess, types.Exact)), true
	})
}

func (a *Analyzer) integerKey(key types.Type) bool {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = a.receivers(key, a.typeBuf)
	return !key.IsNil() && !slices.ContainsFunc(a.typeBuf[mark:], func(atom types.Type) bool { return !isInt(atom) })
}

func neverInteger(key types.Type) bool {
	return !isInt(key) && scalarOrNull(key) || isArray(key) || isObject(key)
}

func (a *Analyzer) heldForWrite(d ast.ArrayDimFetch, held types.Type, s *scope) types.Type {
	held = element(held)
	if held.Kind() == types.KindMixed || !held.IsNil() && a.allOf(held, isArray) {
		return held
	}
	if _, known := a.pathType(d.Expr(), s); known {
		return held
	}
	a.quiet++
	outer := a.expr(d.Array(), s)
	key := a.expr(d.Dim(), s)
	a.quiet--
	switch {
	case outer.Kind() == types.KindMixed:
		return outer
	case held.IsNil():
		return held
	}
	if _, known := a.literalPathType(d, key, s); known || a.offsetExists(outer, key) || a.anyOf(outer, isObject) {
		return held
	}
	return a.arena.Union(held, a.arena.Shape(types.ShapeSpec{}))
}

func (a *Analyzer) withElement(array, key, value types.Type) types.Type {
	ar := a.arena
	if key.IsNil() {
		key = ar.Mixed(types.MixedAny)
	}
	if value.IsNil() {
		value = ar.Mixed(types.MixedAny)
	}
	if array.IsNil() {
		return a.vivified(key, value)
	}
	return ar.Map(array, func(atom types.Type) (types.Type, bool) {
		switch {
		case vivifies(atom):
			return a.vivified(key, value), true
		case isObject(atom):
			return atom, true
		case stringLike(atom):
			return ar.String(types.NonEmpty), true
		case atom.Kind() == types.KindShape && !atom.Unsealed() && literalKey(key):
			return a.withItem(atom, key, value), true
		}
		k, v := a.keyValue(atom)
		return ar.Array(ar.Union(k, key), ar.Union(v, value), types.NonEmptySize), true
	})
}

func (a *Analyzer) vivified(key, value types.Type) types.Type {
	if literalKey(key) {
		return a.withItem(a.arena.Shape(types.ShapeSpec{}), key, value)
	}
	return a.arena.Array(key, value, types.NonEmptySize)
}

func vivifies(atom types.Type) bool {
	return atom.Kind() == types.KindNull || atom.Kind() == types.KindFalse
}

func literalKey(t types.Type) bool {
	return t.Kind() == types.KindIntLit || t.Kind() == types.KindStringLit
}

func (a *Analyzer) withItem(shape, key, value types.Type) types.Type {
	items := make([]types.Type, 0, shape.Len()+1)
	replaced := false
	for i := range shape.Len() {
		item := shape.At(i)
		if types.Equal(item.Key(), key) {
			item, replaced = a.arena.ShapeItem(key, value, false), true
		}
		items = append(items, item)
	}
	if !replaced {
		items = append(items, a.arena.ShapeItem(key, value, false))
	}
	return a.arena.Shape(types.ShapeSpec{Items: items, List: isList(items), UnorderedKeys: !shape.KeyOrderKnown()})
}

func (a *Analyzer) existingElement(array, key, value types.Type) (types.Type, bool) {
	if array.Kind() != types.KindArray || key.IsNil() || value.IsNil() || a.atomPresence(array, key) == absent {
		return types.Type{}, false
	}
	held := array.Value()
	if !a.allOf(held, isShape) || !a.allOf(value, isShape) {
		return types.Type{}, false
	}
	ar := a.arena
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for written := range value.Atoms() {
		if a.anyOf(written, hasOptionalItem) {
			for shape := range held.Atoms() {
				a.typeBuf = append(a.typeBuf, a.mergedShape(shape, written))
			}
			continue
		}
		merged := held
		for item := range written.Elems() {
			v := item.Value()
			if a.offsetPresence(merged, item.Key()) != absent {
				v = ar.Union(a.shapeValues(merged, item.Key()), v)
			}
			merged = ar.Map(merged, func(shape types.Type) (types.Type, bool) { return a.withItem(shape, item.Key(), v), true })
		}
		a.typeBuf = append(a.typeBuf, merged)
	}
	return ar.Array(array.Key(), ar.Union(a.typeBuf[mark:]...), types.NonEmptySize), true
}

func hasOptionalItem(shape types.Type) bool {
	for item := range shape.Elems() {
		if item.Optional() {
			return true
		}
	}
	return false
}

func (a *Analyzer) shapeValues(shapes, key types.Type) types.Type {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for shape := range shapes.Atoms() {
		if v, ok := shapeItem(shape, key); ok {
			a.typeBuf = append(a.typeBuf, v)
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) mergedShape(held, written types.Type) types.Type {
	ar := a.arena
	items := make([]types.Type, 0, held.Len()+written.Len())
	for item := range held.Elems() {
		presence := a.shapeHolds(written, item.Key())
		if presence == absent {
			items = append(items, item)
			continue
		}
		v, _ := shapeItem(written, item.Key())
		items = append(items, ar.ShapeItem(item.Key(), ar.Union(item.Value(), v), presence == maybePresent))
	}
	for item := range written.Elems() {
		if a.shapeHolds(held, item.Key()) == absent {
			items = append(items, item)
		}
	}
	return ar.Shape(types.ShapeSpec{Items: items, List: isList(items), UnorderedKeys: !held.KeyOrderKnown()})
}

func (a *Analyzer) appended(array, value types.Type) types.Type {
	if !array.IsNil() && a.allOf(array, func(atom types.Type) bool { return appendsItem(atom) || vivifies(atom) }) {
		return a.arena.Map(array, func(atom types.Type) (types.Type, bool) {
			if vivifies(atom) {
				atom = a.arena.Shape(types.ShapeSpec{})
			}
			return a.withAppended(atom, a.orMixed(value)), true
		})
	}
	if plainArray(array) && !array.IsList() {
		return a.arena.Array(a.arena.ArrayKey(), a.arena.Mixed(types.MixedAny), types.NonEmptySize)
	}
	if array.IsNil() || a.allOf(array, func(t types.Type) bool { return t.IsList() || vivifies(t) }) {
		var values []types.Type
		for i := range array.NumAtoms() {
			if atom := array.Atom(i); atom.IsList() {
				_, v := a.keyValue(atom)
				values = append(values, v)
			}
		}
		return a.arena.BoundedList(a.appendedBound(array), a.arena.Union(append(values, a.orMixed(value))...), types.NonEmptySize)
	}
	return a.withElement(array, a.arena.IntRange(types.Range{HasMin: true}), value)
}

func appendsItem(atom types.Type) bool {
	if atom.Kind() != types.KindShape || atom.Unsealed() || atom.Len() >= arrayCountLimit {
		return false
	}
	for item := range atom.Elems() {
		if key := item.Key(); key.Kind() == types.KindIntLit && key.IntValue() == math.MaxInt64 {
			return false
		}
	}
	return true
}

func nextIndexes(shape types.Type) []int64 {
	next := int64(0)
	for item := range shape.Elems() {
		if key := item.Key(); !item.Optional() && key.Kind() == types.KindIntLit && key.IntValue() >= next {
			next = key.IntValue() + 1
		}
	}
	indexes := []int64{next}
	for item := range shape.Elems() {
		if key := item.Key(); item.Optional() && key.Kind() == types.KindIntLit && key.IntValue() >= next {
			indexes = append(indexes, key.IntValue()+1)
		}
	}
	return indexes
}

func (a *Analyzer) withAppended(shape, value types.Type) types.Type {
	ar := a.arena
	spec := shape.Spec()
	indexes := nextIndexes(shape)
	items := make([]types.Type, 0, len(spec.Items)+1)
	overwrites := false
	for _, item := range spec.Items {
		if key := item.Key(); key.Kind() == types.KindIntLit && slices.Contains(indexes, key.IntValue()) {
			item = ar.ShapeItem(key, ar.Union(item.Value(), value), overwrites)
			overwrites = true
		}
		items = append(items, item)
	}
	spec.Items = append(items, ar.ShapeItem(ar.IntLit(slices.Max(indexes)), value, overwrites))
	return ar.Shape(spec)
}

func (a *Analyzer) appendedBound(lists types.Type) types.Type {
	if lists.IsNil() || !a.allOf(lists, func(t types.Type) bool { return !t.KeyBound().IsNil() }) {
		return types.Type{}
	}
	bound, _ := intBounds(a.arena.ListKey(lists))
	if bound.Max == math.MaxInt64 {
		return types.Type{}
	}
	bound.Max++
	return a.arena.IntRange(bound)
}

func destructuredItems(target ast.Expr) ast.Nodes[ast.ArrayItem] {
	if arr, ok := ast.As[ast.Array](target); ok {
		return arr.Items()
	}
	return ast.Narrow[ast.List](target).Items()
}

func (a *Analyzer) destructure(target ast.Expr, value types.Type, s *scope) {
	if a.rec != nil {
		a.rec.expr(target, value)
	}
	if a.reports(codes(InvalidDestructuring)) && !a.destructurable(value, target.Span()) {
		outer := a.silence(codes(InvalidDestructuring))
		defer func() { a.silent = outer }()
	}
	values := a.silence(codes(InvalidOffsetValue))
	defer func() { a.silent = values }()
	for i, item := range destructuredItems(target).All() {
		if item.IsNil() {
			continue
		}
		key := a.arena.IntLit(int64(i))
		if !item.Key().IsNil() {
			key = a.expr(item.Key(), s)
		}
		a.destructuredOffset(value, key, target.Span())
		bound := a.destructured(value, a.arena.CastKey(key))
		a.assign(item.Value(), bound, s)
		if a.rec != nil && item.Value().Kind() == ast.KindVariable {
			a.rec.expr(item.Value(), bound)
		}
	}
}

func (a *Analyzer) destructured(value, key types.Type) types.Type {
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for atom := range a.unfolded(value).Atoms() {
		switch {
		case atom.Kind() == types.KindNull:
		case isArray(atom):
			if v, ok := a.arrayElement(atom, key); ok {
				a.typeBuf = append(a.typeBuf, v)
			}
		default:
			return types.Type{}
		}
	}
	if len(a.typeBuf) == mark {
		return types.Type{}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) arrayElement(array, key types.Type) (types.Type, bool) {
	if array.Kind() == types.KindShape {
		if found, ok := shapeItem(array, key); ok {
			return found, true
		}
		if literalKey(key) && !array.Unsealed() {
			return types.Type{}, false
		}
	}
	_, v := a.keyValue(array)
	return v, true
}

const arrayCountLimit = 256

func (a *Analyzer) array(arr ast.Array, s *scope) types.Type {
	ar := a.arena
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	next, shaped, implicit, items := int64(0), true, true, 0
	var target ast.Expr
	for _, item := range arr.Items().All() {
		if item.IsNil() {
			continue
		}
		written := a.expr(item.Value(), s)
		value := a.orMixed(written)
		if item.Unpack() {
			if a.reports(codes(InvalidArrayUnpacking)) && a.notIterable(written) {
				a.report(named(InvalidArrayUnpacking, item.Span(), written.Describe()))
			}
			if spread, ok := a.spreadItems(value, &next); ok {
				implicit = implicit && value.IsList()
				for _, entry := range spread {
					a.typeBuf = append(a.typeBuf, entry, entry.Key(), entry.Value())
				}
				items += len(spread)
				continue
			}
			shaped, implicit = false, implicit && a.allOf(value, func(t types.Type) bool { return t.IsList() })
			k, v := a.keyValue(value)
			a.typeBuf = append(a.typeBuf, types.Type{}, k, v)
			continue
		}
		key := ar.IntLit(next)
		if !item.Key().IsNil() {
			key, implicit = ar.CastKey(a.expr(item.Key(), s)), false
		}
		if key.Kind() == types.KindIntLit {
			next = max(next, key.IntValue()+1)
			if key.IntValue() == callableTarget {
				target = item.Value()
			}
		} else if key.Kind() != types.KindStringLit {
			shaped = false
		}
		a.typeBuf = append(a.typeBuf, ar.ShapeItem(key, value, false), a.orMixed(key), value)
		items++
	}
	entries := len(a.typeBuf) - mark
	oversized := items > arrayCountLimit
	if shaped {
		shape := lastByKey(a.entryColumn(mark, entries, entryItem))
		if !oversized {
			return a.guardedPair(target, ar.Shape(types.ShapeSpec{Items: shape, List: isList(shape) && len(shape) > 0}), s)
		}
		implicit = isList(shape)
	}
	size := types.MaybeEmpty
	switch {
	case oversized:
		size = types.OversizedSize
	case items > 0:
		size = types.NonEmptySize
	}
	if implicit {
		return ar.List(a.orMixed(ar.Union(a.entryColumn(mark, entries, entryValue)...)), size)
	}
	key := a.orMixed(ar.Union(a.entryColumn(mark, entries, entryKey)...))
	return ar.Array(key, a.orMixed(ar.Union(a.entryColumn(mark, entries, entryValue)...)), size)
}

func (a *Analyzer) guardedPair(target ast.Expr, shape types.Type, s *scope) types.Type {
	if target.IsNil() || shape.Len() != callableArrayLen {
		return shape
	}
	if _, method, ok := callableParts(shape); !ok || !a.methodGuarded(target, method.Literal(), s) {
		return shape
	}
	return a.arena.Intersection(shape, a.arena.Callable(types.CallableSpec{}))
}

func lastByKey(items []types.Type) []types.Type {
	out := items[:0]
	for _, item := range items {
		if at := slices.IndexFunc(out, func(earlier types.Type) bool { return types.Equal(earlier.Key(), item.Key()) }); at >= 0 {
			out[at] = item
			continue
		}
		out = append(out, item)
	}
	return out
}

func (a *Analyzer) spreadItems(value types.Type, next *int64) ([]types.Type, bool) {
	if value.Kind() != types.KindShape || value.Unsealed() {
		return nil, false
	}
	out := make([]types.Type, 0, value.Len())
	for item := range value.Elems() {
		if item.Optional() {
			return nil, false
		}
		key := item.Key()
		if key.Kind() == types.KindIntLit {
			key = a.arena.IntLit(*next)
			*next++
		}
		out = append(out, a.arena.ShapeItem(key, item.Value(), false))
	}
	return out, true
}

const (
	entryItem = iota
	entryKey
	entryValue
	arrayEntry
)

func (a *Analyzer) entryColumn(mark, n, column int) []types.Type {
	end := len(a.typeBuf)
	for at := mark + column; at < mark+n; at += arrayEntry {
		a.typeBuf = append(a.typeBuf, a.typeBuf[at])
	}
	return a.typeBuf[end:]
}

func isList(items []types.Type) bool {
	for i, item := range items {
		if item.Key().Kind() != types.KindIntLit || item.Key().IntValue() != int64(i) {
			return false
		}
	}
	return true
}

func (a *Analyzer) orMixed(t types.Type) types.Type {
	if t.IsNil() {
		return a.arena.Mixed(types.MixedAny)
	}
	return t
}

func (a *Analyzer) orArrayKey(t types.Type) types.Type {
	if t.IsNil() {
		return a.arena.ArrayKey()
	}
	return t
}

func (a *Analyzer) binary(op token.Kind, left, right ast.Expr, s *scope) types.Type {
	ar := a.arena
	switch op {
	case token.Coalesce:
		outer := a.enterUndefinedRead(issetRead)
		l := a.expr(left, s)
		a.leaveUndefinedRead(outer)
		held := a.checkSet(left, coalesceCheck, s)
		r := a.orMixed(a.expr(right, s))
		switch {
		case held == neverSet:
			return r
		case isUnknown(l) && !l.Explicit():
			return types.Type{}
		case held == alwaysSet:
			return a.without(l, types.KindNull)
		}
		return ar.Union(a.without(l, types.KindNull), r)
	case token.Pipe:
		value := a.expr(left, s)
		callable := a.expr(right, s)
		a.invocable(callable, right.Span())
		mark := len(a.argBuf)
		a.argBuf = append(a.argBuf, argument{typ: value, span: left.Span(), value: left})
		args := a.argBuf[mark:len(a.argBuf):len(a.argBuf)]
		defer a.dropArguments(args)
		return a.callValue(callable, args, ast.Span{Start: left.Span().Start, End: right.Span().End}, subject{value: callable})
	case token.BooleanAnd, token.And:
		a.shortCircuit(left, right, true, s)
		return ar.Bool()
	case token.BooleanOr, token.Or:
		a.shortCircuit(left, right, false, s)
		return ar.Bool()
	}
	l, r := a.expr(left, s), a.expr(right, s)
	at := ast.Span{Start: left.Span().Start, End: right.Span().End}
	a.operands(op, l, r, at)
	a.comparedOperands(op, l, r, at)
	switch op {
	case token.Dot:
		a.implicitToString(l)
		a.implicitToString(r)
		return ar.Concat(l, r)
	case token.Slash, token.Percent:
		a.divisionThrows(r, at)
	}
	return a.operation(op, l, r)
}

func (a *Analyzer) operation(op token.Kind, l, r types.Type) types.Type {
	ar := a.arena
	if a.hasNoResult(op, l, r) {
		return types.Type{}
	}
	if number, other, ok := a.numberObjectOperation(op, l, r); ok && a.numberObjectAccepts(number, other) {
		return ar.Class(number.class)
	}
	if foldedOperators[op] {
		if folded, ok := a.foldInts(op, l, r); ok {
			return folded
		}
	}
	switch op {
	case token.Plus, token.Minus, token.Asterisk, token.Pow:
		return a.arithmetic(op, l, r)
	case token.Slash:
		return a.quotient(l, r)
	case token.Ampersand, token.BitwiseOr, token.BitwiseXor:
		return a.bitwise(op, l, r)
	case token.Percent:
		return a.modulo(l, r)
	case token.ShiftLeft, token.ShiftRight:
		return ar.Int()
	case token.Spaceship:
		return ar.IntRange(types.Range{Min: -1, Max: 1, HasMin: true, HasMax: true})
	case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.LessThan, token.GreaterThan,
		token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Xor:
		return ar.Bool()
	}
	return types.Type{}
}

var foldedOperators = [token.NumKinds]bool{token.Slash: true, token.Percent: true, token.Pow: true, token.ShiftLeft: true, token.ShiftRight: true}

var bitwiseOps = [token.NumKinds]func(x, y int64) int64{
	token.Ampersand:  func(x, y int64) int64 { return x & y },
	token.BitwiseOr:  func(x, y int64) int64 { return x | y },
	token.BitwiseXor: func(x, y int64) int64 { return x ^ y },
}

func (a *Analyzer) bitwise(op token.Kind, l, r types.Type) types.Type {
	l, r = a.expand(l), a.expand(r)
	switch {
	case a.allOf(l, isTextLiteral) && a.allOf(r, isTextLiteral) && l.NumAtoms()*r.NumAtoms() <= types.ScalarsLimit:
		return a.bitwiseStrings(op, l, r)
	case a.allOf(l, isString) && a.allOf(r, isString):
		return a.arena.String(0)
	}
	l, r = a.bitwiseOperand(l), a.bitwiseOperand(r)
	switch {
	case isUnknown(l) || isUnknown(r) || a.anyOf(l, isString) || a.anyOf(r, isString):
		return types.Type{}
	case !a.allOf(l, isIntLit) || !a.allOf(r, isIntLit) || l.NumAtoms()*r.NumAtoms() > types.ScalarsLimit:
		if mask, ok := maskOf(l, r); ok && op == token.Ampersand {
			return a.arena.IntRange(types.Range{Min: 0, Max: mask, HasMin: true, HasMax: true})
		}
		return a.arena.Int()
	}
	apply := bitwiseOps[op]
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range l.NumAtoms() {
		for j := range r.NumAtoms() {
			a.typeBuf = append(a.typeBuf, a.arena.IntLit(apply(l.Atom(i).IntValue(), r.Atom(j).IntValue())))
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) bitwiseStrings(op token.Kind, l, r types.Type) types.Type {
	apply := bitwiseOps[op]
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	var buf []byte
	for x := range l.Atoms() {
		for y := range r.Atoms() {
			left, right := x.Literal(), y.Literal()
			n := min(len(left), len(right))
			if op == token.BitwiseOr {
				n = max(len(left), len(right))
			}
			buf = buf[:0]
			for i := range n {
				buf = append(buf, byte(apply(int64(byteAt(left, i)), int64(byteAt(right, i)))))
			}
			a.typeBuf = append(a.typeBuf, a.arena.StringLit(string(buf)))
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func byteAt(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return 0
}

func (a *Analyzer) bitwiseOperand(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindStringLit:
			if _, numeric := consteval.NumericString(atom.Literal()); !numeric {
				return types.Type{}, false
			}
		case types.KindTrue, types.KindFalse, types.KindBool, types.KindNull, types.KindFloatLit:
		default:
			return types.Type{}, false
		}
		return a.arena.ToInt(atom), true
	})
}

func isIntLit(t types.Type) bool { return t.Kind() == types.KindIntLit }

func isString(t types.Type) bool {
	return t.Kind() == types.KindString || t.Kind() == types.KindStringLit
}

func maskOf(l, r types.Type) (int64, bool) {
	for _, t := range [...]types.Type{l, r} {
		if t.Kind() == types.KindIntLit && t.IntValue() >= 0 {
			return t.IntValue(), true
		}
	}
	return 0, false
}

func (a *Analyzer) shortCircuit(left, right ast.Expr, continueWhen bool, s *scope) {
	a.expr(left, s)
	rest := a.clone(s)
	a.narrow(left, rest, continueWhen)
	a.expr(right, rest)
	a.absorb(s, rest)
	a.release(rest)
}

func (a *Analyzer) arithmetic(op token.Kind, l, r types.Type) types.Type {
	ar := a.arena
	if l.Kind() == types.KindMixed && !r.IsNil() {
		return a.mixedArithmetic(op, r)
	}
	if r.Kind() == types.KindMixed && !l.IsNil() {
		return a.mixedArithmetic(op, l)
	}
	if isUnknown(l) || isUnknown(r) {
		return types.Type{}
	}
	if op == token.Plus && a.allOf(l, isArray) && a.allOf(r, isArray) {
		return a.arrayPlus(l, r)
	}
	l, r = a.asNumber(l), a.asNumber(r)
	if !a.allOf(l, isNumber) || !a.allOf(r, isNumber) {
		return ar.Union(ar.Int(), ar.Float())
	}
	var ints, floats types.Type
	if li, ri := a.filter(l, isInt), a.filter(r, isInt); li.Kind() != types.KindNever && ri.Kind() != types.KindNever {
		ints = ar.Int()
		if op == token.Plus || op == token.Minus || op == token.Asterisk {
			ints = a.integerArithmetic(op, li, ri)
		}
	}
	switch {
	case !a.anyOf(l, isFloat) && !a.anyOf(r, isFloat):
	case op == token.Pow:
		floats = ar.Float()
	default:
		floats = a.floatArithmetic(op, l, r)
	}
	if l.Benevolent() || r.Benevolent() {
		return ar.Benevolent(ints, floats)
	}
	return ar.Union(ints, floats)
}

func (a *Analyzer) quotient(l, r types.Type) types.Type {
	integers := a.allOf(l, isInt) && a.allOf(r, isInt)
	benevolent := l.Benevolent() || r.Benevolent()
	l, r = a.asNumber(l), a.asNumber(r)
	if isUnknown(l) || isUnknown(r) || !a.allOf(l, isNumber) || !a.allOf(r, isNumber) || a.anyOf(r, isZeroNumber) {
		return a.arena.Union(a.arena.Int(), a.arena.Float())
	}
	q := a.division(l, r)
	if integers && isZeroLit(a.modulo(l, r)) {
		if ints := a.filter(q, isInt); ints.Kind() != types.KindNever {
			q = ints
		}
	}
	if benevolent {
		return a.arena.Benevolent(q)
	}
	return q
}

func isZeroNumber(t types.Type) bool {
	return isZeroLit(t) || t.Kind() == types.KindFloatLit && t.FloatValue() == 0
}

func (a *Analyzer) modulo(l, r types.Type) types.Type {
	l, r = a.moduloOperand(l), a.moduloOperand(r)
	switch {
	case isUnknown(l), isUnknown(r), !a.allOf(l, isInt), !a.allOf(r, isInt), a.anyOf(r, isZeroLit),
		a.allOf(l, isIntLit) && a.allOf(r, isIntLit) && l.NumAtoms()*r.NumAtoms() > types.ScalarsLimit:
		return a.arena.Int()
	}
	return a.arena.IntRange(moduloRange(bounds(l), bounds(r)))
}

func (a *Analyzer) moduloOperand(t types.Type) types.Type {
	if isUnknown(t) {
		return a.arena.Int()
	}
	return a.arena.Map(a.asNumber(t), func(atom types.Type) (types.Type, bool) {
		if isFloat(atom) {
			return a.arena.ToInt(atom), true
		}
		return types.Type{}, false
	})
}

func isZeroLit(t types.Type) bool { return t.Kind() == types.KindIntLit && t.IntValue() == 0 }

func moduloRange(dividend, divisor types.Range) types.Range {
	magnitude, bounded := moduloMagnitude(divisor)
	var out types.Range
	switch {
	case dividend.HasMax && dividend.Max <= 0:
		out.Max, out.HasMax = 0, true
	case !bounded:
		out.Max, out.HasMax = dividend.Max, dividend.HasMax
	case !dividend.HasMax:
		out.Max, out.HasMax = magnitude, true
	default:
		out.Max, out.HasMax = min(dividend.Max, magnitude), true
	}
	switch {
	case dividend.HasMin && dividend.Min >= 0:
		out.Min, out.HasMin = 0, true
	case !bounded:
		out.Min, out.HasMin = dividend.Min, dividend.HasMin
	case !dividend.HasMin:
		out.Min, out.HasMin = -magnitude, true
	default:
		out.Min, out.HasMin = max(dividend.Min, -magnitude), true
	}
	return out
}

func moduloMagnitude(divisor types.Range) (int64, bool) {
	if !divisor.HasMin || !divisor.HasMax || divisor.Min == math.MinInt64 {
		return 0, false
	}
	magnitude := max(-divisor.Min, divisor.Max)
	if magnitude == 0 {
		return 0, false
	}
	return magnitude - 1, true
}

func (a *Analyzer) mixedArithmetic(op token.Kind, other types.Type) types.Type {
	ar := a.arena
	if other.Kind() == types.KindMixed {
		if op == token.Plus {
			return ar.Benevolent(casts[token.ArrayCast](ar), ar.Int(), ar.Float())
		}
		return ar.Benevolent(ar.Int(), ar.Float())
	}
	other = a.asNumber(other)
	switch {
	case !a.allOf(other, isNumber):
		return types.Type{}
	case a.allOf(other, isFloat):
		return ar.Float()
	}
	return ar.Benevolent(ar.Int(), ar.Float())
}

func (a *Analyzer) asNumber(t types.Type) types.Type {
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindNull, types.KindFalse:
			return a.arena.IntLit(0), true
		case types.KindTrue:
			return a.arena.IntLit(1), true
		case types.KindBool:
			return a.arena.Union(a.arena.IntLit(0), a.arena.IntLit(1)), true
		case types.KindArrayKey:
			return a.arena.Int(), true
		case types.KindStringLit:
			return a.numericLiteral(atom.Literal())
		}
		return types.Type{}, false
	})
}

func (a *Analyzer) numericLiteral(text string) (types.Type, bool) {
	v, ok := consteval.NumericString(text)
	if !ok {
		return types.Type{}, false
	}
	if n, isInt := v.Int(); isInt {
		return a.arena.IntLit(n), true
	}
	f, _ := v.Float()
	return a.arena.FloatLit(f), true
}

func (a *Analyzer) integerArithmetic(op token.Kind, l, r types.Type) types.Type {
	if l.NumAtoms()*r.NumAtoms() > types.ScalarsLimit {
		return a.arena.IntRange(intervalArithmetic(op, bounds(l), bounds(r)))
	}
	if folded, ok := a.foldInts(op, l, r); ok {
		return folded
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range l.NumAtoms() {
		for j := range r.NumAtoms() {
			a.typeBuf = append(a.typeBuf, a.arena.IntRange(intervalArithmetic(op, l.Atom(i).Range(), r.Atom(j).Range())))
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func intervalArithmetic(op token.Kind, x, y types.Range) types.Range {
	if op == token.Asterisk {
		return intervalProduct(x, y)
	}
	low, high, hasLow, hasHigh := y.Min, y.Max, y.HasMin, y.HasMax
	if op == token.Minus {
		low, high, hasLow, hasHigh = y.Max, y.Min, y.HasMax, y.HasMin
	}
	var out types.Range
	if x.HasMin && hasLow {
		out.Min, out.HasMin = checkedIntOp(op, x.Min, low)
	}
	if x.HasMax && hasHigh {
		out.Max, out.HasMax = checkedIntOp(op, x.Max, high)
	}
	return out
}

func (a *Analyzer) foldInts(op token.Kind, l, r types.Type) (types.Type, bool) {
	l, r = a.asNumber(l), a.asNumber(r)
	if !a.allOf(l, isIntLit) || !a.allOf(r, isIntLit) || l.NumAtoms()*r.NumAtoms() > types.ScalarsLimit {
		return types.Type{}, false
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	divisible := op == token.Slash
	for i := range l.NumAtoms() {
		for j := range r.NumAtoms() {
			x, y := l.Atom(i).IntValue(), r.Atom(j).IntValue()
			v, ok := intOperation(op, x, y)
			if !ok {
				return types.Type{}, false
			}
			divisible = divisible && x%y == 0
			if v.overflowed {
				a.typeBuf = append(a.typeBuf, a.arena.FloatLit(v.float))
			} else {
				a.typeBuf = append(a.typeBuf, a.arena.IntLit(v.int))
			}
		}
	}
	folded := a.arena.Union(a.typeBuf[mark:]...)
	if ints := a.filter(folded, isIntLit); divisible && ints.Kind() != types.KindNever {
		return ints, true
	}
	return folded, true
}

type intResult struct {
	int        int64
	float      float64
	overflowed bool
}

func intOperation(op token.Kind, x, y int64) (intResult, bool) {
	switch op {
	case token.Slash:
		if y == 0 {
			return intResult{}, false
		}
		if x%y == 0 && (y != -1 || x != math.MinInt64) {
			return intResult{int: x / y}, true
		}
		return intResult{float: float64(x) / float64(y), overflowed: true}, true
	case token.Percent:
		if y == 0 {
			return intResult{}, false
		}
		return intResult{int: x % y}, true
	case token.ShiftLeft, token.ShiftRight:
		if y < 0 {
			return intResult{}, false
		}
		if op == token.ShiftLeft {
			return intResult{int: x << y}, true
		}
		return intResult{int: x >> y}, true
	case token.Pow:
		if v, ok := powChecked(x, y); ok {
			return intResult{int: v}, true
		}
		return intResult{float: math.Pow(float64(x), float64(y)), overflowed: true}, true
	}
	if v, ok := checkedIntOp(op, x, y); ok {
		return intResult{int: v}, true
	}
	return intResult{float: calculateFloat(op, float64(x), float64(y)), overflowed: true}, true
}

func powChecked(base, exponent int64) (int64, bool) {
	if exponent < 0 {
		return 0, false
	}
	result := int64(1)
	for exponent > 0 {
		if exponent&1 == 1 {
			product, ok := mulChecked(result, base)
			if !ok {
				return 0, false
			}
			result = product
		}
		exponent >>= 1
		if exponent == 0 {
			break
		}
		square, ok := mulChecked(base, base)
		if !ok {
			return 0, false
		}
		base = square
	}
	return result, true
}

func checkedIntOp(op token.Kind, x, y int64) (int64, bool) {
	switch op {
	case token.Plus:
		return addChecked(x, y)
	case token.Minus:
		diff := x - y
		return diff, (x >= 0) == (y >= 0) || (diff >= 0) == (x >= 0)
	}
	return mulChecked(x, y)
}

func mulChecked(x, y int64) (int64, bool) {
	if x == 0 || y == 0 {
		return 0, true
	}
	product := x * y
	return product, product/y == x && (y != -1 || x != math.MinInt64)
}

type productCorner struct {
	value  int64
	approx float64
	exact  bool
}

func cornerOf(x, y int64, xBounded, yBounded bool, xSign, ySign float64) productCorner {
	switch {
	case xBounded && x == 0, yBounded && y == 0:
		return productCorner{exact: true}
	case xBounded && yBounded:
		if v, ok := mulChecked(x, y); ok {
			return productCorner{value: v, approx: float64(v), exact: true}
		}
		return productCorner{approx: float64(x) * float64(y)}
	}
	fx, fy := math.Inf(int(xSign)), math.Inf(int(ySign))
	if xBounded {
		fx = float64(x)
	}
	if yBounded {
		fy = float64(y)
	}
	return productCorner{approx: fx * fy}
}

func (c productCorner) less(o productCorner) bool {
	if c.exact && o.exact {
		return c.value < o.value
	}
	return c.approx < o.approx
}

func intervalProduct(x, y types.Range) types.Range {
	corners := [...]productCorner{
		cornerOf(x.Min, y.Min, x.HasMin, y.HasMin, -1, -1),
		cornerOf(x.Min, y.Max, x.HasMin, y.HasMax, -1, 1),
		cornerOf(x.Max, y.Min, x.HasMax, y.HasMin, 1, -1),
		cornerOf(x.Max, y.Max, x.HasMax, y.HasMax, 1, 1),
	}
	low, high := corners[0], corners[0]
	for _, c := range corners[1:] {
		if c.less(low) {
			low = c
		}
		if high.less(c) {
			high = c
		}
	}
	return types.Range{Min: low.value, HasMin: low.exact, Max: high.value, HasMax: high.exact}
}

func bounds(t types.Type) types.Range {
	var hull types.Range
	for i := range t.NumAtoms() {
		r := t.Atom(i).Range()
		if i == 0 {
			hull = r
			continue
		}
		hull.Min, hull.HasMin = min(hull.Min, r.Min), hull.HasMin && r.HasMin
		hull.Max, hull.HasMax = max(hull.Max, r.Max), hull.HasMax && r.HasMax
	}
	return hull
}

func addChecked(x, y int64) (int64, bool) {
	sum := x + y
	return sum, (x >= 0) != (y >= 0) || (sum >= 0) == (x >= 0)
}

func (a *Analyzer) unary(u ast.Unary, s *scope) types.Type {
	operand := a.expr(u.Operand(), s)
	ar := a.arena
	switch u.Op() {
	case token.Minus, token.Plus, token.Tilde:
		if number, ok := a.numberObjectUnary(u.Op(), operand); ok {
			return ar.Class(number.class)
		}
		a.unaryOperand(u, operand)
		if u.Op() != token.Tilde && a.hasNoResult(token.Minus, operand, ar.IntLit(0)) {
			return types.Type{}
		}
	}
	switch u.Op() {
	case token.Bang:
		switch types.Truthiness(operand) {
		case types.AlwaysTruthy:
			return ar.False()
		case types.AlwaysFalsy:
			return ar.True()
		}
		return ar.Bool()
	case token.Minus:
		switch operand.Kind() {
		case types.KindIntLit:
			return ar.IntLit(-operand.IntValue())
		case types.KindFloatLit:
			return ar.FloatLit(-operand.FloatValue())
		}
		if !isUnknown(operand) && a.allOf(operand, isNumber) && a.anyOf(operand, isFloat) {
			ints := a.filter(operand, isInt)
			if ints.Kind() == types.KindNever {
				return a.negatedFloats(operand)
			}
			return ar.Union(a.arithmetic(token.Minus, ints, ints), a.negatedFloats(operand))
		}
		return a.arithmetic(token.Minus, ar.IntLit(0), operand)
	case token.Plus:
		return a.arithmetic(token.Plus, operand, ar.IntLit(0))
	case token.Tilde:
		if isUnknown(operand) {
			return ar.Int()
		}
		return ar.Map(operand, a.bitwiseNot)
	case token.Increment, token.Decrement:
		a.stepOperand(u.Op(), operand, u.Span())
		return a.stepped(u.Op(), operand)
	}
	return operand
}

func (a *Analyzer) bitwiseNot(atom types.Type) (types.Type, bool) {
	if flags, ok := types.StringFlagsOf(atom); ok {
		return a.arena.String(flags & types.NonEmpty), true
	}
	if !isInt(atom) {
		return a.arena.Int(), true
	}
	r := atom.Range()
	return a.arena.IntRange(types.Range{Min: ^r.Max, Max: ^r.Min, HasMin: r.HasMax, HasMax: r.HasMin}), true
}

func (a *Analyzer) ternary(t ast.Ternary, s *scope) types.Type {
	target, expected := a.branchTarget, a.closureParams
	a.branchTarget, a.closureParams = ast.Expr{}, nil
	cond := a.expr(t.Cond(), s)
	whenTrue, whenFalse := a.clone(s), a.clone(s)
	a.narrow(t.Cond(), whenTrue, true)
	a.narrow(t.Cond(), whenFalse, false)
	then, thenExpr := cond, t.Cond()
	if !cond.IsNil() {
		then = a.check.Intersect(a.arena, cond, a.arena.Mixed(types.MixedTruthy))
	}
	if !t.Then().IsNil() {
		thenExpr = t.Then()
		a.closureParams = branchParams(t.Then(), expected)
		then = a.expr(t.Then(), whenTrue)
	}
	a.closureParams = branchParams(t.Else(), expected)
	otherwise := a.expr(t.Else(), whenFalse)
	a.closureParams = nil
	if !target.IsNil() {
		a.assign(target, a.annotatedTarget(target, then), whenTrue)
		a.assign(target, a.annotatedTarget(target, otherwise), whenFalse)
		a.linkObjectAlias(target, thenExpr, false, whenTrue)
		a.linkObjectAlias(target, t.Else(), false, whenFalse)
	}
	a.absorb(whenTrue, whenFalse)
	a.release(whenFalse)
	a.replace(s, whenTrue)
	return a.either(then, otherwise)
}

func branchParams(branch ast.Expr, expected []types.Type) []types.Type {
	if !isLambda(branch) {
		return nil
	}
	return expected
}

func (a *Analyzer) match(m ast.Match, s *scope) types.Type {
	conditions := a.expr(m.Subject(), s).Kind() == types.KindTrue
	rest := a.clone(s)
	mark := len(a.typeBuf)
	for _, arm := range m.Arms().All() {
		a.exprs(arm.Conds(), rest)
		var branch *scope
		if conditions {
			branch = a.armTaken(arm.Conds(), rest)
		} else {
			branch = a.clone(rest)
		}
		t := a.expr(arm.Body(), branch)
		a.typeBuf = append(a.typeBuf, t)
		a.release(branch)
	}
	a.release(rest)
	arms := a.typeBuf[mark:]
	t := a.arena.Union(arms...)
	if slices.ContainsFunc(arms, types.Type.IsNil) {
		t = types.Type{}
	}
	a.typeBuf = a.typeBuf[:mark]
	return t
}

func (a *Analyzer) armTaken(conds ast.Nodes[ast.Expr], rest *scope) *scope {
	if conds.Len() == 0 {
		return a.clone(rest)
	}
	var taken *scope
	for _, cond := range conds.All() {
		branch := a.clone(rest)
		a.narrow(cond, branch, true)
		a.narrow(cond, rest, false)
		if taken == nil {
			taken = branch
			continue
		}
		a.absorb(taken, branch)
		a.release(branch)
	}
	return taken
}

func (a *Analyzer) dimFetch(d ast.ArrayDimFetch, s *scope) types.Type {
	array := a.expr(d.Array(), s)
	key := a.expr(d.Dim(), s)
	a.arrayKey(array, key, d.Dim())
	if a.rec != nil {
		a.rec.note(d.ID(), factOffsetExists, factOffsetMissable, a.offsetExists(array, key))
	}
	if t, ok := a.pathType(d.Expr(), s); ok {
		return t
	}
	if t, ok := a.literalPathType(d, key, s); ok {
		return t
	}
	a.offsetRead(d, array, key)
	return a.offsetValue(d, array, key)
}

func (a *Analyzer) offsetValue(d ast.ArrayDimFetch, array, key types.Type) types.Type {
	if array.IsNil() {
		return types.Type{}
	}
	array = a.unfolded(array)
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	for i := range array.NumAtoms() {
		atom := array.Atom(i)
		switch atom.Kind() {
		case types.KindShape, types.KindArray, types.KindList, types.KindIterable:
			if v, ok := a.arrayElement(atom, a.arena.CastKey(key)); ok && !(generalArray(atom) && a.lacksLiteral(atom, key)) {
				a.typeBuf = append(a.typeBuf, v)
			}
		case types.KindString, types.KindStringLit:
			if !a.allOf(key, neverInteger) {
				a.typeBuf = append(a.typeBuf, a.arena.String(0))
			}
		case types.KindNamed:
			t, ok := a.offsetCall(atom, methodOffsetGet, d, key, types.Type{})
			if !ok {
				return types.Type{}
			}
			a.typeBuf = append(a.typeBuf, t)
		case types.KindMixed:
			if !atom.Explicit() {
				return a.arena.Mixed(types.MixedAny)
			}
			a.typeBuf = append(a.typeBuf, a.arena.ExplicitMixed())
		case types.KindIntersection:
			v, ok := a.callableArrayElement(atom, a.arena.CastKey(key))
			if !ok {
				return types.Type{}
			}
			a.typeBuf = append(a.typeBuf, v)
		default:
			if !scalarOrNull(atom) || stringLike(atom) {
				return types.Type{}
			}
		}
	}
	return a.arena.Union(a.typeBuf[mark:]...)
}

func (a *Analyzer) callableArrayElement(intersection, key types.Type) (types.Type, bool) {
	var array types.Type
	callable := false
	for i := range intersection.Len() {
		switch member := intersection.At(i); {
		case isArray(member):
			array = member
		case member.Kind() == types.KindCallable:
			callable = true
		}
	}
	if array.IsNil() || !callable {
		return types.Type{}, false
	}
	value, ok := a.arrayElement(array, key)
	if !ok {
		return types.Type{}, false
	}
	ar := a.arena
	method := ar.String(types.NonFalsy)
	var element types.Type
	switch {
	case key.Kind() == types.KindIntLit && key.IntValue() == 0:
		element = ar.Union(ar.ClassString(types.AnyClass, types.Type{}), ar.Object())
	case key.Kind() == types.KindIntLit && key.IntValue() == 1:
		element = method
	default:
		element = ar.Union(method, ar.Object())
	}
	return a.check.Intersect(ar, value, element), true
}

var readTargetCodes = codes(MixedArrayAccess)

var argumentListCodes = codes(InvalidArgument, PossiblyInvalidArgument, TooFewArguments, TooManyArguments)

func (a *Analyzer) offsetCall(object types.Type, method string, d ast.ArrayDimFetch, key, value types.Type) (types.Type, bool) {
	k, ok := a.classNamed(object.Class())
	if !ok || !k.Extends(token.TextArrayAccess) {
		return types.Type{}, false
	}
	look, ok := k.Method(method)
	if !ok {
		return types.Type{}, false
	}
	if key.IsNil() {
		key = a.arena.Null()
	}
	keySpan := d.Span()
	if !d.Dim().IsNil() {
		keySpan = d.Dim().Span()
	}
	mark := len(a.argBuf)
	a.argBuf = append(a.argBuf, argument{typ: key, span: keySpan})
	if !value.IsNil() {
		a.argBuf = append(a.argBuf, argument{typ: value, span: d.Span()})
	}
	args := a.argBuf[mark:len(a.argBuf):len(a.argBuf)]
	defer a.dropArguments(args)
	outer := a.silence(argumentListCodes)
	defer func() { a.silent = outer }()
	defer a.leaveCallee(a.enterCallee(d.ID()))
	return a.callLookup(MethodCall, k, look, object, args, d.Span()), true
}

func (a *Analyzer) offsetWrite(d ast.ArrayDimFetch, container, key, value types.Type, s *scope) {
	if container.Kind() == types.KindMixed {
		if _, known := a.pathType(d.Expr(), s); !known && !a.uncheckedMixed(container) {
			a.report(typed(MixedArrayAccess, d.Span(), writtenOffset(d, key, a.src.Text), container))
		}
		return
	}
	a.checkFailedContainers(d, s)
	a.observeOffsetWrite(container, key, value)
	a.checkOffsetWrite(d, container, key, value, s)
	for i := range container.NumAtoms() {
		if atom := container.Atom(i); atom.Kind() == types.KindNamed {
			a.offsetCall(atom, methodOffsetSet, d, key, value)
		}
	}
}

func (a *Analyzer) pathType(e ast.Expr, s *scope) (types.Type, bool) {
	path, ok := a.pathOf(e)
	if !ok {
		return types.Type{}, false
	}
	i := s.find(path)
	if i < 0 {
		return types.Type{}, false
	}
	return s.vars[i].typ, true
}

func (a *Analyzer) rememberOffset(d ast.ArrayDimFetch, key, value types.Type, s *scope) {
	path, ok := a.pathOf(d.Expr())
	if !ok || value.IsNil() {
		return
	}
	s.narrowPath(path, value)
	a.rememberLiteral(d, key, value, s)
}

func (a *Analyzer) rememberLiteral(d ast.ArrayDimFetch, key, value types.Type, s *scope) {
	if path, ok := a.literalPath(d, key); ok {
		s.narrowPath(path, value)
	}
}

func (a *Analyzer) literalPathType(d ast.ArrayDimFetch, key types.Type, s *scope) (types.Type, bool) {
	path, ok := a.literalPath(d, key)
	if !ok {
		return types.Type{}, false
	}
	i := s.find(path)
	if i < 0 {
		return types.Type{}, false
	}
	return s.vars[i].typ, true
}

func shapeItem(shape, key types.Type) (types.Type, bool) {
	if key.IsNil() {
		return types.Type{}, false
	}
	for i := range shape.Len() {
		item := shape.At(i)
		if types.Equal(item.Key(), key) {
			return item.Value(), true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) takeScope() codex.Class {
	k := a.closureScope
	a.closureScope = codex.Class{}
	return k
}

func (a *Analyzer) takeThis(s *scope) (types.Type, bool) {
	bound := a.closureThis
	a.closureThis = types.Type{}
	if !bound.IsNil() {
		return bound, true
	}
	this, ok := s.get(token.TextThis)
	return this.typ, ok
}

type pendingAssignment struct {
	variable string
	value    ast.Expr
	callee   declared
}

func (a *Analyzer) assignmentOf(as ast.Assign) pendingAssignment {
	v, ok := ast.As[ast.Variable](as.Target())
	if !ok {
		return pendingAssignment{}
	}
	return pendingAssignment{variable: ast.VariableName(a.src.Text, v), value: as.Value()}
}

func (a *Analyzer) capturedReference(name string, s *scope) types.Type {
	v, ok := s.get(name)
	t := v.typ
	if !ok {
		t = a.arena.Null()
	}
	if name != a.assigning.variable {
		return t
	}
	if a.assigning.value.Kind() == ast.KindClosure {
		return types.Type{}
	}
	d := a.assigning.callee
	if d.name == token.TextConstructor {
		return a.either(t, d.receiver)
	}
	if !d.ok {
		return t
	}
	c, _ := a.expectingCallee(d, nil)
	return a.either(t, a.templateBounds(a.branches(a.bind(a.expand(d.returnType(a.arena)), nil, c))))
}

func (d declared) returnType(arena *types.Arena) types.Type {
	if d.kind == FunctionCall {
		return d.member.Type()
	}
	return d.look.Type(arena)
}

type lambdaFrame struct {
	assigning              pendingAssignment
	pure, impurity, lambda bool
	exit                   *scope
	effects                *effects
}

func (a *Analyzer) enterLambda() lambdaFrame {
	outer := lambdaFrame{a.assigning, a.fn.pure, a.impurity, a.fn.lambda, a.fn.exit, a.fn.effects}
	a.assigning = pendingAssignment{}
	a.fn.pure, a.impurity, a.fn.lambda, a.fn.exit, a.fn.effects = false, false, true, nil, nil
	return outer
}

func (a *Analyzer) leaveLambda(outer lambdaFrame, params ast.Nodes[ast.Param], body ast.Node) bool {
	pure := !a.impurity && !a.impureSyntax(params, body)
	a.assigning = outer.assigning
	a.fn.pure, a.impurity, a.fn.lambda, a.fn.exit, a.fn.effects = outer.pure, outer.impurity, outer.lambda, outer.exit, outer.effects
	return pure
}

func (a *Analyzer) closure(c ast.Closure, s *scope) types.Type {
	this, bound := a.takeThis(s)
	defer a.rescoped(a.takeScope())()
	expected, sent := a.closureParams, a.closureReturn
	a.closureReturn = types.Type{}
	mark := len(a.declared)
	defer func() { a.declared = a.declared[:mark] }()
	for _, use := range c.Uses().All() {
		if use.ByRef() {
			name := ast.VariableName(a.src.Text, use.Var())
			a.declared = append(a.declared, written{name, a.capturedReference(name, s)})
		}
	}
	refs := a.declared[mark:]
	if len(refs) > 0 {
		a.quiet++
		a.closureParams = expected
		_, end := a.closurePass(c, s, closing{this: this, bound: bound, refs: refs, sent: sent})
		a.quiet--
		for i := range refs {
			refs[i].typ = a.widened(refs[i].typ, a.arena.Union(refs[i].typ, end[i]))
		}
	}
	a.closureParams = expected
	t, _ := a.closurePass(c, s, closing{this: this, bound: bound, refs: refs, sent: sent})
	for _, ref := range refs {
		s.set(ref.variable, ref.typ)
	}
	return t
}

type closing struct {
	this  types.Type
	bound bool
	refs  []written
	sent  types.Type
}

func (a *Analyzer) closurePass(c ast.Closure, s *scope, cl closing) (types.Type, []types.Type) {
	inner := a.fresh()
	if cl.bound && !c.Static() {
		inner.set(token.TextThis, cl.this)
	}
	for _, ref := range cl.refs {
		inner.set(ref.variable, ref.typ)
	}
	for _, use := range c.Uses().All() {
		if use.ByRef() {
			continue
		}
		name := ast.VariableName(a.src.Text, use.Var())
		if v, ok := s.get(name); ok {
			inner.set(name, v.typ)
			inner.copyMethodGuards(s, name, name)
			if !v.native.IsNil() {
				inner.declareNative(name, v.native)
			}
		} else {
			a.report(named(UndefinedVariable, use.Var().Span(), name))
		}
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	params := a.signature(c.Params(), inner)
	returns := a.native(c.ReturnType())
	outer := a.enterLambda()
	f := a.fn
	f.returns, f.subject, f.closure, f.sentReturn, f.head = returns, subject{name: token.TextFunction}, true, cl.sent, bodyHead{params: c.Params(), uses: c.Uses(), returnsRef: c.ByRef()}
	a.body(f, c.Body(), inner)
	pure := a.leaveLambda(outer, c.Params(), c.Body().Node()) && len(cl.refs) == 0
	end := make([]types.Type, len(cl.refs))
	for i, ref := range cl.refs {
		v, _ := inner.get(ref.variable)
		end[i] = v.typ
	}
	a.release(inner)
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Static: c.Static(), Pure: pure, Signature: true, Params: params, Return: a.orMixed(a.lambdaReturn(returns, a.flow.result))}), end
}

func (a *Analyzer) arrow(f ast.ArrowFunction, s *scope) types.Type {
	this, bound := a.takeThis(s)
	defer a.rescoped(a.takeScope())()
	defer a.uncovered()()
	sent := a.closureReturn
	a.closureReturn = types.Type{}
	inner := a.clone(s)
	inner.exited = false
	switch {
	case f.Static():
		inner.unset(token.TextThis)
		inner.forgetPath(lateClassPath)
	case bound:
		inner.set(token.TextThis, this)
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	params := a.signature(f.Params(), inner)
	returns := a.native(f.ReturnType())
	outer := a.enterLambda()
	throws := a.openThrows()
	base := a.flow.base
	a.flow.base = len(a.flow.catches)
	generated := a.fn.generated
	a.fn.generated = [2]types.Type{}
	restore := a.discarding(f.Body())
	inferred := a.sendExpr(f.Body(), inner, func() types.Type { return sent })
	restore()
	if generates(f.Node()) == generatorYes {
		inferred = a.generatorOf(a.fn.generated, a.arena.Void())
	}
	returns = a.lambdaReturn(returns, inferred)
	a.fn.generated = generated
	a.flow.base = base
	a.closeThrows(throws)
	pure := a.leaveLambda(outer, f.Params(), f.Body().Node())
	a.release(inner)
	return a.arena.Callable(types.CallableSpec{Form: types.Closure, Static: f.Static(), Pure: pure, Signature: true, Params: params, Return: a.orMixed(returns)})
}

func (a *Analyzer) signature(ps ast.Nodes[ast.Param], s *scope) []types.Type {
	expected := a.closureParams
	a.closureParams = nil
	mark := len(a.typeBuf)
	for i, p := range ps.All() {
		native := codex.ParamNative(a.arena, a.native(p.Type()), p.Default(), a.src.Text)
		t, local := native, native
		if i < len(expected) && !p.Variadic() && (!isUnknown(expected[i]) || expected[i].Explicit()) {
			if t.IsNil() {
				t = expected[i]
			}
			local = a.narrowed(t, expected[i])
			if native.IsNil() && isUnknown(t) {
				t = types.Type{}
			}
		}
		name := ast.VariableName(a.src.Text, p.Var())
		s.set(name, a.paramType(local, variadic(p)))
		if !native.IsNil() && !p.Variadic() {
			s.declareNative(name, native)
		}
		if a.rec != nil {
			a.rec.note(p.ID(), factEnforced, factDocumented, !native.IsNil() && types.Equal(local, native))
		}
		a.typeBuf = append(a.typeBuf, a.arena.Param(types.ParamSpec{
			Type: a.orMixed(t), Name: name, ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: !p.Default().IsNil() || p.Variadic(),
		}))
	}
	return a.typeBuf[mark:len(a.typeBuf):len(a.typeBuf)]
}

func (a *Analyzer) narrowed(native, inferred types.Type) types.Type {
	t := a.check.Intersect(a.arena, native, inferred)
	switch {
	case t.Kind() == types.KindNever:
		return native
	case a.anyOf(native, isNull):
		return a.arena.Union(t, a.arena.Null())
	}
	return t
}

func (a *Analyzer) native(t ast.Type) types.Type {
	if t.IsNil() {
		return types.Type{}
	}
	out, _ := codex.NativeType(a.arena, t, a.src)
	return out
}
