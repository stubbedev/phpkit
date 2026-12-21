package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

var conditionCodes = codes(RedundantCondition, ImpossibleCondition)

const undecided = types.AlwaysFalsy + 1

func (a *Analyzer) conclude(e ast.Expr, t types.Type, mark int) (types.Type, types.Truth) {
	var truth types.Truth
	switch e.Kind() {
	case ast.KindInstanceOf:
		truth = a.instanceTruth(ast.Narrow[ast.InstanceOf](e), mark)
		a.condition(e, truth)
	case ast.KindBinary:
		truth = a.binaryTruth(ast.Narrow[ast.Binary](e), mark)
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](e)
		if u.Op() != token.Bang {
			return t, undecided
		}
		a.condition(e, a.ownTruth(u.Operand(), mark))
		truth = negate(a.sideTruth(u.Operand(), mark))
		t = a.arena.Bool()
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		truth = a.callTruth(e, mark)
		a.condition(e, truth)
	case ast.KindTernary:
		a.condition(e, a.ownTruth(ast.Narrow[ast.Ternary](e).Cond(), mark))
		return t, undecided
	case ast.KindMatch:
		a.exhaustive(ast.Narrow[ast.Match](e), mark)
		return t, undecided
	case ast.KindThrow:
		if thrown, ok := a.evaluatedType(ast.Narrow[ast.Throw](e).Operand(), mark); ok {
			a.throw(e.Span(), thrown)
		}
		return t, types.MaybeTruthy
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return t, types.MaybeTruthy
	default:
		return t, undecided
	}
	return a.truthType(t, truth), truth
}

func truthOf(t types.Type) types.Truth {
	if !settled(t) {
		return types.MaybeTruthy
	}
	return types.Truthiness(t)
}

func (a *Analyzer) truthType(t types.Type, truth types.Truth) types.Type {
	switch truth {
	case types.AlwaysTruthy:
		return a.arena.True()
	case types.AlwaysFalsy:
		return a.arena.False()
	}
	return t
}

func (a *Analyzer) condition(e ast.Expr, truth types.Truth) {
	code := ImpossibleCondition
	switch {
	case truth == types.MaybeTruthy || !a.reports(conditionCodes) || a.inTrait():
		return
	case truth == types.AlwaysTruthy:
		if e.ID() == a.flow.last {
			return
		}
		code = RedundantCondition
	}
	a.report(named(code, e.Span(), e.Span().Text(a.src.Text)))
}

func (a *Analyzer) inTrait() bool {
	return a.fn.inClass && a.fn.class.Decl().Kind() == symbols.Trait
}

func (a *Analyzer) ownTruth(e ast.Expr, mark int) types.Truth {
	if a.checked(e) {
		return types.MaybeTruthy
	}
	return a.sideTruth(e, mark)
}

func (a *Analyzer) checked(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindInstanceOf, ast.KindTernary, ast.KindIsset, ast.KindEmpty:
		return true
	case ast.KindUnary:
		return ast.Narrow[ast.Unary](e).Op() == token.Bang
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](e).Op() {
		case token.IsEqual, token.IsNotEqual, token.IsIdentical, token.IsNotIdentical, token.LessThan, token.GreaterThan,
			token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.BooleanAnd, token.BooleanOr, token.And, token.Or:
			return true
		}
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		if name, _, ok := a.calledFunction(e); ok && name == functionInArray {
			return true
		}
		call, ok := a.asserting[e.ID()]
		return ok && call.asserts
	}
	return false
}

func settled(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for i := range t.NumAtoms() {
		switch atom := t.Atom(i); atom.Kind() {
		case types.KindMixed:
			if atom.Subtracted().IsNil() {
				return false
			}
		case types.KindNone, types.KindNever, types.KindVoid, types.KindTemplate, types.KindParamRef,
			types.KindConditional, types.KindOperator, types.KindClassConst, types.KindAlias:
			return false
		}
	}
	return true
}

