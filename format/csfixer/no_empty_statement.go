package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const oneLevel = "1"

type noEmptyStatement struct{ onKind }

var (
	beforeEmptyStatement = tokens.SetOf(token.LeftBrace, token.Semicolon, token.OpenTag)
	beforeStatement      = beforeEmptyStatement.With(token.RightBrace)
	uselessStatements    = tokens.SetOf(token.ConstantString, token.FloatLiteral, token.IntegerLiteral, token.Identifier, token.Variable)
	beforeBareBlock      = beforeStatement.With(token.Else, token.Finally, token.Namespace)
	beforeCondition      = tokens.SetOf(token.If, token.ElseIf, token.For, token.Foreach, token.While, token.Switch, token.Catch, token.Declare)
	classHeadNames       = tokens.SetOf(token.Comma, token.Identifier, token.NamespaceSeparator, token.Extends, token.Implements)
)

func (noEmptyStatement) fix(f *file) {
	for i := 0; i < f.Len(); i++ {
		switch f.At(i).Kind {
		case token.Break, token.Continue:
			i = f.Next(i)
			if f.At(i).IsWord(token.IntegerLiteral, oneLevel) {
				f.ClearMerging(i)
			}
		case token.For:
			i = f.BlockEnd(f.Next(i)) + 1
		case token.Semicolon:
			f.dropEmptyStatement(i)
		}
	}
}

func (f *file) dropEmptyStatement(semicolon int) {
	last := f.Prev(semicolon)
	switch before := f.At(last); {
	case before.In(beforeEmptyStatement):
		f.ClearMerging(semicolon)
	case before.Is(token.RightBrace):
		if f.endsStatement(last) {
			f.ClearMerging(semicolon)
		}
	case !f.At(f.Next(semicolon)).Is(tokens.HookClose) && before.In(uselessStatements) && f.At(f.Prev(last)).In(beforeStatement):
		f.ClearMerging(semicolon)
		f.ClearMerging(last)
	}
}

// endsStatement tells whether the } at a place ends a statement that takes no ; after it.
func (f *file) endsStatement(end int) bool {
	head := f.Prev(f.BlockStart(end))
	switch t := f.At(head); {
	case t.In(beforeBareBlock):
		return true
	case t.Is(token.Identifier):
		for head = f.Prev(head); f.At(head).In(classHeadNames); {
			head = f.Prev(head)
		}
		return f.At(head).Is(token.Namespace) || f.At(head).IsClassy() && !f.IsAnonymousClass(head)
	case t.Is(token.RightParen):
		name := f.Prev(f.BlockStart(head))
		return f.At(name).In(beforeCondition) || f.At(name).Is(token.Identifier) && f.At(f.Prev(name)).Is(token.Function)
	default:
		return false
	}
}
