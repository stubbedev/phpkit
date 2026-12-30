package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionStrpos        = "strpos"
	functionStripos       = "stripos"
	functionStrtolower    = "strtolower"
	functionStrStartsWith = "str_starts_with"
	functionStrContains   = "str_contains"
)

type modernizeStrpos struct{ insensitive bool }

var (
	identities         = tokens.SetOf(token.IsIdentical, token.IsNotIdentical)
	bindsMoreThanEqual = tokens.SetOf(token.Decrement, token.Increment, token.InstanceOf, token.IsGreaterOrEqual,
		token.IsSmallerOrEqual, token.Pow, token.ShiftLeft, token.ShiftRight, token.Bang, token.Percent, token.Asterisk,
		token.Plus, token.Minus, token.Dot, token.Slash, token.LessThan, token.GreaterThan, token.Tilde)
)

func newModernizeStrpos(o *options) fixer {
	return modernizeStrpos{insensitive: o.flag(optionModernizeStripos, false)}
}

func (modernizeStrpos) candidate(l *tokens.List) bool {
	return l.Found(token.Identifier) && l.FoundAny(identities)
}

func (r modernizeStrpos) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		insensitive := r.insensitive && f.At(i).IsWord(token.Identifier, functionStripos)
		if !insensitive && !f.At(i).IsWord(token.Identifier, functionStrpos) || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		end := f.BlockEnd(open)
		if len(f.Arguments(open, end)) != 2 {
			continue
		}
		operator, operand, compared := f.comparedPosition(i, f.Prev)
		if !compared {
			operator, operand, compared = f.comparedPosition(end, f.Next)
		}
		if compared {
			f.askForString(i, operator, operand, insensitive)
		}
	}
}

// comparedPosition gives the places of the operator and of the 0 or false that the position from a call is
// compared with on one side of the call.
func (f *file) comparedPosition(from int, step func(int) int) (operator, operand int, ok bool) {
	operator = step(from)
	if f.At(operator).Is(token.NamespaceSeparator) {
		operator = step(operator)
	}
	if !f.At(operator).In(identities) {
		return operator, operand, false
	}
	operand = step(operator)
	if t := f.At(operand); t != (tokens.Token{Kind: token.IntegerLiteral, Text: zeroText}) && !t.IsWord(token.Identifier, token.TextFalse) {
		return operator, operand, false
	}
	beyond := f.At(step(operand))
	return operator, operand, !beyond.In(bindsMoreThanEqual) && !beyond.Is(token.NamespaceSeparator)
}

func (f *file) askForString(name, operator, operand int, insensitive bool) {
	function, negated := functionStrContains, f.At(operator).Is(token.IsIdentical)
	if f.At(operand).Is(token.IntegerLiteral) {
		function, negated = functionStrStartsWith, !negated
	}
	f.ClearMerging(operator)
	f.ClearMerging(operand)
	f.ClearMerging(name)
	if negated {
		start := name
		if qualifier := f.Prev(name); f.At(qualifier).Is(token.NamespaceSeparator) {
			start = qualifier
		}
		f.Insert(start, tokens.Of(token.Bang))
		name++
	}
	f.Insert(name, tokens.Name(function))
	if insensitive {
		f.lowerArguments(name)
	}
}

func (f *file) lowerArguments(name int) {
	call := []tokens.Token{tokens.Name(functionStrtolower), tokens.Of(token.LeftParen)}
	qualified := f.At(name - 1).Is(token.NamespaceSeparator)
	if qualified {
		call = append([]tokens.Token{tokens.Of(token.NamespaceSeparator)}, call...)
	}
	open := f.Next(name)
	arguments := f.Arguments(open, f.BlockEnd(open))
	first, second := arguments[0], arguments[1]
	after := second.End + 1
	if f.At(second.Start).Is(token.Whitespace) {
		second.Start = f.Next(second.Start)
		// The tool takes a comma after the last argument into the call that it puts around that.
		if !qualified {
			after++
		}
	}
	f.Insert(after, tokens.Of(token.RightParen))
	f.Insert(second.Start, call...)
	f.Insert(first.End+1, tokens.Of(token.RightParen))
	f.Insert(first.Start, call...)
}
