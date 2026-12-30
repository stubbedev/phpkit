package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type methodArgumentSpace struct {
	onKind
	keepSpaces, afterHeredoc bool
	onMultiline, attributes  string
}

func newMethodArgumentSpace(o *options) fixer {
	return methodArgumentSpace{
		onKind:       onKind(token.LeftParen),
		keepSpaces:   o.flag(optionKeepMultipleSpacesAfterComma, false),
		afterHeredoc: o.flag(optionAfterHeredoc, false),
		onMultiline: o.choice(optionOnMultiline, valueEnsureFullyMultiline, valueIgnore, valueEnsureSingleLine,
			valueEnsureFullyMultiline, valueEnsureSingleLineForSingleArgument),
		attributes: o.choice(optionAttributePlacement, valueStandalone, valueIgnore, valueSameLine, valueStandalone),
	}
}

var (
	takesArguments = tokens.SetOf(token.List, token.Function, tokens.UseLambda, token.Fn, token.Class)
	nestedEnds     = tokens.SetOf(token.RightParen, tokens.ArrayBracketClose, token.RightBrace)
)

// fix goes only as far as the file had tokens before it, as the tool does.
func (r methodArgumentSpace) fix(f *file) {
	for i, n := 1, f.Len(); i < n; i++ {
		if !f.At(i).Is(token.LeftParen) {
			continue
		}
		before := f.At(f.Prev(i))
		if before.In(tokens.Keywords) && !before.In(takesArguments) {
			continue
		}
		if !r.separate(f, i) || before.Is(token.List) {
			continue
		}
		switch r.onMultiline {
		case valueEnsureFullyMultiline:
			r.breakLines(f, i)
		case valueEnsureSingleLineForSingleArgument:
			if end := f.BlockEnd(i); len(f.Arguments(i, end)) == 1 {
				f.unbreakArgument(i, end)
			} else {
				r.breakLines(f, i)
			}
		}
	}
}

// separate puts in the white space around commas and tells whether the arguments go over a line.
func (r methodArgumentSpace) separate(f *file, open int) bool {
	end := f.BlockEnd(open)
	multiline := false
	for _, i := range [...]int{f.edgeSpace(open, end, 1), f.edgeSpace(end, open, -1)} {
		if i != tokens.None && tokens.Newlines(f.At(i).Text) > 0 &&
			(r.onMultiline != valueEnsureSingleLine || !f.joinLines(i)) {
			multiline = true
		}
	}
	for i := end - 1; i > open; i-- {
		switch t := f.At(i); {
		case t.In(nestedEnds):
			i = f.BlockStart(i)
		case t.Is(token.Comma):
			r.spaceComma(f, i)
			multiline = multiline || startsLine(f.At(i+1))
		}
	}
	return multiline
}

func startsLine(t tokens.Token) bool {
	return t.IsWhitespace() && strings.Contains(t.Text, token.TextNewline)
}

// edgeSpace gives the first white space after a parenthesis, or before it, with only comments between.
func (f *file) edgeSpace(from, to, step int) int {
	for i := from + step; i != to-step; i += step {
		t := f.At(i)
		if t.IsWhitespace() {
			return i
		}
		if !t.IsComment() {
			break
		}
	}
	return tokens.None
}

// joinLines takes the line ends and the indentation out of white space, unless a line comment is before it.
func (f *file) joinLines(i int) bool {
	if before := f.At(i - 1); before.IsComment() && !strings.HasPrefix(before.Text, token.TextBlockCommentStart) {
		return false
	}
	f.EnsureSpaceAt(i, 0, unindented(f.At(i).Text))
	return true
}

