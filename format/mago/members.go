package mago

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// memberPrinter prints the members of a class.
type memberPrinter struct {
	*printer
	open, closing tree.ID
	// members are in the order in which they are printed.
	members []tree.ID
	// comments has the first comment of each member when they are sorted.
	comments []int
	docs     []layout.Doc
	at       int
	previous tree.ID
	// separated tells that the next member needs no empty line before it.
	separated bool
	row       alignment
	// aligned is the last member in the table of the row.
	aligned tree.ID
}

func (p *printer) members(open tree.ID, members []tree.ID, closing tree.ID) layout.Doc {
	m := memberPrinter{
		printer: p, open: open, closing: closing, members: members, separated: true,
		docs: append(p.List(4*len(members)+2), layout.HardLine),
	}
	if p.set.EmptyLineAfterClassLikeOpen {
		m.docs = append(m.docs, layout.HardLine)
	}
	if p.set.SortClassMethods {
		m.sort()
	}
	for m.at < len(m.members) {
		m.printNext()
	}
	if m.comments != nil {
		p.skipCommentsUntil(p.End(members[len(members)-1]))
	}
	return p.Indent(m.docs...)
}

func (m *memberPrinter) printNext() {
	member := m.members[m.at]
	if m.comments != nil {
		m.next = m.comments[m.at]
	}
	if region, ignored := m.region(member); ignored {
		for m.at < len(m.members) && m.End(m.members[m.at]) <= region.End {
			m.at++
		}
		m.keep(region)
		m.separated = true
		return
	}
	if start, ignored := m.takeIgnoreNext(m.Start(member)); ignored {
		m.at++
		m.keep(ast.Span{Start: start, End: m.End(member)})
		return
	}
	if !m.separated && m.set.SeparateClassLikeMembers && m.previous != tree.None &&
		m.memberKind(m.previous) != m.memberKind(member) {
		m.docs = append(m.docs, layout.HardLine)
	}
	m.align(member)
	m.docs = append(m.docs, m.member(member))
	m.alignment = alignment{}
	m.at++
	m.previous = member
	m.endLine(m.endsWithEmptyLine(member) || m.isNextLineEmpty(member))
}

// endLine ends the line of what is printed, when more follows.
func (m *memberPrinter) endLine(emptyLineAfter bool) {
	if m.at == len(m.members) {
		return
	}
	m.docs = append(m.docs, layout.HardLine)
	if emptyLineAfter {
		m.docs = append(m.docs, layout.HardLine)
	}
	m.separated = emptyLineAfter
}

// keep prints a part of the source as it is.
func (m *memberPrinter) keep(span ast.Span) {
	if !m.separated {
		m.docs = append(m.docs, layout.HardLine)
	}
	m.docs = append(m.docs, m.preserved(span.Start, span.End))
	m.previous = tree.None
	m.endLine(m.isLineEmptyAfter(span.End))
}

// region gives the part around a member that comments keep as it is, unless that crosses a brace or
// another member.
func (m *memberPrinter) region(member tree.ID) (ast.Span, bool) {
	region, ignored := m.ignoredAt(m.Start(member))
	if !ignored || region.Start < m.End(m.open) || region.End > m.Start(m.closing) || m.End(member) > region.End {
		return ast.Span{}, false
	}
	return region, !slices.ContainsFunc(m.members, func(other tree.ID) bool {
		start, end := m.Start(other), m.End(other)
		return start < region.Start && region.Start < end || start < region.End && region.End < end
	})
}

// align lets a member add a row to the table of the one before it, or to a new one.
func (m *memberPrinter) align(member tree.ID) {
	if !m.set.AlignAssignmentLike || !m.isAlignableMember(member) {
		m.row = alignment{}
		return
	}
	if !m.row.exists() || m.separated || m.Has(member, tree.RoleAttribute) ||
		!m.alignsWith(m.aligned, member) || m.hasCommentBetween(m.aligned, member) {
		m.row = alignment{table: m.NextID()}
	}
	m.alignment, m.aligned = m.row, member
}

// memberKind is the kind of a member, which is the same for all properties.
func (p *printer) memberKind(member tree.ID) tree.Kind {
	if p.Is(member, tree.HookedProperty) {
		return tree.PlainProperty
	}
	return p.Kind(member)
}

func (p *printer) endsWithEmptyLine(member tree.ID) bool {
	switch p.memberKind(member) {
	case tree.TraitUse:
		return p.set.EmptyLineAfterTraitUse
	case tree.ClassLikeConstant:
		return p.set.EmptyLineAfterClassLikeConstant
	case tree.EnumCase:
		return p.set.EmptyLineAfterEnumCase
	case tree.Method:
		return p.set.EmptyLineAfterMethod
	default:
		return p.set.EmptyLineAfterProperty
	}
}

func (p *printer) member(n tree.ID) layout.Doc {
	return p.print(tree.ClassLikeMember, n, func() layout.Doc {
		switch p.Kind(n) {
		case tree.TraitUse:
			return p.traitUse(n)
		case tree.ClassLikeConstant:
			return p.classConstant(n)
		case tree.EnumCase:
			return p.enumCase(n)
		case tree.Method:
			return p.functionLike(n)
		default:
			return p.property(n)
		}
	})
}

type methodRank uint8

const (
	rankConstructor methodRank = iota
	rankPlain
	rankMagic
	rankDestructor
)

// methodOrder is what methods are sorted by, each field before the next.
type methodOrder struct {
	rank       methodRank
	static     int
	visibility int
	abstract   int
	name       string
}

func (a methodOrder) compare(b methodOrder) int {
	return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.static, b.static),
		cmp.Compare(a.visibility, b.visibility), cmp.Compare(a.abstract, b.abstract),
		token.CompareFoldASCII(a.name, b.name))
}

func (p *printer) methodOrder(method tree.ID) methodOrder {
	order := methodOrder{rank: rankPlain, static: 1, abstract: 1, name: p.source(p.Get(method, tree.RoleName))}
	switch {
	case token.EqualFoldASCII(order.name, token.TextConstructor):
		order.rank = rankConstructor
	case token.EqualFoldASCII(order.name, token.TextDestructor):
		order.rank = rankDestructor
	case strings.HasPrefix(order.name, token.TextMagicPrefix):
		order.rank = rankMagic
		return order
	}
	for _, m := range p.run(method, tree.RoleModifier) {
		switch p.Token(m) {
		case token.Static:
			order.static = 0
		case token.Abstract:
			order.abstract = 0
		case token.Protected:
			order.visibility = 1
		case token.Private:
			order.visibility = 2
		default:
		}
	}
	return order
}

// sort puts the methods in order in the places that methods have, each with the comments before it.
func (m *memberPrinter) sort() {
	type entry struct {
		methodOrder
		member  tree.ID
		comment int
	}
	first := m.next
	comments := make([]int, len(m.members))
	var methods []entry
	for i, member := range m.members {
		comments[i] = m.next
		end := m.End(member)
		if region, ignored := m.region(member); ignored {
			end = region.End
		}
		m.skipCommentsUntil(end)
		if m.Is(member, tree.Method) {
			methods = append(methods, entry{m.methodOrder(member), member, comments[i]})
		}
	}
	m.next = first
	slices.SortStableFunc(methods, func(a, b entry) int { return a.compare(b.methodOrder) })
	m.members, m.comments = slices.Clone(m.members), comments
	for i, member := range m.members {
		if m.Is(member, tree.Method) {
			m.members[i], comments[i] = methods[0].member, methods[0].comment
			methods = methods[1:]
		}
	}
}
