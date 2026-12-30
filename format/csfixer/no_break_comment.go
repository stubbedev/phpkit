package csfixer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	defaultNoBreak = "no break"
	// noBreakPattern has what \s is in a pattern of PHP with the flag u.
	noBreakPattern = `(?i)^(?://|#)[\s\x0B\x{85}\x{180E}\pZ]*%[1]s|/\*\*?[\s\x0B\x{85}\x{180E}\pZ]*%[1]s(?:[\s\x0B\x{85}\x{180E}\pZ]+.*)*\*/$`
)

type noBreakComment struct {
	onKind
	text    string
	pattern *regexp.Regexp
}

func newNoBreakComment(o *options) fixer {
	text := o.text(optionCommentText, defaultNoBreak)
	if strings.ContainsFunc(text, isLineEnd) {
		o.refuse(optionIs, optionCommentText, text)
	}
	text = strings.TrimRight(text, tokens.Blanks)
	return noBreakComment{
		onKind:  onKind(token.Switch),
		text:    text,
		pattern: regexp.MustCompile(fmt.Sprintf(noBreakPattern, regexp.QuoteMeta(text))),
	}
}

var (
	withCondition = tokens.SetOf(token.For, token.Foreach, token.While, token.If, token.ElseIf, token.Switch,
		token.Function, token.Match)
	nestedInCase   = withCondition.With(token.Else, token.Do, token.Class)
	leavesCase     = tokens.SetOf(token.Break, token.Continue, token.Return, token.Exit, token.Goto)
	statementStart = tokens.SetOf(token.LeftBrace, token.Semicolon, token.RightBrace, token.OpenTag)
	silentInCase   = tokens.SetOf(token.Comment, token.Whitespace)
)

func (r noBreakComment) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		switch t := f.At(i); {
		case t.Is(token.Case) && !f.IsEnumCase(i),
			t.Is(token.Default) && !f.At(f.Next(i)).Is(token.DoubleArrow):
			r.fixCase(f, f.NextOf(i, colonOrSemicolon))
		}
	}
}

func (r noBreakComment) fixCase(f *file, head int) {
	empty, falls := true, true
	comment := tokens.None
	for i := head + 1; i < f.Len(); i++ {
		switch t := f.At(i); {
		case t.In(nestedInCase):
			empty = false
			i = f.nestedEnd(i)
		case t.In(leavesCase):
			falls = false
		case t.Is(token.Throw):
			if before := f.Prev(i); before == head || f.At(before).In(statementStart) {
				falls = false
			}
		case t.In(switchEnds):
			f.removeNoBreak(comment)
			return
		case t.IsComment() && r.pattern.MatchString(t.Text):
			comment = i
		case t.In(caseLabels):
			if empty || !falls {
				f.removeNoBreak(comment)
				return
			}
			r.markFall(f, comment, i)
			return
		case !t.In(silentInCase):
			empty = false
		}
	}
}

// markFall makes sure that the comment is right before the case at a place, given where there is one
// already, or None.
func (r noBreakComment) markFall(f *file, comment, next int) {
	if comment != tokens.None && f.PrevNonSpace(next) == comment {
		f.SetText(comment, replaceFold(f.At(comment).Text, r.text))
		f.startLineAt(comment)
		return
	}
	f.removeNoBreak(comment)
	f.insertNoBreak(next, tokens.Token{Kind: token.Comment, Text: token.TextLineComment + oneSpace + r.text})
}

// replaceFold writes a word as it is given wherever the text has it in another case.
func replaceFold(text, word string) string {
	if word == token.TextNone {
		return text
	}
	var out strings.Builder
	for i := 0; i < len(text); {
		if token.HasPrefixFold(text[i:], word) {
			out.WriteString(word)
			i += len(word)
			continue
		}
		out.WriteByte(text[i])
		i++
	}
	return out.String()
}

func (f *file) insertNoBreak(i int, comment tokens.Token) {
	at := f.startLineAt(i)
	space := f.At(at)
	lines := strings.Count(space.Text, f.Newline)
	if before := f.At(at - 1); space.Is(token.OpenTag) && tokens.Newlines(space.Text) > 0 {
		lines++
	} else if before.Is(token.OpenTag) && tokens.Newlines(before.Text) > 0 {
		lines++
		if tokens.Newlines(space.Text) == 0 {
			f.SetText(at, f.Newline+space.Text)
		}
	}
	if lines > 1 {
		start, end := lastLineBreak(space.Text)
		f.SetText(at, space.Text[:start]+f.Newline+f.DetectIndent(at-1))
		at++
		f.Insert(at, tokens.Space(space.Text[start:end]))
	}
	f.Insert(at, comment)
	f.startLineAt(at)
}

// lastLineBreak gives the span of the last end of a line in white space with the blanks after it,
// where one more \n may follow, as at the end of a pattern of PHP, or None.
func lastLineBreak(space string) (start, end int) {
	for i := range len(space) {
		size := tokens.NewlineSize(space[i:])
		if size == 0 {
			continue
		}
		end := docs.SkipBlanks(space, i+size)
		if rest := space[end:]; rest == token.TextNone || rest == token.TextNewline {
			return i, end
		}
	}
	return tokens.None, tokens.None
}

// startLineAt makes the token at a place the first of its line and gives the place of the white space
// before it.
func (f *file) startLineAt(i int) int {
	indent := f.DetectIndent(i)
	before := f.At(i - 1)
	if !before.Is(token.Whitespace) {
		space := f.Newline + indent
		if before.Is(token.OpenTag) {
			space = indent
			if tokens.Newlines(before.Text) == 0 {
				f.SetText(i-1, strings.TrimRightFunc(before.Text, docs.IsSpace)+f.Newline)
			}
		}
		if space == token.TextNone {
			return i - 1
		}
		f.Insert(i, tokens.Space(space))
		return i
	}
	if tokens.Newlines(before.Text) == 0 {
		space := f.Newline + indent
		if tag := f.At(i - 2); tag.Is(token.OpenTag) && tokens.Newlines(tag.Text) > 0 {
			space = indent
		}
		f.Set(i-1, tokens.Space(space))
	}
	return i - 1
}

func (f *file) removeNoBreak(i int) {
	if i == tokens.None {
		return
	}
	if f.At(f.PrevNonSpace(i)).Is(token.OpenTag) {
		if space := f.At(i + 1); space.Is(token.Whitespace) {
			text := space.Text
			if size := tokens.NewlineSize(text); size > 0 {
				text = text[docs.SkipBlanks(text, size):]
			}
			f.EnsureSpaceAt(i+1, 0, text)
		}
	} else if space := f.At(i - 1); space.Is(token.Whitespace) {
		if start, _ := lastLineBreak(space.Text); start != tokens.None {
			f.EnsureSpaceAt(i-1, 0, space.Text[:start])
		}
	}
	f.ClearMerging(i)
}

// nestedEnd gives where the structure ends that starts at a place.
func (f *file) nestedEnd(i int) int {
	kind := f.At(i).Kind
	if withCondition.Has(kind) {
		i = f.afterCondition(i)
	} else if open := f.Next(i); kind == token.Class && f.At(open).Is(token.LeftParen) {
		i = f.BlockEnd(open)
	}
	if kind == token.Function {
		i = f.NextOf(i, leftBrace)
	} else {
		i = f.Next(i)
	}
	if !f.At(i).Is(token.LeftBrace) {
		return f.mustNextOf(i, semicolon)
	}
	i = f.BlockEnd(i)
	if kind == token.Do {
		return f.mustNextOf(f.afterCondition(i), semicolon)
	}
	return i
}