func (r methodArgumentSpace) spaceComma(f *file, comma int) {
	if f.At(comma - 1).IsWhitespace() {
		before := f.At(f.PrevNonSpace(comma - 1))
		if !before.Is(token.Comma) && !before.IsComment() && (r.afterHeredoc || !before.Is(token.EndHeredoc)) {
			f.Clear(comma - 1)
		}
	}
	space := f.At(comma + 1)
	if !space.IsWhitespace() {
		if !f.isCommentAtLineEnd(comma + 1) {
			f.Insert(comma+1, tokens.Space(oneSpace))
		}
		return
	}
	text := space.Text
	if r.onMultiline == valueEnsureSingleLine {
		text = replaceNewlines(text, token.TextNone)
	}
	if (!r.keepSpaces || tokens.Newlines(text) > 0) && !f.isCommentAtLineEnd(comma+2) {
		text = strings.TrimLeft(text, token.TextBlanks)
	}
	if text == token.TextNone {
		text = oneSpace
	}
	f.Set(comma+1, tokens.Space(text))
}

func (f *file) isCommentAtLineEnd(i int) bool {
	after := f.At(i + 1)
	return f.At(i).IsComment() && after.IsWhitespace() && strings.IndexAny(after.Text, token.TextCRLF) == 0
}

var lineBreakHolders = tokens.SetOf(token.EncapsedAndWhitespace, token.InlineHTML, token.Whitespace)

// argumentIndent gives the indentation of the line that a parenthesis is in, and false when that line
// starts in text.
func (f *file) argumentIndent(open int) (string, bool) {
	i := f.PrevOf(open, lineBreakHolders)
	for i != tokens.None && !strings.Contains(f.At(i).Text, token.TextNewline) {
		i = f.PrevOf(i, lineBreakHolders)
	}
	if i == tokens.None {
		return token.TextNone, true
	}
	text := f.At(i).Text
	return text[strings.LastIndexByte(text, token.CharNewline)+1:], f.At(i).Is(token.Whitespace)
}

func (r methodArgumentSpace) breakLines(f *file, open int) {
	outer, known := f.argumentIndent(open)
	if !known {
		return
	}
	indent := outer + f.Indent
	end := f.BlockEnd(open)
	if f.At(end - 1).IsWhitespace() {
		f.EnsureSpaceAt(end-1, 0, f.Newline+outer)
	} else if f.EnsureSpaceAt(end, 0, f.Newline+outer) {
		end++
	}
	for i := end - 1; i > open; i-- {
		switch t := f.At(i); {
		case t.In(nestedEnds):
			i = f.BlockStart(i)
		case f.At(f.Next(i)).Is(token.RightParen):
		case t.Is(tokens.AttributeClose):
			r.placeAttribute(f, i, indent)
			i = f.BlockStart(i)
		case t.Is(token.Comma):
			f.breakAfter(i, indent)
		}
	}
	f.breakAfter(open, indent)
}

func (r methodArgumentSpace) placeAttribute(f *file, end int, indent string) {
	switch r.attributes {
	case valueStandalone:
		f.breakAfter(end, indent)
	case valueSameLine:
		f.joinLines(end + 1)
		f.EnsureSpaceAt(end+1, 0, oneSpace)
	}
}

func (f *file) breakAfter(i int, indent string) {
	if f.At(i + 1).IsComment() {
		return
	}
	if !f.At(i + 2).IsComment() {
		if !f.At(f.Next(i)).Is(token.RightParen) {
			f.EnsureSpaceAt(i+1, 0, f.Newline+indent)
		}
		return
	}
	next := f.Next(i + 2)
	if startsLine(f.At(next - 1)) {
		return
	}
	if f.At(next - 1).IsWhitespace() {
		f.Clear(next - 1)
	}
	f.EnsureSpaceAt(next, 0, f.Newline+indent)
}

func (f *file) unbreakArgument(open, end int) {
	if f.isArgumentMultiline(open, end) {
		return
	}
	for i := end - 1; i > open; i-- {
		if t := f.At(i); t.In(nestedEnds) {
			i = f.BlockStart(i)
		} else if t.IsWhitespace() {
			f.joinLines(i)
		}
	}
}

func (f *file) isArgumentMultiline(open, end int) bool {
	for i := open + 1; i < end; i++ {
		t := f.At(i)
		if t.IsComment() {
			return true
		}
		if i == open+1 || i == end-1 {
			continue
		}
		if t.In(nestedStarts) {
			i = f.BlockEnd(i)
		} else if startsLine(t) {
			return true
		}
	}
	return false
}
