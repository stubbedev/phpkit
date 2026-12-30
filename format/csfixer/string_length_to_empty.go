package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	emptyLiteral = singleQuoteText + singleQuoteText
)

type stringLengthToEmpty struct{ onKind }

type functionCall struct {
	name, open, end int
}

func (stringLengthToEmpty) fix(f *file) {
	var calls []functionCall
	for i := 0; ; {
		name, open, end, found := f.FindCall(functionStrlen, i, f.Len()-1)
		if !found {
			break
		}
		calls = append(calls, functionCall{name, open, end})
		i = open + 1
	}
	for _, call := range slices.Backward(calls) {
		if len(f.Arguments(call.open, call.end)) == 1 {
			f.lengthTestToEmpty(call)
		}
	}
}

var (
	// flippedComparisons are the operators that a length is tested with, each with the one that means the
	// same when its operands change places.
	flippedComparisons = map[token.Kind]token.Kind{
		token.IsIdentical:      token.IsIdentical,
		token.IsNotIdentical:   token.IsNotIdentical,
		token.IsSmallerOrEqual: token.IsGreaterOrEqual,
		token.IsGreaterOrEqual: token.IsSmallerOrEqual,
		token.LessThan:         token.GreaterThan,
		token.GreaterThan:      token.LessThan,
	}
	bindsTighterThanComparison = tokens.SetOf(token.InstanceOf, token.Pow, token.ShiftLeft, token.ShiftRight, token.Bang,
		token.Percent, token.Asterisk, token.Plus, token.Minus, token.Dot, token.Slash, token.Tilde, token.Question)
	measuredParts = tokens.ObjectOperators.Or(tokens.Comments).With(token.Variable, token.Identifier, token.Whitespace,
		token.Invalid)
)

func (f *file) lengthTestToEmpty(call functionCall) {
	before, after := f.Prev(call.name), f.Next(call.end)
	separator := tokens.None
	if f.At(before).Is(token.NamespaceSeparator) {
		separator, before = before, f.Prev(before)
	}
	operator, number := after, f.Next(after)
	comparison := f.At(after).Kind
	if flipped, ok := flippedComparisons[f.At(before).Kind]; ok {
		operator, number, comparison = before, f.Prev(before), flipped
		before = f.Prev(number)
	} else {
		after = f.Next(number)
	}
	test, ok := emptinessTest(comparison, f.At(number))
	if !ok || f.At(before).In(bindsTighterThanComparison) || f.At(after).In(bindsTighterThanComparison) {
		return
	}
	keepsParentheses := f.needsParentheses(call)
	f.Set(number, tokens.Token{Kind: token.ConstantString, Text: emptyLiteral})
	f.Set(operator, tokens.Of(test))
	if !keepsParentheses {
		f.ClearMerging(call.end)
		f.ClearMerging(call.open)
	}
	f.ClearMerging(call.name)
	if separator != tokens.None {
		f.ClearMerging(separator)
	}
}

// emptinessTest gives the operator that compares a string with ” to the same end as the one given
// compares its length with a number.
func emptinessTest(comparison token.Kind, number tokens.Token) (token.Kind, bool) {
	if !number.Is(token.IntegerLiteral) {
		return token.Invalid, false
	}
	switch number.Text {
	case zeroText:
		switch comparison {
		case token.IsIdentical, token.IsSmallerOrEqual:
			return token.IsIdentical, true
		case token.IsNotIdentical, token.GreaterThan:
			return token.IsNotIdentical, true
		}
	case textOne:
		switch comparison {
		case token.LessThan:
			return token.IsIdentical, true
		case token.IsGreaterOrEqual:
			return token.IsNotIdentical, true
		}
	}
	return token.Invalid, false
}

// needsParentheses tells whether the argument of a call is more than a variable, a constant or a call.
func (f *file) needsParentheses(call functionCall) bool {
	i := f.Next(call.open)
	if f.At(i).In(tokens.Casts) {
		i = f.Next(i)
	}
	for ; i < call.end; i++ {
		t := f.At(i)
		switch {
		case t.In(measuredParts):
		case t.OpensBlock():
			i = f.BlockEnd(i)
		default:
			return true
		}
	}
	return false
}
