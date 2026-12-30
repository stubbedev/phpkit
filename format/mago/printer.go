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
	noOffset    = -1
	noLimit     = -1
	asciiSpaces = " \t\n\f\r"
	gapChars    = " \t;,"
	oneSpace    = " "
	semicolon   = ";"
	textHash    = "#"
)

// The marks in comments that keep parts of a file as they are, each of which has two names.
const (
	markIgnore      = "@mago-format-ignore"
	markIgnoreLong  = "@mago-formatter-ignore"
	markSuffixStart = "-start"
	markSuffixEnd   = "-end"
	markSuffixNext  = "-next"
)

// frame is a node that is being printed. Its kind may be that of a wrapper as Expression or Statement,
// which mago has around nodes and the tree has not.
type frame struct {
	kind tree.Kind
	node tree.ID
}

// chainContext tells about the chain of members that ends a statement.
type chainContext struct {
	group     layout.GroupID
	mustBreak bool
}

type argumentState struct {
	expandFirst, expandLast bool
	namedTable              layout.GroupID
}

type parameterState struct {
	list, huggedList layout.GroupID
	column           layout.Column
	hasColumn        bool
}

// printer makes the document of a file. Its memory serves one file after another.
type printer struct {
	*tree.Tree
	*layout.Builder
	version token.Version
	set     Settings
	stack   []frame
	comments
	ignored           []ast.Span
	ignoreNext        []ast.Span
	nextIgnoreNext    int
	scripting         bool
	halted            bool
	terminatesScript  bool
	inCondition       bool
	conditionGroup    layout.GroupID
	wrappedInParens   bool
	inlinedBinary     bool
	leftChainComments map[tree.ID]bool
	arguments         argumentState
	parameters        parameterState
	alignment         alignment
	chain             chainContext
	// links has those of all chains of the file.
	links []tree.ID
}

func (p *printer) start(t *tree.Tree, b *layout.Builder, version token.Version, set Settings) {
	*p = printer{
		Tree: t, Builder: b, version: version, set: set, stack: p.stack[:0], comments: p.comments,
		ignored: p.ignored[:0], ignoreNext: p.ignoreNext[:0], leftChainComments: p.leftChainComments,
		links: p.links[:0],
	}
	clear(p.leftChainComments)
	p.readIgnoreMarks()
	p.placeComments()
}

// hasMark tells whether a comment has the mark with a suffix.
func hasMark(text, suffix string) bool {
	return strings.Contains(text, markIgnore+suffix) || strings.Contains(text, markIgnoreLong+suffix)
}

// ignoresFile tells whether a comment keeps the whole file as it is.
func ignoresFile(t *tree.Tree) bool {
	return slices.ContainsFunc(t.Comments, func(c tree.Comment) bool {
		text := t.Src[c.Start:c.End]
		return hasBareMark(text, markIgnore) || hasBareMark(text, markIgnoreLong)
	})
}

func hasBareMark(text, mark string) bool {
	_, rest, found := strings.Cut(text, mark)
	return found && (rest == token.TextNone || rest[0] != token.CharMinus)
}

func (p *printer) readIgnoreMarks() {
	start := noOffset
	for _, c := range p.Comments {
		text := p.Src[c.Start:c.End]
		if hasMark(text, markSuffixStart) && start == noOffset {
			start = int(c.Start)
		} else if start != noOffset && hasMark(text, markSuffixEnd) {
			p.ignored = append(p.ignored, ast.Span{Start: offset(start), End: c.End})
			start = noOffset
		}
		if hasMark(text, markSuffixNext) {
			p.ignoreNext = append(p.ignoreNext, ast.Span{Start: c.Start, End: c.End})
		}
	}
	if start != noOffset {
		p.ignored = append(p.ignored, ast.Span{Start: offset(start), End: offset(len(p.Src))})
	}
}

func offset(i int) uint32 { return uint32(i) }

// ignoredAt gives the part around an offset that comments keep as it is.
func (p *printer) ignoredAt(at uint32) (ast.Span, bool) {
	for _, s := range p.ignored {
		if at >= s.Start && at < s.End {
			return s, true
		}
	}
	return ast.Span{}, false
}

// takeIgnoreNext gives where the comment starts that keeps the statement at an offset as it is.
func (p *printer) takeIgnoreNext(statement uint32) (uint32, bool) {
	if p.nextIgnoreNext == len(p.ignoreNext) {
		return 0, false
	}
	mark := p.ignoreNext[p.nextIgnoreNext]
	if mark.End >= statement {
		return 0, false
	}
	p.nextIgnoreNext++
	return mark.Start, p.isGap(mark.End, statement)
}

