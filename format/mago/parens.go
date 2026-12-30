package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// addParens puts a document in parentheses, which go on lines of their own around operators that break.
func (p *printer) addParens(doc layout.Doc, kind tree.Kind, n tree.ID, hasLeadingComments bool) layout.Doc {
	open, end := p.symbol(token.LeftParen), p.symbol(token.RightParen)
	if !hasLeadingComments && !isOperation(kind) {
		if p.set.SpaceWithinGroupingParenthesis {
			return p.Group(open, layout.Space, doc, layout.Space, end)
		}
		return p.Group(open, doc, end)
	}
	id := p.NextID()
	indentBy, wrap := id, layout.SoftLine
	if p.set.SpaceWithinGroupingParenthesis {
		wrap = layout.Line
	}
	if p.conditionGroup != 0 && kind == tree.Binary && isLogical(p.operatorToken(n)) {
		indentBy = p.conditionGroup
		wrap = p.IfBreakOf(p.conditionGroup, layout.HardLine, wrap)
	}
	return p.GroupOf(layout.Group{ID: id}, open, p.IndentIfBreak(indentBy, wrap, doc), wrap, end)
}

func isOperation(kind tree.Kind) bool {
	switch kind {
	case tree.UnaryPrefix, tree.UnaryPostfix, tree.Binary, tree.Conditional, tree.Pipe:
		return true
	default:
		return false
	}
}

func (p *printer) precedenceOf(binary tree.ID) tree.Precedence {
	return tree.InfixPrecedence(p.operatorToken(binary))
}

func (p *printer) prefixPrecedenceOf(unary tree.ID) tree.Precedence {
	return tree.PrefixPrecedence(p.operatorToken(unary))
}

// needsParens tells whether the node being printed, which has been entered, gets parentheses.
func (p *printer) needsParens(kind tree.Kind, n tree.ID) bool {
	parent := p.parent()
	if parent.kind == tree.Expression && p.isWrappedInstanceofClass(p.ancestor(2), parent.node) {
		return false
	}
	switch kind {
	case tree.Expression:
		return p.isWrappedOperand(n)
	case tree.Conditional:
		return p.conditionalNeedsParens(n)
	case tree.Binary:
		return p.binaryNeedsParens(n)
	case tree.UnaryPrefix, tree.UnaryPostfix:
		return p.unaryNeedsParens(kind, n)
	case tree.Assignment:
		return p.assignmentNeedsParens(n)
	case tree.Literal:
		return p.isNumber(n) && !p.set.SpaceAroundConcatenationBinaryOperator && p.isIn(2, tree.Binary) &&
			p.operatorToken(p.ancestor(2).node) == token.Dot
	case tree.Pipe:
		return p.pipeNeedsParens()
	case tree.ArrowFunction:
		return p.isIn(2, tree.Pipe) || p.isBeforeOperator(n)
	case tree.Construct:
		return p.isUnbounded(n) && (p.isIn(2, tree.Binary, tree.Conditional, tree.Pipe) || p.isBeforeOperator(n))
	case tree.Yield:
		return p.yieldNeedsParens(n)
	case tree.Throw:
		return p.isBeforeOperator(n)
	case tree.Clone:
		return p.endsWithNumberBeforeDot(n)
	default:
		return false
	}
}

// isIn tells whether the node some steps around the one being printed is of one of the kinds.
func (p *printer) isIn(steps int, kinds ...tree.Kind) bool {
	return slices.Contains(kinds, p.ancestor(steps).kind)
}

func (p *printer) isNumber(n tree.ID) bool { return p.In(n, tree.LiteralInteger, tree.LiteralFloat) }

// isUnbounded tells whether a construct takes all that is to its right.
func (p *printer) isUnbounded(n tree.ID) bool { return p.isInclude(n) || p.Is(n, tree.PrintConstruct) }

func (p *printer) isInclude(n tree.ID) bool {
	return p.In(n, tree.IncludeConstruct, tree.IncludeOnceConstruct, tree.RequireConstruct, tree.RequireOnceConstruct)
}

func (p *printer) conditionalNeedsParens(n tree.ID) bool {
	around := p.ancestor(2)
	if around.kind != tree.Conditional {
		return isOperation(around.kind) || p.isIn(2, tree.Clone, tree.ArrayAppend, tree.VariadicArrayElement)
	}
	isFirst := p.unwrap(p.Get(around.node, tree.RoleCondition)) == n
	return !isFirst || p.Has(n, tree.RoleThen) || p.Has(around.node, tree.RoleThen)
}

