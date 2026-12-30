package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// modifierOrder has the modifiers in the order that they are printed in, one of each line.
var modifierOrder = [...][]token.Kind{
	{token.Final},
	{token.Abstract},
	{token.Public, token.Protected, token.Private},
	{token.PrivateSet, token.ProtectedSet, token.PublicSet},
	{token.Static},
	{token.Readonly},
}

func (p *printer) modifiers(modifiers []tree.ID) []layout.Doc {
	if len(modifiers) == 0 {
		return nil
	}
	docs := p.List(2 * len(modifierOrder))
	for _, kinds := range modifierOrder {
		at := slices.IndexFunc(modifiers, func(m tree.ID) bool { return slices.Contains(kinds, p.Token(m)) })
		if at < 0 {
			continue
		}
		if len(docs) > 0 {
			docs = append(docs, p.Text(oneSpace))
		}
		docs = append(docs, p.modifier(modifiers[at]))
	}
	return docs
}

func (p *printer) modifier(n tree.ID) layout.Doc {
	return p.print(tree.Modifier, n, func() layout.Doc { return p.keyword(n) })
}

// appendModifiers adds the modifiers of a node with a space behind them.
func (p *printer) appendModifiers(parts []layout.Doc, of tree.ID) []layout.Doc {
	if modifiers := p.modifiers(p.run(of, tree.RoleModifier)); len(modifiers) > 0 {
		return append(append(parts, modifiers...), layout.Space)
	}
	return parts
}

func (p *printer) extends(n tree.ID) layout.Doc { return p.inheritance(tree.Extends, n) }

func (p *printer) implements(n tree.ID) layout.Doc { return p.inheritance(tree.Implements, n) }

func (p *printer) inheritance(kind tree.Kind, n tree.ID) layout.Doc {
	return p.print(kind, n, func() layout.Doc {
		return p.Group(p.keyword(p.Get(n, tree.RoleKeyword)), p.Indent(layout.Line),
			p.Indent(p.Join(layout.CommaLine, p.each(p.nodes(n, tree.RoleType), p.identifier)...)))
	})
}

// classSignature prints a class-like from its modifiers up to its body.
func (p *printer) classSignature(n, keyword tree.ID) []layout.Doc {
	parts := append(p.appendModifiers(p.List(24), n), p.keyword(keyword))
	if name := p.Get(n, tree.RoleName); name != tree.None {
		parts = append(parts, layout.Space, p.identifier(name))
	}
	if arguments := p.Get(n, tree.RoleArguments); arguments != tree.None {
		parts = append(parts, p.argumentList(arguments, false))
	}
	if backing := p.Get(n, tree.RoleHint); backing != tree.None {
		parts = append(parts, p.print(tree.EnumBackingTypeHint, backing, func() layout.Doc {
			return p.hintAfterColon(backing)
		}))
	}
	if extends := p.Get(n, tree.RoleExtends); extends != tree.None {
		parts = append(parts, layout.Space, p.extends(extends))
	}
	if implements := p.Get(n, tree.RoleImplements); implements != tree.None {
		parts = append(parts, layout.Space, p.implements(implements))
	}
	return parts
}

func (p *printer) classBody(n tree.ID, anonymousSignature layout.GroupID) layout.Doc {
	return p.classLikeBody(p.Get(n, tree.RoleOpen), p.run(n, tree.RoleMember), p.Get(n, tree.RoleClose), anonymousSignature)
}

func (p *printer) printClassLike(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		keyword := p.Get(n, tree.RoleKeyword)
		if p.Is(n, tree.Class) {
			attributes := p.attributeLists(n)
			class := p.Group(p.Group(p.classSignature(n, keyword)...), p.classBody(n, 0))
			if attributes == layout.Empty {
				return class
			}
			return p.Sequence(attributes, layout.HardLine, class)
		}
		attributes := p.Group(p.appendAttributeLines(nil, n)...)
		return p.Group(attributes, p.Group(p.classSignature(n, keyword)...), p.classBody(n, 0))
	})
}

func (p *printer) anonymousClass(n tree.ID) layout.Doc {
	return p.print(tree.AnonymousClass, n, func() layout.Doc {
		newKeyword, class := p.Get(n, tree.RoleKeyword), p.Get(n, tree.RoleOtherKeyword)
		start := class
		if first := p.Get(n, tree.RoleModifier); first != tree.None {
			start = first
		}
		printedNew := p.keyword(newKeyword)
		inline := p.blocksBetween(p.End(newKeyword), p.Start(start))
		group := p.NextID()
		signature := p.GroupOf(layout.Group{ID: group}, p.classSignature(n, class)...)
		body := p.classBody(n, group)
		if attributes := p.attributeLists(n); attributes != layout.Empty {
			return p.Group(printedNew, p.Indent(layout.HardLine, attributes, layout.HardLine, signature, body))
		}
		return p.Group(printedNew, layout.Space, inline, signature, body)
	})
}

// classLikeBody prints members between braces. The class is anonymous when it has a group for its
// signature.
func (p *printer) classLikeBody(open tree.ID, members []tree.ID, closing tree.ID, anonymousSignature layout.GroupID) layout.Doc {
	inlineEmpty := p.set.InlineEmptyClasslikeBraces
	if anonymousSignature != 0 {
		inlineEmpty = p.set.InlineEmptyAnonymousClassBraces
	}
	inline := inlineEmpty && p.isBlockEmpty(open, closing)
	parts := append(p.List(9), p.symbol(token.LeftBrace), p.trailingComments(p.Span(open)))
	if len(members) > 0 {
		parts = append(parts, p.members(open, members, closing))
	}
	if comments := p.danglingComments(p.End(closing), true); comments != layout.Empty {
		if len(members) > 0 && p.set.EmptyLineBeforeDanglingComments {
			parts = append(parts, layout.SoftLine)
		}
		parts = append(parts, comments)
	} else if len(members) > 0 || !inline {
		parts = append(parts, layout.HardLine)
	}
	if len(members) > 0 && p.set.EmptyLineBeforeClassLikeClose {
		parts = append(parts, layout.HardLine)
	}
	parts = append(parts, p.symbol(token.RightBrace), p.trailingComments(p.Span(closing)))
	return p.Group(p.classBraceSpacing(inline, anonymousSignature), p.Group(parts...))
}

func (p *printer) classBraceSpacing(inline bool, anonymousSignature layout.GroupID) layout.Doc {
	style := p.set.ClasslikeBraceStyle
	if anonymousSignature != 0 {
		style = p.set.ClosureBraceStyle
	}
	if inline || style == BraceSameLine {
		return layout.Space
	}
	nextLine := p.Sequence(layout.HardLine, layout.BreakParent)
	if style == BraceNextLine && anonymousSignature != 0 {
		return p.IfBreakOf(anonymousSignature, layout.Space, nextLine)
	}
	return nextLine
}
