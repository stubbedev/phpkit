package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// yodaStyle has the operators that get the variable on the right and those that get it on the left.
type yodaStyle struct {
	variableRight, variableLeft tokens.Set
	alwaysMove                  bool
}

var (
	equalOperators     = tokens.SetOf(token.IsEqual, token.IsNotEqual)
	identicalOperators = tokens.SetOf(token.IsIdentical, token.IsNotIdentical)
	orderOperators     = tokens.SetOf(token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.LessThan, token.GreaterThan)
)

func newYodaStyle(o *options) fixer {
	r := yodaStyle{alwaysMove: o.flag(optionAlwaysMoveVariable, false)}
	r.configure(o, optionEqual, true, equalOperators)
	r.configure(o, optionIdentical, true, identicalOperators)
	r.configure(o, optionLessAndGreater, nil, orderOperators)
	return r
}

func (r *yodaStyle) configure(o *options, name string, otherwise any, operators tokens.Set) {
	style, given := o.value(name)
	if !given {
		style = otherwise
	}
	switch style {
	case nil:
	case true:
		r.variableRight = r.variableRight.Or(operators)
	case false:
		r.variableLeft = r.variableLeft.Or(operators)
	default:
		o.refuse(optionIs, name, style)
	}
}

func (r yodaStyle) candidate(l *tokens.List) bool {
	return l.FoundAny(r.variableRight.Or(r.variableLeft))
}

func (r yodaStyle) fix(f *file) {
	for i := f.Len() - 1; i > 1; i-- {
		operator := f.At(i)
		if !operator.In(r.variableRight) && !operator.In(r.variableLeft) {
			continue
		}
		left, right := f.comparedBefore(i), f.comparedAfter(i)
		if r.misplaced(f, operator, left, right) {
			r.swap(f, i, left, right)
			i = left.Start
		}
	}
}

func (r yodaStyle) misplaced(f *file, operator tokens.Token, left, right tokens.Span) bool {
	yoda := operator.In(r.variableRight)
	if !yoda && f.At(f.Next(right.End)).In(tokens.Assignments) || f.destructuresIn(left) || f.destructuresIn(right) {
		return false
	}
	onLeft, onRight := r.isVariable(f, left), r.isVariable(f, right)
	if onLeft == onRight {
		return false
	}
	is, side := onRight, right
	if yoda {
		is, side = onLeft, left
	}
	return is && (r.alwaysMove || !f.At(side.Start).Is(token.LeftParen))
}

func mirroredOperator(operator token.Kind) token.Kind {
	switch operator {
	case token.IsSmallerOrEqual:
		return token.IsGreaterOrEqual
	case token.IsGreaterOrEqual:
		return token.IsSmallerOrEqual
	case token.LessThan:
		return token.GreaterThan
	case token.GreaterThan:
		return token.LessThan
	default:
		return operator
	}
}

func (r yodaStyle) swap(f *file, i int, left, right tokens.Span) {
	if operator := f.At(i); mirroredOperator(operator.Kind) != operator.Kind {
		f.Set(i, tokens.Of(mirroredOperator(operator.Kind)))
	}
	newLeft, newRight := r.fixedPart(f, right), r.fixedPart(f, left)
	f.ClearRange(right.Start, right.End)
	f.ClearRange(left.Start, left.End)
	f.Insert(right.Start, newRight...)
	f.Insert(left.Start, newLeft...)
}

// fixedPart gives one side of a comparison with the comparisons in it done.
func (r yodaStyle) fixedPart(f *file, part tokens.Span) []tokens.Token {
	own := f.Copy(part.Start, part.End)
	operators := r.variableRight.Or(r.variableLeft)
	for _, t := range own {
		if t.In(operators) {
			return r.fixedCode(f, f.Text(part.Start, part.End))
		}
	}
	return own
}

func (r yodaStyle) fixedCode(f *file, code string) []tokens.Token {
	of := &file{List: tokens.Lex(token.TextOpenTag+oneSpace+code+tokens.Of(token.Semicolon).Text, f.Version), Style: f.Style, path: f.path}
	r.fix(of)
	of.ClearEmpty()
	return of.Copy(1, of.Len()-2)
}

var (
	lowerThanComparison = tokens.Assignments.Or(tokens.Ampersands).Or(inclusions).With(token.BooleanAnd,
		token.BooleanOr, token.Case, token.DoubleArrow, token.Echo, token.Goto, token.And, token.Or, token.Xor,
		token.OpenTag, token.OpenTagWithEcho, token.Print, token.Return, token.Throw, token.Coalesce, token.Yield,
		token.YieldFrom, token.BitwiseOr, token.BitwiseXor, token.Question, token.Colon, token.Comma,
		token.Semicolon)
	spaceOrComment     = tokens.Comments.With(token.Whitespace)
	destructuringKinds = tokens.SetOf(token.List, tokens.DestructuringOpen, tokens.DestructuringClose)
	notInVariable      = tokens.Casts.With(token.InstanceOf, token.Bang)
	nameOrVariable     = tokens.SetOf(token.Identifier, token.Variable)
	closesConstants    = tokens.SetOf(token.LeftParen, token.RightParen, tokens.ArrayBracketClose)
	numberLiterals     = tokens.SetOf(token.IntegerLiteral, token.FloatLiteral)
)