func (p *printer) assignmentNeedsParens(n tree.ID) bool {
	around := p.ancestor(2)
	if p.set.ParenthesesAroundAssignmentOperand {
		return isOperation(around.kind) || p.isIn(2, tree.VariadicArrayElement, tree.Clone)
	}
	if around.node != tree.None && p.Is(around.node, around.kind) {
		for _, child := range p.Children(around.node) {
			if p.Is(child, tree.Parenthesized) && p.Start(child) <= p.Start(n) && p.Start(n) < p.End(child) {
				return true
			}
		}
	}
	following, found := p.followingPrecedence(n)
	return found && following > tree.BindAssignment
}

func (p *printer) pipeNeedsParens() bool {
	around := p.ancestor(2)
	if around.kind == tree.Binary {
		return p.precedenceOf(around.node) >= tree.BindPipe
	}
	return isOperation(around.kind) || p.isIn(2, tree.VariadicArrayElement, tree.ArrayAppend, tree.Clone)
}

func (p *printer) yieldNeedsParens(n tree.ID) bool {
	following, found := p.followingPrecedence(n)
	switch {
	case !found:
		return false
	case p.Is(n, tree.YieldFrom):
		return following > tree.BindYieldFrom
	case p.Is(n, tree.YieldValue) && !p.Has(n, tree.RoleValue):
		return following == tree.BindAddition
	default:
		return following > tree.BindYield
	}
}

func (p *printer) isBeforeOperator(n tree.ID) bool {
	_, found := p.followingPrecedence(n)
	return found
}

// followingPrecedence gives the precedence of the operator that is printed right after a node. It looks
// through the expressions that end with the node, and gives up when one of them binds looser than the
// operator, for that gets the parentheses.
func (p *printer) followingPrecedence(n tree.ID) (tree.Precedence, bool) {
	end, loosest := p.End(n), tree.BindHighest
	for i := len(p.stack) - 3; i >= 0; i-- {
		of := p.stack[i]
		operator := tree.RoleOperator
		var precedence tree.Precedence
		follows := false
		switch of.kind {
		case tree.Expression, tree.Construct:
			continue
		case tree.Binary:
			precedence = p.precedenceOf(of.node)
			follows = p.Start(p.Get(of.node, operator)) > end
		case tree.Pipe:
			precedence = tree.BindPipe
			follows = p.Start(p.Get(of.node, operator)) > end
		case tree.Conditional:
			precedence = tree.BindConditional
			follows = p.Start(p.Get(of.node, tree.RoleQuestion)) > end
			if !follows && p.Start(p.Get(of.node, tree.RoleColon)) > end {
				return 0, false
			}
		case tree.Assignment:
			if p.Start(p.Get(of.node, operator)) > end {
				return 0, false
			}
			precedence = tree.BindAssignment
		case tree.YieldPair:
			if p.Start(p.Get(of.node, tree.RoleArrow)) > end {
				return 0, false
			}
			precedence = tree.BindYield
		case tree.UnaryPrefix:
			if p.isSilencedInclude(of.node) {
				return 0, false
			}
			precedence = p.prefixPrecedenceOf(of.node)
		case tree.Clone:
			precedence = tree.BindClone
		case tree.Yield, tree.YieldValue:
			precedence = tree.BindYield
		case tree.YieldFrom:
			precedence = tree.BindYieldFrom
		case tree.PrintConstruct:
			precedence = tree.BindPrint
		case tree.ArrowFunction, tree.Throw, tree.IncludeConstruct, tree.IncludeOnceConstruct, tree.RequireConstruct,
			tree.RequireOnceConstruct:
			precedence = tree.BindLowest
		default:
			return 0, false
		}
		if follows {
			return precedence, precedence <= loosest
		}
		loosest = min(loosest, precedence)
	}
	return 0, false
}

