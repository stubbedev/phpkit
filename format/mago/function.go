package mago

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const arrowWithSpaces = " => "

// breaking is what is known about the parameters of a function before they are printed.
type breaking uint8

const (
	mayBreak breaking = iota
	neverBreaks
	alwaysBreaks
)

// functionStyle has the settings for a kind of function.
type functionStyle struct {
	brace                 BraceStyle
	inlineEmpty           bool
	spaceBeforeParameters bool
}

func (p *printer) functionStyle(n tree.ID) functionStyle {
	switch p.Kind(n) {
	case tree.Function:
		return functionStyle{brace: p.set.FunctionBraceStyle, inlineEmpty: p.set.InlineEmptyFunctionBraces}
	case tree.Closure:
		return functionStyle{
			brace: p.set.ClosureBraceStyle, inlineEmpty: p.set.InlineEmptyClosureBraces,
			spaceBeforeParameters: p.set.SpaceBeforeClosureParameterListParenthesis,
		}
	default:
		style := functionStyle{brace: p.set.MethodBraceStyle, inlineEmpty: p.set.InlineEmptyMethodBraces}
		if token.EqualFoldASCII(p.source(p.Get(n, tree.RoleName)), token.TextConstructor) {
			style.inlineEmpty = p.set.InlineEmptyConstructorBraces
		}
		return style
	}
}

// functionLike prints a function, a method or a closure.
func (p *printer) functionLike(n tree.ID) layout.Doc {
	return p.print(p.Kind(n), n, func() layout.Doc {
		list, body := p.Get(n, tree.RoleParameters), p.Get(n, tree.RoleBody)
		attributes := p.functionAttributes(n)
		leading := p.leadingComments(p.Span(p.functionStart(n)), false)
		breaks := p.parametersBreak(list)
		style := p.functionStyle(n)
		signature, group := p.functionSignature(n, style.spaceBeforeParameters)
		hugged := p.parameters.huggedList
		p.parameters.huggedList = 0
		if !p.Is(body, tree.Block) {
			return p.Group(attributes, leading, signature, p.printSemicolon(p.Span(body)))
		}
		dangling := layout.Empty
		if breaks != neverBreaks {
			dangling = p.trailingBetween(p.signatureEnd(n), p.Start(p.Get(body, tree.RoleOpen)))
		}
		if hugged != 0 {
			group, breaks = hugged, mayBreak
		}
		spacing := p.functionBraceSpacing(body, style, group, breaks)
		return p.Group(attributes, leading, signature, p.Group(spacing, dangling, p.block(body)))
	})
}

func (p *printer) functionAttributes(n tree.ID) layout.Doc {
	lists := p.run(n, tree.RoleAttribute)
	if len(lists) == 0 {
		return layout.Empty
	}
	breaks := p.Has(n, tree.RoleStatic) || p.Has(n, tree.RoleUseClause)
	parts := p.List(3 * len(lists))
	for _, list := range lists {
		parts = append(parts, p.attributeList(list), layout.HardLine)
		if breaks {
			parts = append(parts, layout.BreakParent)
		}
	}
	return p.Group(parts...)
}

// functionStart gives the first word of a function after its attributes.
func (p *printer) functionStart(n tree.ID) tree.ID {
	for _, role := range [...]tree.Role{tree.RoleModifier, tree.RoleStatic} {
		if first := p.Get(n, role); first != tree.None {
			return first
		}
	}
	return p.Get(n, tree.RoleKeyword)
}

func (p *printer) signatureEnd(n tree.ID) uint32 {
	for _, role := range [...]tree.Role{tree.RoleReturnHint, tree.RoleUseClause} {
		if last := p.Get(n, role); last != tree.None {
			return p.End(last)
		}
	}
	return p.End(p.Get(n, tree.RoleParameters))
}

