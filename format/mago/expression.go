package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	textIndirectStart = token.TextDollarOpenCurlyBraces + oneSpace
	textIndirectEnd   = " }"
	textPipe          = token.TextPipe + oneSpace
	textArrow         = token.TextDoubleArrow + oneSpace
	textThen          = "? "
	textElse          = ": "
)

// mostPipes is how many calls a chain of pipes has at most on one line.
const mostPipes = 3

// expression prints any expression, without the parentheses that it is written in and with those that it
// needs.
func (p *printer) expression(n tree.ID) layout.Doc {
	n = p.unwrap(n)
	return p.print(tree.Expression, n, func() layout.Doc { return p.expressionContent(n) })
}

func (p *printer) expressionContent(n tree.ID) layout.Doc {
	switch kind := p.Kind(n); kind {
	case tree.Closure:
		return p.functionLike(n)
	case tree.ArrowFunction:
		return p.arrowFunction(n)
	case tree.AnonymousClass:
		return p.anonymousClass(n)
	case tree.Instantiation:
		return p.instantiation(n)
	case tree.ArrayAccess, tree.ArrayAppend, tree.ConstantAccess:
		return p.accessExpression(n)
	default:
		switch {
		case isClassWord(kind):
			return p.keyword(n)
		case tree.IsVariable(kind):
			return p.variable(n)
		case tree.IsLiteral(kind):
			return p.literal(n)
		case tree.IsIdentifier(kind):
			return p.identifier(n)
		case tree.IsCompositeString(kind):
			return p.compositeString(n)
		case tree.IsPartialApplication(kind):
			return p.partialApplication(n)
		case tree.IsCall(kind):
			return p.callExpression(n)
		case tree.IsAccess(kind):
			return p.accessExpression(n)
		case tree.IsConstruct(kind):
			return p.print(tree.Construct, n, func() layout.Doc {
				return p.print(kind, n, func() layout.Doc { return p.construct(n) })
			})
		case tree.IsYield(kind):
			return p.print(tree.Yield, n, func() layout.Doc {
				return p.print(kind, n, func() layout.Doc { return p.yield(n) })
			})
		default:
			return p.print(kind, n, func() layout.Doc { return p.operationContent(n) })
		}
	}
}

func (p *printer) operationContent(n tree.ID) layout.Doc {
	switch p.Kind(n) {
	case tree.Binary:
		return p.binaryish(n)
	case tree.UnaryPrefix:
		return p.unaryPrefix(n)
	case tree.UnaryPostfix:
		operand := p.expression(p.Get(n, tree.RoleOperand))
		sign := p.Get(n, tree.RoleOperator)
		return p.Group(operand, p.punctuation(sign))
	case tree.Assignment:
		return p.assignment(n)
	case tree.Conditional:
		if p.Has(n, tree.RoleThen) {
			return p.conditional(n)
		}
		return p.binaryish(n)
	case tree.Array, tree.LegacyArray, tree.List:
		return p.arrayLike(n)
	case tree.Match:
		return p.match(n)
	case tree.Pipe:
		return p.pipe(n)
	case tree.Throw:
		return p.keywordWith(n, tree.RoleExpression)
	case tree.Clone:
		return p.keywordWith(n, tree.RoleObject)
	default:
		return p.Text(p.source(n))
	}
}

// keywordWith prints the keyword that a node starts with, and an expression after it.
func (p *printer) keywordWith(n tree.ID, role tree.Role) layout.Doc {
	keyword := p.keyword(p.Get(n, tree.RoleKeyword))
	return p.Group(keyword, layout.Space, p.expression(p.Get(n, role)))
}

func (p *printer) variable(n tree.ID) layout.Doc {
	return p.print(tree.Variable, n, func() layout.Doc {
		kind := p.Kind(n)
		return p.print(kind, n, func() layout.Doc {
			switch kind {
			case tree.IndirectVariable:
				open, end := token.TextDollarOpenCurlyBraces, token.RightBrace.Text()
				name := p.Get(n, tree.RoleExpression)
				if p.startsWithConstant(name) {
					open, end = textIndirectStart, textIndirectEnd
				}
				return p.Group(p.Text(open), p.expression(name), p.Text(end))
			case tree.NestedVariable:
				return p.Group(p.symbol(token.Dollar), p.variable(p.Get(n, tree.RoleVariable)))
			default:
				return p.Text(p.source(n))
			}
		})
	})
}

