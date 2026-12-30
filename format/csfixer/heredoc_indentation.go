package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type heredocIndentation struct {
	onKind
	deeper bool
}

func newHeredocIndentation(o *options) fixer {
	deeper := o.choice(optionIndentation, valueStartPlusOne, valueStartPlusOne, valueSameAsStart) == valueStartPlusOne
	return heredocIndentation{onKind(token.StartHeredoc), deeper}
}

var (
	heredocStarts = tokens.SetOf(token.StartHeredoc)
	heredocTexts  = tokens.SetOf(token.EncapsedAndWhitespace, token.Whitespace)
)

func (r heredocIndentation) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.EndHeredoc) {
			continue
		}
		start := f.PrevOf(i, heredocStarts)
		indent := f.DetectIndent(start)
		if r.deeper {
			indent += f.Indent
		}
		f.indentHeredoc(start, i, indent)
		i = start
	}
}

func (f *file) indentHeredoc(start, end int, indent string) {
	marker := f.At(end).Text
	old := marker[:blanksSize(marker)]
	f.SetText(end, indent+marker[len(old):])
	first := start + 1
	if first == end {
		return
	}
	for i := end - 1; i >= first; i-- {
		if t := f.At(i); t.In(heredocTexts) {
			f.SetText(i, reindentedLines(t.Text, old, indent, i == end-1))
		}
	}
	t := f.At(first)
	if !t.Is(token.EncapsedAndWhitespace) {
		if indent != token.TextNone {
			f.Insert(first, tokens.Token{Kind: token.EncapsedAndWhitespace, Text: indent})
		}
		return
	}
	if rest, ok := strings.CutPrefix(t.Text, old); ok && strings.IndexByte(lineBreakChars, t.Text[0]) < 0 {
		f.SetText(first, indent+rest)
	} else if !ok {
		f.SetText(first, t.Text[newWordText(t.Text).blankEnd(0):])
	}
}

// reindentedLines gives the text with another indent for each line that starts in it and is not empty.
// One that has not the old indent loses its blanks.
func reindentedLines(text, old, indent string, isLast bool) string {
	w, out, kept := newWordText(text), rewrite{src: text}, 0
	for i := 0; i < len(text); {
		r, size := w.runeAt(i)
		i += size
		if !isLineEnd(r) {
			continue
		}
		if !strings.HasPrefix(text[i:], old) {
			out.put(text[kept:i])
			i = w.blankEnd(i)
			kept = i
			continue
		}
		line := i + len(old)
		if next, size := w.runeAt(line); size > 0 && isLineEnd(next) || size == 0 && isLast && old == token.TextNone {
			continue
		}
		out.put(text[kept:i])
		out.put(indent)
		i, kept = line, line
	}
	out.put(text[kept:])
	return out.text()
}
