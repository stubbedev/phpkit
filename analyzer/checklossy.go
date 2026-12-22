package analyzer

import (
	"math"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgImplicitStringCast = "%s is converted to a string by its __toString() method"
	msgAbsentJoined       = "%s is joined to a string, and %s becomes an empty string"
	msgArrayToNumber      = "%s of %s gives 0 or 1, depending on whether the array is empty"
	msgFractionDropped    = "%s converts %s to an int, which loses part of its value"
)

var joinedCodes = codes(PossiblyNullConcatenation, PossiblyFalseConcatenation)

func (a *Analyzer) arrayToNumber(t types.Type, conversion string, at ast.Span) {
	if t.IsNil() || !a.enabled.has(RiskyCast) || !a.anyOf(t, isArray) || !a.allOf(t, a.countable) {
		return
	}
	a.breach(RiskyCast, at, msgArrayToNumber, conversion, t.Describe())
}

func (a *Analyzer) countable(atom types.Type) bool { return !isObject(atom) && !isUnknown(atom) }

var integerOperators = [token.NumKinds]bool{
	token.Percent: true, token.Ampersand: true, token.BitwiseOr: true, token.BitwiseXor: true, token.ShiftLeft: true, token.ShiftRight: true,
}

func (a *Analyzer) fractionDropped(op token.Kind, t types.Type, at ast.Span) {
	if t.IsNil() || !a.enabled.has(ImplicitFloatToIntCast) || !a.anyOf(t, losesAsInt) {
		return
	}
	a.breach(ImplicitFloatToIntCast, at, msgFractionDropped, op.Text(), t.Describe())
}

func losesAsInt(atom types.Type) bool {
	if atom.Kind() != types.KindFloatLit {
		return false
	}
	f := atom.FloatValue()
	return math.Trunc(f) != f || f < math.MinInt64 || f >= -math.MinInt64
}

func (a *Analyzer) coercedToString(declared, given types.Type, at ast.Span) {
	if !a.strictTypes && a.enabled.has(ImplicitStringCast) && a.anyOf(declared, isPlainString) {
		a.objectToString(declared, given, at)
	}
}

func (a *Analyzer) objectToString(accepted, given types.Type, at ast.Span) {
	if !a.enabled.has(ImplicitStringCast) || a.inAnonymousClass() {
		return
	}
	if object, ok := a.convertedObject(accepted, given); ok {
		a.breach(ImplicitStringCast, at, msgImplicitStringCast, object)
	}
}

func (a *Analyzer) convertedObject(accepted, given types.Type) (types.Type, bool) {
	for atom := range given.Atoms() {
		if atom.Kind() == types.KindNamed && !isStringable(atom) && !a.check.Contains(accepted, atom) && a.convertible(atom) {
			return atom, true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) joinedToString(t types.Type, operand ast.Expr) {
	if t.IsNil() || t.Benevolent() || a.quiet > 0 || !a.reports(joinedCodes) {
		return
	}
	null, no := a.anyOf(t, isNull), a.anyOf(t, isFalseAtom)
	if !null && !no || a.provenElsewhere(operand) {
		return
	}
	if null {
		a.breach(PossiblyNullConcatenation, operand.Span(), msgAbsentJoined, t.Describe(), token.TextNull)
	}
	if no {
		a.breach(PossiblyFalseConcatenation, operand.Span(), msgAbsentJoined, t.Describe(), token.TextFalse)
	}
}

func (a *Analyzer) provenElsewhere(operand ast.Expr) bool {
	v, ok := ast.As[ast.Variable](operand)
	if !ok {
		name, _, called := a.calledFunction(operand)
		return called && name == functionArrayReduce
	}
	if a.fn.lambda {
		return true
	}
	proven := false
	proves := func(e ast.Expr) {
		w, ok := ast.As[ast.Variable](e)
		proven = proven || ok && ast.VariableName(a.src.Text, w) == ast.VariableName(a.src.Text, v)
	}
	ast.Walk(a.fn.body, func(n ast.Node) bool {
		if proven || n.Span().Start >= operand.Span().Start {
			return false
		}
		switch n.Kind() {
		case ast.KindArg:
			proves(ast.Narrow[ast.Arg](n).Value())
		case ast.KindBinary:
			if b := ast.Narrow[ast.Binary](n); b.Op() == token.IsEqual || b.Op() == token.IsNotEqual {
				proves(b.Left())
				proves(b.Right())
			}
		}
		return true
	})
	return proven
}