// startsWithConstant tells whether a name in ${ } would read as that of a variable without spaces.
func (p *printer) startsWithConstant(n tree.ID) bool {
	for p.Is(n, tree.ArrayAccess) {
		n = p.Get(n, tree.RoleObject)
	}
	return p.Is(n, tree.ConstantAccess)
}

func (p *printer) unaryPrefix(n tree.ID) layout.Doc {
	operand := p.Get(n, tree.RoleOperand)
	separator := layout.Empty
	if p.hasComment(p.Span(operand), leadingComment|blockComment) {
		separator = layout.SoftSpace
	}
	sign := p.unaryOperator(p.Get(n, tree.RoleOperator))
	trailing := layout.Empty
	if p.Is(operand, tree.Parenthesized) {
		trailing = p.trailingBetween(p.End(p.Get(operand, tree.RoleOpen)), p.Start(p.Get(operand, tree.RoleExpression)))
	}
	return p.Group(sign, trailing, separator, p.expression(operand))
}

func (p *printer) unaryOperator(n tree.ID) layout.Doc {
	return p.print(tree.UnaryPrefixOperator, n, func() layout.Doc {
		sign := p.Text(p.lowercased(p.source(n)))
		if p.hasSpaceAfter(p.Token(n)) {
			return p.Sequence(sign, layout.Space)
		}
		return sign
	})
}

func (p *printer) hasSpaceAfter(sign token.Kind) bool {
	switch sign {
	case token.At:
		return p.set.SpaceAfterErrorControlUnaryPrefixOperator
	case token.Ampersand:
		return p.set.SpaceAfterReferenceUnaryPrefixOperator
	case token.Tilde:
		return p.set.SpaceAfterBitwiseNotUnaryPrefixOperator
	case token.Bang:
		return p.set.SpaceAfterLogicalNotUnaryPrefixOperator
	case token.Increment:
		return p.set.SpaceAfterIncrementUnaryPrefixOperator
	case token.Decrement:
		return p.set.SpaceAfterDecrementUnaryPrefixOperator
	case token.Plus, token.Minus:
		return p.set.SpaceAfterAdditiveUnaryPrefixOperator
	default:
		return p.set.SpaceAfterCastUnaryPrefixOperators
	}
}

func (p *printer) pipe(n tree.ID) layout.Doc {
	breaks := p.hasComment(p.Span(n), trailingComment)
	var callables []tree.ID
	input := n
	for ; p.Is(p.unwrap(input), tree.Pipe); input = p.Get(input, tree.RoleLeft) {
		input = p.unwrap(input)
		callable := p.Get(input, tree.RoleRight)
		breaks = breaks || p.set.PreserveBreakingPipeExpression &&
			p.hasNewlineWithin(p.End(p.Get(input, tree.RoleLeft)), p.Start(callable))
		callables = append(callables, callable)
	}
	breaks = breaks || len(callables) > mostPipes
	first := p.expression(input)
	calls := p.List(3 * len(callables))
	for _, callable := range slices.Backward(callables) {
		breaks = breaks || p.hasComment(p.Span(callable), trailingComment)
		calls = append(calls, layout.Line, p.Text(textPipe), p.expression(callable))
	}
	return p.GroupOf(layout.Group{Mode: forcedIf(breaks)}, first, p.Indent(calls...))
}

func forcedIf(breaks bool) layout.BreakMode {
	if breaks {
		return layout.Force
	}
	return layout.Auto
}

func (p *printer) construct(n tree.ID) layout.Doc {
	keyword, value := p.Get(n, tree.RoleKeyword), p.Get(n, tree.RoleValue)
	switch p.Kind(n) {
	case tree.IssetConstruct:
		return p.isset(n)
	case tree.EmptyConstruct, tree.EvalConstruct:
		word := p.keyword(keyword)
		return p.Group(word, p.symbol(token.LeftParen), p.expression(value), p.symbol(token.RightParen))
	case tree.ExitConstruct, tree.DieConstruct:
		return p.callLike(n)
	default:
		return p.Group(p.keywordValues(keyword, []tree.ID{value})...)
	}
}

func (p *printer) isset(n tree.ID) layout.Doc {
	keyword := p.keyword(p.Get(n, tree.RoleKeyword))
	values := append(p.List(2*p.Count(n, tree.RoleValue)+1), layout.SoftLine)
	for value := range p.All(n, tree.RoleValue) {
		if len(values) > 1 {
			values = append(values, layout.CommaLine)
		}
		values = append(values, p.expression(value))
	}
	if p.hasCommaInCalls() {
		values = append(values, p.IfBreak(p.symbol(token.Comma), layout.Empty))
	}
	return p.Group(keyword, p.symbol(token.LeftParen), p.Indent(values...), layout.SoftLine, p.symbol(token.RightParen))
}

