package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// minOverlap is how much wider than an indent a name is before its value goes on the next line.
const minOverlap = 3

// shortArgumentShare is the part of a line, as one of so many, that a short argument takes at most.
const shortArgumentShare = 4

// assignmentStyle is how the two sides of an assignment go over lines.
type assignmentStyle uint8

const (
	styleChain assignmentStyle = iota
	styleChainTailArrow
	styleChainTail
	styleBreakAfterOperator
	styleNeverBreakAfterOperator
	styleBreakLeft
	styleFluid
)

func (p *printer) assignment(n tree.ID) layout.Doc {
	row := p.takeAlignment()
	left := p.expression(p.Get(n, tree.RoleLeft))
	operator := p.Text(p.source(p.Get(n, tree.RoleOperator)))
	return p.assignmentLike(p.ancestor(0), left, operator, p.Get(n, tree.RoleRight), row)
}

// assignmentLike prints a value with what it is given to, which has been printed.
func (p *printer) assignmentLike(of frame, left, operator layout.Doc, right tree.ID, row alignment) layout.Doc {
	style := p.assignmentStyle(of, left, p.unwrap(right))
	value := p.expression(right)
	if row.exists() {
		left = p.Sequence(p.alignmentRow(row), left, p.alignmentCell(row, columnBeforeOperator))
		value = p.Sequence(p.alignmentAnchor(row), value)
	}
	switch style {
	case styleChain:
		return p.Sequence(p.Group(left), layout.Space, operator, layout.Line, value)
	case styleChainTailArrow:
		return p.Sequence(p.Group(left), layout.Space, operator, value)
	case styleChainTail:
		return p.Group(left, layout.Space, operator, p.Indent(layout.HardLine, value))
	case styleBreakAfterOperator:
		id := p.NextID()
		return p.GroupOf(layout.Group{ID: id}, p.Group(left), layout.Space, operator, p.IndentIfBreak(id, layout.Line, value))
	case styleNeverBreakAfterOperator:
		return p.Group(p.Group(left), layout.Space, operator, layout.Space, p.Group(value))
	case styleBreakLeft:
		return p.Group(left, layout.Space, operator, layout.Space, p.Group(value))
	default:
		id := p.NextID()
		return p.Group(left, layout.Space, operator, p.GroupOf(layout.Group{ID: id}, p.Indent(layout.Line)),
			p.IndentIfBreak(id, value))
	}
}

func (p *printer) assignmentStyle(of frame, left layout.Doc, right tree.ID) assignmentStyle {
	isTail := !p.Is(right, tree.Assignment)
	if of.kind == tree.Assignment && p.parent().kind == tree.Assignment && (!isTail || !p.isIn(2, tree.ExpressionStatement)) {
		switch {
		case !isTail:
			return styleChain
		case p.Is(right, tree.ArrowFunction) && p.Is(p.Get(right, tree.RoleExpression), tree.ArrowFunction):
			return styleChainTailArrow
		default:
			return styleChainTail
		}
	}
	if !isTail || p.hasLeadingOwnLineComment(p.Span(right)) {
		return styleBreakAfterOperator
	}
	if p.isInclude(right) || p.Is(right, tree.Binary) && p.keepsBinaryOnLine(right) {
		return styleNeverBreakAfterOperator
	}
	canBreakLeft := p.CanBreak(left)
	if of.kind == tree.Assignment {
		target := p.Get(of.node, tree.RoleLeft)
		if p.isComplexDestructuring(target) ||
			canBreakLeft && tree.IsVariable(p.Kind(target)) && p.Is(p.Get(of.node, tree.RoleRight), tree.ArrowFunction) {
			return styleBreakLeft
		}
	}
	isShort := p.hasShortKey(of)
	if p.breaksAfterOperator(right, isShort) {
		return styleBreakAfterOperator
	}
	kind := p.Kind(right)
	if !canBreakLeft && (isShort || kind == tree.AnonymousClass || tree.IsLiteral(kind) || tree.IsCompositeString(kind) ||
		tree.IsCall(kind)) {
		return styleNeverBreakAfterOperator
	}
	return styleFluid
}

// keepsBinaryOnLine tells whether an operation starts on the line of the assignment, for only its tail
// breaks.
func (p *printer) keepsBinaryOnLine(n tree.ID) bool {
	left, right := p.Get(n, tree.RoleLeft), p.Get(n, tree.RoleRight)
	if p.isChainOrCallWithOne(left) && p.isSimple(right) {
		return true
	}
	return !p.Is(p.unwrap(left), tree.Binary) &&
		(p.inlinesBinary(n) || !isLogical(p.operatorToken(n)) && !p.endsWithCall(right)) && p.isBreaking(right, false)
}

func (p *printer) endsWithCall(n tree.ID) bool {
	for {
		switch kind := p.Kind(n); kind {
		case tree.Parenthesized, tree.ArrowFunction:
			n = p.Get(n, tree.RoleExpression)
		case tree.UnaryPrefix:
			n = p.Get(n, tree.RoleOperand)
		default:
			return kind == tree.Instantiation || tree.IsCall(kind)
		}
	}
}

