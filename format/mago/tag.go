package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	tab         = "\t"
	closingCode = ")]};{: \t"
	blankChars  = " \t"
)

func (p *printer) closingTag(n tree.ID) layout.Doc {
	p.scripting = false
	return p.print(tree.ClosingTag, n, func() layout.Doc {
		if p.set.RemoveTrailingCloseTag && !p.terminatesScript && p.endsFile(n) {
			p.scripting = true
			return layout.TrimNewlines
		}
		space := layout.SoftSpace
		if p.startsLine(p.Start(n)) {
			space = layout.Empty
		}
		return p.Sequence(layout.SuffixBoundary, space, p.Text(token.TextCloseTag))
	})
}

// endsFile tells whether nothing but white space follows a node.
func (p *printer) endsFile(n tree.ID) bool { return p.skip(int(p.End(n)), layout.IsSpace) == noOffset }

func (p *printer) inline(n tree.ID) layout.Doc {
	if p.halted {
		return p.Text(p.source(n))
	}
	return p.replaceLineEnds(p.source(n), layout.BrokenLiteralLine)
}

func (p *printer) echoTag(n tree.ID) layout.Doc {
	values, terminator := p.nodes(n, tree.RoleValue), p.lastTerminator(n)
	if len(values) == 1 {
		return p.Group(p.Text(token.TextOpenTagWithEcho), layout.Space, p.expression(values[0]), p.terminator(terminator))
	}
	id := p.NextID()
	group := p.GroupOf(layout.Group{ID: id}, p.Join(layout.CommaLine, p.each(values, p.expression)...))
	return p.Group(p.Text(token.TextOpenTagWithEcho), p.IndentIfBreak(id, layout.Line, group),
		layout.SoftLine, p.terminator(terminator))
}

// lastTerminator gives the terminator that a node ends with.
func (p *printer) lastTerminator(n tree.ID) tree.ID {
	children := p.Children(n)
	if last := len(children) - 1; last >= 0 && p.Is(children[last], tree.Terminator) {
		return children[last]
	}
	return tree.None
}

// closesTag tells whether a statement ends with a closing tag that no opening tag follows.
func (p *printer) closesTag(statement tree.ID) bool {
	terminator := p.Children(p.lastTerminator(statement))
	return len(terminator) > 0 && p.Is(terminator[len(terminator)-1], tree.ClosingTag)
}

// endsScript tells whether text follows a statement and not code.
func (p *printer) endsScript(n tree.ID) bool {
	switch p.Kind(n) {
	case tree.ClosingTag, tree.HaltCompiler:
		return true
	case tree.Constant:
		return false
	case tree.Namespace:
		body := p.Get(n, tree.RoleBody)
		if statements := p.run(body, tree.RoleStatement); p.Is(body, tree.NamespaceImplicitBody) && len(statements) > 0 {
			return p.endsScript(statements[len(statements)-1])
		}
		return p.closesTag(body)
	case tree.Declare, tree.For, tree.Foreach, tree.While, tree.Switch:
		body := p.Get(n, tree.RoleBody)
		return tree.IsStatement(p.Kind(body)) && p.endsScript(body) || p.closesTag(body)
	case tree.If:
		body := p.Get(n, tree.RoleBody)
		if p.Is(body, tree.IfColonDelimitedBody) {
			return p.closesTag(body)
		}
		last := body
		if clause := p.Get(body, tree.RoleElse); clause != tree.None {
			last = clause
		} else if clauses := p.run(body, tree.RoleElseIf); len(clauses) > 0 {
			last = clauses[len(clauses)-1]
		}
		return p.endsScript(p.Get(last, tree.RoleStatement))
	default:
		return p.closesTag(n)
	}
}