func (a *Analyzer) known(t types.Type) bool {
	if !settled(t) {
		return false
	}
	for i := range t.NumAtoms() {
		if atom := t.Atom(i); atom.Kind() == types.KindNamed {
			if _, ok := a.classNamed(atom.Class()); !ok {
				return false
			}
		}
	}
	return true
}

func (a *Analyzer) exact(t types.Type) types.Type {
	if !a.anyOf(t, late) {
		return t
	}
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindNamed || atom.Late() == types.Exact {
			return types.Type{}, false
		}
		return a.withElems(atom, func(args []types.Type) types.Type { return a.arena.Named(atom.Class(), types.Exact, args...) }), true
	})
}

func late(t types.Type) bool { return t.Kind() == types.KindNamed && t.Late() != types.Exact }

func stored(e ast.Expr) bool {
	switch assigned(e).Kind() {
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		return true
	}
	return false
}

func (a *Analyzer) instanceTruth(i ast.InstanceOf, mark int) types.Truth {
	operand, ok := a.evaluatedType(i.Operand(), mark)
	if !ok || !a.known(operand) || stored(i.Operand()) {
		return types.MaybeTruthy
	}
	if ref, ok := codex.ClassOf(i.Class(), a.src); ok {
		if _, ok := a.classNamed(ref.Name); !ok {
			return types.MaybeTruthy
		}
		return a.relation(operand, a.arena.Named(ref.Name, ref.Late))
	}
	class, _ := a.evaluatedType(i.Class(), mark)
	object, certain := a.classObject(class)
	if object.IsNil() {
		return types.MaybeTruthy
	}
	if truth := a.relation(operand, object); truth != types.AlwaysTruthy || certain {
		return truth
	}
	return types.MaybeTruthy
}

