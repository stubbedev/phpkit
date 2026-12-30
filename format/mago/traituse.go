package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) traitUse(n tree.ID) layout.Doc {
	return p.print(tree.TraitUse, n, func() layout.Doc {
		keyword, specification := p.Get(n, tree.RoleKeyword), p.Get(n, tree.RoleSpecification)
		abstract := p.Is(specification, tree.TraitUseAbstractSpecification)
		if abstract && p.set.SeparateTraitUse && p.Count(n, tree.RoleTrait) > 1 {
			// mago returns here without leaving the node, which what is around it then sees.
			p.enter(tree.TraitUse, n)
			return p.Join(layout.HardLine, p.each(p.nodes(n, tree.RoleTrait), func(trait tree.ID) layout.Doc {
				return p.Sequence(p.keyword(keyword), layout.Space, p.identifier(trait), p.symbol(token.Semicolon))
			})...)
		}
		parts := append(p.List(4), p.keyword(keyword), layout.Space, p.traitNames(n))
		if abstract {
			parts = append(parts, p.terminator(p.Get(specification, tree.RoleTerminator)))
		} else {
			parts = append(parts, p.traitUseSpecification(specification))
		}
		return p.Group(parts...)
	})
}

func (p *printer) traitNames(n tree.ID) layout.Doc {
	return p.Join(p.Text(commaSpace), p.each(p.nodes(n, tree.RoleTrait), p.identifier)...)
}

func (p *printer) traitUseSpecification(n tree.ID) layout.Doc {
	return p.print(tree.TraitUseSpecification, n, func() layout.Doc {
		return p.Sequence(layout.Space, p.print(tree.TraitUseConcreteSpecification, n, func() layout.Doc {
			return p.printBlockOfNodes(p.Get(n, tree.RoleOpen), p.run(n, tree.RoleAdaptation), p.Get(n, tree.RoleClose), false, p.traitUseAdaptation)
		}))
	})
}

// traitUseAdaptation prints one of the rules between the braces of a trait use.
func (p *printer) traitUseAdaptation(n tree.ID) layout.Doc {
	return p.print(tree.TraitUseAdaptation, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			parts := append(p.List(9), p.traitMethod(p.Get(n, tree.RoleReference)), layout.Space)
			if p.Is(n, tree.TraitUsePrecedenceAdaptation) {
				parts = append(parts, p.keyword(p.Get(n, tree.RoleOtherKeyword)), layout.Space, p.traitNames(n))
			} else {
				parts = append(parts, p.keyword(p.Get(n, tree.RoleAs)))
				if modifier := p.Get(n, tree.RoleModifier); modifier != tree.None {
					parts = append(parts, layout.Space, p.modifier(modifier))
				}
				if alias := p.Get(n, tree.RoleAlias); alias != tree.None {
					parts = append(parts, layout.Space, p.identifier(alias))
				}
			}
			return p.Group(append(parts, p.terminator(p.Get(n, tree.RoleTerminator)))...)
		})
	})
}

func (p *printer) traitMethod(n tree.ID) layout.Doc {
	return p.print(tree.TraitUseMethodReference, n, func() layout.Doc {
		if !p.Is(n, tree.TraitUseAbsoluteMethodReference) {
			return p.identifier(n)
		}
		return p.print(tree.TraitUseAbsoluteMethodReference, n, func() layout.Doc {
			return p.Group(p.identifier(p.Get(n, tree.RoleTrait)), p.symbol(token.DoubleColon),
				p.identifier(p.Get(n, tree.RoleName)))
		})
	})
}
