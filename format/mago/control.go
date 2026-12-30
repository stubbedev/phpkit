package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) clause(statement tree.ID) layout.Doc {
	return p.adjustClause(statement, p.statement(statement))
}

// adjustClause puts what is needed around a statement that is the body of a control structure.
func (p *printer) adjustClause(statement tree.ID, clause layout.Doc) layout.Doc {
	of := p.ancestor(0)
	isBlock := p.Is(statement, tree.Block)
	switch {
	case p.Is(statement, tree.Noop):
	case isBlock:
		clause = p.Sequence(p.spaceBeforeBlock(statement), clause)
	case of.kind == tree.IfStatementBodyElseClause && p.Is(statement, tree.If):
		clause = p.Sequence(layout.Space, clause)
	default:
		clause = p.Indent(layout.BreakParent, layout.HardLine, clause)
	}
	if !p.isClauseBehind(of) {
		return clause
	}
	if end := p.End(statement); !isBlock || p.isCommentOnNextLine(end) || p.isLineCommentBehind(end) ||
		p.set.FollowingClauseOnNewline && of.kind != tree.DoWhile {
		return p.Sequence(clause, layout.HardLine)
	}
	return p.Sequence(clause, layout.Space)
}

func (p *printer) spaceBeforeBlock(block tree.ID) layout.Doc {
	switch {
	case p.set.ControlBraceStyle == BraceSameLine,
		p.set.InlineEmptyControlBraces && p.isBlockEmpty(p.Get(block, tree.RoleOpen), p.Get(block, tree.RoleClose)):
		return layout.Space
	case p.set.ControlBraceStyle == BraceNextLine:
		return layout.Line
	default:
		return layout.HardLine
	}
}

// isClauseBehind tells whether an else or the while of a do follows the clause that a node has.
func (p *printer) isClauseBehind(of frame) bool {
	switch of.kind {
	case tree.DoWhile:
		return true
	case tree.IfStatementBody:
		return p.Has(of.node, tree.RoleElse) || p.Has(of.node, tree.RoleElseIf)
	case tree.IfStatementBodyElseIfClause:
		body := p.parent()
		if body.kind != tree.IfStatementBody {
			return false
		}
		clauses := p.run(body.node, tree.RoleElseIf)
		return p.Has(body.node, tree.RoleElse) || clauses[len(clauses)-1] != of.node
	default:
		return false
	}
}

func (p *printer) condition(open, condition, closing tree.ID) layout.Doc {
	wasInCondition, outer := p.inCondition, p.conditionGroup
	p.inCondition, p.conditionGroup = true, 0
	defer func() { p.inCondition, p.conditionGroup = wasInCondition, outer }()
	breaks := p.set.PreserveBreakingConditionExpression &&
		(p.hasNewlineWithin(p.End(open), p.Start(condition)) ||
			p.set.PreserveBreakingBinaryExpression && p.hasBrokenBinary(condition))
	if !breaks && p.isExpandable(condition, true) && !p.hasConcatenatedCall(condition) &&
		!p.hasComment(p.Span(condition), leadingComment|trailingComment) {
		return p.Group(layout.Space, p.punctuation(open), p.expression(condition), p.punctuation(closing))
	}
	id := p.NextID()
	if p.set.PreserveBreakingConditionExpression {
		p.conditionGroup = id
	}
	line, mode := layout.SoftLine, layout.Auto
	if breaks {
		line, mode = layout.HardLine, layout.Force
	}
	return p.GroupOf(layout.Group{ID: id, Mode: mode},
		layout.Space, p.punctuation(open), p.IndentIfBreak(id, line, p.expression(condition)), line, p.punctuation(closing))
}

// conditionOf prints the condition in parentheses that a node has.
func (p *printer) conditionOf(n tree.ID, role tree.Role) layout.Doc {
	return p.condition(p.Get(n, tree.RoleOpen), p.Get(n, role), p.Get(n, tree.RoleClose))
}

