package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// returnValue prints what a return or an arrow function gives, in parentheses when it goes over lines
// that would else read badly.
func (p *printer) returnValue(value tree.ID) layout.Doc {
	limit := p.limit
	if at := p.skip(int(p.End(value)), isASCIISpace); at != noOffset &&
		(p.Src[at] == token.CharComma || p.Src[at] == token.CharSemicolon) {
		limit = at
	}
	value = p.unwrap(value)
	if p.startsWithComment(value) {
		return p.Sequence(p.symbol(token.LeftParen), p.Indent(layout.HardLine, p.wrapped(value)), layout.HardLine,
			p.symbol(token.RightParen))
	}
	if !p.wrapsReturnValue(value) {
		return p.expression(value)
	}
	previous := p.limit
	p.limit = limit
	doc := p.wrapped(value)
	p.limit = previous
	id := p.NextID()
	return p.GroupOf(layout.Group{ID: id}, p.IfBreak(p.symbol(token.LeftParen), layout.Empty),
		p.IndentIfBreak(id, layout.SoftLine, doc), layout.SoftLine, p.IfBreak(p.symbol(token.RightParen), layout.Empty))
}

// wrapped prints an expression that gets parentheses around it.
func (p *printer) wrapped(n tree.ID) layout.Doc {
	was := p.wrappedInParens
	p.wrappedInParens = true
	doc := p.expression(n)
	p.wrappedInParens = was
	return doc
}

// startsWithComment tells whether a comment that ends the line is before a value or its leftmost operand.
func (p *printer) startsWithComment(n tree.ID) bool {
	breaks := func(c tree.Comment) bool {
		return !c.IsBlock && p.newlineAt(c.End) || p.newlineBefore(c.Start) || p.hasNewlineWithin(c.Start, c.End)
	}
	for ; n != tree.None; n = p.leftSide(n) {
		if p.hasCommentThat(p.Span(n), leadingComment, breaks) {
			return true
		}
	}
	return false
}

func (p *printer) wrapsReturnValue(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.Binary:
		left, right := p.Get(n, tree.RoleLeft), p.Get(n, tree.RoleRight)
		return (!p.isSimpleOperand(left) || !p.isExpandable(right, true)) &&
			(!p.isExpandable(left, false) || !p.isSimpleOperand(right))
	case tree.Conditional:
		then, other := p.Get(n, tree.RoleThen), p.Get(n, tree.RoleElse)
		return then == tree.None || p.isExpandable(then, false) || p.isExpandable(other, false) ||
			p.Is(p.unwrap(then), tree.Conditional) || p.Is(p.unwrap(other), tree.Conditional)
	default:
		return false
	}
}

// isSimpleOperand tells whether an expression, or both sides of it, are simple and on one line.
func (p *printer) isSimpleOperand(n tree.ID) bool {
	if p.Is(n, tree.Binary) {
		return p.staysOnLine(p.Get(n, tree.RoleLeft)) && p.staysOnLine(p.Get(n, tree.RoleRight))
	}
	return p.staysOnLine(n)
}

func (p *printer) staysOnLine(n tree.ID) bool { return p.isSimple(n) || p.isSimpleOnOneLine(n) }