// isGap tells whether there is nothing but white space, comments, semicolons and commas between two
// offsets.
func (p *printer) isGap(from, to uint32) bool {
	for i, end := int(from), min(int(to), len(p.Src)); i < end; {
		switch c := p.Src[i]; {
		case strings.IndexByte(gapChars, c) >= 0, token.IsLineBreak(c):
			i++
		case startsLineComment(p.Src[i:end]):
			for i < end && !token.IsLineBreak(p.Src[i]) {
				i++
			}
		case strings.HasPrefix(p.Src[i:end], token.TextBlockCommentStart):
			closing := strings.Index(p.Src[i+len(token.TextBlockCommentStart):end], token.TextBlockCommentEnd)
			if closing < 0 {
				return true
			}
			i += len(token.TextBlockCommentStart) + closing + len(token.TextBlockCommentEnd)
		default:
			return false
		}
	}
	return true
}

func startsLineComment(text string) bool {
	return strings.HasPrefix(text, token.TextLineComment) ||
		strings.HasPrefix(text, textHash) && !strings.HasPrefix(text, token.TextAttribute)
}

// preserved prints the source between two offsets as it is, with the comments before it.
func (p *printer) preserved(start, end uint32) layout.Doc {
	leading := p.leadingComments(ast.Span{Start: start, End: end}, false)
	p.skipCommentsUntil(end)
	return p.surround(leading, p.Text(p.Src[start:end]), layout.Empty)
}

// Text prints a text as it is.
func (p *printer) Text(text string) layout.Doc { return p.Builder.Text(text) }

// source gives the text of a node.
func (p *printer) source(n tree.ID) string { return p.Tree.Text(n) }

func (p *printer) enter(kind tree.Kind, n tree.ID) { p.stack = append(p.stack, frame{kind, n}) }

func (p *printer) leave() { p.stack = p.stack[:len(p.stack)-1] }

// ancestor gives the node that the one being printed is in by some steps, which is itself for 0, or a
// frame without a node.
func (p *printer) ancestor(steps int) frame {
	if at := len(p.stack) - 1 - steps; at >= 0 {
		return p.stack[at]
	}
	return frame{}
}

func (p *printer) parent() frame { return p.ancestor(1) }

// endsStatement tells whether the node being printed ends an expression statement, an assignment or a
// return, but for operators and parentheses around it.
func (p *printer) endsStatement() bool {
	for i := len(p.stack) - 2; i >= 0; i-- {
		switch p.stack[i].kind {
		case tree.ExpressionStatement, tree.Assignment, tree.Return:
			return true
		case tree.Expression, tree.Binary, tree.Parenthesized, tree.UnaryPrefix:
		default:
			return false
		}
	}
	return false
}

// print prints a node of a kind with the comments and parentheses that belong to it.
func (p *printer) print(kind tree.Kind, n tree.ID, content func() layout.Doc) layout.Doc {
	p.enter(kind, n)
	span := p.Span(n)
	withComments := p.mayHaveComments() && !p.isBracelessBody(kind, n)
	wasWrapped, needsParens := p.wrappedInParens, p.needsParens(kind, n)
	p.wrappedInParens = wasWrapped || needsParens
	leading, trailing := layout.Empty, layout.Empty
	if withComments {
		leading = p.leadingComments(span, p.isDeclaration(kind, n))
	}
	doc := content()
	withComments = withComments || p.mayHaveComments()
	if withComments {
		trailing = p.trailingComments(span)
	}
	if needsParens {
		doc = p.surround(leading, doc, trailing)
		hasLeading := leading != layout.Empty
		if withComments {
			if placed := p.takePlacedLeading(span); placed != layout.Empty {
				doc, hasLeading = p.Sequence(placed, doc), true
			}
		}
		doc = p.addParens(doc, kind, n, hasLeading)
	} else {
		if withComments {
			doc = p.withUnclaimed(span, doc)
		}
		doc = p.surround(leading, doc, trailing)
	}
	p.leave()
	p.wrappedInParens = wasWrapped
	return doc
}

func (p *printer) isBracelessBody(kind tree.Kind, n tree.ID) bool {
	switch kind {
	case tree.IfBody, tree.IfStatementBody:
		return p.Is(n, tree.IfStatementBody) && !p.Is(p.Get(n, tree.RoleStatement), tree.Block)
	case tree.WhileBody, tree.ForBody, tree.ForeachBody, tree.DeclareBody:
		return !p.In(n, tree.Block, tree.WhileColonDelimitedBody, tree.ForColonDelimitedBody,
			tree.ForeachColonDelimitedBody, tree.DeclareColonDelimitedBody)
	default:
		return false
	}
}

func isGapChar(c byte) bool { return strings.IndexByte(gapChars, c) >= 0 }

