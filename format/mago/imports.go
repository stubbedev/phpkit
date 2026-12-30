package mago

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// imported is a name that a use statement imports, or all of them when groups are kept.
type imported struct {
	use, useType, alias tree.ID
	name                string
}

func (p *printer) appendUses(parts []layout.Doc, uses []tree.ID, after gap) []layout.Doc {
	if len(uses) == 0 {
		return parts
	}
	parts = p.appendImports(parts, uses)
	switch after {
	case spaceGap:
		parts = append(parts, layout.Space)
	case lineGap:
		parts = append(parts, layout.HardLine)
		if p.set.EmptyLineAfterUse {
			parts = append(parts, layout.HardLine)
		}
	}
	return parts
}

func (p *printer) appendImports(parts []layout.Doc, uses []tree.ID) []layout.Doc {
	names := make([]imported, 0, len(uses))
	for _, use := range uses {
		names = p.appendNames(names, use)
	}
	if order := p.set.SortUses.SortOrder; order != SortPreserve {
		slices.SortStableFunc(names, func(a, b imported) int {
			return cmp.Or(cmp.Compare(p.useTypeOrder(a.useType), p.useTypeOrder(b.useType)), order.compare(a.name, b.name))
		})
	}
	last := uses[len(uses)-1]
	for i, name := range names {
		isLast := i == len(names)-1
		terminator := func() layout.Doc {
			switch {
			case isLast && p.closesTag(last):
				return p.terminator(p.lastTerminator(last))
			case p.closesTag(name.use):
				return p.symbol(token.Semicolon)
			default:
				return p.terminator(p.lastTerminator(name.use))
			}
		}
		if p.set.ExpandUseGroups {
			parts = append(parts, p.importedName(name, terminator))
		} else {
			parts = append(parts, p.use(name.use, terminator))
		}
		if isLast {
			break
		}
		parts = append(parts, layout.HardLine)
		if p.set.SeparateUseTypes && p.useTypeOrder(name.useType) != p.useTypeOrder(names[i+1].useType) {
			parts = append(parts, layout.HardLine)
		}
	}
	return parts
}

// appendNames appends the names that a statement imports, or the first of them when groups are kept.
func (p *printer) appendNames(names []imported, use tree.ID) []imported {
	items := p.Get(use, tree.RoleItem)
	useType, prefix := p.Get(items, tree.RoleType), token.TextNone
	if namespace := p.Get(items, tree.RoleNamespace); namespace != tree.None {
		prefix = p.source(namespace) + token.TextNamespaceSeparator
	}
	for item := range p.All(items, tree.RoleItem) {
		of := useType
		if p.Is(item, tree.MaybeTypedUseItem) {
			of, item = p.Get(item, tree.RoleType), p.Get(item, tree.RoleItem)
		}
		names = append(names, imported{
			use: use, useType: of, alias: p.Get(item, tree.RoleAlias), name: prefix + p.useItemName(item),
		})
		if !p.set.ExpandUseGroups {
			break
		}
	}
	return names
}

func (p *printer) useItemName(item tree.ID) string { return p.source(p.Get(item, tree.RoleName)) }

// useTypeOrder puts classes first, then functions, then constants.
func (p *printer) useTypeOrder(useType tree.ID) int {
	switch {
	case useType == tree.None:
		return 0
	case p.Token(useType) == token.Function:
		return 1
	default:
		return 2
	}
}

func (o SortOrder) compare(a, b string) int {
	switch o {
	case SortAlphanumericAscending:
		return token.CompareFoldASCII(a, b)
	case SortAlphanumericDescending:
		return token.CompareFoldASCII(b, a)
	case SortLengthAscending:
		return cmp.Or(cmp.Compare(len(a), len(b)), token.CompareFoldASCII(a, b))
	case SortLengthDescending:
		return cmp.Or(cmp.Compare(len(b), len(a)), token.CompareFoldASCII(a, b))
	default:
		return 0
	}
}

func (p *printer) importedName(name imported, terminator func() layout.Doc) layout.Doc {
	parts := append(p.List(9), p.keyword(p.Get(name.use, tree.RoleKeyword)), layout.Space)
	if name.useType != tree.None {
		parts = append(parts, p.useType(name.useType), layout.Space)
	}
	parts = append(parts, p.Text(name.name))
	if name.alias != tree.None {
		parts = append(parts, layout.Space, p.symbol(token.As), layout.Space,
			p.Text(p.source(p.Get(name.alias, tree.RoleName))))
	}
	return p.Group(append(parts, terminator())...)
}

func (p *printer) use(n tree.ID, terminator func() layout.Doc) layout.Doc {
	return p.print(tree.Use, n, func() layout.Doc {
		return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.useItems(p.Get(n, tree.RoleItem)), terminator())
	})
}

func (p *printer) useItems(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		contents := p.List(7)
		if useType := p.Get(n, tree.RoleType); useType != tree.None {
			contents = append(contents, p.useType(useType), layout.Space)
		}
		if p.In(n, tree.UseItemSequence, tree.TypedUseItemSequence) {
			contents = append(contents, p.Indent(p.sortedUseItems(n)))
			if p.Is(n, tree.TypedUseItemSequence) {
				contents = append(contents, layout.SoftLine)
			}
			return p.Group(contents...)
		}
		contents = append(contents, p.identifier(p.Get(n, tree.RoleNamespace)), p.Text(token.TextNamespaceSeparator),
			p.symbol(token.LeftBrace), p.Indent(layout.SoftLine, p.sortedUseItems(n)))
		if comments := p.danglingComments(p.End(n), true); comments != layout.Empty {
			contents = append(contents, comments)
		} else {
			contents = append(contents, layout.SoftLine)
		}
		return p.Group(append(contents, p.symbol(token.RightBrace))...)
	})
}

func (p *printer) sortedUseItems(n tree.ID) layout.Doc {
	items := p.nodes(n, tree.RoleItem)
	if p.set.SortUses.SortOrder != SortPreserve {
		slices.SortStableFunc(items, p.compareUseItems)
	}
	return p.Join(layout.CommaLine, p.each(items, p.useItem)...)
}

func (p *printer) compareUseItems(a, b tree.ID) int {
	if p.Is(a, tree.MaybeTypedUseItem) {
		order := cmp.Compare(p.useTypeOrder(p.Get(a, tree.RoleType)), p.useTypeOrder(p.Get(b, tree.RoleType)))
		a, b = p.Get(a, tree.RoleItem), p.Get(b, tree.RoleItem)
		if order != 0 {
			return order
		}
	}
	return token.CompareFoldASCII(p.useItemName(a), p.useItemName(b))
}

func (p *printer) useItem(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		if p.Is(n, tree.MaybeTypedUseItem) {
			item := p.Get(n, tree.RoleItem)
			useType := p.Get(n, tree.RoleType)
			if useType == tree.None {
				return p.useItem(item)
			}
			return p.Group(p.useType(useType), layout.Space, p.useItem(item))
		}
		name := p.identifier(p.Get(n, tree.RoleName))
		if alias := p.Get(n, tree.RoleAlias); alias != tree.None {
			return p.Group(name, layout.Space, p.useAlias(alias))
		}
		return p.Group(name)
	})
}

func (p *printer) useAlias(n tree.ID) layout.Doc {
	return p.print(tree.UseItemAlias, n, func() layout.Doc {
		return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), layout.Space, p.identifier(p.Get(n, tree.RoleName)))
	})
}

func (p *printer) useType(n tree.ID) layout.Doc {
	return p.print(tree.UseType, n, func() layout.Doc { return p.keyword(n) })
}
