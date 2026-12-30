package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionArrayPush = "array_push"
	arrayPushSize     = 7
)

type arrayPush struct{}

var (
	pushedTo = tokens.SetOf(token.Dollar, token.LeftBracket, token.LeftParen, tokens.DynamicPropOpen, tokens.DynamicVarOpen,
		tokens.NamespaceOperator, token.NamespaceSeparator, token.Static, token.Identifier, token.Variable)
	notPushed = tokens.SetOf(token.Comma, token.Yield, token.YieldFrom, token.And, token.Or, token.Xor)
)

func (arrayPush) candidate(l *tokens.List) bool {
	return l.Len() > arrayPushSize && l.Found(token.Identifier)
}

func (arrayPush) fix(f *file) {
	for i := f.Len() - arrayPushSize; i > 0; i-- {
		if !f.At(i).IsWord(token.Identifier, functionArrayPush) || !f.IsGlobalCall(i) {
			continue
		}
		name, qualifier := i, tokens.None
		i = f.Prev(i)
		if f.At(i).Is(token.NamespaceSeparator) {
			i, qualifier = f.Prev(i), i
		}
		open := f.Next(name)
		end := f.BlockEnd(open)
		if after := f.Next(end); !f.At(i).In(beforeStepStatement) || after != tokens.None && !f.At(after).In(statementEnds) {
			continue
		}
		comma := f.Next(f.pushedToEnd(open))
		if !f.At(comma).Is(token.Comma) || !f.isOnePushed(f.Next(comma), end) {
			continue
		}
		f.ClearMerging(end)
		f.ClearMerging(comma)
		f.Insert(comma, tokens.Of(token.LeftBracket), tokens.Of(token.RightBracket), tokens.Space(oneSpace), tokens.Of(token.Equals))
		f.ClearMerging(open)
		f.ClearMerging(name)
		if qualifier != tokens.None {
			f.ClearMerging(qualifier)
		}
	}
}

// pushedToEnd gives the place where the variable ends that starts after a place.
func (f *file) pushedToEnd(before int) int {
	for {
		i := f.Next(before)
		for ; f.At(i).In(pushedTo); i = f.Next(i) {
			if f.At(i).OpensBlock() {
				i = f.BlockEnd(i)
			}
			before = i
		}
		switch t := f.At(i); {
		case t.Is(token.ObjectOperator):
			before = i
		case t.Is(token.DoubleColon):
			before = f.Next(i)
		default:
			return before
		}
	}
}

// isOnePushed tells whether what starts at a place is one value up to the end of the call, that needs no
// parentheses after a =.
func (f *file) isOnePushed(i, end int) bool {
	if f.At(i).Is(token.Ellipsis) {
		return false
	}
	for ; i <= end; i++ {
		for f.At(i).OpensBlock() {
			i = f.Next(f.BlockEnd(i))
		}
		if f.At(i).In(notPushed) {
			return false
		}
	}
	return true
}
