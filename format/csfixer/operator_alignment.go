package csfixer

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type alignedOperator struct {
	text string
	operatorSpacing
}

// aligner puts operators below each other. PHP CS Fixer writes a mark with the number of a level before
// each operator that it aligns, and then aligns the marks of one level after the other in the text.
type aligner struct {
	*file
	operators      []alignedOperator
	deepest, level int
	marks          []alignMark
}

// alignMark is an operator to align.
type alignMark struct {
	index, level, line int
	// columns is how wide what is between the mark and the one before it, or the start of the line, is
	// without the white space at its end, which is gap.
	columns int
	gap     string
}

// markColumns is how wide a mark is in the text, besides its level.
const markColumns = 13

const arrowWithSpace = token.TextDoubleArrow + oneSpace

func (a *aligner) add(operator alignedOperator) {
	if !slices.Contains(a.operators, operator) {
		a.operators = append(a.operators, operator)
	}
}

func (a *aligner) align(operator alignedOperator) {
	if operator.space != spaceAligned {
		for i := a.Len() - 2; i > 0; i-- {
			if a.isAligned(i, operator.text) {
				a.spaceBeforeAligned(i, operator.space)
			}
		}
	}
	a.marks = a.marks[:0]
	if operator.text == token.TextDoubleArrow {
		a.markArrows(0, a.Len())
	} else {
		a.markOperators(0, a.Len(), operator.text)
	}
	if len(a.marks) == 0 {
		return
	}
	a.measure()
	a.move(operator.operatorSpacing)
	a.write()
}

func (a *aligner) isAligned(i int, operator string) bool {
	return token.EqualFoldASCII(a.At(i).Text, operator) && a.IsBinary(i) && a.declareOf(i) == tokens.None
}

func (a *aligner) spaceBeforeAligned(i int, space operatorSpace) {
	if space == spaceAlignedMinimal {
		a.putOneSpace(i-1, i, i-2)
	} else {
		a.needSpace(i-1, i)
	}
}

func (a *aligner) mark(i int) {
	a.marks = append(a.marks, alignMark{index: i, level: a.level})
}

var alignedDeclarationEnds = tokens.SetOf(token.LeftBrace, token.Semicolon, token.LeftParen)

func (a *aligner) markOperators(start, end int, operator string) {
	within := func(start, end int) {
		a.deeper(start, end, func() { a.markOperators(start, end, operator) })
	}
	fresh := true
	for i := start; i < end; i++ {
		t := a.At(i)
		fresh = fresh || t.HasNewline()
		if fresh && a.isAligned(i, operator) {
			a.mark(i)
			fresh = false
			continue
		}
		if t.Is(token.Function) || t.Is(token.Class) {
			i = a.NextOf(i, alignedDeclarationEnds)
			t = a.At(i)
			if t.Is(token.LeftParen) {
				i = a.BlockEnd(i)
				continue
			}
		}
		switch t.Kind {
		case token.Fn:
			from, until := a.Next(i), a.ArrowFunctionEnd(i)
			within(from+1, until-1)
			i = until
		case token.LeftBrace, token.LeftParen, tokens.ArrayBracketOpen:
			until := a.BlockEnd(i)
			within(i+1, until-1)
			i = until
		case token.LeftBracket:
			i = a.BlockEnd(i)
		}
	}
}

// deeper marks what is between two places on a level of its own when it goes over a line.
func (a *aligner) deeper(start, end int, mark func()) {
	if !a.HasNewline(start, end) {
		return
	}
	a.deepest++
	level := a.level
	a.level = a.deepest
	mark()
	a.level = level
}

func (a *aligner) markArrows(start, end int) {
	within := func(start, end int) {
		a.deeper(start, end, func() { a.markArrows(start, end) })
	}
	fresh, yields := true, false
	for i := start; i < end; i++ {
		t := a.At(i)
		fresh = fresh || t.HasNewline()
		switch t.Kind {
		case token.Yield:
			yields = true
		case token.Fn:
			yields = false
			from, until := a.Next(i), a.ArrowFunctionEnd(i)
			within(from+1, until-1)
			i = until
		case token.Array, tokens.ArrayBracketOpen:
			yields = false
			open := a.arrayOpen(i)
			i = a.BlockEnd(open)
			within(open+1, i-1)
		case token.LeftBrace, token.LeftParen:
			until := a.BlockEnd(i)
			within(i+1, until-1)
			i = until
		case token.DoubleArrow:
			if !fresh {
				continue
			}
			if yields {
				a.deepest++
				a.level = a.deepest
			}
			a.mark(i)
			a.spaceAfterArrow(i)
			fresh, yields = false, false
		case token.Semicolon:
			a.deepest++
			a.level++
		case token.Comma:
			var breaks bool
			i, breaks = a.skipItem(i, end)
			fresh = fresh || breaks
		}
	}
}

func (a *aligner) arrayOpen(i int) int {
	if a.At(i).Is(token.Array) {
		return a.Next(i)
	}
	return i
}

