package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type blankLineBeforeStatement struct{ onAny }

var (
	statementKinds = map[string]token.Kind{
		valueBreak:       token.Break,
		valueCase:        token.Case,
		valueContinue:    token.Continue,
		valueDeclare:     token.Declare,
		valueDefault:     token.Default,
		valueDo:          token.Do,
		valueExit:        token.Exit,
		valueFor:         token.For,
		valueForeach:     token.Foreach,
		valueGoto:        token.Goto,
		valueIf:          token.If,
		valueInclude:     token.Include,
		valueIncludeOnce: token.IncludeOnce,
		valuePhpdoc:      token.DocComment,
		valueRequire:     token.Require,
		valueRequireOnce: token.RequireOnce,
		valueReturn:      token.Return,
		valueSwitch:      token.Switch,
		valueThrow:       token.Throw,
		valueTry:         token.Try,
		valueWhile:       token.While,
		valueYield:       token.Yield,
		valueYieldFrom:   token.YieldFrom,
	}
	usualStatements = []string{valueBreak, valueContinue, valueDeclare, valueReturn, valueThrow, valueTry}
)

func newBlankLineBeforeStatement(o *options) fixer {
	var kinds tokens.Set
	for _, name := range o.texts(optionStatements, usualStatements, slices.Sorted(maps.Keys(statementKinds))) {
		kinds = kinds.With(statementKinds[name])
	}
	return blankLineBeforeStatement{onAny(kinds)}
}

func (r blankLineBeforeStatement) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		switch t := f.At(i); {
		case !t.In(tokens.Set(r.onAny)),
			t.Is(token.While) && f.IsWhileOfDo(i),
			t.Is(token.Case) && f.IsEnumCase(i):
			continue
		}
		start := f.withCommentsBefore(i)
		i = f.PrevNonSpace(start)
		if f.endsStatementInLine(i) {
			f.blankLineBefore(start)
		}
	}
}

// withCommentsBefore gives the place of the first of the comments that are each on a line of their own
// right before a place, or that place.
func (f *file) withCommentsBefore(i int) int {
	for i > 0 {
		if space := f.At(i - 1); space.IsWhitespace() && strings.Count(space.Text, token.TextNewline) > 1 {
			break
		}
		before := f.PrevNonSpace(i)
		if !f.At(before).IsComment() {
			break
		}
		if space := f.At(before - 1); !space.IsWhitespace() || strings.Count(space.Text, token.TextNewline) != 1 {
			break
		}
		i = before
	}
	return i
}

// endsStatementInLine tells whether a statement ends at a place, or before the comments there on the
// same line.
func (f *file) endsStatementInLine(i int) bool {
	if !f.At(i).IsComment() {
		return f.At(i).In(bodyOrStatementEnds)
	}
	for i--; i >= 0; i-- {
		t := f.At(i)
		if t.HasNewline() {
			return false
		}
		if !t.IsWhitespace() && !t.IsComment() {
			return t.In(bodyOrStatementEnds)
		}
	}
	return false
}

func (f *file) blankLineBefore(i int) {
	space := f.At(i - 1)
	if !space.IsWhitespace() {
		f.Insert(i, tokens.Space(f.Newline+f.Newline))
		return
	}
	switch strings.Count(space.Text, token.TextNewline) {
	case 0:
		f.Set(i-1, tokens.Space(strings.TrimRight(space.Text, token.TextBlanks)+f.Newline+f.Newline))
	case 1:
		f.Set(i-1, tokens.Space(f.Newline+space.Text))
	}
}
