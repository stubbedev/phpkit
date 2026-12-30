package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUselessElse struct{ onKind }

func (noUselessElse) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.Else) {
			continue
		}
		if after := f.At(f.Next(i)); after.Is(token.Colon) || after.Is(token.If) {
			continue
		}
		// Functions and classes in an else are declared only when it runs, but always outside of one.
		if f.isEmptyElse(i) || f.isSuperfluousElse(i) && !f.elseDeclares(i) {
			f.clearElse(i)
		}
	}
}

func (f *file) isEmptyElse(i int) bool {
	next := f.Next(i)
	if f.At(next).Is(token.LeftBrace) {
		return f.Next(next) == f.BlockEnd(next)
	}
	return next == f.NextOf(i, statementEnds)
}

func (f *file) clearElse(i int) {
	f.ClearMerging(i)
	if open := f.Next(i); f.At(open).Is(token.LeftBrace) {
		f.ClearMerging(f.BlockEnd(open))
		f.ClearMerging(open)
	}
}

func (f *file) elseDeclares(i int) bool {
	open := f.Next(i)
	if !f.At(open).Is(token.LeftBrace) {
		return false
	}
	for i, end := open+1, f.BlockEnd(open); i < end; i++ {
		if t := f.At(i); t.Is(token.Function) && !f.IsLambda(i) || t.IsClassy() && !f.IsAnonymousClass(i) {
			return true
		}
	}
	return false
}

var (
	ifBranches     = tokens.SetOf(token.If, token.ElseIf, token.Else)
	jumpsOrLimits  = tokens.SetOf(token.Break, token.Continue, token.Exit, token.Goto, token.Return, token.Throw).Or(noJumps)
	noJumps        = tokens.SetOf(token.Semicolon, token.CloseTag, token.If)
	conditionEdges = tokens.SetOf(token.RightParen, token.Semicolon, token.Colon)
)

// isSuperfluousElse tells whether all branches before the else or elseif at a place leave the code
// that is around them.
func (f *file) isSuperfluousElse(i int) bool {
	for {
		start, end := f.branchBefore(i)
		if f.At(end).Is(token.RightBrace) {
			end = f.Prev(end)
		}
		if !f.At(end).Is(token.Semicolon) || f.At(f.Prev(end)).Is(token.LeftBrace) {
			return false
		}
		jump := f.PrevOf(end, jumpsOrLimits)
		if jump == tokens.None || f.At(jump).In(noJumps) {
			return false
		}
		if f.At(jump).Is(token.Throw) && !f.At(f.Prev(jump)).In(bodyOrEnd) {
			return false
		}
		if f.isInCondition(jump, start) || f.isInBranchWithoutBraces(jump, start) {
			return false
		}
		if f.At(start).Is(token.If) {
			return true
		}
		i = start
	}
}

// branchBefore gives the places where the branch before the one at a place starts and ends.
func (f *file) branchBefore(i int) (start, end int) {
	end = f.Prev(i)
	from := end
	if f.At(end).Is(token.RightBrace) {
		from = f.BlockStart(end)
	}
	start = f.PrevOf(from, ifBranches)
	if f.At(start).Is(token.If) {
		if before := f.Prev(start); f.At(before).Is(token.Else) {
			start = before
		}
	}
	return start, end
}

func (f *file) isInCondition(i, limit int) bool {
	edge := f.PrevOf(i, conditionEdges)
	switch f.At(edge).Kind {
	case token.Colon:
		return true
	case token.RightParen:
		return f.Prev(f.BlockStart(edge)) > limit
	default:
		return false
	}
}

func (f *file) isInBranchWithoutBraces(i, limit int) bool {
	for again := true; again; again = i > limit {
		if f.At(i).IsComment() || f.At(i).IsWhitespace() {
			i = f.Prev(i)
		}
		switch t := f.At(i); {
		case t.In(ifBranches):
			return true
		case t.Is(token.Semicolon):
			return false
		case t.Is(token.RightParen):
			i = f.Prev(f.BlockStart(i))
		case t.Is(token.LeftBrace):
			i = f.Prev(i)
			if f.At(i).Is(token.Do) {
				i--
				continue
			}
			if !f.At(i).Is(token.RightParen) {
				return false
			}
			i = f.Prev(f.BlockStart(i))
			if f.At(i).In(ifBranches.Without(token.Else)) {
				return false
			}
		default:
			i--
		}
	}
	return false
}