// isTemplate tells whether statements have closing tags but for one at their end.
func (p *printer) isTemplate(statements []tree.ID) bool {
	first, last := statements[0], statements[len(statements)-1]
	if !strings.Contains(p.Src[p.Start(first):p.End(last)], token.TextCloseTag) {
		return false
	}
	tags := 0
	for _, n := range statements {
		tags += p.closingTags(n)
	}
	if p.endsWithTag(statements) {
		tags--
	}
	return tags > 0
}

// closingTags counts the closing tags in a node, without that of a __halt_compiler, which mago does not count.
func (p *printer) closingTags(n tree.ID) int {
	switch p.Kind(n) {
	case tree.ClosingTag:
		return 1
	case tree.HaltCompiler:
		return 0
	default:
	}
	tags := 0
	for _, c := range p.Children(n) {
		tags += p.closingTags(c)
	}
	return tags
}

func (p *printer) endsWithTag(statements []tree.ID) bool {
	last := len(statements) - 1
	if last < 0 {
		return false
	}
	switch n := statements[last]; p.Kind(n) {
	case tree.ClosingTag:
		return true
	case tree.Inline, tree.InlineShebang:
		return strings.Trim(p.source(n), asciiSpaces) == token.TextNone && last > 0 &&
			p.Is(statements[last-1], tree.ClosingTag)
	case tree.Namespace:
		body := p.Get(n, tree.RoleBody)
		return p.Is(body, tree.NamespaceImplicitBody) && p.endsWithTag(p.run(body, tree.RoleStatement))
	default:
		return false
	}
}

// tagIndent gives the indent of the line that an opening tag is on, when the code behind the tag
// is aligned with it.
func (p *printer) tagIndent(n tree.ID) string {
	start := p.Start(n)
	lineStart := strings.LastIndexAny(p.Src[:start], token.TextCRLF) + 1
	line := p.Src[lineStart:start]
	if line == token.TextNone {
		return token.TextNone
	}
	indent, inText := p.indentBeforeTag(line, lineStart)
	if indent == token.TextNone || !p.Is(n, tree.OpeningTag) && len(line) != len(indent) && !inText {
		return token.TextNone
	}
	width := p.set.TabWidth
	if width == 0 {
		return indent
	}
	column := layout.ColumnAfter(indent, 0, width)
	if p.set.UseTabs {
		return strings.Repeat(tab, (column+width-1)/width)
	}
	return strings.Repeat(oneSpace, column)
}

// indentBeforeTag gives the indent of what is on a line before a tag, and tells whether that ends as
// text which the tag can be aligned with.
func (p *printer) indentBeforeTag(line string, lineStart int) (indent string, inText bool) {
	blanks := len(line) - len(strings.TrimLeft(line, asciiSpaces))
	indent = line[:blanks]
	inCode, aligned := false, true
	for i := 0; i < len(line); {
		switch rest := line[i:]; {
		case !inCode && strings.HasPrefix(rest, token.TextShortOpenTag):
			inCode = true
		case inCode && strings.HasPrefix(rest, token.TextCloseTag):
			inCode = false
		case strings.HasPrefix(rest, token.TextCloseTag):
			if strings.Trim(line[blanks:i], closingCode) == token.TextNone {
				break
			}
			if of, isEcho := p.echoIndent(lineStart); isEcho {
				indent = of
			} else {
				aligned = false
			}
		default:
			i++
			continue
		}
		i += len(token.TextCloseTag)
	}
	return indent, !inCode && aligned
}

// echoIndent gives the indent of the line on which the echo tag opens that a line continues.
func (p *printer) echoIndent(lineStart int) (string, bool) {
	opener := strings.LastIndex(p.Src[:lineStart], token.TextShortOpenTag)
	if opener < 0 || !strings.HasPrefix(p.Src[opener:], token.TextOpenTagWithEcho) {
		return token.TextNone, false
	}
	line := p.Src[strings.LastIndexByte(p.Src[:opener], token.CharNewline)+1 : opener]
	return line[:len(line)-len(strings.TrimLeft(line, blankChars))], true
}
