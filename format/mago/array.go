package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// tableWiggleRoom is the width that a table in an array has to keep free, and also what one has at least.
const tableWiggleRoom = 20

// arrayLike prints an array, a list or an array() without its frame.
func (p *printer) arrayLike(n tree.ID) layout.Doc {
	id := p.NextID()
	open, end := p.Get(n, tree.RoleOpen), p.Get(n, tree.RoleClose)
	start := p.List(3)
	if keyword := p.Get(n, tree.RoleKeyword); keyword != tree.None {
		start = append(start, p.keyword(keyword))
	}
	start = append(start, p.Text(p.source(open)), p.trailingComments(p.Span(open)))
	parts := append(p.List(5), p.Sequence(start...))

	elements := p.nodes(n, tree.RoleElement)
	for len(elements) > 0 && p.Is(elements[len(elements)-1], tree.MissingArrayElement) {
		elements = elements[:len(elements)-1]
	}
	if len(elements) == 0 {
		return p.Group(append(parts, p.danglingComments(p.End(n), true), p.closingBracket(end))...)
	}

	preserves := p.set.PreserveBreakingArrayLike && p.hasNewlineWithin(p.Start(n), p.Start(elements[0]))
	floating := p.hasFloatingComments(elements)
	if !preserves && !floating && len(elements) == 1 {
		if element := p.inlineElement(elements[0]); element != layout.Empty {
			return p.Group(append(parts, element, p.closingBracket(end))...)
		}
	}

	var widths []int
	if p.set.ArrayTableStyleAlignment {
		widths = p.tableWidths(elements)
	}
	outer := p.alignment
	p.alignment = alignment{}
	if widths != nil {
		parts = append(parts, p.IndentIfBreak(id, p.tableRows(elements, widths)...))
	} else {
		parts = append(parts, p.IndentIfBreak(id, p.arrayElements(elements)...))
	}
	p.alignment = outer

	if p.set.TrailingComma {
		parts = append(parts, p.IfBreak(p.symbol(token.Comma), layout.Empty))
	}
	if dangling := p.danglingComments(p.End(n), true); dangling != layout.Empty {
		parts = append(parts, dangling)
	} else {
		parts = append(parts, layout.SoftLine)
	}
	parts = append(parts, p.closingBracket(end))

	mode := layout.Auto
	if widths != nil || floating {
		mode = layout.Force
	} else if preserves {
		mode = layout.Preserve
	}
	return p.GroupOf(layout.Group{ID: id, Mode: mode}, parts...)
}

func (p *printer) closingBracket(n tree.ID) layout.Doc {
	return p.Sequence(p.Text(p.source(n)), p.trailingComments(p.Span(n)))
}

func (p *printer) hasFloatingComments(elements []tree.ID) bool {
	for i := 1; i < len(elements); i++ {
		if p.hasInnerComment(ast.Span{Start: p.End(elements[i-1]), End: p.Start(elements[i])}) {
			return true
		}
	}
	return false
}

func (p *printer) arrayElements(elements []tree.ID) []layout.Doc {
	docs := append(p.List(4*len(elements)), layout.SoftLine)
	var row alignment
	if p.set.AlignAssignmentLike {
		row.table = p.NextID()
	}
	for i, element := range elements {
		if p.Is(element, tree.KeyValueArrayElement) {
			p.alignment = row
		}
		docs = append(docs, p.arrayElement(element))
		p.alignment = alignment{}
		if i == len(elements)-1 {
			break
		}
		isLineEmpty := p.isNextLineEmpty(element)
		if row.exists() && (isLineEmpty || p.hasCommentBetween(element, elements[i+1])) {
			row.table = p.NextID()
		}
		docs = append(docs, layout.CommaLine)
		if isLineEmpty {
			docs = append(docs, layout.BreakParent, layout.HardLine)
		}
	}
	return docs
}

// inlineElement prints the only element of an array that hugs it, or gives Empty when it does not.
func (p *printer) inlineElement(n tree.ID) layout.Doc {
	value := p.Get(n, tree.RoleValue)
	switch p.Kind(n) {
	case tree.KeyValueArrayElement:
		key := p.Get(n, tree.RoleKey)
		if !tree.IsLiteral(p.Kind(p.unwrap(key))) && !p.isStringWord(key) || !p.isExpandable(value, true) ||
			p.hasNestedArray(value) || !p.canBreakWithin(value) {
			return layout.Empty
		}
		left := p.expression(key)
		return p.Group(left, layout.Space, p.symbol(token.DoubleArrow), layout.Space, p.expression(value))
	case tree.ValueArrayElement, tree.VariadicArrayElement:
		if p.isExpandable(value, true) {
			return p.elementContent(n)
		}
	}
	return layout.Empty
}

// canBreakWithin tells whether a value has a place in its brackets where it can break.
func (p *printer) canBreakWithin(n tree.ID) bool {
	switch kind := p.Kind(n); kind {
	case tree.Parenthesized, tree.Throw:
		return p.canBreakWithin(p.Get(n, tree.RoleExpression))
	case tree.UnaryPrefix:
		return p.canBreakWithin(p.Get(n, tree.RoleOperand))
	case tree.Array, tree.LegacyArray, tree.List, tree.Closure, tree.AnonymousClass, tree.Match:
		return true
	case tree.Instantiation:
		return p.isSubstantial(p.argumentsOf(n))
	default:
		return tree.IsPartialApplication(kind) || tree.IsCall(kind) && p.isSubstantial(p.argumentsOf(n))
	}
}

