package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnneededControlParentheses struct {
	onAny
	statements map[string]bool
}

func newNoUnneededControlParentheses(o *options) fixer {
	given := o.texts(optionStatements,
		[]string{valueBreak, valueClone, valueContinue, valueEchoPrint, valueReturn, valueSwitchCase, valueYield},
		[]string{
			valueBreak, valueClone, valueContinue, valueEchoPrint, valueNegativeInstanceof, valueOthers,
			valueReturn, valueSwitchCase, valueYield, valueYieldFrom,
		})
	statements := make(map[string]bool, len(given))
	for _, name := range given {
		statements[name] = true
	}
	return noUnneededControlParentheses{onAny: onAny(openParens), statements: statements}
}

var (
	operandBlockStarts = tokens.SetOf(tokens.ArrayBracketOpen, token.LeftBrace, tokens.DestructuringOpen, tokens.DynamicPropOpen, tokens.DynamicVarOpen, token.LeftBracket, token.LeftParen)
	operandBlockEnds   = tokens.SetOf(tokens.ArrayBracketClose, token.RightBrace, tokens.DestructuringClose, tokens.DynamicPropClose, tokens.DynamicVarClose, token.RightBracket, token.RightParen)
	startsAlone        = inclusions.With(token.Semicolon, token.LeftBrace, token.OpenTag, token.OpenTagWithEcho, token.Echo,
		token.Print, token.Return, token.Throw, token.Yield, token.YieldFrom, token.Break, token.Continue)
	takesArgument    = inclusions.With(token.Print, token.Yield, token.YieldFrom)
	needsParentheses = inclusions.With(tokens.ClassConstant, tokens.DynamicVarClose, tokens.ReturnRef,
		tokens.UseLambda, token.Array, token.Catch, token.Class, token.Declare, token.ElseIf, token.Empty,
		token.Exit, token.Eval, token.Fn, token.Foreach, token.For, token.Function, token.HaltCompiler, token.If,
		token.Isset, token.List, token.Identifier, token.Switch, token.Static, token.Unset, token.Variable,
		token.While, token.Match)
	operandParts = tokens.ObjectOperators.Or(tokens.MagicConstants).With(token.Dollar, token.ConstantString,
		token.FloatLiteral, token.DoubleColon, token.IntegerLiteral, token.NamespaceSeparator, token.Identifier,
		token.Variable, token.Static)
	accessStarts    = tokens.ObjectOperators.With(token.LeftBracket)
	accessParts     = tokens.ObjectOperators.With(token.Dollar, token.DoubleColon, token.Identifier, token.Variable)
	returnTypeParts = tokens.SetOf(token.Identifier, tokens.TypeIntersection, tokens.TypeAlternation)
	arrowBodyEnds   = tokens.SetOf(token.Semicolon, token.Comma, token.CloseTag)
	noSpaceAfter    = arrowBodyEnds.Or(accessStarts).Or(operandBlockEnds)
	noSpaceBefore   = operandBlockStarts.With(token.RightBrace, token.Exit, token.OpenTag)
	caseOrTernary   = tokens.SetOf(token.Case, token.Question)
)

// statementOf gives the option that is for parentheses after a kind, or none.
func statementOf(before token.Kind) string {
	switch before {
	case token.Break:
		return valueBreak
	case token.Case:
		return valueSwitchCase
	case token.Continue:
		return valueContinue
	case token.Echo, token.Print:
		return valueEchoPrint
	case token.Return:
		return valueReturn
	case token.Yield:
		return valueYield
	case token.YieldFrom:
		return valueYieldFrom
	default:
		if inclusions.Has(before) {
			return token.TextNone
		}
		return valueOthers
	}
}

// parentheses are a pair and what is around it.
type parentheses struct {
	open, end     int
	before, after int
}

func (r noUnneededControlParentheses) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).In(openParens) {
			continue
		}
		end := f.BlockEnd(i)
		p := parentheses{open: i, end: end, before: f.Prev(i), after: f.Next(end)}
		if statement := f.uselessFor(p); r.statements[statement] {
			f.unwrap(p)
		}
	}
}

