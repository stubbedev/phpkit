package mago

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	docCommentStart  = "/** "
	docCommentEnd    = " */"
	hashReplacement  = "// "
	emptyCommentLine = " *"
	commentLineStart = " * "
	asterisk         = "*"
	shortestDoc      = 5
	docStartSize     = 3
)

// commentFlags tell which comments around a node are asked for.
type commentFlags uint8

const (
	leadingComment commentFlags = 1 << iota
	trailingComment
	danglingComment
	blockComment
	lineComment
)

type placement uint8

const (
	notPlaced placement = iota
	placedLeading
	placedTrailing
)

// placedComment is a comment that belongs to a node by its place among operators.
type placedComment struct {
	comment   int
	placement placement
	ownLine   bool
	// next is one more than the index of the next one of the same node.
	next int
}

// comments has how far the comments of a file are printed.
type comments struct {
	next int
	// limit keeps the comments after an offset from being taken as trailing.
	limit      int
	consumed   []bool
	placements []placement
	placed     []placedComment
	placedOn   map[ast.Span]int
}

// comment is one with what printing it goes by.
type comment struct {
	tree.Comment
	single   bool
	suffixed bool
}

func (c comment) isInline() bool { return !c.IsBlock || c.single }

func (p *printer) comment(i int) comment {
	c := p.Comments[i]
	return comment{Comment: c, single: !c.IsBlock || !strings.ContainsAny(p.Src[c.Start:c.End], token.TextCRLF)}
}

func (p *printer) surround(before, doc, after layout.Doc) layout.Doc {
	switch {
	case before != layout.Empty && after != layout.Empty:
		return p.Sequence(before, doc, after)
	case before != layout.Empty:
		return p.Sequence(before, doc)
	case after != layout.Empty:
		return p.Sequence(doc, after)
	default:
		return doc
	}
}

func (p *printer) mayHaveComments() bool {
	return p.next != len(p.Comments) || len(p.placed) > 0
}

func (p *printer) skipCommentsUntil(end uint32) {
	for p.next < len(p.Comments) && p.Comments[p.next].End <= end {
		p.next++
	}
}

// isCommentOnNextLine tells whether the line after a node starts with a comment.
func (p *printer) isCommentOnNextLine(end uint32) bool {
	at := p.skip(int(end), layout.IsBlank)
	if at == noOffset || !p.newlineAt(offset(at)) {
		return false
	}
	at = p.skip(at, layout.IsSpace)
	return at != noOffset && startsComment(p.Src[at:])
}

func startsComment(text string) bool {
	return startsLineComment(text) || strings.HasPrefix(text, token.TextBlockCommentStart)
}

// isLineCommentBehind tells whether a comment follows a node that ends with the line.
func (p *printer) isLineCommentBehind(end uint32) bool {
	at := p.skip(int(end), layout.IsBlank)
	return at != noOffset && !p.newlineBefore(offset(at)) && startsLineComment(p.Src[at:])
}

func (p *printer) isHeredocAfterLineComment(at uint32) bool {
	if !strings.HasPrefix(p.Src[at:], token.TextHeredocStart) {
		return false
	}
	c, ok := p.lineCommentBefore(at)
	return ok && !p.newlineBefore(c.Start)
}

// lineCommentBefore gives the comment before an offset, when it ends with its line and nothing but
// white space is between.
func (p *printer) lineCommentBefore(at uint32) (tree.Comment, bool) {
	i, _ := slices.BinarySearchFunc(p.Comments, at, func(c tree.Comment, at uint32) int {
		if c.End <= at {
			return -1
		}
		return 1
	})
	if i == 0 {
		return tree.Comment{}, false
	}
	c := p.Comments[i-1]
	return c, !c.IsBlock && strings.Trim(p.Src[c.End:at], asciiSpaces) == token.TextNone
}

