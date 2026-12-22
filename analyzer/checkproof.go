package analyzer

import (
	"math"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	belowKey = "\\below\\"
	aboveKey = "\\above\\"

	msgIntegerOverflow = "%s %s %s can leave the integer range and become a float"
	msgUnprovenOffset  = "nothing shows that the offset %s exists on %s"
	msgNumericKey      = "the key %s may be a decimal integer, which PHP stores as an int"
	msgUnprovenVarTag  = "nothing shows that %s has the type %s of its @var: it is %s"
	msgUnprovenReturn  = "nothing shows that %s returns %s in the case where it returns %s"
	msgUnprovenResult  = "nothing shows that %s returns %s: PHP declares that it can return %s"
)

var provenByOthers = codes(MismatchedVarTag, UninitializedProperty, UnsetProperty, UninitializedRead, UnprovenArgument)

func (c *Config) EnableProofRules() {
	c.Strict |= StrictNulls | StrictMixed | StrictImplicitMixed | StrictFloats | StrictMaybes
	c.enableGroup(proofRules)
	for code := range registeredCodes() {
		if provenByOthers.has(code) {
			c.Severities[code] = Error
		}
	}
}

func (a *Analyzer) provenRange(op token.Kind, l, r types.Type, at ast.Span) {
	if !a.reports(codes(PossibleIntegerOverflow)) || isUnknown(l) || isUnknown(r) {
		return
	}
	left, right := a.filter(a.asNumber(l), isInt), a.filter(a.asNumber(r), isInt)
	if left.Kind() == types.KindNever || right.Kind() == types.KindNever {
		return
	}
	for x := range left.Atoms() {
		for y := range right.Atoms() {
			if !staysInteger(op, extent(x), extent(y)) {
				a.breach(PossibleIntegerOverflow, at, msgIntegerOverflow, l, op.Text(), r)
				return
			}
		}
	}
}

func (a *Analyzer) provenOperation(op token.Kind, left, right ast.Expr, l, r types.Type, s *scope) {
	if !a.reports(codes(PossibleIntegerOverflow)) {
		return
	}
	switch {
	case op == token.Plus && (isOneLit(r) && a.holdsLimit(belowKey, left, s) || isOneLit(l) && a.holdsLimit(belowKey, right, s)),
		op == token.Minus && isOneLit(r) && a.holdsLimit(aboveKey, left, s):
		return
	}
	a.provenRange(op, l, r, ast.Span{Start: left.Span().Start, End: right.Span().End})
}

func (a *Analyzer) provenStep(op token.Kind, operand ast.Expr, held types.Type, s *scope) {
	by, limit := token.Plus, belowKey
	if op == token.Decrement {
		by, limit = token.Minus, aboveKey
	}
	if a.reports(codes(PossibleIntegerOverflow)) && !a.holdsLimit(limit, operand, s) {
		a.provenRange(by, held, a.arena.IntLit(1), operand.Span())
	}
}

func isOneLit(t types.Type) bool { return t.Kind() == types.KindIntLit && t.IntValue() == 1 }

func (a *Analyzer) limitKey(limit string, e ast.Expr) (string, bool) {
	if v, ok := ast.As[ast.Variable](e); ok {
		return limit + token.TextVariablePrefix + ast.VariableName(a.src.Text, v), true
	}
	path, ok := a.pathOf(e)
	return limit + token.TextVariablePrefix + path, ok
}

func (a *Analyzer) holdsLimit(limit string, e ast.Expr, s *scope) bool {
	key, ok := a.limitKey(limit, e)
	return ok && s.find(key) >= 0
}

func (a *Analyzer) limitApart(b ast.Binary, s *scope, truthy bool) {
	if !a.enabled.has(PossibleIntegerOverflow) {
		return
	}
	left, right, op := assigned(b.Left()), assigned(b.Right()), b.Op()
	if !truthy {
		op = negated[op]
	}
	if !a.allOf(a.quietly(left, s).typ, isInt) || !a.allOf(a.quietly(right, s).typ, isInt) {
		return
	}
	switch op {
	case token.LessThan:
		a.limitTo(belowKey, left, s)
		a.limitTo(aboveKey, right, s)
	case token.GreaterThan:
		a.limitTo(aboveKey, left, s)
		a.limitTo(belowKey, right, s)
	}
}

func (a *Analyzer) limitTo(limit string, e ast.Expr, s *scope) {
	if key, ok := a.limitKey(limit, e); ok {
		s.narrowPath(key, documented(a.arena.True()))
	}
}

func extent(integer types.Type) types.Range {
	r := integer.Range()
	if !r.HasMin {
		r.Min = math.MinInt64
	}
	if !r.HasMax {
		r.Max = math.MaxInt64
	}
	return r
}

