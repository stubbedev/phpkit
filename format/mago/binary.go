package mago

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const textElvis = "?:"

// operator is that of a Binary, or the ?: of a Conditional without a second operand, which is laid out as
// one and has the kind token.Question.
type operator struct {
	kind token.Kind
	text string
	span ast.Span
}

func (o operator) isElvis() bool { return o.kind == token.Question }

// inlinesRight tells whether an operator keeps an array, a call or a closure behind it on its line.
func (o operator) inlinesRight() bool { return o.kind == token.Coalesce || isComparison(o.kind) }

// flattens tells whether an operator goes on with the chain of another one.
func (o operator) flattens(other operator) bool {
	switch {
	case o.isElvis() && other.isElvis():
		return true
	case isWordOperator(o.kind) || tree.InfixPrecedence(o.kind) != tree.InfixPrecedence(other.kind):
		return false
	case o.kind == token.Minus, o.kind == token.Slash, o.kind == token.Pow, isShift(o.kind):
		return false
	default:
		return tree.InfixPrecedence(o.kind).Associativity() != tree.NonAssociative && o.kind == other.kind
	}
}

// operation is an operator with its operands, without the parentheses around them.
type operation struct {
	operator
	left, right tree.ID
	// rightParent is the operation that has the right operand on its left and is printed as a part of
	// this chain.
	rightParent tree.ID
	rightPrefix layout.Doc
	// inParens is set for what is in parentheses, and isPart for what goes on with a chain.
	inParens, isPart bool
	breaks, inlines  bool
	// rightIsChain is set when the right operand is, in parentheses, a chain of the same operator.
	rightIsChain                bool
	leftInParens, rightInParens bool
}

// operands gives the parts of a Binary or of a Conditional without a second operand.
func (p *printer) operands(n tree.ID) (left tree.ID, by operator, right tree.ID, found bool) {
	switch {
	case p.Is(n, tree.Binary):
		o := p.Get(n, tree.RoleOperator)
		return p.Get(n, tree.RoleLeft), operator{p.Token(o), p.source(o), p.Span(o)}, p.Get(n, tree.RoleRight), true
	case p.Is(n, tree.Conditional) && !p.Has(n, tree.RoleThen):
		span := ast.Span{Start: p.Start(p.Get(n, tree.RoleQuestion)), End: p.End(p.Get(n, tree.RoleColon))}
		return p.Get(n, tree.RoleCondition), operator{token.Question, textElvis, span}, p.Get(n, tree.RoleElse), true
	default:
		return tree.None, operator{}, tree.None, false
	}
}

// around gives the space and the line end that go around an operator.
func (p *printer) around(o operator) (space, line layout.Doc) {
	if o.kind == token.Dot && !p.set.SpaceAroundConcatenationBinaryOperator {
		return layout.Empty, layout.SoftLine
	}
	return p.Text(oneSpace), layout.Line
}