// comparedAfter gives what the operator at a place compares with. It ends before it starts when that
// is an operator that binds less, as an include.
func (f *file) comparedAfter(i int) tokens.Span {
	at := i + 1
	for at < f.Len() {
		t := f.At(at)
		if t.In(lowerThanComparison) || t.ClosesBlock() {
			break
		}
		if t.OpensBlock() {
			at = f.BlockEnd(at)
		}
		at++
	}
	end := f.Prev(at)
	if f.At(end).Is(token.CloseTag) {
		end = f.Prev(end)
	}
	return tokens.Span{Start: f.Next(i), End: end}
}

func (f *file) comparedBefore(i int) tokens.Span {
	at := i - 1
	for other := false; at >= 0; at-- {
		t := f.At(at)
		if t.In(spaceOrComment) {
			continue
		}
		if t.Is(tokens.NamedArgumentColon) || t.In(lowerThanComparison) || t.OpensBlock() ||
			other && t.Is(token.RightBrace) {
			break
		}
		if t.ClosesBlock() {
			at = f.BlockStart(at)
			continue
		}
		other = true
	}
	return tokens.Span{Start: f.Next(at), End: f.Prev(i)}
}

func (f *file) destructuresIn(s tokens.Span) bool {
	for i := s.Start; i <= s.End; i++ {
		if f.At(i).In(destructuringKinds) {
			return true
		}
	}
	return false
}

func (r yodaStyle) isVariable(f *file, s tokens.Span) bool {
	first := f.At(s.Start)
	switch {
	case s.Start > s.End:
		return false
	case s.Start == s.End:
		return first.Is(token.Variable)
	case first.Is(token.LeftParen):
		return true
	case r.alwaysMove && f.hasOperator(s):
		return false
	}
	member := false
	for i := s.Start; i <= s.End; {
		t := f.At(i)
		if t.IsComment() || t.IsWhitespace() {
			i++
			continue
		}
		named := token.Variable
		if member {
			named = token.Identifier
		}
		if i == s.End {
			return t.Is(named)
		}
		next := f.Next(i)
		after := f.At(next)
		switch {
		case t.In(destructuringKinds):
			return false
		case t.Is(token.Identifier) && after.Is(token.DoubleColon):
			i = f.Next(next)
		case t.Is(token.NamespaceSeparator) && after.Is(token.Identifier),
			t.Is(token.Identifier) && after.Is(token.NamespaceSeparator):
			i = next
		case t.In(nameOrVariable) && after.IsObjectOperator():
			i = f.Next(next)
			member = true
		case t.Is(named) && after.Is(token.LeftBracket):
			end := f.BlockEnd(next)
			if end == s.End {
				return true
			}
			i = f.Next(end)
			if !f.At(i).In(accessStarts) {
				return false
			}
			i = f.Next(i)
			member = true
		case r.alwaysMove && t.In(nameOrVariable) && after.Is(token.LeftParen):
			return false
		case member && t.Is(tokens.DynamicPropOpen):
			end := f.BlockEnd(i)
			if end == s.End {
				return true
			}
			i = f.Next(end)
			if !f.At(i).IsObjectOperator() {
				return false
			}
			i = f.Next(i)
		default:
			return !f.isConstantValue(s)
		}
	}
	return !f.isConstantValue(s)
}

func (f *file) hasOperator(s tokens.Span) bool {
	for i := s.Start; i <= s.End; i++ {
		if f.At(i).In(notInVariable) || f.IsBinary(i) {
			return true
		}
	}
	return false
}

// isConstantValue tells whether a span is a literal, a number with a minus or an empty array.
func (f *file) isConstantValue(s tokens.Span) bool {
	i := s.Start
	if f.At(i).In(spaceOrComment) {
		i = f.Next(i)
	}
	if f.IsArray(i) {
		for i = f.Next(i); i != tokens.None && i <= s.End; i = f.Next(i) {
			if !f.At(i).In(closesConstants) {
				return false
			}
		}
		return true
	}
	negative := false
	for ; f.At(i).Is(token.Minus); i = f.Next(i) {
		if negative {
			return false
		}
		negative = true
	}
	literal := f.At(i).In(numberLiterals) || !negative && f.isLiteral(i)
	return literal && f.Next(i) > s.End
}

func (f *file) isLiteral(i int) bool {
	switch t := f.At(i); t.Kind {
	case token.ConstantString:
		return true
	case token.Identifier:
		return t.Text == token.TextTrue || t.Text == token.TextFalse || t.Text == token.TextNull
	default:
		return false
	}
}