func (p *printer) hasLeadingOwnLineComment(span ast.Span) bool {
	return p.hasCommentThat(span, leadingComment, func(c tree.Comment) bool { return p.newlineAt(c.End) })
}

func (p *printer) hasComment(span ast.Span, flags commentFlags) bool {
	return p.hasCommentThat(span, flags, func(tree.Comment) bool { return true })
}

// hasCommentThat tells whether there is a comment of the kinds that are asked for among those that are
// not printed yet and that a condition holds for up to there.
func (p *printer) hasCommentThat(span ast.Span, flags commentFlags, holds func(tree.Comment) bool) bool {
	for _, c := range p.Comments[p.next:] {
		if !holds(c) {
			break
		}
		matches := (flags&blockComment == 0 || c.IsBlock) && (flags&lineComment == 0 || !c.IsBlock)
		wanted := danglingComment
		switch {
		case c.End <= span.Start:
			wanted = leadingComment
		case span.End < c.Start && p.isPunctuated(span.End, c.Start):
			wanted = trailingComment
		case c.End > span.End:
			return false
		}
		if matches && flags&wanted != 0 {
			return true
		}
	}
	return false
}

func (p *printer) hasInnerComment(span ast.Span) bool {
	return p.hasCommentWithin(span.Start, span.End, func(tree.Comment) bool { return true })
}

func (p *printer) hasInnerLineComment(start, end uint32) bool {
	return p.hasCommentWithin(start, end, func(c tree.Comment) bool { return !c.IsBlock })
}

func (p *printer) hasCommentWithin(start, end uint32, holds func(tree.Comment) bool) bool {
	for _, c := range p.Comments[p.next:] {
		if c.Start > end {
			break
		}
		if c.Start >= start && c.End <= end && holds(c) {
			return true
		}
	}
	return false
}

// leadingComments prints the comments before a node. Those before a declaration that have several
// lines end the line.
func (p *printer) leadingComments(span ast.Span, declaration bool) layout.Doc {
	var parts []layout.Doc
	for ; p.next < len(p.Comments) && p.Comments[p.next].End <= span.Start; p.next++ {
		if p.consumed[p.next] || p.placements[p.next] == placedLeading {
			continue
		}
		if parts == nil {
			parts = p.List(4)
		}
		c := p.comment(p.next)
		if _, ignored := p.ignoredAt(c.Start); ignored {
			parts = p.appendLeading(parts, c, p.Text(p.Src[c.Start:c.End]), false, true)
		} else {
			parts = p.appendLeading(parts, c, p.printComment(c), declaration, false)
		}
		p.consumed[p.next] = true
	}
	return p.sequenceOf(parts)
}

func (p *printer) sequenceOf(parts []layout.Doc) layout.Doc {
	if len(parts) == 0 {
		return layout.Empty
	}
	return p.Sequence(parts...)
}

func (p *printer) appendLeading(parts []layout.Doc, c comment, printed layout.Doc, declaration, breaks bool) []layout.Doc {
	switch endsLine := p.newlineAt(c.End); {
	case c.IsBlock && endsLine && !p.newlineBefore(c.Start):
		parts = append(parts, p.Sequence(printed, layout.Line))
	case endsLine, c.IsBlock && declaration && !c.single, !c.IsBlock && breaks:
		parts = append(parts, p.Sequence(printed, layout.BreakParent, layout.HardLine))
	default:
		parts = append(parts, p.Sequence(printed, layout.SoftSpace))
	}
	if at := p.skipNewline(p.skip(int(c.End), layout.IsBlank)); at != noOffset && p.newlineAt(offset(at)) {
		parts = append(parts, layout.BreakParent, layout.HardLine)
	}
	return parts
}

