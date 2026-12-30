package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type controlStructureBraces struct{ always }

var (
	unconditioned    = tokens.SetOf(token.Do, token.Else, token.Finally, token.Try)
	bracedStructures = unconditioned.With(token.Declare, token.ElseIf, token.For, token.Foreach, token.If, token.While,
		token.Catch, token.Switch)
	afterHead          = tokens.SetOf(token.Semicolon, token.LeftBrace, token.Colon, token.CloseTag)
	withAlternativeEnd = tokens.SetOf(token.If, token.For, token.Foreach, token.Switch, token.While)
)

func (controlStructureBraces) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).In(bracedStructures) || f.At(i).Is(token.Else) && f.At(f.Next(i)).Is(token.If) {
			continue
		}
		head := f.headEnd(i)
		if f.At(f.Next(head)).In(afterHead) {
			continue
		}
		end := f.bodyEnd(head)
		closing := []tokens.Token{tokens.Space(oneSpace), tokens.Of(token.RightBrace)}
		if !f.At(end).In(bodyOrStatementEnds) {
			closing = append([]tokens.Token{tokens.Of(token.Semicolon)}, closing...)
		}
		f.InsertAll([]tokens.Slice{
			{Index: head + 1, Tokens: []tokens.Token{tokens.Space(oneSpace), tokens.Of(token.LeftBrace)}},
			{Index: end + 1, Tokens: closing},
		})
	}
}

// bodyEnd gives where the only statement after the head of a structure ends.
func (f *file) bodyEnd(head int) int {
	first := f.Next(head)
	if !f.At(first).In(withAlternativeEnd) || !f.IsAlternativeBlock(first) {
		return f.statementEnd(head)
	}
	end := f.AlternativeEnd(first)
	if semicolon := f.Next(end); f.At(semicolon).Is(token.Semicolon) {
		return semicolon
	}
	return end
}

// headEnd gives where the condition of the structure at a place ends, or the place itself without one.
func (f *file) headEnd(i int) int {
	if f.At(i).In(unconditioned) {
		return i
	}
	if open := f.Next(i); f.At(open).Is(token.LeftParen) {
		return f.BlockEnd(open)
	}
	return i
}

// branching gives the keywords that may go on with a statement that starts with one of a kind, and
// of these the one that is always last.
func branching(kind token.Kind) (all, last tokens.Set) {
	switch kind {
	case token.If:
		return tokens.SetOf(token.Else, token.ElseIf), tokens.SetOf(token.Else)
	case token.Do:
		return tokens.SetOf(token.While), tokens.Set{}
	case token.Try:
		return tokens.SetOf(token.Catch, token.Finally), tokens.SetOf(token.Finally)
	default:
		return tokens.Set{}, tokens.Set{}
	}
}

func (f *file) statementEnd(head int) int {
	first := f.Next(head)
	switch t := f.At(first); {
	case t.Is(token.LeftBrace):
		return f.BlockEnd(first)
	case t.In(bracedStructures):
		return f.structureEnd(first)
	}
	for i := head + 1; ; i = f.mustNextOf(i, statementEdges) {
		switch f.At(i).Kind {
		case token.LeftBrace:
			i = f.BlockEnd(i)
		case token.Semicolon:
			return i
		case token.CloseTag:
			return f.PrevNonSpace(i)
		}
	}
}

func (f *file) structureEnd(i int) int {
	all, last := branching(f.At(i).Kind)
	end := f.statementEnd(f.headEnd(i))
	for {
		next := f.Next(end)
		if !f.At(next).In(all) {
			return end
		}
		end = f.statementEnd(f.headEnd(next))
		if f.At(next).In(last) {
			return end
		}
	}
}