func (p *printer) binaryNeedsParens(n tree.ID) bool {
	precedence, around := p.precedenceOf(n), p.ancestor(2)
	switch around.kind {
	case tree.Clone, tree.ArrayAppend, tree.VariadicArrayElement, tree.UnaryPostfix, tree.PropertyAccess,
		tree.NullSafePropertyAccess:
		return true
	case tree.UnaryPrefix:
		return precedence < p.prefixPrecedenceOf(around.node)
	case tree.Binary:
		outer := p.Get(around.node, tree.RoleOperator)
		if !p.set.SpaceAroundConcatenationBinaryOperator && p.Token(outer) == token.Dot && p.Start(outer) < p.Start(n) &&
			p.isNumber(p.unwrap(p.Get(n, tree.RoleLeft))) {
			return true
		}
		return p.binaryInBinaryNeedsParens(n, around.node) || p.keepsLogicalParens(n, around.node)
	case tree.Pipe:
		return precedence < tree.BindPipe
	case tree.PrintConstruct:
		return precedence < tree.BindPrint
	case tree.YieldValue, tree.YieldPair:
		return precedence < tree.BindYield
	case tree.YieldFrom:
		return precedence < tree.BindYieldFrom
	case tree.ArrowFunction:
		return false
	case tree.Conditional:
		return precedence < tree.BindConditional
	case tree.ArrayAccess:
		return p.Start(p.Get(around.node, tree.RoleOpen)) > p.Start(n)
	case tree.Assignment:
		return precedence < tree.BindAssignment
	default:
		return p.isIn(3, tree.Access)
	}
}

// keepsLogicalParens tells whether parentheses that PHP does not need stay around a logical operator in
// another one.
func (p *printer) keepsLogicalParens(n, outer tree.ID) bool {
	if !p.set.PreserveRedundantLogicalBinaryExpressionParentheses || !isLogical(p.operatorToken(n)) ||
		!isLogical(p.operatorToken(outer)) {
		return false
	}
	side := tree.RoleRight
	if p.Start(p.Get(n, tree.RoleOperator)) < p.Start(p.Get(outer, tree.RoleOperator)) {
		side = tree.RoleLeft
	}
	return p.isWrittenInParens(n, p.Get(outer, side))
}

func (p *printer) isWrittenInParens(binary, within tree.ID) bool {
	inner := p.unwrap(within)
	if inner == binary {
		return inner != within
	}
	return p.Is(inner, tree.Binary) && (p.isWrittenInParens(binary, p.Get(inner, tree.RoleLeft)) ||
		p.isWrittenInParens(binary, p.Get(inner, tree.RoleRight)))
}

func (p *printer) binaryInBinaryNeedsParens(n, outer tree.ID) bool {
	of := p.Get(outer, tree.RoleOperator)
	operator, outerOperator := p.operatorToken(n), p.Token(of)
	precedence, around := tree.InfixPrecedence(operator), tree.InfixPrecedence(outerOperator)
	if precedence < around {
		return true
	}
	if precedence == around {
		switch around.Associativity() {
		case tree.NonAssociative:
			return true
		case tree.RightAssociative:
			if p.End(n) < p.Start(of) {
				return true
			}
		case tree.LeftAssociative:
			if p.Start(n) > p.End(of) {
				return true
			}
		}
	}
	return p.arithmeticNeedsParens(operator, outerOperator) || p.bitwiseNeedsParens(operator, outerOperator)
}

func (p *printer) arithmeticNeedsParens(operator, outer token.Kind) bool {
	if !isArithmetic(operator) {
		return false
	}
	if !isArithmetic(outer) {
		return !p.set.OmitRedundantArithmeticBinaryExpressionParentheses || !isComparison(outer) && outer != token.Coalesce
	}
	return isMultiplicative(operator) || isMultiplicative(outer)
}

func (p *printer) bitwiseNeedsParens(operator, outer token.Kind) bool {
	if p.set.OmitRedundantBitwiseBinaryExpressionParentheses {
		return isShift(operator) && outer == token.Dot && !p.set.SpaceAroundConcatenationBinaryOperator
	}
	return isShift(operator) && !isShift(outer) || isBitwise(operator) && isBitwise(outer) && operator != outer
}