// trailingComments prints the comments behind a node that nothing but punctuation is before.
func (p *printer) trailingComments(span ast.Span) layout.Doc {
	var parts []layout.Doc
	var previous comment
	for ; p.next < len(p.Comments); p.next++ {
		if p.consumed[p.next] {
			continue
		}
		c := p.comment(p.next)
		if p.limit != noLimit && int(c.Start) > p.limit || !p.isPunctuated(span.End, c.Start) ||
			c.IsBlock && strings.IndexByte(p.Src[span.End:c.Start], token.CharComma) >= 0 {
			break
		}
		if parts == nil {
			parts = p.List(4)
		}
		if _, ignored := p.ignoredAt(c.Start); ignored {
			parts = p.appendPreserved(parts, c)
			previous = c
		} else {
			parts, previous = p.appendTrailing(parts, c, previous, span.End)
		}
		p.consumed[p.next] = true
	}
	return p.sequenceOf(parts)
}

func (p *printer) appendPreserved(parts []layout.Doc, c comment) []layout.Doc {
	text := p.Text(p.Src[c.Start:c.End])
	switch {
	case p.newlineBefore(c.Start):
		return append(parts, text, p.ownLineSuffix(c.Start))
	case c.isInline():
		return append(parts, p.LineSuffix(layout.SoftSpace, text))
	default:
		return append(parts, p.Sequence(layout.SoftSpace, text))
	}
}

func (p *printer) ownLineSuffix(start uint32) layout.Doc {
	if p.isPreviousLineEmpty(start) {
		return p.LineSuffix(layout.BreakParent, layout.HardLine, layout.HardLine)
	}
	return p.LineSuffix(layout.BreakParent, layout.HardLine)
}

func (p *printer) appendTrailing(parts []layout.Doc, c, previous comment, end uint32) ([]layout.Doc, comment) {
	printed := p.printComment(c)
	suffixed := c
	suffixed.suffixed = true
	if p.next > 0 && strings.Trim(p.Src[min(p.Comments[p.next-1].End, c.Start):c.Start], asciiSpaces) == semicolon {
		return append(parts, p.LineSuffix(layout.HardLine, printed)), suffixed
	}
	if previous.suffixed && !previous.isInline() || p.newlineBefore(c.Start) {
		return append(parts, printed, p.ownLineSuffix(c.Start)), suffixed
	}
	if !c.IsBlock || previous.suffixed {
		return append(parts, p.LineSuffix(layout.SoftSpace, printed)), suffixed
	}
	at := p.skip(int(c.End), layout.IsBlank)
	if at != noOffset && p.Src[at] == token.CharSemicolon || strings.IndexByte(p.Src[end:c.Start], token.CharSemicolon) >= 0 {
		return append(parts, p.LineSuffix(layout.SoftSpace, printed)), suffixed
	}
	return append(parts, p.Sequence(layout.SoftSpace, printed)), c
}

// takeComments takes the comments from the next one on that a condition holds for.
func (p *printer) takeComments(holds func(comment) bool) []comment {
	var taken []comment
	for ; p.next < len(p.Comments); p.next++ {
		c := p.comment(p.next)
		if !holds(c) {
			break
		}
		if !p.consumed[p.next] {
			p.consumed[p.next] = true
			taken = append(taken, c)
		}
	}
	return taken
}

func (p *printer) commentsBeforeTerminator(start uint32) layout.Doc {
	taken := p.takeComments(func(c comment) bool { return c.End <= start })
	if len(taken) == 0 {
		return layout.Empty
	}
	_, afterLineComment := p.lineCommentBefore(taken[0].Start)
	parts := p.List(2 * len(taken))
	for i, c := range taken {
		if i == 0 && !afterLineComment {
			parts = append(parts, layout.SoftSpace)
		} else {
			parts = append(parts, layout.HardLine)
		}
		parts = append(parts, p.printComment(c))
	}
	if afterLineComment {
		return p.LineSuffix(parts...)
	}
	return p.Sequence(parts...)
}

// endWithComments gives where a node ends with the comments behind it that are printed.
func (p *printer) endWithComments(end uint32) uint32 {
	if p.next > 0 {
		return max(end, p.Comments[p.next-1].End)
	}
	return end
}