func (p *printer) isSubstantial(arguments elements) bool {
	return arguments.len() > 1 || arguments.len() == 1 && p.canBreakWithin(p.argumentValue(arguments.at(0)))
}

func (p *printer) isArrayLike(n tree.ID) bool {
	return p.In(n, tree.Array, tree.LegacyArray, tree.List)
}

func (p *printer) hasNestedArray(n tree.ID) bool {
	if !p.isArrayLike(n) {
		return false
	}
	for element := range p.All(n, tree.RoleElement) {
		if p.isArrayLike(p.Get(element, tree.RoleValue)) {
			return true
		}
	}
	return false
}

// tableRows prints arrays with their elements in columns.
func (p *printer) tableRows(rows []tree.ID, widths []int) []layout.Doc {
	docs := append(p.List(4*len(rows)), layout.SoftLine)
	for i, row := range rows {
		docs = append(docs, p.tableRow(p.arrayElement(row), widths))
		if i == len(rows)-1 {
			break
		}
		docs = append(docs, layout.CommaHardLine)
		if p.isNextLineEmpty(row) {
			docs = append(docs, layout.HardLine)
		}
	}
	return docs
}

// tableRow pads the elements of an array that has been printed.
func (p *printer) tableRow(doc layout.Doc, widths []int) layout.Doc {
	contents := p.Contents(doc)
	switch {
	case p.IsSequence(doc) && len(contents) > 0:
		last := len(contents) - 1
		row := append(p.List(len(contents)), contents...)
		row[last] = p.tableRow(contents[last], widths)
		return p.Sequence(row...)
	case p.IsGroup(doc):
		if open, elements, end := p.printedElements(contents); len(elements) > 0 && end != layout.Empty {
			return p.Group(open, p.Sequence(p.padded(elements, widths)...), end)
		}
	}
	return doc
}

// printedElements finds the brackets and the elements in what arrayLike has made.
func (p *printer) printedElements(contents []layout.Doc) (open layout.Doc, elements []layout.Doc, end layout.Doc) {
	for _, doc := range contents {
		switch {
		case p.IsSequence(doc):
			for _, part := range p.Contents(doc) {
				text, _ := p.AsText(part)
				if text == token.LeftBracket.Text() || text == token.TextLeftParen {
					open = doc
				} else if text == token.RightBracket.Text() || text == token.TextRightParen {
					end = doc
				}
			}
		case p.IsIndent(doc) && elements == nil:
			inner := p.Contents(doc)
			start := 1
			for i, item := range inner {
				if item == layout.CommaLine {
					elements = append(elements, inner[start])
					start = i + 1
				}
			}
			elements = append(elements, inner[start])
		}
	}
	return open, elements, end
}

func (p *printer) padded(elements []layout.Doc, widths []int) []layout.Doc {
	docs := p.List(3 * len(elements))
	for i, element := range elements {
		docs = append(docs, element)
		if i < len(elements)-1 {
			padding := max(0, widths[i]-p.documentWidth(element)) + 1
			docs = append(docs, p.symbol(token.Comma), p.Text(strings.Repeat(oneSpace, padding)))
		}
	}
	return docs
}

// tableWidths gives the widths of the columns when the elements are arrays of simple values, most of
// which have the same length, and nil when they are no table.
func (p *printer) tableWidths(rows []tree.ID) []int {
	if len(rows) < 2 || p.set.PrintWidth <= tableWiggleRoom {
		return nil
	}
	var widths []int
	widest, longest, numLongest := 0, 0, 0
	for _, row := range rows {
		array := p.Get(row, tree.RoleValue)
		if p.hasInnerComment(p.Span(row)) || !p.Is(row, tree.ValueArrayElement) || !p.In(array, tree.Array, tree.LegacyArray) {
			return nil
		}
		size, total := 0, 0
		for element := range p.All(array, tree.RoleElement) {
			if !p.Is(element, tree.ValueArrayElement) {
				return nil
			}
			width, known := p.expressionWidth(p.Get(element, tree.RoleValue))
			if !known {
				return nil
			}
			if size == len(widths) {
				widths = append(widths, 0)
			}
			widths[size] = max(widths[size], width)
			total += width
			size++
		}
		total += (size - 1) * 2
		if size == 0 || total > p.set.PrintWidth-tableWiggleRoom {
			return nil
		}
		widest = max(widest, total)
		if size > longest {
			longest, numLongest = size, 0
		}
		if size == longest {
			numLongest++
		}
	}
	if widest < tableWiggleRoom || 5*numLongest < 3*len(rows) {
		return nil
	}
	return widths
}

func (p *printer) arrayElement(n tree.ID) layout.Doc {
	return p.print(tree.ArrayElement, n, func() layout.Doc { return p.elementContent(n) })
}

func (p *printer) elementContent(n tree.ID) layout.Doc {
	kind := p.Kind(n)
	return p.print(kind, n, func() layout.Doc {
		switch kind {
		case tree.KeyValueArrayElement:
			row := p.takeAlignment()
			key := p.expression(p.Get(n, tree.RoleKey))
			return p.Group(p.assignmentLike(p.ancestor(0), key, p.symbol(token.DoubleArrow), p.Get(n, tree.RoleValue), row))
		case tree.VariadicArrayElement:
			return p.Sequence(p.symbol(token.Ellipsis), p.expression(p.Get(n, tree.RoleValue)))
		case tree.ValueArrayElement:
			return p.expression(p.Get(n, tree.RoleValue))
		default:
			return layout.Empty
		}
	})
}
