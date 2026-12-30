package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	quote  = string(rune(token.CharSingleQuote))
	tabKey = string(rune(token.CharTab))
	// partIndents is how many indents an expression has that starts behind blanks in a heredoc.
	partIndents = 2
)

func (p *printer) compositeString(n tree.ID) layout.Doc {
	return p.print(tree.CompositeString, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			if p.Is(n, tree.DocumentString) {
				return p.document(n)
			}
			return p.interpolated(n)
		})
	})
}

func (p *printer) interpolated(n tree.ID) layout.Doc {
	parts := p.List(p.Count(n, tree.RolePart) + 3)
	if prefix := p.Get(n, tree.RolePrefix); prefix != tree.None {
		parts = append(parts, p.Text(p.source(prefix)))
	}
	parts = append(parts, p.Text(p.source(p.Get(n, tree.RoleOpen))))
	indent := token.TextNone
	for part := range p.All(n, tree.RolePart) {
		literal := p.Is(part, tree.LiteralStringPart)
		if literal {
			indent = lastIndent(p.source(part), indent)
		}
		printed := p.stringPart(part)
		if !literal && indent != token.TextNone &&
			(p.Is(n, tree.InterpolatedString) || p.Is(part, tree.BracedExpressionStringPart)) {
			printed = p.Align(indent, printed)
		}
		parts = append(parts, printed)
	}
	return p.Group(append(parts, p.Text(p.source(p.Get(n, tree.RoleClose))))...)
}

// lastIndent gives the blanks that the last line of a text starts with, or those before when it is
// empty.
func lastIndent(text, before string) string {
	if text == token.TextNone {
		return before
	}
	line := text[strings.LastIndexAny(withoutLineEnd(text), token.TextCRLF)+1:]
	return line[:len(line)-len(strings.TrimLeft(line, token.TextBlanks))]
}

func withoutLineEnd(text string) string {
	if rest, isPair := strings.CutSuffix(text, token.TextCRLF); isPair {
		return rest
	}
	if last := len(text) - 1; last >= 0 && token.IsLineBreak(text[last]) {
		return text[:last]
	}
	return text
}

func (p *printer) stringPart(n tree.ID) layout.Doc {
	return p.print(tree.StringPart, n, func() layout.Doc {
		switch kind := p.Kind(n); kind {
		case tree.LiteralStringPart:
			return p.print(kind, n, func() layout.Doc {
				return p.replaceLineEnds(p.source(n), layout.BrokenLiteralLine)
			})
		case tree.BracedExpressionStringPart:
			return p.print(kind, n, func() layout.Doc { return p.braced(n) })
		default:
			return p.expression(n)
		}
	})
}

func (p *printer) document(n tree.ID) layout.Doc {
	contents := p.List(6)
	contents = append(contents, layout.SuffixBoundary)
	if prefix := p.Get(n, tree.RolePrefix); prefix != tree.None {
		contents = append(contents, p.Text(p.source(prefix)))
	}
	closing := p.source(p.Get(n, tree.RoleClose))
	label := strings.TrimLeft(closing, token.TextBlanks)
	contents = append(contents, p.Text(token.TextHeredocStart))
	if strings.Contains(p.source(p.Get(n, tree.RoleOpen)), quote) {
		contents = append(contents, p.Text(quote+label+quote))
	} else {
		contents = append(contents, p.Text(label))
	}
	inner := p.documentBody(n, closing[:len(closing)-len(label)])
	inner = append(inner, layout.HardLine, p.Text(label))
	if p.set.IndentHeredoc {
		return p.Group(append(contents, p.Indent(inner...))...)
	}
	return p.Group(append(contents, p.Sequence(inner...))...)
}

func (p *printer) documentBody(n tree.ID, closingIndent string) []layout.Doc {
	inner := p.List(p.Count(n, tree.RolePart) + 3)
	inner = append(inner, layout.HardLine)
	indent := token.TextNone
	for part := range p.All(n, tree.RolePart) {
		if p.Is(part, tree.LiteralStringPart) {
			indent = lastIndent(p.source(part), indent)
			inner = append(inner, p.documentText(p.source(part)))
			continue
		}
		inner = append(inner, p.Align(p.partAlignment(indent, closingIndent), p.stringPart(part)))
	}
	return inner
}

func (p *printer) documentText(text string) layout.Doc {
	lines := splitLines(text)
	parts := p.List(3*len(lines) + 1)
	for i, line := range lines {
		if i > 0 {
			parts = append(parts, layout.HardLine)
		}
		if line != token.TextNone {
			parts = append(parts, p.Text(line), layout.DoNotTrim)
		}
	}
	if text != token.TextNone && token.IsLineBreak(text[len(text)-1]) {
		parts = append(parts, layout.HardLine)
	}
	return p.Sequence(parts...)
}

// partAlignment gives what the lines of an expression in a heredoc start with. As mago does, a closing
// label with both tabs and spaces before it counts for as many tabs as it has spaces, and the other way
// around.
func (p *printer) partAlignment(indent, closingIndent string) string {
	if p.set.IndentHeredoc {
		step := tabKey
		if !p.set.UseTabs {
			step = strings.Repeat(oneSpace, p.set.TabWidth)
		}
		if indent == token.TextNone {
			return step
		}
		return strings.Repeat(step, partIndents) + indent
	}
	tabs := strings.Count(closingIndent, tabKey)
	spaces := len(closingIndent) - tabs
	if tabs > 0 && spaces > 0 {
		tabs, spaces = spaces, tabs
	}
	return strings.Repeat(tabKey, tabs) + strings.Repeat(oneSpace, spaces) + indent
}
