package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

func newEmptyLoopCondition(o *options) fixer {
	if o.choice(optionStyle, valueWhile, valueWhile, valueFor) == valueFor {
		return endlessFor{onAny(endlessLoops)}
	}
	return endlessWhile{onAny(endlessLoops)}
}

var (
	endlessLoops     = tokens.SetOf(token.For, token.While)
	endlessWhileHead = []tokens.Token{
		tokens.Of(token.While), tokens.Space(oneSpace), tokens.Of(token.LeftParen), tokens.Name(token.TextTrue),
		tokens.Of(token.RightParen),
	}
	endlessForHead = []tokens.Token{
		tokens.Of(token.For), tokens.Of(token.LeftParen), tokens.Of(token.Semicolon), tokens.Of(token.Semicolon),
		tokens.Of(token.RightParen),
	}
)

type endlessWhile struct{ onAny }

func (endlessWhile) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		switch {
		case f.isEndlessFor(i):
			f.replaceLoopHead(i, endlessWhileHead)
		case f.isEndlessWhile(i):
			if do := f.doOfWhile(i); do != tokens.None {
				f.replaceDo(do, i, endlessWhileHead)
			}
		}
	}
}

type endlessFor struct{ onAny }

func (endlessFor) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.isEndlessWhile(i) {
			continue
		}
		if do := f.doOfWhile(i); do != tokens.None {
			f.replaceDo(do, i, endlessForHead)
		} else {
			f.replaceLoopHead(i, endlessForHead)
		}
	}
}

func (f *file) isEndlessFor(i int) bool {
	if !f.At(i).Is(token.For) {
		return false
	}
	open := f.NextOf(i, leftParen)
	first := f.Next(open)
	second := f.Next(first)
	return f.At(first).Is(token.Semicolon) && f.At(second).Is(token.Semicolon) && f.Next(second) == f.BlockEnd(open)
}

func (f *file) isEndlessWhile(i int) bool {
	if !f.At(i).Is(token.While) {
		return false
	}
	open := f.NextOf(i, leftParen)
	condition := f.Next(open)
	return f.At(condition) == tokens.Name(token.TextTrue) && f.Next(condition) == f.BlockEnd(open)
}

// doOfWhile gives the place of the do that the while at a place ends, or None.
func (f *file) doOfWhile(i int) int {
	end := f.Prev(i)
	if !f.At(end).Is(token.RightBrace) {
		return tokens.None
	}
	if do := f.Prev(f.BlockStart(end)); f.At(do).Is(token.Do) {
		return do
	}
	return tokens.None
}

func (f *file) replaceLoopHead(i int, head []tokens.Token) {
	f.clearAllButComments(i, f.afterCondition(i))
	f.Insert(i, head...)
}

func (f *file) replaceDo(do, while int, head []tokens.Token) {
	f.clearAllButComments(while, f.Next(f.afterCondition(while)))
	f.Clear(do)
	f.Insert(do, head...)
}

func (f *file) clearAllButComments(start, end int) {
	for i := start; i <= end; i++ {
		if !f.At(i).IsComment() {
			f.ClearMerging(i)
		}
	}
}