// hasConcatenatedCall tells whether an argument of a call or a new is a concatenation with a call.
func (p *printer) hasConcatenatedCall(n tree.ID) bool {
	if !tree.IsCall(p.Kind(n)) && !p.Is(n, tree.Instantiation) {
		return false
	}
	return slices.ContainsFunc(p.Children(p.Get(n, tree.RoleArguments)), func(argument tree.ID) bool {
		if p.Role(argument) != tree.RoleArgument {
			return false
		}
		value := p.unwrap(p.Get(argument, tree.RoleValue))
		return p.Is(value, tree.Binary) && p.Token(p.Get(value, tree.RoleOperator)) == token.Dot &&
			(tree.IsCall(p.Kind(p.Get(value, tree.RoleLeft))) || tree.IsCall(p.Kind(p.Get(value, tree.RoleRight))))
	})
}

// hasBrokenBinary tells whether the operands of an operator are on different lines.
func (p *printer) hasBrokenBinary(n tree.ID) bool {
	switch n = p.unwrap(n); p.Kind(n) {
	case tree.Binary:
		left, right := p.unwrap(p.Get(n, tree.RoleLeft)), p.unwrap(p.Get(n, tree.RoleRight))
		return p.hasNewlineWithin(p.End(left), p.Start(right)) || p.hasBrokenBinary(left) || p.hasBrokenBinary(right)
	case tree.UnaryPrefix, tree.UnaryPostfix:
		return p.hasBrokenBinary(p.Get(n, tree.RoleOperand))
	default:
		return false
	}
}

func (p *printer) ifStatement(n tree.ID) layout.Doc {
	return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), p.conditionOf(n, tree.RoleCondition), p.ifBody(p.Get(n, tree.RoleBody)))
}

func (p *printer) ifBody(n tree.ID) layout.Doc {
	return p.print(tree.IfBody, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			if p.Is(n, tree.IfColonDelimitedBody) {
				return p.ifColonBody(n)
			}
			parts := append(p.List(4), p.clause(p.Get(n, tree.RoleStatement)))
			for clause := range p.All(n, tree.RoleElseIf) {
				parts = append(parts, p.elseClause(clause))
			}
			if clause := p.Get(n, tree.RoleElse); clause != tree.None {
				parts = append(parts, p.elseClause(clause))
			}
			return p.Group(parts...)
		})
	})
}

// elseClause prints an else or an elseif without a colon.
func (p *printer) elseClause(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		parts := append(p.List(3), p.keyword(p.Get(n, tree.RoleKeyword)))
		if p.Is(n, tree.IfStatementBodyElseIfClause) {
			parts = append(parts, p.conditionOf(n, tree.RoleCondition))
		}
		return p.Group(append(parts, p.clause(p.Get(n, tree.RoleStatement)))...)
	})
}

func (p *printer) ifColonBody(n tree.ID) layout.Doc {
	statements := p.run(n, tree.RoleStatement)
	parts := append(p.List(9), p.symbol(token.Colon), p.bodyBehindColon(statements), p.lineAfterBranch(statements))
	for clause := range p.All(n, tree.RoleElseIf) {
		parts = append(parts, p.elseColonClause(clause), p.lineAfterBranch(p.run(clause, tree.RoleStatement)))
	}
	if clause := p.Get(n, tree.RoleElse); clause != tree.None {
		parts = append(parts, p.elseColonClause(clause), p.lineAfterBranch(p.run(clause, tree.RoleStatement)))
	}
	return p.Group(append(parts, p.keyword(p.Get(n, tree.RoleEnd)), p.terminator(p.lastTerminator(n)))...)
}

func (p *printer) lineAfterBranch(statements []tree.ID) layout.Doc {
	if p.endsWithOpeningTag(statements) {
		return layout.Space
	}
	return layout.HardLine
}

func (p *printer) elseColonClause(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		statements := p.run(n, tree.RoleStatement)
		parts := append(p.List(4), p.keyword(p.Get(n, tree.RoleKeyword)))
		if p.Is(n, tree.IfColonDelimitedBodyElseIfClause) {
			condition := p.conditionOf(n, tree.RoleCondition)
			if len(statements) > 0 && p.Is(statements[0], tree.ClosingTag) {
				condition = p.Indent(condition)
			}
			parts = append(parts, condition)
		}
		return p.Group(append(parts, p.symbol(token.Colon), p.bodyBehindColon(statements))...)
	})
}

