package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type useArrowFunctions struct{ onAll }

func (useArrowFunctions) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if f.At(i).Is(tokens.AttributeClose) {
			i = f.BlockStart(i)
			continue
		}
		if !f.At(i).Is(token.Function) || !f.IsLambda(i) {
			continue
		}
		if l, ok := f.returningLambda(i); ok {
			f.makeArrow(l)
		}
	}
}

// returningLambda is a function that has only a return: the places of its parts. Use is that of the
// variables that it takes, or starts at None.
type returningLambda struct {
	keyword   int
	use       tokens.Span
	open      int
	returns   int
	semicolon int
	end       int
}

func (f *file) returningLambda(i int) (returningLambda, bool) {
	l := returningLambda{keyword: i, use: tokens.Span{Start: f.lambdaUse(i)}}
	signatureEnd := f.BlockEnd(f.NextOf(i, leftParen))
	if l.use.Start != tokens.None {
		open := f.Next(l.use.Start)
		l.use.End = f.BlockEnd(open)
		if slices.ContainsFunc(f.Copy(open, l.use.End), tokens.Token.IsAmpersand) {
			return l, false
		}
		signatureEnd = l.use.End
		if f.At(l.use.Start - 1).Is(token.Whitespace) {
			l.use.Start--
		}
	}
	l.open = f.NextOf(signatureEnd, leftBrace)
	l.returns = f.skipSpace(l.open + 1)
	if !f.At(l.returns).Is(token.Return) {
		return l, false
	}
	l.semicolon = f.NextOf(l.returns, bodyOrEnd)
	if !f.At(l.semicolon).Is(token.Semicolon) {
		return l, false
	}
	l.end = f.skipSpace(l.semicolon + 1)
	if !f.At(l.end).Is(token.RightBrace) || f.isPiped(i, l.end) {
		return l, false
	}
	included := f.NextOf(l.returns, inclusions)
	return l, l.use.Start == tokens.None || included == tokens.None || included > l.semicolon
}

// skipSpace gives a place, or the one after it when there is white space.
func (f *file) skipSpace(i int) int {
	if f.At(i).Is(token.Whitespace) {
		return i + 1
	}
	return i
}

// isPiped tells whether a function is on either side of a |>.
func (f *file) isPiped(start, end int) bool {
	if f.At(f.Next(end)).Is(token.Pipe) {
		return true
	}
	for {
		start = f.Prev(start)
		switch f.At(start).Kind {
		case token.Static:
		case tokens.AttributeClose:
			start = f.BlockStart(start)
		default:
			return f.At(start).Is(token.Pipe)
		}
	}
}

func (f *file) makeArrow(l returningLambda) {
	arrow := []tokens.Token{tokens.Of(token.DoubleArrow)}
	if f.Next(l.returns) == l.semicolon {
		arrow = append(arrow, tokens.Space(oneSpace), tokens.Name(token.TextNull))
	}
	f.ClearRange(l.semicolon, l.end-1)
	f.ClearMerging(l.end)
	f.ClearRange(l.open+1, l.returns)
	f.Override(l.open, l.open, arrow)
	if l.use.Start != tokens.None {
		f.ClearRange(l.use.Start, l.use.End)
	}
	f.Set(l.keyword, tokens.Of(token.Fn))
}