// ownLineCommentsBehind prints the comments on lines of their own from the end of a node up to the
// next token, inside the body that the node is in.
func (p *printer) ownLineCommentsBehind(end uint32) layout.Doc {
	end = p.endWithComments(end)
	var parts []layout.Doc
	for ; p.next < len(p.Comments); p.next++ {
		if p.consumed[p.next] {
			continue
		}
		c := p.comment(p.next)
		if c.Start < end || strings.Trim(p.Src[end:c.Start], asciiSpaces) != token.TextNone {
			break
		}
		if p.isLineEmptyAfter(end) {
			parts = append(parts, layout.HardLine)
		}
		parts = append(parts, layout.HardLine, p.printComment(c))
		end = c.End
		p.consumed[p.next] = true
	}
	if len(parts) == 0 {
		return layout.Empty
	}
	return p.Indent(parts...)
}

func (p *printer) printAll(taken []comment) []layout.Doc {
	parts := p.List(len(taken))
	for _, c := range taken {
		parts = append(parts, p.printComment(c))
	}
	return parts
}

// innerComments prints the comments within a span as all that is there.
func (p *printer) innerComments(span ast.Span) layout.Doc {
	taken := p.takeComments(func(c comment) bool { return c.Start >= span.Start && c.End <= span.End })
	if len(taken) == 0 {
		return layout.Empty
	}
	mode := layout.Auto
	if slices.ContainsFunc(taken, func(c comment) bool { return !c.IsBlock }) {
		mode = layout.Force
	}
	return p.GroupOf(layout.Group{Mode: mode},
		p.Indent(layout.Line, p.Join(layout.HardLine, p.printAll(taken)...)), layout.Line)
}

func (p *printer) danglingComments(end uint32, indented bool) layout.Doc {
	taken := p.takeComments(func(c comment) bool { return c.End <= end })
	if len(taken) == 0 {
		return layout.Empty
	}
	parts := p.printAll(taken)
	if indented {
		return p.Sequence(p.Indent(layout.BreakParent, layout.HardLine, p.Join(layout.HardLine, parts...)), layout.HardLine)
	}
	for i, c := range taken {
		if p.isLineEmptyAfter(c.End) {
			parts[i] = p.Sequence(parts[i], layout.HardLine)
		}
	}
	return p.Sequence(p.Join(layout.HardLine, parts...), layout.HardLine)
}

// commentOfNextBranch gives where the first comment is that has the indent of the closing brace before
// an else, and so belongs to that.
func (p *printer) commentOfNextBranch(last, brace ast.Span) (uint32, bool) {
	next := strings.TrimLeft(p.Src[brace.End:], asciiSpaces)
	word := next[:len(next)-len(strings.TrimLeftFunc(next, isLetter))]
	if !strings.EqualFold(word, token.TextElse) && !strings.EqualFold(word, token.TextElseIf) {
		return 0, false
	}
	indent, starts := p.lineIndent(brace.Start)
	inner, innerStarts := p.lineIndent(last.Start)
	if !starts || !innerStarts || len(inner) <= len(indent) {
		return 0, false
	}
	for _, c := range p.Comments[p.next:] {
		if c.End > brace.Start {
			break
		}
		if at, starts := p.lineIndent(c.Start); starts && c.Start > last.Start && at == indent {
			return c.Start, true
		}
	}
	return 0, false
}

func isLetter(r rune) bool {
	return r >= token.CharUpperA && r <= token.CharUpperZ || r >= token.CharLowerA && r <= token.CharLowerZ
}

func (p *printer) danglingBetween(after, before uint32) layout.Doc {
	taken := p.takeComments(func(c comment) bool {
		return c.Start >= after && c.End <= before && p.isPunctuated(after, c.Start)
	})
	if len(taken) == 0 {
		return layout.Empty
	}
	return p.Indent(layout.BreakParent, layout.HardLine, p.Join(layout.HardLine, p.printAll(taken)...))
}