// spaceAfterArrow puts the white space that is missing after an arrow in the token itself, so that all
// places stay. write takes it out again.
func (a *aligner) spaceAfterArrow(i int) {
	switch after := a.At(i + 1); {
	case !after.IsWhitespace():
		a.SetText(i, arrowWithSpace)
	case after.IsWhitespaceOf(token.TextBlanks):
		a.Set(i+1, tokens.Space(oneSpace))
	}
}

// skipItem gives the last place after a comma that is before the arrow of the next item, an array over
// several lines or the end of the line, and whether it was the last.
func (a *aligner) skipItem(i, end int) (int, bool) {
	for ; i < end-1; i++ {
		if a.At(i).HasNewline() {
			return i, true
		}
		next := a.At(i + 1)
		if next.Is(token.DoubleArrow) {
			return i, false
		}
		if a.IsArray(i + 1) {
			open := a.arrayOpen(i + 1)
			if a.HasNewline(open, a.BlockEnd(open)) {
				return i, false
			}
		}
	}
	return i, false
}

// measure finds on which line each mark is and how wide what is before it is.
func (a *aligner) measure() {
	line, columns := 0, 0
	onLastLine := func(text string) string {
		breaks := strings.Count(text, token.TextNewline)
		if breaks == 0 {
			return text
		}
		line += breaks
		columns = 0
		return text[strings.LastIndexByte(text, token.CharNewline)+1:]
	}
	at := 0
	for m := range a.marks {
		mark := &a.marks[m]
		columns = 0
		for ; at < mark.index; at++ {
			text := onLastLine(a.At(at).Text)
			if at == mark.index-1 && a.At(at).IsWhitespace() {
				mark.gap = text
			} else {
				columns += tokens.Width(text)
			}
		}
		mark.line, mark.columns = line, columns
	}
}

func (a *aligner) move(spacing operatorSpacing) {
	byLevel := make([]int, len(a.marks))
	for m := range byLevel {
		byLevel[m] = m
	}
	slices.SortStableFunc(byLevel, func(x, y int) int { return cmp.Compare(a.marks[x].level, a.marks[y].level) })
	for start := 0; start < len(byLevel); {
		end := start + 1
		for end < len(byLevel) && a.isSameGroup(byLevel[end-1], byLevel[end], spacing.byScope) {
			end++
		}
		a.moveGroup(byLevel[start:end], spacing.space)
		start = end
	}
}

func (a *aligner) isSameGroup(m, next int, byScope bool) bool {
	before, after := a.marks[m], a.marks[next]
	return before.level == after.level && (byScope || after.line-before.line <= 1)
}

// moveGroup puts the first mark of each line below the others of the group. Further ones on a line move
// as far as the first.
func (a *aligner) moveGroup(group []int, space operatorSpace) {
	rightmost := 0
	for g, m := range group {
		if g > 0 && a.marks[group[g-1]].line == a.marks[m].line {
			continue
		}
		a.marks[m].tidyGap(space)
		rightmost = max(rightmost, a.column(m))
	}
	missing := 0
	for g, m := range group {
		if g == 0 || a.marks[group[g-1]].line != a.marks[m].line {
			missing = rightmost - a.column(m)
		}
		a.marks[m].gap += strings.Repeat(oneSpace, missing)
	}
}

func (m *alignMark) tidyGap(space operatorSpace) {
	switch space {
	case spaceAlignedSingle:
		if !strings.HasSuffix(m.gap, oneSpace) {
			m.gap += oneSpace
		}
	case spaceAlignedMinimal:
		isIndent := m.columns == 0 && m.gap != token.TextNone && strings.Trim(m.gap, token.TextBlanks) == token.TextNone
		if !isIndent {
			m.gap = strings.TrimRight(m.gap, tokens.Blanks) + oneSpace
		}
	}
}

// column gives how wide the text before a mark is, with the marks of deeper levels, which are still in it.
func (a *aligner) column(m int) int {
	of := a.marks[m]
	columns := of.columns + tokens.Width(of.gap)
	for m--; m >= 0 && a.marks[m].line == of.line; m-- {
		before := a.marks[m]
		columns += before.columns + tokens.Width(before.gap)
		if before.level > of.level {
			columns += markColumns + len(strconv.Itoa(before.level))
		}
	}
	return columns
}

func (a *aligner) write() {
	for _, m := range slices.Backward(a.marks) {
		if a.At(m.index).Text == arrowWithSpace {
			a.SetText(m.index, token.TextDoubleArrow)
			a.Insert(m.index+1, tokens.Space(oneSpace))
		}
		before := a.At(m.index - 1)
		switch {
		case before.IsWhitespace():
			lines := before.Text[:strings.LastIndexByte(before.Text, token.CharNewline)+1]
			a.Set(m.index-1, tokens.Space(lines+m.gap))
		case m.gap != token.TextNone:
			a.Insert(m.index, tokens.Space(m.gap))
		}
	}
}
