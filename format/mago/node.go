package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const commaSpace = ", "

// run gives the children with a role, which have nothing between them.
func (p *printer) run(n tree.ID, role tree.Role) []tree.ID {
	children := p.Children(n)
	hasRole := func(c tree.ID) bool { return p.Role(c) == role }
	from := slices.IndexFunc(children, hasRole)
	if from < 0 {
		return nil
	}
	to := from
	for to < len(children) && hasRole(children[to]) {
		to++
	}
	return children[from:to]
}

func (p *printer) nodes(n tree.ID, role tree.Role) []tree.ID {
	return slices.Collect(p.All(n, role))
}

func (p *printer) each(nodes []tree.ID, print func(tree.ID) layout.Doc) []layout.Doc {
	docs := p.List(len(nodes))
	for _, n := range nodes {
		docs = append(docs, print(n))
	}
	return docs
}

// symbol prints a token that is always written the same.
func (p *printer) symbol(k token.Kind) layout.Doc { return p.Text(k.Text()) }

// punctuation prints a token with the comments around it.
func (p *printer) punctuation(n tree.ID) layout.Doc { return p.textAt(p.Span(n), p.source(n)) }

// textAt prints a text in the place of a part of the source, with the comments around that.
func (p *printer) textAt(span ast.Span, text string) layout.Doc {
	leading := p.leadingComments(span, false)
	trailing := p.trailingComments(span)
	return p.surround(leading, p.Text(text), trailing)
}

func (p *printer) keyword(n tree.ID) layout.Doc {
	return p.print(tree.Keyword, n, func() layout.Doc { return p.Text(p.lowercased(p.source(n))) })
}

func (p *printer) identifier(n tree.ID) layout.Doc {
	return p.print(tree.Identifier, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc { return p.Text(p.source(n)) })
	})
}

// commaSeparated appends items behind a keyword, which break onto lines of their own if there are several.
func (p *printer) commaSeparated(contents []layout.Doc, items []tree.ID, print func(tree.ID) layout.Doc) []layout.Doc {
	switch len(items) {
	case 0:
		return contents
	case 1:
		return append(contents, layout.Space, print(items[0]))
	default:
		return append(contents, p.Indent(layout.Line),
			p.Indent(p.Join(layout.CommaLine, p.each(items, print)...)), layout.SoftLine)
	}
}

// keywordValues prints a keyword and the values behind it. A single value that can expand has its own
// indent, so that nothing breaks between the keyword and it.
func (p *printer) keywordValues(keyword tree.ID, values []tree.ID) []layout.Doc {
	hugs := len(values) == 1 && p.isExpandable(values[0], true) &&
		!p.hasLeadingOwnLineComment(p.Span(p.unwrap(values[0]))) && !p.isLineCommentBehind(p.End(keyword))
	contents := append(p.List(5), p.keyword(keyword))
	if hugs {
		return append(contents, layout.Space, p.expression(values[0]))
	}
	id := p.NextID()
	group := p.GroupOf(layout.Group{ID: id}, p.Join(layout.CommaLine, p.each(values, p.expression)...))
	return append(contents, p.IndentIfBreak(id, layout.Line, group))
}

func (p *printer) assigned(n tree.ID, name layout.Doc) layout.Doc {
	return p.assignmentLike(frame{p.Kind(n), n}, name, p.symbol(token.Equals), p.Get(n, tree.RoleValue), p.takeAlignment())
}