func (p *printer) unaryNeedsParens(kind tree.Kind, n tree.ID) bool {
	precedence := tree.BindUnary
	if kind == tree.UnaryPrefix {
		if p.isSilencedInclude(n) && p.isBeforeOperator(n) || p.isSignAfterSign(n) || p.endsWithNumberBeforeDot(n) {
			return true
		}
		precedence = p.prefixPrecedenceOf(n)
	}
	around := p.ancestor(2)
	var outer tree.Precedence
	operator := tree.RoleOperator
	switch around.kind {
	case tree.VariadicArrayElement:
		return true
	case tree.Binary:
		outer = p.precedenceOf(around.node)
	case tree.Conditional:
		outer, operator = tree.BindConditional, tree.RoleQuestion
	case tree.Pipe:
		outer = tree.BindPipe
	default:
		following, found := p.followingPrecedence(n)
		return found && following > precedence
	}
	if precedence != outer {
		return precedence < outer
	}
	isLeft := p.End(n) < p.Start(p.Get(around.node, operator))
	switch outer.Associativity() {
	case tree.LeftAssociative:
		return !isLeft
	case tree.RightAssociative:
		return isLeft
	default:
		return true
	}
}

// isSignAfterSign tells whether -(-$a) would read as --$a without parentheses.
func (p *printer) isSignAfterSign(n tree.ID) bool {
	if p.set.SpaceAfterAdditiveUnaryPrefixOperator {
		return false
	}
	for i := len(p.stack) - 2; i >= 0; i-- {
		of := p.stack[i]
		switch of.kind {
		case tree.Expression:
			continue
		case tree.Binary:
			if operator := p.Get(of.node, tree.RoleOperator); p.Token(operator) == token.Pow &&
				p.Start(p.Get(n, tree.RoleOperand)) <= p.Start(operator) {
				continue
			}
		case tree.UnaryPrefix:
			sign := p.operatorToken(n)
			switch p.operatorToken(of.node) {
			case token.Minus:
				return sign == token.Minus || sign == token.Decrement
			case token.Plus:
				return sign == token.Plus || sign == token.Increment
			}
		}
		return false
	}
	return false
}

// endsWithNumberBeforeDot tells whether a unary operator or a clone would, without parentheses, end with a
// number that takes the dot of a concatenation behind it for its own.
func (p *printer) endsWithNumberBeforeDot(n tree.ID) bool {
	if p.set.SpaceAroundConcatenationBinaryOperator {
		return false
	}
	operand := n
	for {
		switch p.Kind(operand) {
		case tree.UnaryPrefix:
			operand = p.Get(operand, tree.RoleOperand)
		case tree.Clone:
			operand = p.Get(operand, tree.RoleObject)
		case tree.Parenthesized:
			operand = p.Get(operand, tree.RoleExpression)
		case tree.LiteralInteger, tree.LiteralFloat:
			return p.isBeforeDot(n)
		default:
			return false
		}
	}
}

func (p *printer) isBeforeDot(n tree.ID) bool {
	isRight := false
	for i := len(p.stack) - 3; i >= 0; i-- {
		of := p.stack[i]
		switch of.kind {
		case tree.Expression:
		case tree.Binary:
			operator := p.Get(of.node, tree.RoleOperator)
			isDot := p.Token(operator) == token.Dot
			if p.Start(operator) >= p.End(n) {
				return isDot
			}
			if !isDot || isRight {
				return false
			}
			isRight = true
		default:
			return false
		}
	}
	return false
}

// isWrappedOperand tells whether an expression that is called, or of which a member is read, needs
// parentheses.
func (p *printer) isWrappedOperand(n tree.ID) bool {
	parent := p.parent()
	if p.isWrappedInstanceofClass(parent, n) {
		return true
	}
	if p.Is(n, tree.ConstantAccess) && (p.isIn(1, tree.StaticMethodCall, tree.StaticMethodPartialApplication,
		tree.StaticPropertyAccess, tree.ClassConstantAccess) ||
		parent.kind == tree.Call && p.Is(parent.node, tree.StaticMethodCall)) {
		return true
	}
	if around := p.ancestor(2); around.kind == tree.PartialApplication {
		if p.Is(around.node, tree.FunctionPartialApplication) {
			return p.functionNeedsParens(n)
		}
		return p.calleeNeedsParens(n, false)
	}
	switch parent.kind {
	case tree.Call:
		if p.Is(parent.node, tree.FunctionCall) {
			return p.functionNeedsParens(n)
		}
		return p.calleeNeedsParens(n, false)
	case tree.Instantiation:
		return p.calleeNeedsParens(n, true)
	case tree.ArrayAccess:
		return !p.Is(n, tree.Binary) && p.End(n) < p.Start(p.Get(parent.node, tree.RoleOpen)) && p.calleeNeedsParens(n, false)
	case tree.ArrayAppend:
		return !p.In(n, tree.Binary, tree.Conditional, tree.Pipe) && p.calleeNeedsParens(n, false)
	}
	if around := p.ancestor(2); around.kind == tree.Access {
		if p.In(n, tree.Binary, tree.Conditional) {
			return p.Is(n, tree.Conditional)
		}
		return p.End(n) < p.Start(p.memberOperator(around.node)) && p.calleeNeedsParens(n, false)
	}
	return false
}