func (p *printer) doWhile(n tree.ID) layout.Doc {
	return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), p.clause(p.Get(n, tree.RoleStatement)),
		p.keyword(p.Get(n, tree.RoleOtherKeyword)), p.conditionOf(n, tree.RoleCondition),
		p.terminator(p.lastTerminator(n)))
}

func (p *printer) whileLoop(n tree.ID) layout.Doc {
	return p.Sequence(p.keyword(p.Get(n, tree.RoleKeyword)), p.conditionOf(n, tree.RoleCondition),
		p.body(tree.WhileBody, p.Get(n, tree.RoleBody)))
}

// body prints the body of a loop or a declare in a frame of a kind.
func (p *printer) body(kind tree.Kind, n tree.ID) layout.Doc {
	return p.print(kind, n, func() layout.Doc {
		if tree.IsStatement(p.Kind(n)) {
			return p.clause(n)
		}
		return p.colonBody(n)
	})
}

func (p *printer) forLoop(n tree.ID) layout.Doc {
	return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.punctuation(p.Get(n, tree.RoleOpen)),
		p.Group(p.Indent(
			layout.SoftLine, p.forExpressions(p.nodes(n, tree.RoleInitialization)),
			p.symbol(token.Semicolon), p.forPart(p.nodes(n, tree.RoleCondition)),
			p.symbol(token.Semicolon), p.forPart(p.nodes(n, tree.RoleIncrement)),
		), layout.SoftLine),
		p.punctuation(p.Get(n, tree.RoleClose)), p.body(tree.ForBody, p.Get(n, tree.RoleBody)))
}

func (p *printer) forPart(expressions []tree.ID) layout.Doc {
	if len(expressions) == 0 {
		return layout.Empty
	}
	return p.Sequence(layout.Line, p.forExpressions(expressions))
}

func (p *printer) forExpressions(expressions []tree.ID) layout.Doc {
	switch len(expressions) {
	case 0:
		return layout.Empty
	case 1:
		return p.expression(expressions[0])
	}
	contents := append(p.List(2*len(expressions)), p.expression(expressions[0]))
	for _, n := range expressions[1:] {
		contents = append(contents, p.symbol(token.Comma), p.Indent(layout.Line, p.expression(n)))
	}
	return p.Group(contents...)
}

func (p *printer) foreachLoop(n tree.ID) layout.Doc {
	return p.Sequence(p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.punctuation(p.Get(n, tree.RoleOpen)),
		p.expression(p.Get(n, tree.RoleExpression)), layout.Space, p.keyword(p.Get(n, tree.RoleAs)), layout.Space,
		p.foreachTarget(p.Get(n, tree.RoleTarget)), p.punctuation(p.Get(n, tree.RoleClose)),
		p.body(tree.ForeachBody, p.Get(n, tree.RoleBody)))
}

func (p *printer) foreachTarget(n tree.ID) layout.Doc {
	return p.print(tree.ForeachTarget, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			value := p.Get(n, tree.RoleValue)
			if p.Is(n, tree.ForeachValueTarget) {
				return p.expression(value)
			}
			return p.Group(p.expression(p.Get(n, tree.RoleKey)), layout.Space, p.symbol(token.DoubleArrow),
				layout.Space, p.expression(value))
		})
	})
}

func (p *printer) switchStatement(n tree.ID) layout.Doc {
	return p.Sequence(p.keyword(p.Get(n, tree.RoleKeyword)), p.conditionOf(n, tree.RoleExpression),
		p.switchBody(p.Get(n, tree.RoleBody)))
}

