package tokens

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

var (
	lineBreakers = SetOf(token.Whitespace, token.InlineHTML)
	phpEdges     = SetOf(token.OpenTag, token.CloseTag)
)

// LineIndent gives the white space at the start of the line that a place is on.
func (l *List) LineIndent(i int) string {
	at := l.LineBreakBefore(i)
	if at == None {
		return token.TextNone
	}
	return TrailingIndent(l.LineBreakText(at))
}

// LineBreakBefore gives the place of the closest token before a place that has the end of a line as
// white space, or None.
func (l *List) LineBreakBefore(i int) int {
	for i > 0 {
		i = l.PrevOf(i, lineBreakers)
		if i == None || l.HasLineBreak(i) {
			return i
		}
	}
	return None
}

// HasLineBreak tells whether a new line starts at a place: the token is white space, or text outside of
// PHP, with the end of a line, also when that is in the tag before it.
func (l *List) HasLineBreak(i int) bool {
	t := l.At(i)
	if t.Is(token.OpenTag) && l.Has(i+1) && !l.At(i+1).IsWhitespace() && Newlines(t.Text) > 0 {
		return true
	}
	return t.In(lineBreakers) && Newlines(l.LineBreakText(i)) > 0
}

// LineBreakText gives the text at a place, after the white space of a tag before it.
func (l *List) LineBreakText(i int) string {
	text := l.At(i).Text
	if before := l.At(i - 1); before.In(phpEdges) {
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(token.TextSpaces, r) {
				return r
			}
			return -1
		}, before.Text) + text
	}
	return text
}

// TrailingIndent gives the white space at the start of the last line of a text of several lines.
func TrailingIndent(text string) string {
	at := strings.LastIndexAny(text, lineEnds)
	if at < 0 {
		return token.TextNone
	}
	line := text[at+1:]
	return line[:len(line)-len(strings.TrimLeft(line, token.TextBlanks))]
}

const lineEnds = "\n\v\f\r"

// DetectIndent gives what is after the last \n of the closest white space before a place that has one.
func (l *List) DetectIndent(i int) string {
	for {
		i = l.PrevOf(i, SetOf(token.Whitespace))
		if i == None {
			return token.TextNone
		}
		text := l.tokens[i].Text
		if _, last, found := strings.CutLast(text, token.TextNewline); found {
			return last
		}
		if before := l.At(i - 1); before.Is(token.OpenTag) && strings.HasSuffix(before.Text, token.TextNewline) {
			return text
		}
	}
}

// FindCall gives the places of the name and the parentheses of the next call of a function in no
// namespace that is between two places, or false.
func (l *List) FindCall(function string, start, end int) (name, open, closing int, found bool) {
	for {
		at := l.FindSequence(start, end, Match{Kind: token.Identifier, Text: function}, Match{Kind: token.LeftParen})
		if at == nil {
			return None, None, None, false
		}
		if l.IsGlobalCall(at[0]) {
			return at[0], at[1], l.BlockEnd(at[1]), true
		}
		start = at[1]
	}
}

// SameCode tells whether two spans have the same tokens but for white space, comments and parentheses
// around all of either.
func (l *List) SameCode(a, b Span) bool {
	a, b = l.unwrapped(a), l.unwrapped(b)
	for {
		x, y := l.At(a.Start), l.At(b.Start)
		if x != y && (!x.IsAmpersand() || !y.IsAmpersand()) {
			return false
		}
		a.Start, b.Start = l.Next(a.Start), l.Next(b.Start)
		endA := a.Start == None || a.Start > a.End
		endB := b.Start == None || b.Start > b.End
		if endA || endB {
			return endA && endB
		}
	}
}

func (l *List) unwrapped(s Span) Span {
	if l.At(s.Start).In(trivia) {
		s.Start = l.Next(s.Start)
	}
	for l.At(s.Start).Is(token.LeftParen) && l.At(s.End).Is(token.RightParen) {
		s.Start, s.End = l.Next(s.Start), l.Prev(s.End)
	}
	return s
}

var (
	afterReferred = SetOf(token.Equals, token.As, token.Callable, token.DoubleArrow, ArrayTypeHint)
	beforeType    = SetOf(token.LeftParen, token.Comma, token.NamespaceSeparator, NullableType)
)

// IsReference tells whether the & at a place makes a reference.
func (l *List) IsReference(i int) bool {
	if l.At(i).Is(ReturnRef) {
		return true
	}
	if !l.At(i).IsAmpersand() {
		return false
	}
	i = l.Prev(i)
	if l.At(i).In(afterReferred) {
		return true
	}
	if l.At(i).Is(token.Identifier) {
		i = l.Prev(i)
	}
	return l.At(i).In(beforeType)
}