// binaryish prints the operation that is the node being printed.
func (p *printer) binaryish(n tree.ID) layout.Doc {
	writtenLeft, by, writtenRight, _ := p.operands(n)
	left, right := p.unwrap(writtenLeft), p.unwrap(writtenRight)
	outer := p.ancestor(2)
	isArgument := p.isIn(2, tree.PositionalArgument, tree.NamedArgument)
	isCondition := p.isIn(2, tree.If, tree.IfStatementBodyElseIfClause, tree.IfColonDelimitedBodyElseIfClause, tree.While,
		tree.Switch, tree.DoWhile, tree.Match)
	inParens := p.wrappedInParens || isCondition || isArgument

	if by.kind == token.Dot && isArgument && (tree.IsCall(p.Kind(left)) || tree.IsCall(p.Kind(right))) {
		return p.concatenatedCall(left, by, right)
	}
	outerKind := token.Invalid
	isPart := false
	if outer.kind == tree.Binary {
		_, outerOperator, _, _ := p.operands(outer.node)
		outerKind = outerOperator.kind
		isPart = by.flattens(outerOperator) && (isLogical(by.kind) || isComparison(by.kind))
	}

	var parts []layout.Doc
	if by.kind == token.Coalesce && (p.isCoalesce(left) || p.isCoalesce(right)) {
		parts = p.coalesceParts(n, inParens)
	} else {
		parts = p.operationParts(n, inParens, isPart)
	}

	preserves := p.set.PreserveBreakingBinaryExpression
	isUnaryOperand := p.isIn(2, tree.UnaryPrefix, tree.UnaryPostfix)
	if inParens {
		hasBinary := p.Is(left, tree.Binary) || p.Is(right, tree.Binary)
		if (!hasBinary || !isLogical(by.kind)) && !preserves {
			return p.Group(parts...)
		}
		if !preserves || isCondition || p.wrappedInParens && (outer.kind == tree.Binary || isUnaryOperand) {
			return p.Sequence(parts...)
		}
	}
	if isUnaryOperand || p.isCallee() {
		return p.Group(p.Indent(layout.SoftLine, p.Sequence(parts...)), layout.SoftLine)
	}
	isReturned := p.isIn(2, tree.Return, tree.Throw)
	if isComparison(outerKind) && isComparison(by.kind) || isLogical(outerKind) && isLogical(by.kind) ||
		isReturned && !preserves || p.isIn(2, tree.ArrowFunction, tree.For) || p.isIndentedCondition() {
		if isPart {
			return p.Sequence(parts...)
		}
		return p.Group(parts...)
	}

	isAssigned := p.isIn(2, tree.Assignment, tree.PropertyItem, tree.ConstantItem)
	_, leftOperator, _, leftIsOperation := p.operands(left)
	leftIsPart := leftIsOperation && leftOperator.flattens(by)
	inlines := p.inlinesRightOperand(right, by)
	continues := inlines && !leftIsPart && p.set.IndentBinaryExpressionContinuation && isAssigned ||
		preserves && (isAssigned || p.wrappedInParens || isReturned) &&
			(!p.inlinedBinary && p.isChainOf(by, right) || p.hasNewlineWithin(p.End(left), p.Start(writtenRight)))
	switch {
	case inlines && !leftIsPart && !continues:
		return p.Group(parts...)
	case !inlines && isAssigned:
		if p.set.IndentBinaryExpressionContinuation && by.inlinesRight() {
			return p.Group(parts[0], p.Indent(parts[1:]...))
		}
		return p.Group(parts...)
	case continues:
		return p.Group(parts[0], p.Indent(parts[1:]...))
	case leftIsPart && inlines:
		return p.Group(parts...)
	}
	id := p.NextID()
	return p.GroupOf(layout.Group{ID: id}, parts[0], p.IndentIfBreak(id, parts[1:]...))
}

// concatenatedCall prints a concatenation with a call as an argument.
func (p *printer) concatenatedCall(left tree.ID, by operator, right tree.ID) layout.Doc {
	id := p.NextID()
	space, line := p.around(by)
	first := p.expression(left)
	sign := p.textAt(by.span, by.text)
	return p.GroupOf(layout.Group{ID: id}, first, p.IndentIfBreak(id, line, sign, space, p.expression(right)))
}

// isIndentedCondition tells whether the operation being printed is in a ternary that has an indent
// already where it is.
func (p *printer) isIndentedCondition() bool {
	return p.isIn(2, tree.Conditional) && !p.isIn(3, tree.Return, tree.Throw) && !p.isInCall() &&
		p.isIn(4, indentingKinds...)
}

// indentingKinds are what a ternary is in when its branches need no indent of their own.
var indentingKinds = []tree.Kind{
	tree.Assignment, tree.PropertyItem, tree.ConstantItem, tree.Binary, tree.KeyValueArrayElement,
	tree.ValueArrayElement, tree.VariadicArrayElement, tree.PositionalArgument, tree.NamedArgument, tree.Return,
	tree.Throw, tree.Yield,
}

func (p *printer) isCoalesce(n tree.ID) bool {
	return p.Is(n, tree.Binary) && p.operatorToken(n) == token.Coalesce
}

// operationParts prints an operation, with those on its left that go on with the same operator.
func (p *printer) operationParts(n tree.ID, inParens, isPart bool) []layout.Doc {
	writtenLeft, by, writtenRight, _ := p.operands(n)
	left, right := p.unwrap(writtenLeft), p.unwrap(writtenRight)
	breaks := p.breaksOperation(left, right) ||
		right != writtenRight && p.hasPlacedCommentAtStart(writtenRight) ||
		p.set.PreserveBreakingBinaryExpression && p.hasNewlineWithin(p.End(writtenLeft), p.Start(writtenRight))
	rightIsChain := p.isChainOf(by, right)
	inlines := !breaks && (p.inlinedBinary || !rightIsChain && p.inlinesRightOperand(right, by))

	wasInlined := p.inlinedBinary
	p.inlinedBinary = inlines
	_, leftOperator, _, leftIsOperation := p.operands(left)
	leftIsPart := leftIsOperation && by.flattens(leftOperator)
	var parts []layout.Doc
	if leftIsPart {
		if leading := p.takePlacedLeading(p.Span(left)); leading != layout.Empty {
			parts = append(parts, leading)
		}
		if leftOperator.isElvis() {
			parts = append(parts, p.operationParts(left, inParens, true)...)
		} else {
			p.enterExpression(left)
			parts = append(parts, p.operationParts(left, inParens, true)...)
			p.leaveExpression()
		}
	} else {
		parts = append(p.List(6), p.expression(left))
	}
	if left != writtenLeft {
		if trailing := p.trailingComments(p.Span(writtenLeft)); trailing != layout.Empty {
			parts = append(parts, trailing)
		}
	}
	p.inlinedBinary = wasInlined

	groupsOperands := !isPart && !isLogical(by.kind)
	parts = p.appendOperation(parts, operation{
		operator: by, left: left, right: right, inParens: inParens, isPart: isPart, breaks: breaks, inlines: inlines,
		rightIsChain:  rightIsChain,
		leftInParens:  groupsOperands && !leftIsPart && p.operandNeedsParens(left),
		rightInParens: groupsOperands && p.operandNeedsParens(right),
	})
	if right != writtenRight {
		if trailing := p.trailingComments(p.Span(writtenRight)); trailing != layout.Empty {
			parts = append(parts, trailing)
		}
	}
	return parts
}

