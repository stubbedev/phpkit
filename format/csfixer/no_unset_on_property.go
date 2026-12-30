package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUnsetOnProperty struct{}

var (
	propertyOperators = tokens.SetOf(token.ObjectOperator, token.DoubleColon)
	unsets            = tokens.SetOf(token.Unset)
	closingParens     = tokens.SetOf(token.RightParen)
	commas            = tokens.SetOf(token.Comma)
)

func (noUnsetOnProperty) candidate(l *tokens.List) bool {
	return l.Found(token.Unset) && l.FoundAny(propertyOperators)
}

func (noUnsetOnProperty) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(token.Unset) {
			f.unsetProperties(i)
		}
	}
}

func (f *file) unsetProperties(unset int) {
	open := f.NextOf(unset, leftParen)
	all := f.Arguments(open, f.BlockEnd(open))
	for i, a := range all {
		all[i] = tokens.Span{Start: f.Next(a.Start - 1), End: f.Prev(a.End + 1)}
	}
	if !slices.ContainsFunc(all, f.isPropertyPath) {
		return
	}
	for i, a := range slices.Backward(all) {
		first, last := i == 0, i == len(all)-1
		if f.isPropertyPath(a) {
			f.propertyToNull(a, first, last)
		} else {
			f.unsetAlone(a, first, last)
		}
	}
}

func (f *file) propertyToNull(a tokens.Span, first, last bool) {
	if first {
		open := f.PrevOf(a.Start, leftParen)
		unset := f.PrevOf(open, unsets)
		f.ClearMerging(open)
		f.ClearMerging(unset)
	}
	if last {
		end := f.NextOf(a.End, closingParens)
		if before := f.Prev(end); f.At(before).Is(token.Comma) {
			f.ClearMerging(before)
		}
		f.ClearMerging(end)
	} else {
		f.Set(f.NextOf(a.End, commas), tokens.Of(token.Semicolon))
	}
	f.Insert(a.End+1, tokens.Space(oneSpace), tokens.Of(token.Equals), tokens.Space(oneSpace), tokens.Name(token.TextNull))
}

func (f *file) unsetAlone(a tokens.Span, first, last bool) {
	if !last {
		f.Set(f.NextOf(a.End, commas), tokens.Of(token.Semicolon))
		f.Insert(a.End+1, tokens.Of(token.RightParen))
	}
	if !first {
		f.Insert(a.Start, tokens.Of(token.Unset), tokens.Of(token.LeftParen))
	}
}

func (f *file) isPropertyPath(a tokens.Span) bool {
	var name int
	var kind token.Kind
	switch t := f.At(a.Start); {
	case t.Is(token.Variable):
		operator := f.Next(a.Start)
		if !f.At(operator).Is(token.ObjectOperator) {
			return false
		}
		name, kind = f.Next(operator), token.Identifier
	case t.In(nameKinds):
		name, kind = f.NextNotOf(a.Start, nameKinds.With(token.DoubleColon)), token.Variable
	default:
		return false
	}
	after := f.Next(name)
	return f.At(name).Is(kind) && (after == tokens.None || after >= a.End)
}
