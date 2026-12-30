package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// measure tells which expressions have a width on one line.
type measure uint8

const (
	// plainWidth is for values, names, and calls of functions and static methods.
	plainWidth measure = iota
	// chainWidth has the members of objects too.
	chainWidth
	// operatorsWidth has what is in the arguments of functions too, and binary operators.
	operatorsWidth
)

const (
	bracketsWidth  = 2
	separatorWidth = 2
	variableWidth  = 1
)

func (p *printer) expressionWidth(n tree.ID) (int, bool) { return p.widthOf(n, plainWidth) }

func (p *printer) widthOf(n tree.ID, by measure) (int, bool) {
	switch kind := p.Kind(n); {
	case tree.IsLiteral(kind), kind == tree.MagicConstant, kind == tree.LocalIdentifier, kind == tree.DirectVariable:
		return layout.Width(p.source(n)), true
	case kind == tree.ConstantAccess:
		return layout.Width(p.source(n)), p.Is(p.Get(n, tree.RoleName), tree.LocalIdentifier)
	case tree.IsCompositeString(kind):
		return p.stringWidth(n)
	case kind == tree.FunctionCall:
		if by == chainWidth {
			by = plainWidth
		}
		return p.memberWidth(n, by)
	case kind == tree.StaticMethodCall:
		if by == plainWidth && !p.Is(p.Get(n, tree.RoleSelector), tree.LocalIdentifier) {
			return 0, false
		}
		return p.memberWidth(n, by)
	case kind == tree.ClassConstantAccess:
		if !p.Is(p.Get(n, tree.RoleSelector), tree.LocalIdentifier) {
			return 0, false
		}
		return p.memberWidth(n, plainWidth)
	case by == plainWidth:
		return 0, false
	case p.isObjectMember(n):
		return p.memberWidth(n, by)
	case kind == tree.Parenthesized:
		width, ok := p.widthOf(p.Get(n, tree.RoleExpression), by)
		return width + bracketsWidth, ok
	case kind == tree.Binary && by == operatorsWidth:
		left, leftOK := p.widthOf(p.Get(n, tree.RoleLeft), by)
		right, rightOK := p.widthOf(p.Get(n, tree.RoleRight), by)
		return left + bracketsWidth + layout.Width(p.source(p.Get(n, tree.RoleOperator))) + right, leftOK && rightOK
	default:
		return 0, false
	}
}

func (p *printer) memberWidth(n tree.ID, by measure) (int, bool) {
	object, ok := p.widthOf(p.leftSide(n), by)
	if !ok {
		return 0, false
	}
	link, ok := p.linkWidth(n, by)
	return object + link, ok
}

// linkWidth gives the width of a call or an access without what it is of.
func (p *printer) linkWidth(n tree.ID, by measure) (int, bool) {
	width := 0
	if selector := p.Get(n, tree.RoleSelector); selector != tree.None {
		name, ok := p.selectorWidth(selector)
		if !ok {
			return 0, false
		}
		width = name + layout.Width(p.source(p.memberOperator(n)))
	}
	list := p.Get(n, tree.RoleArguments)
	if list == tree.None {
		return width, true
	}
	arguments, ok := p.argumentsWidth(p.argumentsIn(list), by)
	return width + arguments, ok
}

func (p *printer) selectorWidth(selector tree.ID) (int, bool) {
	if p.Is(selector, tree.ClassLikeMemberExpressionSelector) {
		width, ok := p.widthOf(p.Get(selector, tree.RoleExpression), chainWidth)
		return width + bracketsWidth, ok
	}
	return p.variableOrNameWidth(selector)
}

func (p *printer) variableOrNameWidth(n tree.ID) (int, bool) {
	switch p.Kind(n) {
	case tree.IndirectVariable:
		width, ok := p.expressionWidth(p.Get(n, tree.RoleExpression))
		return width + variableWidth + bracketsWidth, ok
	case tree.NestedVariable:
		width, ok := p.variableOrNameWidth(p.Get(n, tree.RoleVariable))
		return width + variableWidth, ok
	default:
		return layout.Width(p.source(n)), true
	}
}

func (p *printer) argumentsWidth(arguments elements, by measure) (int, bool) {
	total := bracketsWidth
	for i := range arguments.len() {
		argument := arguments.at(i)
		width, ok := p.widthOf(p.argumentValue(argument), by)
		if !ok {
			return 0, false
		}
		if i > 0 {
			total += separatorWidth
		}
		if p.isNamed(argument) {
			total += layout.Width(p.source(p.Get(argument, tree.RoleName))) + separatorWidth
		} else if p.Has(argument, tree.RoleVariadic) {
			total += len(token.TextEllipsis)
		}
		total += width
	}
	return total, true
}

func (p *printer) stringWidth(n tree.ID) (int, bool) {
	if p.Is(n, tree.DocumentString) {
		return 0, false
	}
	total := bracketsWidth
	if p.Has(n, tree.RolePrefix) {
		total++
	}
	for part := range p.All(n, tree.RolePart) {
		var width int
		var ok bool
		switch p.Kind(part) {
		case tree.LiteralStringPart:
			text := p.source(part)
			width, ok = layout.Width(text), !strings.ContainsAny(text, token.TextCRLF)
		case tree.BracedExpressionStringPart:
			width, ok = p.expressionWidth(p.Get(part, tree.RoleExpression))
			width += bracketsWidth
		default:
			width, ok = p.expressionWidth(part)
		}
		if !ok {
			return 0, false
		}
		total += width
	}
	return total, true
}

// operandsWidth gives the width of all operands of a binary operator, and of those in them.
func (p *printer) operandsWidth(n tree.ID) int {
	if !p.Is(n, tree.Binary) {
		return 0
	}
	return p.operandWidth(p.Get(n, tree.RoleLeft)) + p.operandWidth(p.Get(n, tree.RoleRight))
}

func (p *printer) operandWidth(n tree.ID) int {
	total := operatorWidth + p.operandsWidth(n)
	if width, ok := p.expressionWidth(n); ok {
		total += width
	}
	return total
}