func (p *printer) enterExpression(n tree.ID) {
	p.enter(tree.Expression, n)
	p.enter(p.Kind(n), n)
}

func (p *printer) leaveExpression() {
	p.leave()
	p.leave()
}

func (p *printer) breaksOperation(left, right tree.ID) bool {
	return p.hasPlacedTrailingLine(p.Span(left)) || p.hasPlacedTrailingLine(p.Span(right)) ||
		p.hasPlacedOwnLine(p.Span(right)) || p.hasCommentLineOnLeft(left)
}

// operandNeedsParens tells whether an operand is an operation that will be printed in parentheses, and so
// as one piece.
func (p *printer) operandNeedsParens(n tree.ID) bool {
	if !p.Is(n, tree.Binary) {
		return false
	}
	p.enterExpression(n)
	needsParens := p.needsParens(tree.Binary, n)
	p.leaveExpression()
	return needsParens
}

// chainOperand is an operand of a chain of ?? with the operator before it. Its parent is the operation
// that has it on its left, when that is not the outermost one.
type chainOperand struct {
	by           operator
	node, parent tree.ID
	prefix       []layout.Doc
}

// coalesceParts prints a chain of ??, whichever side of each other the operations are on.
func (p *printer) coalesceParts(n tree.ID, inParens bool) []layout.Doc {
	var chain []chainOperand
	var next chainOperand
	var flatten func(n, parent tree.ID)
	flattenOperation := func(n, parent tree.ID) {
		left, by, right, _ := p.operands(n)
		flatten(left, parent)
		next.by = by
		flatten(right, tree.None)
	}
	flatten = func(n, parent tree.ID) {
		n = p.unwrap(n)
		if p.isCoalesce(n) {
			if leading := p.takePlacedLeading(p.Span(n)); leading != layout.Empty {
				next.prefix = append(next.prefix, leading)
			}
			flattenOperation(n, n)
			return
		}
		next.node, next.parent = n, parent
		chain = append(chain, next)
		next = chainOperand{}
	}
	flattenOperation(n, tree.None)

	wasInlined := p.inlinedBinary
	p.inlinedBinary = false
	first := chain[0]
	parts := append(append(p.List(4*len(chain)), first.prefix...), p.expressionIn(first.node, first.parent))
	left := first.node
	for _, operand := range chain[1:] {
		o := operation{
			operator: operand.by, left: left, right: operand.node, rightParent: operand.parent, inParens: inParens,
			isPart: true,
			breaks: p.breaksOperation(left, operand.node) || p.set.PreserveBreakingBinaryExpression &&
				p.hasNewlineWithin(p.End(left), p.Start(operand.node)),
		}
		if operand.prefix != nil {
			o.rightPrefix = p.Sequence(operand.prefix...)
		}
		parts = p.appendOperation(parts, o)
		left = operand.node
	}
	p.inlinedBinary = wasInlined
	return parts
}

// expressionIn prints an operand of a chain as one of the operation that it is in, if any.
func (p *printer) expressionIn(n, parent tree.ID) layout.Doc {
	if parent == tree.None {
		return p.expression(n)
	}
	p.enterExpression(parent)
	doc := p.expression(n)
	p.leaveExpression()
	return doc
}

