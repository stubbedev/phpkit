package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var (
	commutativeOperators  = tokens.Ampersands.With(token.Asterisk, token.BitwiseOr, token.BitwiseXor)
	beforeShortAssignment = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.LeftParen,
		token.RightParen, token.Comma, token.OpenTag, token.Return)
	assignedParts = nameKinds.With(token.Variable, token.Dollar, token.RightBracket, token.RightParen,
		tokens.DynamicPropClose, tokens.DynamicVarClose)
	bracelessControls    = tokens.SetOf(token.If, token.Else, token.ElseIf, token.For, token.Foreach, token.While)
	beforeOperandInBlock = tokens.BlockStarts.With(token.Comma)
	operandEnd           = statementEnds.With(token.Comma)
)

// shortenAssignments makes of $a = $a + 1 what is $a += 1, for each operator that has such a form:
// assignment gives it for the one at a place, or false.
func (f *file) shortenAssignments(assignment func(f *file, i int) (token.Kind, bool)) {
	for i := f.Len() - 1; i > 3; i-- {
		kind, ok := assignment(f, i)
		if !ok {
			continue
		}
		operand := f.operandBefore(i)
		equals := f.Prev(operand.Start)
		if !f.At(equals).Is(token.Equals) {
			continue
		}
		assigned := f.operandBefore(equals)
		if !f.startsAssignment(f.Prev(assigned.Start)) {
			continue
		}
		if !f.SameCode(assigned, operand) {
			if !f.At(i).In(commutativeOperators) {
				continue
			}
			operand = f.operandAfter(i)
			if !f.SameCode(assigned, operand) {
				continue
			}
		}
		f.Set(equals, tokens.Of(kind))
		f.ClearMerging(i)
		f.clearCode(operand)
		f.spaceInLineAfter(equals)
		f.spaceInLineAfter(assigned.End)
	}
}

// startsAssignment tells whether what follows the token at a place may be an assignment of which the
// value is not part of something else.
func (f *file) startsAssignment(before int) bool {
	if !f.At(before).Is(token.Colon) {
		return f.At(before).In(beforeShortAssignment)
	}
	label := f.Prev(before)
	return f.At(label).Is(token.Default) || f.At(f.Prev(label)).Is(token.Case) || f.IsAlternativeColon(before)
}

// clearCode clears what is between two places but for white space and comments. The last is neither.
func (f *file) clearCode(span tokens.Span) {
	for i := span.End; i >= span.Start; i = f.Prev(i) {
		f.ClearMerging(i)
	}
}

func (f *file) spaceInLineAfter(i int) {
	i = f.NextNonEmpty(i)
	if t := f.At(i); t.IsWhitespaceOf(token.TextBlanks) {
		f.Set(i, tokens.Space(oneSpace))
	} else if !t.IsWhitespace() {
		f.Insert(i, tokens.Space(oneSpace))
	}
}

func (f *file) operandAfter(i int) tokens.Span {
	i = f.Next(i)
	span := tokens.Span{Start: i, End: i}
	for {
		i = f.Next(i)
		t := f.At(i)
		if i == tokens.None || t.In(operandEnd) || t.ClosesBlock() {
			return span
		}
		if t.OpensBlock() {
			i = f.BlockEnd(i)
		}
		span.End = i
	}
}

func (f *file) operandBefore(i int) tokens.Span {
	prev := f.Prev(i)
	if f.At(prev).In(beforeOperandInBlock) {
		return tokens.Span{Start: i, End: i}
	}
	span := tokens.Span{Start: prev, End: prev}
	for f.At(prev).In(assignedParts) {
		if f.At(prev).ClosesBlock() {
			open := f.BlockStart(prev)
			if f.At(prev).Is(token.RightParen) && f.At(f.Prev(open)).In(bracelessControls) {
				break
			}
			prev = open
		}
		span.Start = prev
		prev = f.Prev(prev)
	}
	switch f.At(prev).Kind {
	case token.ObjectOperator:
		span.Start = f.operandBefore(prev).Start
	case token.DoubleColon:
		span.Start = f.operandBefore(f.Prev(prev)).Start
	}
	return span
}
