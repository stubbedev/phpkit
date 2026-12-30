package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type methodChainingIndentation struct{ onAny }

var (
	memberEnds = tokens.SetOf(token.LeftParen, token.Semicolon, token.Comma, token.CloseTag)
	callEnds   = tokens.SetOf(token.RightParen)
)

func (methodChainingIndentation) fix(f *file) {
	for i, count := 1, f.Len(); i < count; i++ {
		if !f.At(i).IsObjectOperator() {
			continue
		}
		end := f.NextOf(i, memberEnds)
		called := f.At(end).Is(token.LeftParen)
		if end == tokens.None || !called && f.PrevOf(i, callEnds) == tokens.None {
			continue
		}
		if f.isAfterCommentLine(i) {
			if f.At(i - 1).IsWhitespace() {
				f.Set(i-1, tokens.Space(f.Newline))
			} else {
				f.Insert(i, tokens.Space(f.Newline))
				i++
				end++
			}
		}
		was, ok := f.indentAt(i - 1)
		if !ok {
			continue
		}
		now := f.chainIndent(i)
		if was == now {
			continue
		}
		f.Set(i-1, tokens.Space(f.Newline+now))
		if !called {
			continue
		}
		for at, end := i+1, f.BlockEnd(end); at < end; at++ {
			if t := f.At(at); t.IsWhitespace() {
				f.SetText(at, swapLastIndent(t.Text, was, now, atTextEnd))
			}
		}
	}
}

// chainIndent gives the indent that the operator at a place has when it starts a line.
func (f *file) chainIndent(i int) string {
	last := f.Prev(i)
	for at := last; at >= 0; at-- {
		if f.At(at).Is(token.RightParen) {
			at = f.BlockStart(at)
		}
		indent, ok := f.indentAt(at)
		if !ok {
			continue
		}
		if f.startsChain(at, last) {
			return indent + f.Indent
		}
		return indent
	}
	return f.Indent
}

// isAfterCommentLine tells whether there is a comment and then no new line before a place that is not
// on the line of the code before it.
func (f *file) isAfterCommentLine(i int) bool {
	commented := false
	for at, code := i-1, f.Prev(i); at > code; at-- {
		t := f.At(at)
		switch {
		case t.IsComment():
			commented = true
		case t.IsWhitespace() && tokens.Newlines(t.Text) > 0:
			return commented
		}
	}
	return false
}

// indentAt gives the indent of the line that starts with the token at a place, or false when none does.
func (f *file) indentAt(i int) (string, bool) {
	t := f.At(i)
	if !t.Is(token.Whitespace) && !t.Is(token.InlineHTML) {
		return token.TextNone, false
	}
	text := t.Text
	if before := f.At(i - 1); t.Is(token.Whitespace) && before.Is(token.OpenTag) {
		text = before.Text + text
	}
	for {
		start := strings.IndexAny(text, lineEnds)
		if start < 0 {
			return token.TextNone, false
		}
		text = text[start+tokens.NewlineSize(text[start:]):]
		if size := blanksSize(text); atLastLine(text[size:]) {
			return text[:size], true
		}
	}
}

// startsChain tells whether the line that starts at a place is the first of a chain of calls that goes
// on after another place.
func (f *file) startsChain(start, end int) bool {
	first := f.Next(start)
	if f.At(first).IsObjectOperator() {
		open := f.Next(f.Next(first))
		return f.At(open).Is(token.LeftParen) && f.BlockEnd(open) > end
	}
	return !f.At(end).Is(token.RightParen) || f.BlockStart(end) >= start
}