func staysInteger(op token.Kind, x, y types.Range) bool {
	fits := func(l, r int64) bool {
		_, ok := checkedIntOp(op, l, r)
		return ok
	}
	switch op {
	case token.Plus:
		return fits(x.Min, y.Min) && fits(x.Max, y.Max)
	case token.Minus:
		return fits(x.Min, y.Max) && fits(x.Max, y.Min)
	case token.Asterisk:
		return fits(x.Min, y.Min) && fits(x.Min, y.Max) && fits(x.Max, y.Min) && fits(x.Max, y.Max)
	case token.Pow:
		_, low := powChecked(x.Min, y.Max)
		_, high := powChecked(x.Max, y.Max)
		return y.Min >= 0 && low && high
	case token.Slash:
		return x.Min > math.MinInt64 || y.Min > -1 || y.Max < -1
	}
	return true
}

func (a *Analyzer) provenOffsets(l offsetLookup) {
	if a.undefinedRead != definedRead || !a.reports(codes(UnprovenOffset)) {
		return
	}
	key := a.arena.CastKey(l.key)
	for _, atom := range l.atoms {
		if !a.provesOffset(atom, key) {
			a.breach(UnprovenOffset, l.at, msgUnprovenOffset, l.key, l.array)
			return
		}
	}
}

func (a *Analyzer) provesOffset(atom, key types.Type) bool {
	switch atom.Kind() {
	case types.KindShape:
		return a.offsetExists(atom, key)
	case types.KindList, types.KindString:
		return atom.NonEmpty() && isZeroLit(key)
	case types.KindArray:
		return atom.NonEmpty() && literalKey(key) && types.Equal(atom.Key(), key)
	case types.KindStringLit:
		within := extent(key)
		length := int64(len(atom.Literal()))
		return isInt(key) && within.Min >= -length && within.Max < length
	}
	return true
}

func (a *Analyzer) provenKey(key types.Type, at ast.Span) {
	if a.reports(codes(PossiblyNumericKey)) && !key.IsNil() && a.anyOf(key, mayBecomeInteger) && !a.reportedWithin(at, codes(PossiblyNumericKey), at) {
		a.breach(PossiblyNumericKey, at, msgNumericKey, key)
	}
}

func mayBecomeInteger(key types.Type) bool {
	return key.Kind() == types.KindString && key.StringFlags()&types.NonDecimalInt == 0
}

func (a *Analyzer) provenVarTag(v taggedValue, annotated types.Type) {
	if !a.reports(codes(UnprovenVarTag)) {
		return
	}
	held := a.expand(v.held.typ)
	if isUnknown(held) {
		held = a.arena.ExplicitMixed()
	}
	if !a.check.Contains(annotated, held) {
		a.breach(UnprovenVarTag, v.at, msgUnprovenVarTag, v.of, annotated, held)
	}
}

func (a *Analyzer) provenReturn(t types.Type, at ast.Span, s *scope) {
	if !a.reports(codes(UnprovenReturn)) || a.fn.returns.IsNil() || !a.anyOf(a.fn.returns, isConditional) || a.returnsInEveryCase(a.fn.returns, t, s) {
		return
	}
	a.breach(UnprovenReturn, at, msgUnprovenReturn, a.fn.subject, a.fn.returns, t)
}

func (a *Analyzer) returnsInEveryCase(declared, t types.Type, s *scope) bool {
	if declared.Kind() != types.KindConditional {
		return !isUnknown(t) && a.check.Contains(a.expand(declared), t) || isUnknown(declared) || !a.allOf(declared, isConditional) && a.anyOf(declared, func(atom types.Type) bool {
			return isConditional(atom) && a.returnsInEveryCase(atom, t, s)
		})
	}
	truth := types.MaybeTruthy
	if subject := declared.Subject(); subject.Kind() == types.KindParamRef && s.holdsBinding(subject.Name(), boundByParameter) {
		held, _ := s.get(subject.Name())
		truth = a.relation(a.orMixed(held.typ), a.expand(declared.Target()))
	}
	if declared.Negated() {
		truth = negate(truth)
	}
	return (truth == types.AlwaysFalsy || a.returnsInEveryCase(declared.Then(), t, s)) &&
		(truth == types.AlwaysTruthy || a.returnsInEveryCase(declared.Else(), t, s))
}

func (a *Analyzer) provenResult(c callee, result types.Type, at ast.Span) {
	if !a.reports(codes(UnprovenResult)) || isUnknown(result) {
		return
	}
	if readsPosition(c) {
		a.missingResult(c, result, a.arena.Null(), at)
		return
	}
	hooked := c.subject.class == token.TextNone && len(a.hooks.returns.functions[string(a.hooks.lowered(c.subject.name))]) > 0
	if hooked || c.returns.Kind() == types.KindNever ||
		a.anyOf(c.returns, func(atom types.Type) bool { return isConditional(atom) || isTemplate(atom) }) {
		return
	}
	native := a.arena.Import(c.member.Native())
	for _, absent := range [...]types.Type{a.arena.Null(), a.arena.False()} {
		if !native.IsNil() && !isUnknown(native) && a.check.Contains(native, absent) {
			a.missingResult(c, result, absent, at)
		}
	}
}

func (a *Analyzer) missingResult(c callee, result, absent types.Type, at ast.Span) {
	if !a.check.Contains(result, absent) {
		a.breach(UnprovenResult, at, msgUnprovenResult, c.subject, result, absent)
	}
}