// functionSignature prints all before the body, and gives the name of the group of the parameters.
func (p *printer) functionSignature(n tree.ID, spaceBeforeParameters bool) (layout.Doc, layout.GroupID) {
	name := p.Get(n, tree.RoleName)
	parts := p.appendModifiers(p.List(20), n)
	if static := p.Get(n, tree.RoleStatic); static != tree.None {
		parts = append(parts, p.keyword(static), layout.Space)
	}
	parts = append(parts, p.keyword(p.Get(n, tree.RoleKeyword)))
	if spaceBeforeParameters || name != tree.None {
		parts = append(parts, layout.Space)
	}
	if p.Has(n, tree.RoleByRef) {
		parts = append(parts, p.symbol(token.Ampersand))
	}
	if name != tree.None {
		parts = append(parts, p.identifier(name))
	}
	group := p.NextID()
	parts = append(parts, p.GroupOf(layout.Group{ID: group}, p.parameterList(p.Get(n, tree.RoleParameters))))
	if uses := p.Get(n, tree.RoleUseClause); uses != tree.None {
		parts = append(parts, layout.Space, p.useClause(uses))
	}
	if returns := p.Get(n, tree.RoleReturnHint); returns != tree.None {
		parts = append(parts, p.returnHint(returns))
	}
	return p.Group(parts...), group
}

func (p *printer) functionBraceSpacing(body tree.ID, style functionStyle, signature layout.GroupID, breaks breaking) layout.Doc {
	if style.brace == BraceSameLine ||
		style.inlineEmpty && p.isBlockEmpty(p.Get(body, tree.RoleOpen), p.Get(body, tree.RoleClose)) {
		return layout.Space
	}
	if style.brace == BraceAlwaysNextLine || breaks == neverBreaks {
		return layout.HardLine
	}
	return p.IfBreakOf(signature, layout.Space, layout.HardLine)
}

// printSemicolon prints the end of a member that has no body.
func (p *printer) printSemicolon(span ast.Span) layout.Doc {
	doc := p.surround(layout.Empty, p.symbol(token.Semicolon), p.commentsBeforeTerminator(span.Start))
	return p.surround(layout.Empty, doc, p.trailingComments(span))
}

func (p *printer) useClause(n tree.ID) layout.Doc {
	return p.print(tree.ClosureUseClause, n, func() layout.Doc {
		parts := append(p.List(6), p.keyword(p.Get(n, tree.RoleKeyword)))
		if p.set.SpaceBeforeClosureUseClauseParenthesis {
			parts = append(parts, layout.Space)
		}
		variables := p.Join(layout.CommaLine, p.each(p.nodes(n, tree.RoleVariable), p.useClauseVariable)...)
		parts = append(parts, p.symbol(token.LeftParen),
			p.Indent(layout.SoftLine, variables, p.trailingCommaIfBroken()),
			p.danglingOr(p.End(p.Get(n, tree.RoleClose)), layout.SoftLine), p.symbol(token.RightParen))
		return p.Group(parts...)
	})
}

// danglingOr prints the comments up to an offset with an indent, or another document if there are none.
func (p *printer) danglingOr(end uint32, other layout.Doc) layout.Doc {
	if comments := p.danglingComments(end, true); comments != layout.Empty {
		return comments
	}
	return other
}

func (p *printer) useClauseVariable(n tree.ID) layout.Doc {
	return p.print(tree.ClosureUseClauseVariable, n, func() layout.Doc {
		variable := p.variable(p.Get(n, tree.RoleVariable))
		if p.Has(n, tree.RoleByRef) {
			return p.Group(p.symbol(token.Ampersand), variable)
		}
		return variable
	})
}

func (p *printer) arrowFunction(n tree.ID) layout.Doc {
	return p.print(tree.ArrowFunction, n, func() layout.Doc {
		parts := p.List(10)
		if attributes := p.attributeLists(n); attributes != layout.Empty {
			parts = append(parts, attributes, layout.Line)
		}
		if static := p.Get(n, tree.RoleStatic); static != tree.None {
			parts = append(parts, p.keyword(static), layout.Space)
		}
		parts = append(parts, p.keyword(p.Get(n, tree.RoleKeyword)))
		if p.set.SpaceBeforeArrowFunctionParameterListParenthesis {
			parts = append(parts, layout.Space)
		}
		if p.Has(n, tree.RoleByRef) {
			parts = append(parts, p.symbol(token.Ampersand))
		}
		parts = append(parts, p.parameterList(p.Get(n, tree.RoleParameters)))
		if returns := p.Get(n, tree.RoleReturnHint); returns != tree.None {
			parts = append(parts, p.returnHint(returns))
		}
		parts = append(parts, p.Text(arrowWithSpaces), p.returnValue(p.Get(n, tree.RoleExpression)))
		return p.Group(parts...)
	})
}