// trailingBetween prints the comments behind an opening brace on its line.
func (p *printer) trailingBetween(after, before uint32) layout.Doc {
	var parts []layout.Doc
	var previous comment
	for ; p.next < len(p.Comments); p.next++ {
		if p.consumed[p.next] {
			continue
		}
		c := p.comment(p.next)
		if c.IsBlock && p.placements[p.next] == placedLeading || c.Start < after || c.End > before ||
			after != c.Start && !p.isPunctuated(after, c.Start) {
			break
		}
		parts, previous = p.appendTrailing(parts, c, previous, after)
		p.consumed[p.next] = true
	}
	return p.sequenceOf(parts)
}

// blocksBetween prints the comments between two offsets, when there is nothing else and none of them
// ends with its line.
func (p *printer) blocksBetween(after, before uint32) layout.Doc {
	var taken []int
	end := after
	isWhite := func(to uint32) bool { return strings.Trim(p.Src[end:to], asciiSpaces) == token.TextNone }
	for i := p.next; i < len(p.Comments); i++ {
		c := p.Comments[i]
		if c.Start < after {
			continue
		}
		if c.End > before {
			break
		}
		if !isWhite(c.Start) || !p.consumed[i] && !c.IsBlock {
			return layout.Empty
		}
		if !p.consumed[i] {
			taken = append(taken, i)
		}
		end = c.End
	}
	if len(taken) == 0 || !isWhite(before) {
		return layout.Empty
	}
	parts := p.List(2 * len(taken))
	for _, i := range taken {
		p.consumed[i] = true
		parts = append(parts, p.printComment(p.comment(i)), layout.SoftSpace)
	}
	p.next = max(p.next, taken[len(taken)-1]+1)
	return p.Sequence(parts...)
}

func (p *printer) printComment(c comment) layout.Doc {
	text := p.Src[c.Start:c.End]
	switch {
	case c.IsHash:
		return p.Text(hashReplacement + strings.Trim(text[1:], asciiSpaces))
	case !c.IsBlock:
		return p.Text(text)
	case !strings.ContainsAny(text, token.TextCRLF):
		if len(text) > shortestDoc && strings.HasPrefix(text, token.TextDocCommentStart) &&
			text[docStartSize] != token.CharSpace && text[docStartSize] != token.CharAsterisk {
			inner := text[docStartSize : len(text)-len(token.TextBlockCommentEnd)]
			return p.Text(docCommentStart + strings.Trim(inner, asciiSpaces) + docCommentEnd)
		}
		return p.Text(text)
	}
	lines := splitLines(text)
	starred := strings.HasPrefix(text, token.TextDocCommentStart) || needsStars(lines[1:len(lines)-1])
	parts := append(p.List(2*len(lines)), layout.SuffixBreak, p.Text(lines[0]))
	for _, line := range lines[1:] {
		parts = append(parts, layout.HardLine, p.Text(commentLine(strings.Trim(line, asciiSpaces), starred)))
	}
	return p.Group(parts...)
}

func commentLine(line string, starred bool) string {
	switch {
	case !starred || strings.HasPrefix(line, asterisk):
		return oneSpace + line
	case line == token.TextNone:
		return emptyCommentLine
	default:
		return commentLineStart + line
	}
}

// needsStars tells whether the lines within a comment get a * before them: not when all start with
// another sign.
func needsStars(lines []string) bool {
	first := byte(0)
	for _, line := range lines {
		if line = strings.TrimLeft(line, asciiSpaces); line != token.TextNone {
			first = line[0]
			break
		}
	}
	if first == 0 || first == token.CharAsterisk || isLetter(rune(first)) || first >= token.CharDigitZero && first <= token.CharDigitNine {
		return true
	}
	return slices.ContainsFunc(lines, func(line string) bool {
		line = strings.TrimLeft(line, asciiSpaces)
		return line == token.TextNone || line[0] != first
	})
}