// isClassReference tells whether an expression is the name of a class or stands for one.
func (p *printer) isClassReference(n tree.ID) bool {
	return tree.IsIdentifier(p.Kind(n)) || isClassWord(p.Kind(n))
}

// calleeNeedsParens tells whether an expression needs parentheses where a member of it is read, or where
// it is the class of an instantiation.
func (p *printer) calleeNeedsParens(n tree.ID, instantiation bool) bool {
	if instantiation {
		return p.instantiatedNeedsParens(n)
	}
	if p.Is(n, tree.Instantiation) {
		return p.instantiationNeedsParens(n)
	}
	kind := p.Kind(n)
	isSafe := p.In(n, tree.LiteralString, tree.LiteralTrue, tree.LiteralFalse, tree.LiteralNull, tree.Array,
		tree.LegacyArray, tree.ArrayAccess, tree.ArrayAppend, tree.ConstantAccess) || p.isClassReference(n) ||
		tree.IsVariable(kind) || tree.IsCall(kind) || tree.IsAccess(kind) || tree.IsPartialApplication(kind)
	return !isSafe || p.isCloneCall(n)
}

func (p *printer) instantiatedNeedsParens(n tree.ID) bool {
	for {
		n = p.unwrap(n)
		switch p.Kind(n) {
		case tree.ArrayAccess, tree.PropertyAccess, tree.NullSafePropertyAccess:
			n = p.Get(n, tree.RoleObject)
		case tree.StaticPropertyAccess:
			n = p.Get(n, tree.RoleClass)
		default:
			return !tree.IsVariable(p.Kind(n)) && !p.isClassReference(n)
		}
	}
}

func (p *printer) functionNeedsParens(n tree.ID) bool {
	if p.Is(n, tree.Instantiation) {
		return p.instantiationNeedsParens(n)
	}
	kind := p.Kind(n)
	isSafe := p.In(n, tree.LiteralString, tree.Array, tree.LegacyArray, tree.ArrayAccess) || p.isClassReference(n) ||
		tree.IsVariable(kind) || tree.IsCall(kind) || tree.IsPartialApplication(kind)
	return !isSafe || p.isCloneCall(n)
}

func (p *printer) instantiationNeedsParens(tree.ID) bool {
	return p.version < token.PHP84 || p.set.ParenthesesAroundNewInMemberAccess
}

// isSilencedInclude tells whether a node is an include with an @, which gets the parentheses that the
// include would have.
func (p *printer) isSilencedInclude(unary tree.ID) bool {
	return p.operatorToken(unary) == token.At && p.isInclude(p.Get(unary, tree.RoleOperand))
}

func (p *printer) isCloneCall(n tree.ID) bool {
	if !p.In(n, tree.FunctionCall, tree.FunctionPartialApplication) {
		return false
	}
	function := p.Get(n, tree.RoleFunction)
	return p.Is(function, tree.LocalIdentifier) && token.EqualFoldASCII(p.source(function), token.TextClone)
}

// isWrappedInstanceofClass tells whether an expression is on the right of an instanceof and is neither a
// name nor a variable, which is all that PHP takes there without parentheses.
func (p *printer) isWrappedInstanceofClass(around frame, n tree.ID) bool {
	if around.kind != tree.Binary {
		return false
	}
	operator := p.Get(around.node, tree.RoleOperator)
	return p.Token(operator) == token.InstanceOf && p.Start(n) > p.Start(operator) && !p.isClassReference(n) &&
		!p.isNewVariable(n)
}

// isNewVariable tells whether an expression is what PHP's grammar names a new_variable.
func (p *printer) isNewVariable(n tree.ID) bool {
	for {
		switch kind := p.Kind(n); kind {
		case tree.ArrayAccess, tree.PropertyAccess, tree.NullSafePropertyAccess:
			n = p.Get(n, tree.RoleObject)
		case tree.StaticPropertyAccess:
			n = p.Get(n, tree.RoleClass)
			if p.isClassReference(n) {
				return true
			}
		default:
			return tree.IsVariable(kind)
		}
	}
}
