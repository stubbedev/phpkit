package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleLineThrow struct{ onKind }

var (
	throwEnds     = tokens.SetOf(token.RightParen, token.RightBracket, token.Comma, token.Semicolon, token.CloseTag)
	closeUpAround = tokens.ObjectOperators.With(token.LeftParen, token.DoubleColon)
	closeUpAfter  = closeUpAround.With(token.LeftBracket)
	closeUpBefore = closeUpAround.With(token.RightParen, token.RightBracket, token.Comma, token.Semicolon)
)

func (singleLineThrow) fix(f *file) {
	for i := range f.Len() {
		if f.At(i).Is(token.Throw) {
			f.unbreakLines(i, f.Prev(f.throwEnd(i)))
		}
	}
}

func (f *file) throwEnd(i int) int {
	for i = f.Next(i); i != tokens.None; i = f.Next(i) {
		t := f.At(i)
		if t.In(throwEnds) || t.Is(token.LeftBrace) || t.ClosesBlock() {
			return i
		}
		if t.OpensBlock() {
			i = f.BlockEnd(i)
		}
	}
	return f.Len()
}

func (f *file) unbreakLines(start, end int) {
	for i := start; i < end; i++ {
		switch t := f.At(i); {
		case t.Is(token.Comment):
			f.unbreakComment(i)
		case !t.Is(token.Whitespace) || tokens.Newlines(t.Text) == 0:
		case f.closesUp(f.PrevNonEmpty(i), f.NextNonEmpty(i)):
			f.Clear(i)
		default:
			f.Set(i, tokens.Space(oneSpace))
		}
	}
}

func (f *file) closesUp(prev, next int) bool {
	return f.At(prev).In(closeUpAfter) || f.At(next).In(closeUpBefore) && !f.At(prev).Is(token.Function)
}

// unbreakComment makes a comment one that code can follow in the same line.
func (f *file) unbreakComment(i int) {
	t := f.At(i)
	switch t.CommentStyle() {
	case tokens.CommentHash:
		f.closeComment(i, t.Text[1:])
	case tokens.CommentSlashes:
		f.closeComment(i, t.Text[len(token.TextLineComment):])
	case tokens.CommentBlock:
		f.SetText(i, replaceNewlines(t.Text, oneSpace))
	}
}

func (f *file) closeComment(i int, text string) {
	f.SetText(i, token.TextBlockCommentStart+text+oneSpace+token.TextBlockCommentEnd)
	f.Clear(i + 1)
}
