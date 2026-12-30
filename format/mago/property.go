package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) classConstant(n tree.ID) layout.Doc {
	return p.print(tree.ClassLikeConstant, n, func() layout.Doc {
		row := p.takeAlignment()
		parts := p.appendAttributes(p.List(24), n)
		if row.exists() {
			parts = append(parts, p.alignmentRow(row))
		}
		parts = append(p.appendModifiers(parts, n), p.keyword(p.Get(n, tree.RoleKeyword)))
		if hint := p.Get(n, tree.RoleHint); hint != tree.None {
			parts = append(parts, layout.Space, p.hint(hint))
			if row.exists() {
				parts = append(parts, p.alignmentCell(row, columnAfterHint))
			}
		}
		p.continueRow(row)
		parts = p.commaSeparated(parts, p.nodes(n, tree.RoleItem), p.namedValue)
		p.alignment = alignment{}
		return p.Group(append(parts, p.terminator(p.Get(n, tree.RoleTerminator)))...)
	})
}

func (p *printer) namedValue(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		return p.assigned(n, p.identifier(p.Get(n, tree.RoleName)))
	})
}

func (p *printer) enumCase(n tree.ID) layout.Doc {
	return p.print(tree.EnumCase, n, func() layout.Doc {
		parts := p.appendAttributeLines(p.List(12), n)
		parts = append(parts, p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space,
			p.enumCaseItem(p.Get(n, tree.RoleItem)), p.terminator(p.Get(n, tree.RoleTerminator)))
		return p.Group(parts...)
	})
}

func (p *printer) enumCaseItem(n tree.ID) layout.Doc {
	return p.print(tree.EnumCaseItem, n, func() layout.Doc {
		if p.Is(n, tree.EnumCaseBackedItem) {
			return p.namedValue(n)
		}
		return p.print(tree.EnumCaseUnitItem, n, func() layout.Doc { return p.identifier(p.Get(n, tree.RoleName)) })
	})
}

func (p *printer) property(n tree.ID) layout.Doc {
	return p.print(tree.Property, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			if p.Is(n, tree.HookedProperty) {
				return p.hookedProperty(n)
			}
			return p.plainProperty(n)
		})
	})
}

func (p *printer) plainProperty(n tree.ID) layout.Doc {
	row := p.takeAlignment()
	parts, spaced := p.appendPropertyStart(p.List(24), n, row)
	p.continueRow(row)
	if p.Count(n, tree.RoleItem) == 1 {
		if spaced {
			parts = append(parts, layout.Space)
		}
		parts = append(parts, p.propertyItem(p.Get(n, tree.RoleItem)))
	} else {
		items := p.Join(layout.CommaLine, p.each(p.nodes(n, tree.RoleItem), p.propertyItem)...)
		if spaced {
			parts = append(parts, p.Indent(layout.Line, items), layout.SoftLine)
		} else {
			parts = append(parts, items)
		}
	}
	p.alignment = alignment{}
	return p.Group(append(parts, p.terminator(p.Get(n, tree.RoleTerminator)))...)
}

func (p *printer) hookedProperty(n tree.ID) layout.Doc {
	parts, spaced := p.appendPropertyStart(p.List(24), n, alignment{})
	if spaced {
		parts = append(parts, layout.Space)
	}
	parts = append(parts, p.propertyItem(p.Get(n, tree.RoleItem)), layout.Space, p.hookList(p.Get(n, tree.RoleHooks)))
	return p.Group(parts...)
}

// appendPropertyStart adds what is before the variables of a property, and tells whether a space goes
// behind it.
func (p *printer) appendPropertyStart(parts []layout.Doc, n tree.ID, row alignment) ([]layout.Doc, bool) {
	parts = p.appendAttributes(parts, n)
	if row.exists() {
		parts = append(parts, p.alignmentRow(row))
	}
	modifiers := p.modifiers(p.run(n, tree.RoleModifier))
	parts = append(parts, modifiers...)
	spaced := len(modifiers) > 0
	if word := p.Get(n, tree.RoleVar); word != tree.None {
		if spaced {
			parts = append(parts, layout.Space)
		}
		parts = append(parts, p.keyword(word))
		spaced = true
	}
	if hint := p.Get(n, tree.RoleHint); hint != tree.None {
		if spaced {
			parts = append(parts, layout.Space)
		}
		parts = append(parts, p.hint(hint))
		if row.exists() {
			parts = append(parts, p.alignmentCell(row, columnAfterHint))
		}
		spaced = true
	}
	return parts, spaced
}