func (a *Analyzer) relation(t, against types.Type) types.Truth {
	t = a.exact(t)
	switch {
	case a.check.Contains(against, t):
		return types.AlwaysTruthy
	case a.check.Intersect(a.arena, t, against).Kind() == types.KindNever:
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func (a *Analyzer) binaryTruth(b ast.Binary, mark int) types.Truth {
	var truth types.Truth
	switch b.Op() {
	case token.IsIdentical:
		truth = a.identity(b, mark)
		a.condition(b.Expr(), truth)
	case token.IsNotIdentical:
		truth = negate(a.identity(b, mark))
		a.condition(b.Expr(), truth)
	case token.LessThan, token.IsSmallerOrEqual, token.GreaterThan, token.IsGreaterOrEqual:
		truth = a.comparison(b, mark)
		a.condition(b.Expr(), truth)
	case token.BooleanAnd, token.And:
		truth = a.logical(b, mark, types.AlwaysFalsy)
	case token.BooleanOr, token.Or:
		truth = a.logical(b, mark, types.AlwaysTruthy)
	}
	return truth
}

func (a *Analyzer) comparison(b ast.Binary, mark int) types.Truth {
	l, lok := a.evaluatedType(b.Left(), mark)
	r, rok := a.evaluatedType(b.Right(), mark)
	if !lok || !rok || stored(b.Left()) || stored(b.Right()) || a.dynamic(b.Left()) || a.dynamic(b.Right()) {
		return types.MaybeTruthy
	}
	lr, ok := intBounds(l)
	if !ok {
		return types.MaybeTruthy
	}
	rr, ok := intBounds(r)
	if !ok {
		return types.MaybeTruthy
	}
	switch b.Op() {
	case token.GreaterThan:
		lr, rr = rr, lr
		fallthrough
	case token.LessThan:
		return ordered(lr.HasMax && rr.HasMin && lr.Max < rr.Min, lr.HasMin && rr.HasMax && lr.Min >= rr.Max)
	case token.IsGreaterOrEqual:
		lr, rr = rr, lr
	}
	return ordered(lr.HasMax && rr.HasMin && lr.Max <= rr.Min, lr.HasMin && rr.HasMax && lr.Min > rr.Max)
}

func ordered(always, never bool) types.Truth {
	switch {
	case always:
		return types.AlwaysTruthy
	case never:
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func intBounds(t types.Type) (types.Range, bool) {
	var out types.Range
	for i := range t.NumAtoms() {
		atom := t.Atom(i)
		if !isInt(atom) {
			return types.Range{}, false
		}
		r := atom.Range()
		if i == 0 {
			out = r
			continue
		}
		out.HasMin = out.HasMin && r.HasMin
		out.HasMax = out.HasMax && r.HasMax
		out.Min, out.Max = min(out.Min, r.Min), max(out.Max, r.Max)
	}
	return out, !t.IsNil()
}

func isBoolean(t types.Type) bool {
	switch t.Kind() {
	case types.KindBool, types.KindTrue, types.KindFalse:
		return true
	}
	return false
}

func negate(t types.Truth) types.Truth {
	switch t {
	case types.AlwaysTruthy:
		return types.AlwaysFalsy
	case types.AlwaysFalsy:
		return types.AlwaysTruthy
	}
	return t
}

func (a *Analyzer) identity(b ast.Binary, mark int) types.Truth {
	l, lok := a.evaluatedType(b.Left(), mark)
	r, rok := a.evaluatedType(b.Right(), mark)
	if !lok || !rok || l == r && !literal(l) || shares(l, r) || shares(r, l) ||
		stored(b.Left()) || stored(b.Right()) || a.dynamic(b.Left()) || a.dynamic(b.Right()) || !a.known(l) || !a.known(r) {
		return types.MaybeTruthy
	}
	if literal(l) && types.Equal(l, r) {
		return types.AlwaysTruthy
	}
	if a.check.Intersect(a.arena, l, r).Kind() == types.KindNever {
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func shares(t, value types.Type) bool {
	if !t.IsUnion() || !literal(value) {
		return false
	}
	for i := range t.NumAtoms() {
		if types.Equal(t.Atom(i), value) {
			return true
		}
	}
	return false
}

func (a *Analyzer) dynamic(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindConstFetch:
		_, keyword := codex.KeywordConstant(a.arena, e.Span().Text(a.src.Text))
		return !keyword
	case ast.KindClassConstFetch:
		ref, ok := codex.ClassOf(ast.Narrow[ast.ClassConstFetch](e).Class(), a.src)
		return !ok || ref.Late != types.Exact
	}
	return false
}

func (a *Analyzer) logical(b ast.Binary, mark int, decisive types.Truth) types.Truth {
	left, right := a.sideTruth(b.Left(), mark), a.sideTruth(b.Right(), mark)
	var truth types.Truth
	switch {
	case left == decisive || right == decisive:
		truth = decisive
	case left != types.MaybeTruthy && right != types.MaybeTruthy:
		truth = negate(decisive)
	default:
		return types.MaybeTruthy
	}
	if b.ID() != a.flow.statement && !a.reportedSide(b.Left(), left) && !a.reportedSide(b.Right(), right) {
		a.condition(b.Expr(), truth)
	}
	return truth
}

func (a *Analyzer) sideTruth(e ast.Expr, mark int) types.Truth {
	if ev, ok := a.evaluation(e, mark); ok {
		return ev.decided()
	}
	return types.MaybeTruthy
}

func (ev evaluation) decided() types.Truth {
	if ev.truth == undecided {
		return truthOf(ev.typ)
	}
	return ev.truth
}

func (a *Analyzer) reportedSide(e ast.Expr, truth types.Truth) bool {
	return truth != types.MaybeTruthy && !a.checked(e)
}

func (a *Analyzer) callTruth(e ast.Expr, mark int) types.Truth {
	if name, args, ok := a.calledFunction(e); ok && name == functionInArray {
		return a.membershipTruth(args, mark)
	}
	call, ok := a.asserting[e.ID()]
	if !ok || !call.asserts || !a.allOf(a.branches(call.declared.member.Type()), isBoolean) {
		return types.MaybeTruthy
	}
	site := callSiteOf(e)
	typeMark := len(a.typeBuf)
	for _, arg := range site.args.Args().All() {
		t, _ := a.evaluatedType(arg.Value(), mark)
		a.typeBuf = append(a.typeBuf, t)
	}
	argTypes := a.typeBuf[typeMark:len(a.typeBuf):len(a.typeBuf)]
	assertedMark := len(a.flow.asserted)
	truth, seen := types.AlwaysTruthy, false
	for _, target := range a.asserted(call, site, argTypes, codex.AssertsIfTrue) {
		if target.kind != codex.AssertsIfTrue || target.equality {
			continue
		}
		seen = true
		arg := argTypes[target.index]
		if !a.known(arg) || !a.narrowable(assigned(target.arg)) || stored(assigned(target.arg)) {
			truth = types.MaybeTruthy
			continue
		}
		relation := a.relation(arg, target.typ)
		if target.negated {
			relation = negate(relation)
		}
		if relation == types.AlwaysFalsy {
			truth = types.AlwaysFalsy
			break
		}
		if relation == types.MaybeTruthy {
			truth = types.MaybeTruthy
		}
	}
	a.flow.asserted = a.flow.asserted[:assertedMark]
	a.typeBuf = a.typeBuf[:typeMark]
	kindExists, autoloads := classExistsKinds[token.ToLowerASCII(call.declared.member.Name())]
	if autoloads && len(argTypes) > 0 && a.namesOtherKind(argTypes[0], kindExists) {
		return types.AlwaysFalsy
	}
	if !seen || truth == types.AlwaysTruthy && autoloads {
		return types.MaybeTruthy
	}
	return truth
}

func (a *Analyzer) membershipTruth(args ast.ArgList, mark int) types.Truth {
	list := args.Args()
	if list.Len() <= strictArgument {
		return types.MaybeTruthy
	}
	for _, arg := range list.All() {
		if arg.Unpack() || !arg.Name().IsNil() {
			return types.MaybeTruthy
		}
	}
	strict, _ := a.evaluatedType(list.At(strictArgument).Value(), mark)
	needle, _ := a.evaluatedType(list.At(0).Value(), mark)
	haystack, _ := a.evaluatedType(list.At(1).Value(), mark)
	if strict.Kind() != types.KindTrue || !a.known(needle) || !a.allOf(haystack, generalArray) || a.allOf(haystack, types.Type.NonEmpty) {
		return types.MaybeTruthy
	}
	if _, values := a.keyValue(haystack); settled(values) && a.relation(needle, values) == types.AlwaysFalsy {
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func generalArray(t types.Type) bool {
	return t.Kind() == types.KindArray || t.Kind() == types.KindList
}

var classExistsKinds = map[string]func(symbols.ClassKind) bool{
	token.TextClassExists:     func(k symbols.ClassKind) bool { return k != symbols.Interface && k != symbols.Trait },
	token.TextInterfaceExists: func(k symbols.ClassKind) bool { return k == symbols.Interface },
	token.TextTraitExists:     func(k symbols.ClassKind) bool { return k == symbols.Trait },
	token.TextEnumExists:      func(k symbols.ClassKind) bool { return k == symbols.Enum },
}

func (a *Analyzer) namesOtherKind(t types.Type, exists func(symbols.ClassKind) bool) bool {
	return a.allOf(t, func(atom types.Type) bool {
		name, ok := atom.StringValue()
		if !ok {
			return false
		}
		k, ok := a.classNamed(name)
		return ok && !exists(k.Decl().Kind())
	})
}

func autoloadedOneName(t types.Type) bool {
	return t.Kind() == types.KindStringLit || t.Kind() == types.KindClassStringLit
}