// uselessFor gives the option by which parentheses are useless, or none when they are not.
func (f *file) uselessFor(p parentheses) string {
	before := f.At(p.before)
	switch {
	case f.Next(p.open) == p.end:
		if before.Is(token.Exit) {
			return valueOthers
		}
		return token.TextNone
	case before.In(needsParentheses):
		return token.TextNone
	case f.wrapsAll(p.before, p.after):
		return statementOf(before.Kind)
	case before.Is(token.Clone):
		if f.wrapsCloned(p) {
			return valueClone
		}
		return token.TextNone
	}
	if at := f.onlyInstanceOf(p); at != tokens.None {
		switch {
		case !f.wrapsInstanceOf(p, at):
			return token.TextNone
		case before.Is(token.Bang):
			return valueNegativeInstanceof
		default:
			return valueOthers
		}
	}
	if f.wrapsOperand(p) {
		return statementOf(before.Kind)
	}
	return token.TextNone
}

func (f *file) wrapsAll(before, after int) bool {
	return f.wrapsArgument(before, after) || f.wrapsValue(before, after)
}

// wrapsValue tells whether what is between two places is all of a statement, of the body of an arrow
// function, of a part of a for or of an item.
func (f *file) wrapsValue(before, after int) bool {
	return f.wrapsStatement(before, after) || f.wrapsArrowBody(before, after) ||
		f.wrapsPartOfFor(before, after) || f.wrapsItem(before, after)
}

func (f *file) wrapsStatement(before, after int) bool {
	if f.At(before).Is(token.Case) {
		return f.At(after).In(colonOrSemicolon)
	}
	return f.At(after).In(statementEnds) && f.startsStatement(before)
}

func (f *file) startsStatement(before int) bool {
	if f.At(before).Is(token.RightBrace) {
		return !f.endsDynamicName(before)
	}
	return f.At(before).In(startsAlone)
}

// endsDynamicName tells whether the } at a place is that of a name as in A::{$b}.
func (f *file) endsDynamicName(i int) bool {
	i = f.Prev(f.BlockStart(i))
	switch f.At(i).Kind {
	case token.DoubleColon:
		return true
	case token.Colon:
		return !f.At(f.PrevOf(i, caseOrTernary)).Is(token.Case)
	default:
		return false
	}
}

func (f *file) wrapsArrowBody(before, after int) bool {
	if !f.At(before).Is(token.DoubleArrow) {
		return false
	}
	i := f.Prev(before)
	if f.At(i).Is(token.Identifier) {
		for f.At(i).In(returnTypeParts) {
			i = f.Prev(i)
		}
		if !f.At(i).Is(tokens.TypeColon) {
			return false
		}
		i = f.Prev(i)
	}
	if !f.At(i).Is(token.RightParen) {
		return false
	}
	i = f.Prev(f.BlockStart(i))
	if f.At(i).Is(tokens.ReturnRef) {
		i = f.Prev(i)
	}
	return f.At(i).Is(token.Fn) && f.At(after).In(arrowBodyEnds)
}

func (f *file) wrapsPartOfFor(before, after int) bool {
	switch {
	case f.At(before).Is(token.LeftParen) && f.At(after).Is(token.Semicolon):
		return f.At(f.Prev(before)).Is(token.For)
	case f.At(before).Is(token.Semicolon) && f.At(after).Is(token.RightParen):
		return f.At(f.Prev(f.BlockStart(after))).Is(token.For)
	default:
		return false
	}
}

func (f *file) wrapsArgument(before, after int) bool {
	return f.At(before).In(takesArgument) && f.wrapsItem(f.Prev(before), after)
}

func (f *file) wrapsItem(before, after int) bool {
	return f.startsItem(before) && f.endsItem(after)
}

func (f *file) startsItem(before int) bool {
	return f.At(before).Is(token.Comma) || f.At(before).In(operandBlockStarts)
}

func (f *file) endsItem(after int) bool {
	return f.At(after).Is(token.Comma) || f.At(after).In(operandBlockEnds)
}

