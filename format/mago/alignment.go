package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// The columns of a table of assignments, after the start of a row.
const (
	columnAfterHint      = 1
	columnBeforeOperator = 2
)

// alignment is a table that a node adds a row to. The zero value is none.
type alignment struct {
	table    layout.GroupID
	adjacent bool
	started  bool
}

func (a alignment) exists() bool { return a.table != 0 }

// alignmentRow starts a row, unless that is done.
func (p *printer) alignmentRow(a alignment) layout.Doc {
	if a.started {
		return layout.Empty
	}
	return p.alignmentCell(a, 0)
}

// alignmentAnchor is a point that only has to be on the line of its row.
func (p *printer) alignmentAnchor(a alignment) layout.Doc {
	return p.alignmentCell(a, layout.AnchorIndex)
}

func (p *printer) alignmentCell(a alignment, index uint8) layout.Doc {
	return p.Column(layout.Column{Table: a.table, Index: index, Adjacent: a.adjacent})
}

func (p *printer) takeAlignment() alignment {
	taken := p.alignment
	p.alignment = alignment{}
	return taken
}

// continueRow lets the next assignment go on with a row that is started.
func (p *printer) continueRow(a alignment) {
	a.started = a.exists()
	p.alignment = a
}

// firstCommentFrom gives the index of the first comment that starts at an offset or after it.
func (p *printer) firstCommentFrom(start uint32) int {
	i, _ := slices.BinarySearchFunc(p.Comments, start, func(c tree.Comment, start uint32) int {
		if c.Start < start {
			return -1
		}
		return 1
	})
	return i
}

func (p *printer) hasCommentBetween(previous, next tree.ID) bool {
	i := p.firstCommentFrom(p.End(previous))
	return i < len(p.Comments) && p.Comments[i].End <= p.Start(next)
}

// isAlignableMember tells whether a member can be a row of a table.
func (p *printer) isAlignableMember(member tree.ID) bool {
	switch p.Kind(member) {
	case tree.PlainProperty:
		for item := range p.All(member, tree.RoleItem) {
			if p.Is(item, tree.PropertyConcreteItem) {
				return true
			}
		}
		return false
	case tree.ClassLikeConstant:
		return true
	case tree.EnumCase:
		return p.Is(p.Get(member, tree.RoleItem), tree.EnumCaseBackedItem)
	default:
		return false
	}
}

// alignsWith tells whether two members go in one table: those with the same modifiers, and either both
// with a type or both without.
func (p *printer) alignsWith(previous, member tree.ID) bool {
	return p.Kind(previous) == p.Kind(member) &&
		p.Has(previous, tree.RoleHint) == p.Has(member, tree.RoleHint) &&
		p.modifierSet(previous) == p.modifierSet(member)
}

var allModifiers = [...]token.Kind{
	token.Public, token.Protected, token.Private, token.Static, token.Final, token.Abstract, token.Readonly,
	token.PublicSet, token.ProtectedSet, token.PrivateSet,
}

// modifierSet has a bit for each modifier of a member.
func (p *printer) modifierSet(member tree.ID) uint16 {
	set := uint16(0)
	for _, m := range p.run(member, tree.RoleModifier) {
		set |= 1 << slices.Index(allModifiers[:], p.Token(m))
	}
	return set
}