func (p *printer) isBreakableChain(n tree.ID) bool {
	chain, found := p.collectChain(n)
	return found && p.isChainable(chain)
}

func (p *printer) isChainOrCallWithOne(n tree.ID) bool {
	if p.isBreakableChain(n) {
		return true
	}
	if !p.In(n, tree.FunctionCall, tree.MethodCall) {
		return false
	}
	arguments := p.argumentsOf(n)
	return arguments.len() == 1 && p.isBreakableChain(p.argumentValue(arguments.at(0)))
}

// isComplexDestructuring tells whether an array that is assigned to has more than two elements and a key.
func (p *printer) isComplexDestructuring(target tree.ID) bool {
	if !p.isArrayLike(target) || p.Count(target, tree.RoleElement) <= 2 {
		return false
	}
	for element := range p.All(target, tree.RoleElement) {
		if p.Is(element, tree.KeyValueArrayElement) {
			return true
		}
	}
	return false
}

// hasShortKey tells whether the name of a constant, a case, a property or a key is so short that a value
// on the next line would not start before it.
func (p *printer) hasShortKey(of frame) bool {
	var name tree.ID
	switch of.kind {
	case tree.ClassLikeConstantItem, tree.ConstantItem, tree.EnumCaseBackedItem:
		name = p.Get(of.node, tree.RoleName)
	case tree.PropertyConcreteItem:
		name = p.Get(of.node, tree.RoleVariable)
	case tree.YieldPair, tree.KeyValueArrayElement:
		name = p.Get(of.node, tree.RoleKey)
		if !p.In(name, tree.DirectVariable, tree.LocalIdentifier, tree.LiteralString) {
			return false
		}
	default:
		return false
	}
	return layout.Width(p.source(name)) < p.set.TabWidth+minOverlap
}

func (p *printer) breaksAfterOperator(right tree.ID, isShort bool) bool {
	switch p.Kind(right) {
	case tree.Binary:
		if p.inlinesBinary(right) {
			break
		}
		if p.operatorToken(right) != token.Coalesce {
			return true
		}
		first := p.Kind(p.unwrap(p.Get(right, tree.RoleLeft)))
		if !tree.IsAccess(first) && !tree.IsCall(first) {
			return true
		}
		second := p.Get(right, tree.RoleRight)
		return !p.isBreakableChain(second) && !p.Is(p.unwrap(second), tree.Instantiation)
	case tree.Conditional:
		condition := p.unwrap(p.Get(right, tree.RoleCondition))
		return p.Is(condition, tree.Binary) && p.Is(p.unwrap(p.Get(condition, tree.RoleLeft)), tree.Binary) &&
			p.Is(p.unwrap(p.Get(condition, tree.RoleRight)), tree.Binary) && !p.inlinesBinary(condition)
	case tree.Closure, tree.ArrowFunction:
		if p.Has(right, tree.RoleAttribute) {
			return true
		}
	}
	return !isShort && p.isPoorlyBreakable(right)
}

// isPoorlyBreakable tells whether an expression is a chain whose calls all have one short argument or
// none.
func (p *printer) isPoorlyBreakable(n tree.ID) bool {
	if p.isBreakableChain(n) {
		return false
	}
	hasCall := false
	for {
		switch kind := p.Kind(n); {
		case kind == tree.Parenthesized:
			n = p.Get(n, tree.RoleExpression)
		case tree.IsCall(kind):
			if !p.hasLoneShortArgument(p.argumentsOf(n)) {
				return false
			}
			hasCall = true
			n = p.leftSide(n)
		case tree.IsAccess(kind):
			n = p.leftSide(n)
		default:
			return hasCall && (tree.IsVariable(kind) || p.isClassReference(n))
		}
	}
}

func (p *printer) hasLoneShortArgument(arguments elements) bool {
	switch {
	case arguments.len() == 0:
		return true
	case arguments.len() > 1,
		p.set.AlwaysBreakNamedArgumentsList && !p.isPositional(arguments.at(0)):
		return false
	default:
		return p.isLoneShortArgument(p.argumentValue(arguments.at(0)))
	}
}

func (p *printer) isLoneShortArgument(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.LiteralFalse, tree.LiteralTrue, tree.LiteralNull, tree.LiteralInteger, tree.LiteralFloat,
		tree.StaticExpression, tree.SelfExpression, tree.ParentExpression, tree.MagicConstant:
		return true
	case tree.DirectVariable, tree.LocalIdentifier:
		return layout.Width(p.source(n))*shortArgumentShare < p.set.PrintWidth+shortArgumentShare
	case tree.UnaryPrefix:
		return !isCast(p.operatorToken(n)) && p.isLoneShortArgument(p.Get(n, tree.RoleOperand))
	default:
		return false
	}
}