func isASCIISpace(c byte) bool { return strings.IndexByte(asciiSpaces, c) >= 0 }

// skip gives the first offset from one on that a condition does not hold for, or noOffset at the end.
func (p *printer) skip(at int, over func(byte) bool) int {
	if at == noOffset {
		return noOffset
	}
	for ; at < len(p.Src); at++ {
		if !over(p.Src[at]) {
			return at
		}
	}
	return noOffset
}

func (p *printer) skipBack(at int, over func(byte) bool) int {
	for ; at >= 0; at-- {
		if !over(p.Src[at]) {
			return at
		}
	}
	return noOffset
}

func (p *printer) skipNewline(at int) int {
	if at >= len(p.Src) {
		return noOffset
	}
	if at == noOffset || !token.IsLineBreak(p.Src[at]) {
		return at
	}
	if strings.HasPrefix(p.Src[at:], token.TextCRLF) {
		return at + len(token.TextCRLF)
	}
	return at + 1
}

func (p *printer) skipNewlineBack(at int) int {
	if at == noOffset || !token.IsLineBreak(p.Src[at]) {
		return at
	}
	if at > 0 && p.Src[at-1:at+1] == token.TextCRLF {
		return at - 2
	}
	return at - 1
}

// newlineAt tells whether a line ends at an offset, but for blanks.
func (p *printer) newlineAt(at uint32) bool {
	i := p.skip(int(at), layout.IsBlank)
	return i != p.skipNewline(i)
}

// newlineBefore tells whether a line ends before an offset, but for blanks.
func (p *printer) newlineBefore(at uint32) bool {
	i := p.skipBack(int(at)-1, layout.IsBlank)
	return i != p.skipNewlineBack(i)
}

func (p *printer) isPreviousLineEmpty(at uint32) bool {
	i := p.skipBack(int(at)-1, layout.IsBlank)
	i = p.skipBack(p.skipNewlineBack(i), layout.IsBlank)
	return i != p.skipNewlineBack(i)
}

func (p *printer) isNextLineEmpty(n tree.ID) bool { return p.isLineEmptyAfter(p.End(n)) }

// isLineEmptyAfter tells whether the line after the one with an offset is empty, when nothing but
// comments and punctuation follows on that one.
func (p *printer) isLineEmptyAfter(at uint32) bool {
	last, i := noOffset, int(at)
	for i != last {
		last = i
		i = p.skip(p.skipInlineComment(p.skip(i, isGapChar)), layout.IsBlank)
	}
	i = p.skipNewline(p.skipInlineComment(i))
	return i != noOffset && p.newlineAt(offset(i))
}

// skipInlineComment gives where the comment at an offset ends when it is all on the line.
func (p *printer) skipInlineComment(at int) int {
	if at == noOffset || at+1 >= len(p.Src) {
		return at
	}
	rest := p.Src[at:]
	if startsLineComment(rest) {
		for i := at; i < len(p.Src); i++ {
			if token.IsLineBreak(p.Src[i]) || strings.HasPrefix(p.Src[i:], token.TextCloseTag) {
				return i
			}
		}
		return noOffset
	}
	if inner, ok := strings.CutPrefix(rest, token.TextBlockCommentStart); ok {
		if text, _, closed := strings.Cut(inner, token.TextBlockCommentEnd); closed && !strings.ContainsAny(text, token.TextCRLF) {
			return at + len(token.TextBlockCommentStart) + len(text) + len(token.TextBlockCommentEnd)
		}
	}
	return at
}

// isPunctuated tells whether something is between two offsets, and that nothing but blanks, commas
// and semicolons.
func (p *printer) isPunctuated(from, to uint32) bool {
	return from < to && int(to) <= len(p.Src) && strings.Trim(p.Src[from:to], gapChars) == token.TextNone
}

// lineIndent gives what is before an offset on its line, when that is all white space.
func (p *printer) lineIndent(at uint32) (string, bool) {
	line := p.Src[strings.LastIndexAny(p.Src[:at], token.TextCRLF)+1 : at]
	return line, strings.Trim(line, asciiSpaces) == token.TextNone
}

func (p *printer) startsLine(at uint32) bool {
	_, starts := p.lineIndent(at)
	return starts
}

// lines goes over the lines of a text, of which an empty last one does not count.
func splitLines(text string) []string {
	lines := strings.Split(lineBreaks.Replace(text), token.TextNewline)
	if last := len(lines) - 1; lines[last] == token.TextNone {
		lines = lines[:last]
	}
	return lines
}

var lineBreaks = strings.NewReplacer(token.TextCRLF, token.TextNewline, string(rune(token.CharCarriageReturn)), token.TextNewline)
