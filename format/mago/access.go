package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// accessExpression prints a constant, a member or an element of an array that is an expression.
func (p *printer) accessExpression(n tree.ID) layout.Doc {
	switch kind := p.Kind(n); kind {
	case tree.ConstantAccess:
		return p.print(kind, n, func() layout.Doc { return p.identifier(p.Get(n, tree.RoleName)) })
	case tree.ArrayAccess:
		return p.print(kind, n, func() layout.Doc {
			array := p.expression(p.Get(n, tree.RoleObject))
			index := p.expression(p.Get(n, tree.RoleIndex))
			return p.Group(array, p.symbol(token.LeftBracket), index, p.symbol(token.RightBracket))
		})
	case tree.ArrayAppend:
		return p.print(kind, n, func() layout.Doc {
			return p.Group(p.expression(p.Get(n, tree.RoleObject)), p.symbol(token.LeftBracket),
				p.symbol(token.RightBracket))
		})
	default:
		if chain, isChain := p.collectChain(n); isChain && p.isChainable(chain) {
			return p.printChain(chain)
		}
		return p.print(tree.Access, n, func() layout.Doc { return p.memberAccess(n) })
	}
}

func (p *printer) memberAccess(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		object := p.expression(p.leftSide(n))
		selector := p.Get(n, tree.RoleSelector)
		var member layout.Doc
		switch p.Kind(n) {
		case tree.StaticPropertyAccess:
			member = p.variable(selector)
		case tree.ClassConstantAccess:
			member = p.selector(tree.ClassLikeConstantSelector, selector)
		default:
			member = p.memberSelector(selector)
		}
		return p.Group(object, p.Text(p.source(p.memberOperator(n))), member)
	})
}

// memberOperator gives the arrow or the colons before a member.
func (p *printer) memberOperator(n tree.ID) tree.ID {
	if arrow := p.Get(n, tree.RoleArrow); arrow != tree.None {
		return arrow
	}
	return p.Get(n, tree.RoleDoubleColon)
}

func (p *printer) accessOperator(operator tree.ID) layout.Doc {
	return p.textAfterComments(operator, p.source(operator))
}

func (p *printer) memberSelector(n tree.ID) layout.Doc {
	return p.selector(tree.ClassLikeMemberSelector, n)
}

func (p *printer) selector(wrapper tree.Kind, n tree.ID) layout.Doc {
	return p.print(wrapper, n, func() layout.Doc {
		switch kind := p.Kind(n); {
		case kind == tree.LocalIdentifier:
			return p.identifier(n)
		case tree.IsVariable(kind):
			return p.variable(n)
		default:
			return p.print(kind, n, func() layout.Doc { return p.braced(n) })
		}
	})
}

// braced prints the expression of a node that has braces around it.
func (p *printer) braced(n tree.ID) layout.Doc {
	return p.Group(p.symbol(token.LeftBrace), p.expression(p.Get(n, tree.RoleExpression)), p.symbol(token.RightBrace))
}