func (f *file) wrapsAssigned(before, after int) bool {
	return f.At(before).Is(token.Equals) && f.At(after).In(statementEnds)
}

func (f *file) wrapsCloned(p parentheses) bool {
	before := f.Prev(p.before)
	if !f.At(before).Is(token.Question) && !f.wrapsAssigned(before, p.after) && !f.wrapsValue(before, p.after) {
		return false
	}
	start := p.open
	if first := f.Next(start); f.At(first).Is(token.New) {
		start = first
	}
	return !f.hasOperation(start, p.end)
}

func (f *file) onlyInstanceOf(p parentheses) int {
	kinds := tokens.SetOf(token.InstanceOf)
	at := f.NextOf(p.open, kinds)
	if at == tokens.None || at > p.end {
		return tokens.None
	}
	if another := f.NextOf(at, kinds); another != tokens.None && another < p.end {
		return tokens.None
	}
	return at
}

func (f *file) wrapsInstanceOf(p parentheses, at int) bool {
	if f.hasOperation(p.open, at) || f.hasOperation(at, p.end) {
		return false
	}
	before := p.before
	if f.At(before).Is(token.Bang) {
		before = f.Prev(before)
	}
	return f.wrapsAssigned(before, p.after) || f.wrapsValue(before, p.after)
}

func (f *file) wrapsOperand(p parentheses) bool {
	if f.hasOperation(p.open, p.end) {
		return false
	}
	before, after := p.before, p.after
	for f.isBeforeOperand(before) {
		before = f.Prev(before)
	}
	if f.At(after).In(accessStarts) {
		after = f.accessEnd(after)
		if f.IsUnaryAfter(after) {
			after = f.Next(after)
		}
	}
	if before != p.before || after != p.after {
		if f.At(before).In(needsParentheses) {
			return false
		}
		if f.wrapsAll(before, after) {
			return true
		}
	}
	operatorBefore, operatorAfter := f.IsBinary(before), f.IsBinary(after)
	switch {
	case operatorBefore && operatorAfter:
		return true
	case operatorBefore:
		return f.endsItem(after) || f.At(after).In(statementEnds)
	case operatorAfter:
		return f.startsItem(before) || f.At(before).Is(token.Case) || f.startsStatement(before)
	default:
		return false
	}
}

// isBeforeOperand tells whether the token at a place is a cast or an operator with one operand.
func (f *file) isBeforeOperand(i int) bool {
	return f.At(i).In(tokens.Casts) || f.IsUnaryBefore(i)
}

func (f *file) accessEnd(i int) int {
	for {
		switch t := f.At(i); {
		case t.In(operandBlockStarts):
			i = f.Next(f.BlockEnd(i))
		case t.In(accessParts):
			i = f.Next(i)
		default:
			return i
		}
	}
}

func (f *file) hasOperation(start, end int) bool {
	for i := f.Next(start); i != end; i = f.Next(i) {
		if f.At(i).OpensBlock() {
			i = f.BlockEnd(i)
			continue
		}
		if !f.At(i).In(operandParts) {
			return true
		}
	}
	return false
}

func (f *file) unwrap(p parentheses) {
	before, after := f.At(p.before), f.At(p.after)
	spaceAfter := !after.In(noSpaceAfter) && (!after.Is(token.Colon) || !before.Is(token.Case))
	spaceBefore := !before.In(noSpaceBefore) && !f.isBeforeOperand(p.before)
	f.removeParenthesis(p.end, spaceAfter)
	f.removeParenthesis(p.open, spaceBefore)
}

func (f *file) removeParenthesis(i int, spaced bool) {
	if spaced && !f.isSpaceOrComment(f.PrevNonEmpty(i)) && !f.isSpaceOrComment(f.NextNonEmpty(i)) {
		f.Set(i, tokens.Space(oneSpace))
		return
	}
	f.ClearMerging(i)
}

func (f *file) isSpaceOrComment(i int) bool {
	return f.At(i).IsWhitespace() || f.At(i).IsComment()
}