func (p *printer) hasPlacedOwnLine(span ast.Span) bool {
	return p.hasPlaced(span, placedLeading, func(c tree.Comment) bool {
		return !c.IsBlock || strings.ContainsAny(p.Src[c.Start:c.End], token.TextCRLF)
	})
}

func (p *printer) hasPlacedTrailingLine(span ast.Span) bool {
	return p.hasPlaced(span, placedTrailing, func(c tree.Comment) bool { return !c.IsBlock })
}

func (p *printer) hasPlaced(span ast.Span, where placement, holds func(tree.Comment) bool) bool {
	for at := p.placedOn[span]; at > 0; at = p.placed[at-1].next {
		if c := p.placed[at-1]; c.placement == where && holds(p.Comments[c.comment]) {
			return true
		}
	}
	return false
}

func (p *printer) takePlacedLeading(span ast.Span) layout.Doc {
	var parts []layout.Doc
	for at := p.placedOn[span]; at > 0; at = p.placed[at-1].next {
		placed := p.placed[at-1]
		if placed.placement != placedLeading || p.consumed[placed.comment] {
			continue
		}
		p.consumed[placed.comment] = true
		c := p.comment(placed.comment)
		parts = append(parts, p.printComment(c))
		switch {
		case !c.IsBlock || !c.single:
			parts = append(parts, layout.BreakParent, layout.HardLine)
		case p.newlineAt(c.End):
			parts = append(parts, layout.Line)
		default:
			parts = append(parts, layout.SoftSpace)
		}
	}
	return p.sequenceOf(parts)
}

func (p *printer) takePlacedTrailing(span ast.Span) layout.Doc {
	var parts []layout.Doc
	afterOwnLine := false
	for at := p.placedOn[span]; at > 0; at = p.placed[at-1].next {
		placed := p.placed[at-1]
		if placed.placement != placedTrailing || p.consumed[placed.comment] {
			continue
		}
		p.consumed[placed.comment] = true
		c := p.comment(placed.comment)
		printed := p.printComment(c)
		switch {
		case !c.IsBlock && !placed.ownLine:
			parts = append(parts, p.LineSuffix(layout.SoftSpace, printed), layout.BreakParent)
		case !c.IsBlock || afterOwnLine:
			parts = append(parts, layout.BreakParent, layout.HardLine, printed)
			afterOwnLine = true
		default:
			parts = append(parts, layout.SoftSpace, printed)
		}
	}
	return p.sequenceOf(parts)
}

// withUnclaimed puts the comments before a node that no parentheses within it took.
func (p *printer) withUnclaimed(span ast.Span, doc layout.Doc) layout.Doc {
	if p.placedOn[span] == 0 {
		return doc
	}
	parent := p.parent()
	if parent.node != tree.None && p.Span(parent.node) == span {
		return doc
	}
	switch placed := p.takePlacedLeading(span); {
	case placed == layout.Empty:
		return doc
	case parent.kind == tree.UnaryPrefix:
		return p.Sequence(layout.SoftSpace, placed, doc)
	default:
		return p.Sequence(placed, doc)
	}
}

// isDeclaration tells whether a docblock before a node is always on lines of its own.
func (p *printer) isDeclaration(kind tree.Kind, n tree.ID) bool {
	switch kind {
	case tree.Statement:
		return p.In(n, tree.Class, tree.Interface, tree.Trait, tree.Enum, tree.Function, tree.Constant)
	case tree.ClassLikeMember, tree.Function, tree.Method, tree.Class, tree.Interface, tree.Trait, tree.Enum,
		tree.Property, tree.PlainProperty, tree.HookedProperty, tree.ClassLikeConstant, tree.Constant, tree.EnumCase:
		return true
	default:
		return false
	}
}
