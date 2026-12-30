package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const defaultNamespaceBreaks = 2

type blankLinesBeforeNamespace struct {
	onKind
	least, most int
}

func newBlankLinesBeforeNamespace(o *options) fixer {
	least := o.number(optionMinLineBreaks, defaultNamespaceBreaks)
	most := o.number(optionMaxLineBreaks, defaultNamespaceBreaks)
	if least < 0 {
		o.refuse(optionIs, optionMinLineBreaks, least)
	}
	if most < least {
		o.refuse(optionIs, optionMaxLineBreaks, most)
	}
	return blankLinesBeforeNamespace{onKind: onKind(token.Namespace), least: least, most: most}
}

func (r blankLinesBeforeNamespace) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if f.At(i).Is(token.Namespace) {
			r.fixBefore(f, i)
		}
	}
}

func (r blankLinesBeforeNamespace) fixBefore(f *file, i int) {
	tag, breaks := f.breaksBefore(i)
	if breaks >= r.least && breaks <= r.most {
		return
	}
	before := f.At(i - 1)
	if r.most == 0 {
		if before.IsWhitespace() {
			f.Clear(i - 1)
		}
		if open := f.At(tag); open.HasNewline() {
			f.SetText(tag, strings.TrimRight(open.Text, tokens.Blanks)+oneSpace)
		}
		return
	}
	breaks = min(max(breaks, r.least), r.most)
	if tag != tokens.None {
		f.SetText(tag, strings.TrimRight(f.At(tag).Text, tokens.Blanks)+f.Newline)
		breaks--
	}
	lines := strings.Repeat(f.Newline, breaks)
	switch {
	case !before.IsWhitespace():
		if breaks > 0 {
			f.Insert(i, tokens.Space(lines))
		}
	case breaks == 0:
		f.Clear(i - 1)
	default:
		if line := strings.LastIndexByte(before.Text, token.CharNewline); line >= 0 {
			lines += before.Text[line+1:]
		}
		f.Set(i-1, tokens.Space(lines))
	}
}

// breaksBefore gives how many lines end in the white space before a place, and the place of the tag
// that is right before that, or None.
func (f *file) breaksBefore(i int) (tag, breaks int) {
	for at := i - 1; at >= max(i-2, 0); at-- {
		t := f.At(at)
		if t.Is(token.OpenTag) {
			if t.HasNewline() {
				breaks++
			}
			return at, breaks
		}
		if !t.Is(token.Whitespace) {
			break
		}
		breaks += strings.Count(t.Text, token.TextNewline)
	}
	return tokens.None, breaks
}