func (p *printer) switchBody(n tree.ID) layout.Doc {
	return p.print(tree.SwitchBody, n, func() layout.Doc {
		cases := p.run(n, tree.RoleCase)
		if p.Is(n, tree.SwitchColonDelimitedBody) {
			return p.print(tree.SwitchColonDelimitedBody, n, func() layout.Doc { return p.switchColonBody(n, cases) })
		}
		space := layout.HardLine
		if p.set.ControlBraceStyle == BraceSameLine || len(cases) == 0 && p.set.InlineEmptyControlBraces {
			space = layout.Space
		}
		return p.Sequence(space, p.print(tree.SwitchBraceDelimitedBody, n, func() layout.Doc {
			return p.printBlockOfNodes(p.Get(n, tree.RoleOpen), cases, p.Get(n, tree.RoleClose),
				p.set.InlineEmptyControlBraces, p.switchCase)
		}))
	})
}

func (p *printer) switchColonBody(n tree.ID, cases []tree.ID) layout.Doc {
	contents := append(p.List(4+2*len(cases)), p.symbol(token.Colon))
	for _, c := range cases {
		contents = append(contents, p.Indent(layout.HardLine, p.switchCase(c)))
		if p.isLineEmptyAfter(p.endWithComments(p.End(c))) {
			contents = append(contents, layout.HardLine)
		}
	}
	end := p.Get(n, tree.RoleEnd)
	if comments := p.danglingComments(p.End(end), true); comments != layout.Empty {
		contents = append(contents, comments)
	} else {
		contents = append(contents, layout.HardLine)
	}
	return p.Group(append(contents, p.keyword(end), p.terminator(p.lastTerminator(n)))...)
}

func (p *printer) switchCase(n tree.ID) layout.Doc {
	return p.print(tree.SwitchCase, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			parts := append(p.List(6), p.keyword(p.Get(n, tree.RoleKeyword)))
			if p.Is(n, tree.SwitchExpressionCase) {
				parts = append(parts, layout.Space, p.expression(p.Get(n, tree.RoleExpression)))
			}
			separator := p.Get(n, tree.RoleSeparator)
			parts = append(parts, p.print(tree.SwitchCaseSeparator, separator, func() layout.Doc {
				return p.Text(p.source(separator))
			}))
			if statements := p.statementSequence(p.run(n, tree.RoleStatement)); len(statements) > 0 {
				parts = append(parts, p.Indent(layout.HardLine, p.Sequence(statements...)))
			}
			return p.Group(append(parts, p.ownLineCommentsBehind(p.End(n)))...)
		})
	})
}

// jump prints a break or a continue.
func (p *printer) jump(n tree.ID) layout.Doc {
	parts := append(p.List(4), p.keyword(p.Get(n, tree.RoleKeyword)))
	if level := p.Get(n, tree.RoleLevel); level != tree.None {
		parts = append(parts, layout.Space, p.expression(level))
	}
	return p.Group(append(parts, p.terminator(p.lastTerminator(n)))...)
}

func (p *printer) try(n tree.ID) layout.Doc {
	block := p.Get(n, tree.RoleBlock)
	parts := append(p.List(8), p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.block(block))
	for _, c := range p.Children(n) {
		if !p.In(c, tree.TryCatchClause, tree.TryFinallyClause) {
			continue
		}
		parts = append(parts, p.clauseSeparator(p.End(block)), p.tryClause(c))
		block = p.Get(c, tree.RoleBlock)
	}
	return p.Group(parts...)
}

func (p *printer) clauseSeparator(end uint32) layout.Doc {
	if p.set.FollowingClauseOnNewline || p.isCommentOnNextLine(end) || p.isLineCommentBehind(end) {
		return layout.HardLine
	}
	return layout.Space
}

func (p *printer) tryClause(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		parts := append(p.List(7), p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space)
		if p.Is(n, tree.TryCatchClause) {
			id := p.NextID()
			open := p.punctuation(p.Get(n, tree.RoleOpen))
			caught := append(p.List(4), layout.SoftLine, p.hint(p.Get(n, tree.RoleHint)))
			if variable := p.Get(n, tree.RoleVariable); variable != tree.None {
				caught = append(caught, layout.Space, p.variable(variable))
			}
			parts = append(parts, open, p.GroupOf(layout.Group{ID: id}, p.IndentIfBreak(id, caught...), layout.SoftLine),
				p.punctuation(p.Get(n, tree.RoleClose)), layout.Space)
		}
		return p.Group(append(parts, p.block(p.Get(n, tree.RoleBlock)))...)
	})
}