func (p *printer) yield(n tree.ID) layout.Doc {
	keyword, value := p.keyword(p.Get(n, tree.RoleKeyword)), p.Get(n, tree.RoleValue)
	switch {
	case p.Is(n, tree.YieldFrom):
		from := p.keyword(p.Get(n, tree.RoleFrom))
		return p.Group(keyword, layout.Space, from, layout.Space, p.expression(value))
	case p.Is(n, tree.YieldPair):
		key := p.expression(p.Get(n, tree.RoleKey))
		return p.Group(keyword, layout.Space,
			p.assignmentLike(p.ancestor(0), key, p.symbol(token.DoubleArrow), value, alignment{}))
	case value == tree.None:
		return keyword
	case p.isHeredocAfterLineComment(p.Start(value)):
		return p.Group(keyword, p.Indent(layout.HardLine, p.expression(value)))
	default:
		return p.Group(keyword, layout.Space, p.expression(value))
	}
}

func (p *printer) conditional(n tree.ID) layout.Doc {
	condition, question := p.Get(n, tree.RoleCondition), p.Get(n, tree.RoleQuestion)
	then, colon, other := p.Get(n, tree.RoleThen), p.Get(n, tree.RoleColon), p.Get(n, tree.RoleElse)
	preserves := p.set.PreserveBreakingConditionalExpression && p.hasNewlineWithin(p.End(condition), p.Start(colon))
	mode := layout.Auto
	if p.hasPlacedTrailingLine(p.Span(p.unwrap(condition))) || p.hasPlacedTrailingLine(p.Span(p.unwrap(then))) {
		mode = layout.Force
	} else if preserves {
		mode = layout.Preserve
	}
	inlinesColon := !p.hasNewlineWithin(p.End(then), p.Start(other)) && p.couldExpand(then, false)

	id, thenID, conditionID := p.NextID(), p.NextID(), p.NextID()
	conditionDoc := p.expression(condition)
	questionDoc := p.textAfterComments(question, textThen)
	thenDoc := p.expression(then)
	beforeColon := layout.Line
	if inlinesColon {
		beforeColon = layout.Space
		if !preserves {
			beforeColon = p.IfBreakOf(thenID, layout.Space, p.IfBreakOf(id, layout.HardLine, layout.Space))
		}
	}
	colonDoc := p.textAfterComments(colon, textElse)
	otherDoc := p.expression(other)

	thenDoc = p.GroupOf(layout.Group{ID: thenID}, thenDoc)
	// indent holds for an operation behind a line that ends also when the ternary is on one line.
	indent := func(operand tree.ID, before, doc layout.Doc) layout.Doc {
		if p.Is(p.unwrap(operand), tree.Binary) && p.WillBreak(before) {
			return p.Indent(doc)
		}
		return p.IndentIfBreak(id, doc)
	}
	tail := p.Sequence(p.IndentIfBreak(id, layout.Line, questionDoc), indent(then, conditionDoc, thenDoc),
		p.IndentIfBreak(id, beforeColon, colonDoc), indent(other, thenDoc, otherDoc))
	if !p.isIn(2, indentingKinds...) {
		tail = p.IndentIfBreak(conditionID, tail)
	}
	return p.GroupOf(layout.Group{ID: id, Mode: mode}, p.GroupOf(layout.Group{ID: conditionID}, conditionDoc), tail)
}

// textAfterComments prints a text in the place of a token, with the comments before that.
func (p *printer) textAfterComments(n tree.ID, text string) layout.Doc {
	return p.surround(p.leadingComments(p.Span(n), false), p.Text(text), layout.Empty)
}

func (p *printer) match(n tree.ID) layout.Doc {
	keyword := p.keyword(p.Get(n, tree.RoleKeyword))
	condition := p.condition(p.Get(n, tree.RoleOpen), p.Get(n, tree.RoleExpression), p.Get(n, tree.RoleClose))
	open, end := p.Get(n, tree.RoleBodyOpen), p.Get(n, tree.RoleBodyClose)
	beforeBrace := layout.Space
	switch p.set.ControlBraceStyle {
	case BraceNextLine:
		beforeBrace = layout.Line
	case BraceAlwaysNextLine:
		beforeBrace = layout.HardLine
	}
	contents := append(p.List(7), keyword, condition, beforeBrace, p.punctuation(open))

	arms := p.nodes(n, tree.RoleArm)
	breaks := len(arms) > 1 || len(arms) == 1 && p.hasNewlineWithin(p.Start(arms[0]), p.End(arms[0]))
	line := layout.Line
	if breaks {
		line = layout.HardLine
	}
	if len(arms) > 0 {
		contents = append(contents, p.Indent(line, p.matchArms(arms, breaks)))
	}
	if dangling := p.danglingComments(p.End(end), true); dangling != layout.Empty {
		contents = append(contents, dangling)
	} else {
		contents = append(contents, line)
	}
	contents = append(contents, p.punctuation(end))
	return p.GroupOf(layout.Group{Mode: forcedIf(breaks)}, contents...)
}