// appendOperation prints an operator with its right operand after the left one.
func (p *printer) appendOperation(parts []layout.Doc, o operation) []layout.Doc {
	if trailing := p.takePlacedTrailing(p.Span(o.left)); trailing != layout.Empty {
		parts = append(parts, trailing)
	}
	space, line := p.around(o.operator)
	isLineBefore := p.set.LineBeforeBinaryOperator && !p.hasLeadingOwnLineComment(p.Span(o.right)) &&
		!p.hasPlacedCommentAtStart(o.right)
	hasComment := p.hasComment(o.span, leadingComment)

	before := space
	if p.conditionGroup != 0 && isLineBefore && isLogical(o.kind) {
		before = p.IfBreakOf(p.conditionGroup, layout.HardLine, layout.Space)
	} else if hasComment || isLineBefore && !o.inlines {
		before = line
	}
	sign := p.textAt(o.span, o.text)
	after := line
	if hasComment || isLineBefore || o.inlines {
		after = space
	}
	right := p.expressionIn(o.right, o.rightParent)
	if o.rightPrefix != layout.Empty {
		right = p.Sequence(o.rightPrefix, right)
	}
	if o.inlines && !o.rightIsChain {
		right = p.Group(right)
	}

	isGroup := !hasComment && !o.isPart && (o.breaks || (!o.inParens || !isLogical(o.kind)) &&
		p.parent().kind != tree.Binary && (o.leftInParens || !p.Is(o.left, tree.Binary)) &&
		(o.rightInParens || !p.Is(o.right, tree.Binary)))
	if isGroup {
		mode := layout.Auto
		if o.breaks {
			mode = layout.Force
		}
		return append(parts, p.GroupOf(layout.Group{Mode: mode}, before, sign, after, right))
	}
	parts = append(parts, before, sign, after, right)
	if o.isPart && o.breaks {
		parts = append(parts, layout.BreakParent)
	}
	return parts
}

// inlinesBinary tells whether what is on the right of an operation starts on the line of the operator.
func (p *printer) inlinesBinary(n tree.ID) bool {
	n = p.unwrap(n)
	left, by, right, found := p.operands(n)
	switch {
	case !found:
		return false
	case by.isElvis():
		return p.inlinesRightOperand(left, by)
	default:
		return !p.Is(p.unwrap(left), tree.Binary) && !p.Is(p.unwrap(right), tree.Binary) && p.inlinesRightOperand(right, by)
	}
}

// isChainOf tells whether an operand is a chain of the same logical operator.
func (p *printer) isChainOf(by operator, right tree.ID) bool {
	if !p.Is(right, tree.Binary) || !isLogical(by.kind) && !isComparison(by.kind) {
		return false
	}
	_, inner, _, _ := p.operands(right)
	return by.flattens(inner)
}

func (p *printer) inlinesRightOperand(right tree.ID, by operator) bool {
	if p.inlinedBinary {
		return true
	}
	right = p.unwrap(right)
	switch kind := p.Kind(right); kind {
	case tree.UnaryPrefix:
		return isCast(p.operatorToken(right)) && p.inlinesRightOperand(p.Get(right, tree.RoleOperand), by)
	case tree.Assignment:
		return true
	case tree.Array, tree.List, tree.LegacyArray:
		return p.Has(right, tree.RoleElement) && (by.inlinesRight() || isLogical(by.kind))
	case tree.Match:
		return by.inlinesRight() || by.isElvis() || by.kind == token.Dot
	case tree.Binary:
		_, inner, _, _ := p.operands(right)
		return by.flattens(inner)
	case tree.Conditional:
		return by.isElvis() && !p.Has(right, tree.RoleThen)
	case tree.Throw:
		return by.kind == token.Coalesce
	default:
		return (kind == tree.Instantiation || kind == tree.Closure || tree.IsCall(kind)) && (by.inlinesRight() || by.isElvis())
	}
}

// hasPlacedCommentAtStart tells whether a comment that ends a line belongs to an operand or to one that
// it starts with.
func (p *printer) hasPlacedCommentAtStart(n tree.ID) bool {
	for {
		n = p.unwrap(n)
		if p.hasPlacedOwnLine(p.Span(n)) {
			return true
		}
		left, _, _, found := p.operands(n)
		if !found {
			return false
		}
		n = left
	}
}

// hasCommentLineOnLeft tells whether a comment ends a line in the operations that an operand starts with.
func (p *printer) hasCommentLineOnLeft(n tree.ID) bool {
	if len(p.placed) == 0 {
		return false
	}
	n = p.unwrap(n)
	left, _, right, found := p.operands(n)
	if !found {
		return false
	}
	if has, known := p.leftChainComments[n]; known {
		return has
	}
	has := p.hasPlacedTrailingLine(p.Span(p.unwrap(left))) || p.hasPlacedOwnLine(p.Span(p.unwrap(right))) ||
		p.hasCommentLineOnLeft(left)
	if p.leftChainComments == nil {
		p.leftChainComments = map[tree.ID]bool{}
	}
	p.leftChainComments[n] = has
	return has
}
