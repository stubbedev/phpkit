package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	thisVariable       = token.TextVariablePrefix + token.TextThis
	emptyArguments     = token.TextLeftParen + token.TextRightParen
	callableArguments  = token.TextLeftParen + token.TextEllipsis + token.TextRightParen
	outsideOfNewFrames = 2
)

// callExpression prints a call that is an expression, which may end a chain of them.
func (p *printer) callExpression(n tree.ID) layout.Doc {
	if chain, isChain := p.collectChain(n); isChain && p.isChainable(chain) {
		return p.printChain(chain)
	}
	return p.print(tree.Call, n, func() layout.Doc { return p.callLike(n) })
}

func (p *printer) instantiation(n tree.ID) layout.Doc {
	return p.print(tree.Instantiation, n, func() layout.Doc { return p.callLike(n) })
}

// callLike prints a call, an instantiation, an attribute, an exit or a die.
func (p *printer) callLike(n tree.ID) layout.Doc {
	if p.isObjectCall(n) {
		return p.methodCall(n)
	}
	parts := p.List(4)
	switch p.Kind(n) {
	case tree.StaticMethodCall:
		parts = append(parts, p.expression(p.Get(n, tree.RoleClass)), p.symbol(token.DoubleColon),
			p.memberSelector(p.Get(n, tree.RoleSelector)))
	case tree.Instantiation:
		parts = append(parts, p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.expression(p.Get(n, tree.RoleClass)))
	case tree.Attribute:
		parts = append(parts, p.identifier(p.Get(n, tree.RoleName)))
	case tree.FunctionCall:
		parts = append(parts, p.expression(p.Get(n, tree.RoleFunction)))
	default:
		parts = append(parts, p.keyword(p.Get(n, tree.RoleKeyword)))
	}
	return p.Group(append(parts, p.callArguments(n))...)
}

func (p *printer) methodCall(n tree.ID) layout.Doc {
	object, operator := p.Get(n, tree.RoleObject), p.memberOperator(n)
	gap := between(p.End(object), p.Start(operator))
	breaks := p.hasInnerComment(gap) ||
		p.set.PreserveBreakingMemberAccessChain && p.hasNewlineWithin(gap.Start, gap.End)
	base := p.expression(object)
	link := p.List(4)
	if breaks {
		link = append(link, layout.HardLine)
	}
	link = append(link, p.accessOperator(operator))
	link = append(link, p.memberSelector(p.Get(n, tree.RoleSelector)))
	link = append(link, p.callArguments(n))
	if breaks {
		return p.Group(base, p.Indent(link...), layout.BreakParent)
	}
	return p.Group(base, p.Sequence(link...))
}

func (p *printer) callArguments(n tree.ID) layout.Doc {
	list := p.Get(n, tree.RoleArguments)
	if list == tree.None {
		if p.keepsEmptyArguments(n) {
			return p.Text(emptyArguments)
		}
		return layout.Empty
	}
	if p.argumentsIn(list).len() > 0 || p.keepsEmptyArguments(n) {
		if p.Is(n, tree.Attribute) {
			return p.argumentList(list, true)
		}
		return p.memberArgumentList(list, !p.isAssertion(n))
	}
	comments := p.innerComments(p.Span(list))
	if comments == layout.Empty {
		return layout.Empty
	}
	return p.Sequence(p.symbol(token.LeftParen), comments, p.symbol(token.RightParen))
}

// keepsEmptyArguments tells whether parentheses are printed that have nothing in them.
func (p *printer) keepsEmptyArguments(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.Instantiation:
		return p.set.ParenthesesInNewExpression || p.isNewWithMember()
	case tree.ExitConstruct, tree.DieConstruct:
		return p.set.ParenthesesInExitAndDie
	case tree.Attribute:
		return p.set.ParenthesesInAttribute
	default:
		return true
	}
}

// isNewWithMember tells whether a member of the instantiation that is being printed is used without
// parentheses around that.
func (p *printer) isNewWithMember() bool {
	if p.version < token.PHP84 || p.set.ParenthesesAroundNewInMemberAccess {
		return false
	}
	steps := outsideOfNewFrames
	for p.ancestor(steps).kind == tree.Expression {
		steps++
	}
	switch kind := p.ancestor(steps).kind; kind {
	case tree.Call, tree.PropertyAccess, tree.NullSafePropertyAccess, tree.StaticPropertyAccess, tree.ClassConstantAccess:
		return true
	default:
		return isCallKind(kind) && kind != tree.FunctionCall
	}
}

// isAssertion tells whether a call is one of the assertions of PHPUnit.
func (p *printer) isAssertion(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.MethodCall:
		object := p.Get(n, tree.RoleObject)
		if !p.Is(object, tree.DirectVariable) || !token.EqualFoldASCII(p.source(object), thisVariable) {
			return false
		}
	case tree.StaticMethodCall:
		if !isClassWord(p.Kind(p.Get(n, tree.RoleClass))) {
			return false
		}
	default:
		return false
	}
	return p.hasNameWithPrefix(n, token.TextAssert)
}

func (p *printer) hasNameWithPrefix(member tree.ID, prefix string) bool {
	selector := p.Get(member, tree.RoleSelector)
	return p.Is(selector, tree.LocalIdentifier) && strings.HasPrefix(p.source(selector), prefix)
}

func (p *printer) partialApplication(n tree.ID) layout.Doc {
	return p.print(tree.PartialApplication, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			parts := p.List(4)
			parts = append(parts, p.expression(p.leftSide(n)))
			if selector := p.Get(n, tree.RoleSelector); selector != tree.None {
				parts = append(parts, p.Text(p.source(p.memberOperator(n))), p.memberSelector(selector))
			}
			return p.Group(append(parts, p.partialArgumentList(p.Get(n, tree.RoleArguments)))...)
		})
	})
}

func (p *printer) partialArgumentList(list tree.ID) layout.Doc {
	return p.print(tree.PartialArgumentList, list, func() layout.Doc { return p.argumentList(list, false) })
}
