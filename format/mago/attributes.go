package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// attributeLists prints the attributes of a node, sorted and each on its own as the settings have it.
func (p *printer) attributeLists(of tree.ID) layout.Doc {
	lists := p.run(of, tree.RoleAttribute)
	if len(lists) == 0 {
		return layout.Empty
	}
	if p.set.SeparateAttributes {
		return p.separateAttributes(lists)
	}
	lists = p.sorted(lists, func(list tree.ID) string {
		return p.attributeName(p.Get(list, tree.RoleItem))
	})
	return p.Group(p.Join(layout.HardLine, p.each(lists, p.attributeList)...))
}

func (p *printer) attributeName(attribute tree.ID) string {
	return p.source(p.Get(attribute, tree.RoleName))
}

func (p *printer) separateAttributes(lists []tree.ID) layout.Doc {
	var attributes []tree.ID
	for _, list := range lists {
		attributes = slices.AppendSeq(attributes, p.All(list, tree.RoleItem))
	}
	attributes = p.sorted(attributes, p.attributeName)
	return p.Group(p.Join(layout.HardLine, p.each(attributes, func(attribute tree.ID) layout.Doc {
		return p.Group(p.symbol(token.Attribute), p.attribute(attribute), p.symbol(token.RightBracket))
	})...))
}

// sorted gives nodes in the order that the settings have for attributes.
func (p *printer) sorted(nodes []tree.ID, key func(tree.ID) string) []tree.ID {
	order := p.set.AttributesOrder
	if order == SortPreserve || len(nodes) < 2 {
		return nodes
	}
	nodes = slices.Clone(nodes)
	slices.SortStableFunc(nodes, func(a, b tree.ID) int { return order.compare(key(a), key(b)) })
	return nodes
}

// appendAttributeLines adds each list of attributes of a node as it is, on a line of its own.
func (p *printer) appendAttributeLines(parts []layout.Doc, of tree.ID) []layout.Doc {
	for _, list := range p.run(of, tree.RoleAttribute) {
		parts = append(parts, p.attributeList(list), layout.HardLine)
	}
	return parts
}

// appendAttributes adds the attributes of a node with a line end behind them.
func (p *printer) appendAttributes(parts []layout.Doc, of tree.ID) []layout.Doc {
	if attributes := p.attributeLists(of); attributes != layout.Empty {
		return append(parts, attributes, layout.HardLine)
	}
	return parts
}

func (p *printer) attribute(n tree.ID) layout.Doc {
	return p.print(tree.Attribute, n, func() layout.Doc { return p.callLike(n) })
}

func (p *printer) attributeList(n tree.ID) layout.Doc {
	return p.print(tree.AttributeList, n, func() layout.Doc {
		attributes := p.nodes(n, tree.RoleItem)
		open := p.Get(n, tree.RoleOpen)
		mode := layout.Auto
		if p.set.PreserveBreakingAttributeList && p.hasNewlineWithin(p.End(open), p.Start(attributes[0])) {
			mode = layout.Preserve
		}
		attributes = p.sorted(attributes, p.attributeName)
		parts := append(p.List(7), p.symbol(token.Attribute), p.trailingComments(p.Span(open)))
		if mode == layout.Auto && len(attributes) == 1 {
			parts = append(parts, p.attribute(attributes[0]))
		} else {
			parts = append(parts, p.Indent(layout.SoftLine, p.Join(layout.CommaLine, p.each(attributes,
				func(attribute tree.ID) layout.Doc { return p.Group(p.attribute(attribute)) })...)))
			if p.set.TrailingComma {
				parts = append(parts, p.IfBreak(p.symbol(token.Comma), layout.Empty))
			}
			parts = append(parts, layout.SoftLine)
		}
		parts = append(parts, p.leadingComments(p.Span(p.Get(n, tree.RoleClose)), false), p.symbol(token.RightBracket))
		return p.GroupOf(layout.Group{Mode: mode}, parts...)
	})
}
