package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// placeComments gives the comments around operators to the operand that they belong to.
func (p *printer) placeComments() {
	n := len(p.Comments)
	p.next, p.limit, p.placed = 0, noLimit, p.placed[:0]
	p.consumed = slices.Grow(p.consumed[:0], n)[:n]
	p.placements = slices.Grow(p.placements[:0], n)[:n]
	clear(p.consumed)
	clear(p.placements)
	clear(p.placedOn)
	if n == 0 {
		return
	}
	cursor := 0
	p.placeWithin(p.Root(), &cursor)
}

// unwrap gives the expression in any parentheses.
func (p *printer) unwrap(n tree.ID) tree.ID {
	for p.Is(n, tree.Parenthesized) {
		n = p.Get(n, tree.RoleExpression)
	}
	return n
}

func (p *printer) isBinaryLike(n tree.ID) bool {
	return p.In(p.unwrap(n), tree.Binary, tree.Conditional)
}

func (p *printer) placeWithin(n tree.ID, cursor *int) {
	if *cursor == len(p.Comments) || p.Comments[*cursor].Start >= p.End(n) {
		return
	}
	transparent := !p.isBinaryLike(n)
	previous := tree.None
	enclosing := func(at uint32) tree.ID {
		if transparent && previous != tree.None && at >= p.End(previous) && p.isBinaryLike(previous) {
			return previous
		}
		return n
	}
	for _, outer := range p.Children(n) {
		if p.Is(outer, tree.Token) {
			continue
		}
		child := p.unwrap(outer)
		for ; *cursor < len(p.Comments); *cursor++ {
			at := p.Comments[*cursor].Start
			if at < p.Start(n) || at >= p.Start(child) {
				break
			}
			if at > p.Start(outer) {
				p.place(outer, *cursor)
			} else {
				p.place(enclosing(at), *cursor)
			}
		}
		p.placeWithin(child, cursor)
		if *cursor == len(p.Comments) {
			return
		}
		previous = child
	}
	for ; *cursor < len(p.Comments); *cursor++ {
		at := p.Comments[*cursor].Start
		if at < p.Start(n) || at >= p.End(n) {
			break
		}
		p.place(enclosing(at), *cursor)
	}
}

// place gives a comment that is somewhere in a node to one of its operands.
func (p *printer) place(enclosing tree.ID, comment int) {
	if p.Is(enclosing, tree.Parenthesized) {
		p.placeOn(p.unwrap(enclosing), comment, placedLeading)
		return
	}
	at := p.Comments[comment].Start
	switch p.Kind(enclosing) {
	case tree.Binary:
		p.placeAmong(comment, []tree.ID{
			p.Get(enclosing, tree.RoleLeft), p.Get(enclosing, tree.RoleOperator), p.Get(enclosing, tree.RoleRight),
		})
	case tree.Conditional:
		p.placeInConditional(enclosing, comment)
	case tree.ArrowFunction:
		body := p.unwrap(p.Get(enclosing, tree.RoleExpression))
		if at >= p.End(p.Get(enclosing, tree.RoleArrow)) && at < p.Start(body) {
			p.placeOn(body, comment, placedLeading)
		}
	default:
	}
}

func (p *printer) placeInConditional(n tree.ID, comment int) {
	condition, question := p.Get(n, tree.RoleCondition), p.Get(n, tree.RoleQuestion)
	other := p.Get(n, tree.RoleElse)
	if then := p.Get(n, tree.RoleThen); then != tree.None {
		p.placeAmong(comment, []tree.ID{condition, question, then, p.Get(n, tree.RoleColon), other})
		return
	}
	at := p.Comments[comment].Start
	if at >= p.Start(question) && at < p.Start(p.unwrap(other)) {
		p.placeOn(p.unwrap(other), comment, placedLeading)
		return
	}
	p.placeAmong(comment, []tree.ID{condition, question, other})
}

// placeAmong gives a comment to one of the operands, which operators are between: behind an operand it
// trails that, and behind an operator it leads the next one.
func (p *printer) placeAmong(comment int, parts []tree.ID) {
	at, afterOperator := p.Comments[comment].Start, true
	for i, part := range parts {
		if i%2 == 1 {
			afterOperator = at >= p.End(part)
			continue
		}
		operand := p.unwrap(part)
		if at < p.Start(operand) {
			if afterOperator {
				p.placeOn(operand, comment, placedLeading)
			}
			return
		}
		if at < p.End(operand) {
			return
		}
		if i+1 == len(parts) || at < p.Start(parts[i+1]) {
			p.placeOn(operand, comment, placedTrailing)
			return
		}
	}
}

func (p *printer) placeOn(n tree.ID, comment int, where placement) {
	at, ownLine := int(p.Comments[comment].Start), true
	for at--; at >= 0; at-- {
		if c := p.Src[at]; !layout.IsBlank(c) {
			ownLine = token.IsLineBreak(c)
			break
		}
	}
	p.placed = append(p.placed, placedComment{comment: comment, placement: where, ownLine: ownLine})
	p.placements[comment] = where
	if p.placedOn == nil {
		p.placedOn = map[ast.Span]int{}
	}
	span, added := p.Span(n), len(p.placed)
	last := p.placedOn[span]
	if last == 0 {
		p.placedOn[span] = added
		return
	}
	for p.placed[last-1].next > 0 {
		last = p.placed[last-1].next
	}
	p.placed[last-1].next = added
}