func (p *printer) matchArms(arms []tree.ID, breaks bool) layout.Doc {
	separator := layout.CommaLine
	if breaks {
		separator = layout.CommaHardLine
	}
	var row alignment
	if p.set.AlignAssignmentLike {
		row.table = p.NextID()
	}
	docs := p.List(2 * len(arms))
	for i, arm := range arms {
		if i > 0 {
			docs = append(docs, separator)
			if row.exists() && p.hasCommentBetween(arms[i-1], arm) {
				row.table = p.NextID()
			}
		}
		docs = append(docs, p.matchArm(arm, row))
	}
	if p.set.TrailingComma {
		comma := p.symbol(token.Comma)
		if !breaks {
			comma = p.IfBreak(comma, layout.Empty)
		}
		docs = append(docs, comma)
	}
	return p.Sequence(docs...)
}

func (p *printer) matchArm(n tree.ID, row alignment) layout.Doc {
	return p.print(tree.MatchArm, n, func() layout.Doc {
		kind := p.Kind(n)
		return p.print(kind, n, func() layout.Doc {
			start, cell := layout.Empty, layout.Empty
			if row.exists() {
				start, cell = p.alignmentRow(row), p.alignmentCell(row, columnAfterHint)
			}
			if kind == tree.MatchDefaultArm {
				return p.matchDefaultArm(n, start, cell)
			}
			return p.matchExpressionArm(n, start, cell)
		})
	})
}

func (p *printer) matchDefaultArm(n tree.ID, start, cell layout.Doc) layout.Doc {
	result := p.matchResult(n, p.startsResultLine(n))
	keyword := p.keyword(p.Get(n, tree.RoleKeyword))
	arrow := p.textAt(p.Span(p.Get(n, tree.RoleArrow)), textArrow)
	return p.Group(start, keyword, layout.Space, cell, arrow, result)
}

func (p *printer) matchExpressionArm(n tree.ID, start, cell layout.Doc) layout.Doc {
	conditions := p.nodes(n, tree.RoleCondition)
	last := len(conditions) - 1
	startsLine := p.startsResultLine(n)
	breaks := slices.ContainsFunc(conditions[:last], func(condition tree.ID) bool {
		return p.hasComment(p.Span(condition), trailingComment|lineComment)
	})
	line, separator := layout.Line, layout.CommaLine
	if breaks {
		line, separator = layout.HardLine, layout.CommaHardLine
	}
	contents := append(p.List(2*len(conditions)+3), start)
	for i, condition := range conditions {
		contents = append(contents, p.expression(condition))
		if i < last {
			contents = append(contents, separator)
		} else if p.set.TrailingComma && i > 0 {
			contents = append(contents, p.IfBreak(p.symbol(token.Comma), layout.Empty))
		}
	}
	id := p.NextID()
	contents = append(contents,
		p.IndentIfBreak(id, line, cell, p.textAt(p.Span(p.Get(n, tree.RoleArrow)), textArrow)))
	result := p.matchResult(n, startsLine)
	mode := forcedIf(breaks)
	return p.GroupOf(layout.Group{ID: id, Mode: mode}, p.GroupOf(layout.Group{Mode: mode}, contents...), result)
}

// matchResult prints what an arm gives, on the line of the arrow or the next.
func (p *printer) matchResult(n tree.ID, startsLine bool) layout.Doc {
	result := p.expression(p.Get(n, tree.RoleExpression))
	if startsLine {
		return p.Indent(layout.HardLine, result)
	}
	return result
}

// startsResultLine tells whether a comment between the arrow and the result of an arm ends a line.
func (p *printer) startsResultLine(arm tree.ID) bool {
	arrow := p.End(p.Get(arm, tree.RoleArrow))
	return p.hasCommentThat(p.Span(p.Get(arm, tree.RoleExpression)), leadingComment, func(c tree.Comment) bool {
		return c.Start >= arrow && (p.newlineAt(c.End) || p.hasNewlineWithin(c.Start, c.End))
	})
}
