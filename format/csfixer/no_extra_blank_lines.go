package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noExtraBlankLines struct{ onAny }

// blankLinePlace is a kind of token and how the blank lines go that are extra there.
type blankLinePlace struct {
	kind token.Kind
	fix  func(f *file, i int)
}

var blankLinePlaces = map[string]blankLinePlace{
	valueAttribute:             {tokens.AttributeClose, (*file).noBlankLineAfterStatement},
	valueBreak:                 {token.Break, (*file).noBlankLineAfterStatement},
	valueCase:                  {token.Case, (*file).noBlankLineAfterCase},
	valueComma:                 {token.Comma, (*file).noBlankLineAfterStatement},
	valueContinue:              {token.Continue, (*file).noBlankLineAfterStatement},
	valueCurlyBraceBlock:       {token.LeftBrace, (*file).noBlankLineAtEdges},
	valueDefault:               {token.Default, (*file).noBlankLineAfterStatement},
	valueExtra:                 {token.Whitespace, (*file).oneBlankLine},
	valueParenthesisBraceBlock: {token.LeftParen, (*file).noBlankLineAtEdges},
	valueReturn:                {token.Return, (*file).noBlankLineAfterStatement},
	valueSquareBraceBlock:      {tokens.ArrayBracketOpen, (*file).noBlankLineAtEdges},
	valueSwitch:                {token.Switch, (*file).noBlankLineAfterStatement},
	valueThrow:                 {token.Throw, (*file).noBlankLineAfterThrow},
	valueUse:                   {token.Use, (*file).noBlankLineBetweenUses},
	valueUseTrait:              {tokens.UseTrait, (*file).noBlankLineBetweenUses},
}

var blankLineFixes = func() map[token.Kind]func(f *file, i int) {
	fixes := make(map[token.Kind]func(f *file, i int), len(blankLinePlaces))
	for _, p := range blankLinePlaces {
		fixes[p.kind] = p.fix
	}
	return fixes
}()

func newNoExtraBlankLines(o *options) fixer {
	var kinds tokens.Set
	for _, name := range o.texts(optionTokens, []string{valueExtra}, slices.Sorted(maps.Keys(blankLinePlaces))) {
		kinds = kinds.With(blankLinePlaces[name].kind)
	}
	return noExtraBlankLines{onAny(kinds)}
}

func (r noExtraBlankLines) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if kind := f.At(i).Kind; tokens.Set(r.onAny).Has(kind) {
			blankLineFixes[kind](f, i)
		}
	}
}

func (f *file) noBlankLineBetweenUses(i int) {
	end := f.NextOf(i, statementEnds)
	if !f.At(end).Is(token.Semicolon) {
		return
	}
	next := f.Next(end)
	if f.At(next).Is(f.At(i).Kind) && f.goesOverLine(i+1, next) {
		f.noBlankLineAfterLine(end)
	}
}

func (f *file) goesOverLine(start, end int) bool {
	for i := start; i <= end; i++ {
		if tokens.Newlines(f.At(i).Text) > 0 {
			return true
		}
	}
	return false
}

func (f *file) oneBlankLine(i int) {
	lines := 2
	if before := f.At(i - 1); before.Is(token.OpenTag) && tokens.Newlines(before.Text) > 0 {
		lines = 1
	}
	space := f.At(i).Text
	count, kept, last := 0, 0, 0
	for at := 0; at < len(space); count++ {
		if count == lines {
			kept = at
		}
		last = at
		at += lineSize(space[at:])
	}
	if count > lines {
		f.SetText(i, space[:kept]+strings.TrimRight(space[last:], token.TextCRLF))
	}
}

// lineSize gives how long the first line of white space is with its end.
func lineSize(space string) int {
	if end := strings.IndexByte(space, token.CharNewline); end >= 0 {
		return end + 1
	}
	if end := strings.LastIndexByte(space, token.CharCarriageReturn); end >= 0 {
		return end + 1
	}
	return len(space)
}

func (f *file) noBlankLineAfterStatement(i int) {
	for at := i - 1; at > 0; at-- {
		t := f.At(at)
		if t.Is(token.Function) && f.IsLambda(at) || t.Is(token.Class) && f.IsAnonymousClass(at) || t.In(arrayBrackets) {
			return
		}
		if t.IsWhitespace() && t.HasNewline() {
			break
		}
	}
	f.noBlankLineAfterLine(i)
}

var caseHolders = tokens.SetOf(token.Switch, token.Enum)

func (f *file) noBlankLineAfterCase(i int) {
	if f.At(f.PrevOf(i, caseHolders)).Is(token.Switch) {
		f.noBlankLineAfterLine(i)
	}
}

func (f *file) noBlankLineAfterThrow(i int) {
	before := f.Prev(i)
	if f.At(before).In(needNoSemicolon) && (!f.At(before).Is(token.Colon) || f.IsSwitchColon(before)) {
		f.noBlankLineAfterStatement(i)
	}
}

func (f *file) noBlankLineAtEdges(open int) {
	for i := f.BlockEnd(open) - 1; i >= open; i-- {
		if f.At(i).HasNewline() {
			f.noBlankLineAfterLine(i)
			f.noBlankLineAfterLine(open)
			return
		}
	}
}

func (f *file) noBlankLineAfterLine(i int) {
	for depth := 0; ; i++ {
		if !f.Has(i) {
			return
		}
		t := f.At(i)
		if t.Is(token.LeftParen) {
			depth++
			continue
		}
		if t.Is(token.RightParen) {
			depth--
			if depth < 0 {
				return
			}
			continue
		}
		if t.Is(token.RightBrace) || t.HasNewline() {
			break
		}
	}
	for ; f.Has(i) && f.At(i).IsWhitespace(); i++ {
		if t := f.At(i); t.HasNewline() {
			f.SetText(i, f.Newline+tokens.TrailingIndent(t.Text))
		}
	}
}