func (p *printer) propertyItem(n tree.ID) layout.Doc {
	return p.print(tree.PropertyItem, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			variable := p.variable(p.Get(n, tree.RoleVariable))
			if p.Is(n, tree.PropertyAbstractItem) {
				return variable
			}
			return p.assigned(n, variable)
		})
	})
}

func (p *printer) hookList(n tree.ID) layout.Doc {
	return p.print(tree.PropertyHookList, n, func() layout.Doc {
		open, closing, hooks := p.Get(n, tree.RoleOpen), p.Get(n, tree.RoleClose), p.run(n, tree.RoleHook)
		inline := p.set.InlineAbstractPropertyHooks && len(hooks) > 0 && !p.hasInnerComment(p.Span(n)) &&
			!slices.ContainsFunc(hooks, func(hook tree.ID) bool { return !p.isPlainAbstractHook(hook) })
		parts := append(p.List(8), p.symbol(token.LeftBrace), p.trailingComments(p.Span(open)))
		switch {
		case inline:
			parts = append(parts, p.Text(oneSpace), p.Join(p.Text(oneSpace), p.each(hooks, p.hook)...),
				p.danglingComments(p.End(n), true), p.Text(oneSpace))
		case len(hooks) == 0:
			parts = append(parts, p.danglingComments(p.End(n), true))
		default:
			parts = append(parts, p.Indent(layout.HardLine, p.Join(layout.HardLine, p.each(hooks, p.hook)...)),
				p.danglingOr(p.End(n), layout.HardLine))
		}
		return p.Group(append(parts, p.symbol(token.RightBrace), p.trailingComments(p.Span(closing)))...)
	})
}

func (p *printer) isPlainAbstractHook(hook tree.ID) bool {
	return !p.Has(hook, tree.RoleAttribute) && !p.Has(hook, tree.RoleModifier) &&
		p.Is(p.Get(hook, tree.RoleBody), tree.PropertyHookAbstractBody)
}

func (p *printer) hook(n tree.ID) layout.Doc {
	return p.print(tree.PropertyHook, n, func() layout.Doc {
		parts := p.appendModifiers(p.appendAttributes(p.List(20), n), n)
		if p.Has(n, tree.RoleByRef) {
			parts = append(parts, p.symbol(token.Ampersand))
		}
		parts = append(parts, p.identifier(p.Get(n, tree.RoleName)))
		if parameters := p.Get(n, tree.RoleParameters); parameters != tree.None {
			if p.set.SpaceBeforeHookParameterListParenthesis {
				parts = append(parts, layout.Space)
			}
			parts = append(parts, p.parameterList(parameters))
		}
		body := p.Get(n, tree.RoleBody)
		if p.Is(body, tree.PropertyHookAbstractBody) {
			parts = append(parts, p.printSemicolon(p.Span(body)))
		} else {
			parts = append(parts, p.hookBody(body))
		}
		return p.Group(parts...)
	})
}

func (p *printer) hookBody(n tree.ID) layout.Doc {
	return p.print(tree.PropertyHookBody, n, func() layout.Doc {
		return p.print(tree.PropertyHookConcreteBody, n, func() layout.Doc {
			if p.Is(n, tree.Block) {
				return p.Group(layout.Space, p.block(n))
			}
			return p.Group(layout.Space, p.print(tree.PropertyHookConcreteExpressionBody, n, func() layout.Doc {
				return p.Group(p.symbol(token.DoubleArrow), layout.Space,
					p.expression(p.Get(n, tree.RoleExpression)), p.symbol(token.Semicolon))
			}))
		})
	})
}
