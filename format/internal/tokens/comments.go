package tokens

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

// IsHeaderComment tells whether the comment at a place is the first thing in a file, but for a
// declare.
func (l *List) IsHeaderComment(i int) bool {
	if l.Next(i) == None {
		return false
	}
	prev := l.PrevNonSpace(i)
	if l.At(prev).Is(token.Semicolon) {
		end := l.Prev(prev)
		if !l.At(end).Is(token.RightParen) {
			return false
		}
		declare := l.Prev(l.BlockStart(end))
		if !l.At(declare).Is(token.Declare) {
			return false
		}
		prev = l.PrevNonSpace(declare)
	}
	return l.At(prev).Is(token.OpenTag)
}

var (
	structural = Classy.Or(Promotions).Or(SetScopes).With(token.Private, token.Protected, token.Public, token.Var,
		token.Function, token.Fn, token.Abstract, token.Const, token.Namespace, token.Require, token.RequireOnce,
		token.Include, token.IncludeOnce, token.Final, token.Readonly)
	documentedControls = SetOf(token.For, token.Foreach, token.If, token.Switch, token.While)
	documentedCalls    = SetOf(token.List, token.Print, token.Echo)
)

// IsBeforeStructure tells whether the comment at a place is before something that a docblock may
// describe.
func (l *List) IsBeforeStructure(i int) bool {
	next := l.documented(i)
	of := l.At(next)
	switch {
	case next == None, of.Is(token.RightBrace):
		return false
	case of.In(structural), of.Is(UseTrait):
		return true
	}
	text := l.At(i).Text
	switch {
	case of.Is(token.Identifier):
		return of.IsWord(token.Identifier, token.TextHookGet) || of.IsWord(token.Identifier, token.TextHookSet)
	case of.Is(token.Case):
		return l.At(l.PrevOf(next, enumOrSwitch)).Is(token.Enum)
	case of.Is(token.Static):
		return !l.At(l.Next(next)).Is(token.DoubleColon)
	case of.In(documentedControls):
		open := l.Next(next)
		return l.namesVariable(text, open, l.BlockEnd(open))
	case of.Is(token.Variable):
		return l.At(l.Next(next)).In(Assignments)
	case of.In(documentedCalls):
		return l.namesVariable(text, next, l.NextOf(next, SetOf(token.RightParen)))
	case of.Is(DestructuringOpen):
		return l.namesVariable(text, next, l.NextOf(next, SetOf(DestructuringClose)))
	}
	return false
}

// IsBeforeReturn tells whether the comment at a place is before a return.
func (l *List) IsBeforeReturn(i int) bool {
	return l.At(l.documented(i)).Is(token.Return)
}

func (l *List) namesVariable(text string, start, end int) bool {
	for i := start + 1; i < end; i++ {
		if t := l.tokens[i]; t.Is(token.Variable) && strings.Contains(text, t.Text) {
			return true
		}
	}
	return false
}

func (l *List) documented(i int) int {
	for {
		i = l.SkipAttributes(l.Next(i))
		if !l.At(i).Is(token.LeftParen) {
			return i
		}
	}
}

// CommentStyle is how a comment is written.
type CommentStyle uint8

const (
	CommentHash CommentStyle = iota
	CommentSlashes
	CommentBlock
)

func (t Token) CommentStyle() CommentStyle {
	switch {
	case t.Text[0] == token.CharHash:
		return CommentHash
	case t.Text[1] == token.CharAsterisk:
		return CommentBlock
	default:
		return CommentSlashes
	}
}

// CommentRun gives the places of the line comments that follow each other from a place on.
func (l *List) CommentRun(i int) []int {
	style := l.tokens[i].CommentStyle()
	run := []int{i}
	if style == CommentBlock {
		return run
	}
	for i++; i < len(l.tokens); i++ {
		t := l.tokens[i]
		switch {
		case t.IsComment():
			if t.CommentStyle() != style {
				return run
			}
			run = append(run, i)
		case !t.IsWhitespace(), Newlines(t.Text) > 1:
			return run
		}
	}
	return run
}

// Newlines counts the ends of lines in a text.
func Newlines(text string) int {
	n := 0
	for i := 0; i < len(text); {
		if size := NewlineSize(text[i:]); size > 0 {
			n++
			i += size
			continue
		}
		i++
	}
	return n
}
