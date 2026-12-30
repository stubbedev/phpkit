package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type doctrineAnnotationIndentation struct {
	doctrineAnnotations
	mixedLines bool
}

func newDoctrineAnnotationIndentation(o *options) fixer {
	return doctrineAnnotationIndentation{newDoctrineAnnotations(o), o.flag(optionIndentMixedLines, false)}
}

func (r doctrineAnnotationIndentation) fix(f *file) {
	r.each(f, r.indent)
}

func (r doctrineAnnotationIndentation) indent(l doctrineTokens) doctrineTokens {
	var annotations []tokens.Span
	for i := 0; i < len(l); i++ {
		if l[i].kind != doctrineAt {
			continue
		}
		end := l.annotationEnd(i)
		if end == tokens.None {
			return l
		}
		annotations = append(annotations, tokens.Span{Start: i, End: end})
		i = end
	}
	level := 0
	for i, t := range l {
		if !t.isLineText() || !l.isAnnotationLine(i, annotations) {
			continue
		}
		opened, closed := l.lineBraces(i)
		both := opened == closed && opened > 0
		extra := 0
		if level > 0 && (opened < closed || both) {
			level--
			if r.mixedLines && l.endsAfterContent(i) {
				extra = 1
			}
		}
		l[i].text = indentDocLines(t.text, oneSpace+strings.Repeat(defaultIndent, level+extra))
		if opened > closed || both {
			level++
		}
	}
	return l
}

func (l doctrineTokens) isAnnotationLine(i int, annotations []tokens.Span) bool {
	return l.is(i+1, doctrineAt) ||
		slices.ContainsFunc(annotations, func(a tokens.Span) bool { return a.Start <= i && i <= a.End })
}

// lineBraces counts what the line after a place opens and does not close, and the other way around.
func (l doctrineTokens) lineBraces(i int) (opened, closed int) {
	for _, t := range l[i+1:] {
		switch {
		case t.isLineText():
			return opened, closed
		case t.opens():
			opened++
		case !t.closes():
		case opened > 0:
			opened--
		default:
			closed++
		}
	}
	return opened, closed
}

// endsAfterContent tells whether the line after a place starts with something else than what closes.
func (l doctrineTokens) endsAfterContent(i int) bool {
	for _, t := range l[i+1:] {
		if t.kind != doctrineText {
			return !t.closes()
		}
		if t.hasNewline() {
			break
		}
	}
	return false
}

// indentDocLines replaces the blanks at the end of a text, or before a last \n, that follow a line break
// and the * of a docblock.
func indentDocLines(text, indent string) string {
	out := rewrite{src: text}
	for {
		at := strings.IndexByte(text, token.CharNewline)
		if at < 0 {
			break
		}
		start := at + 1
		if star := start + spacesSize(text[start:]); star > start && star < len(text) && text[star] == token.CharAsterisk {
			start = star + 1
		}
		if end := start + spacesSize(text[start:]); atLastLine(text[end:]) {
			out.put(text[:start])
			out.put(indent)
			start = end
		} else {
			start = at + 1
			out.put(text[:start])
		}
		text = text[start:]
	}
	out.put(text)
	return out.text()
}

func spacesSize(text string) int {
	return len(text) - len(strings.TrimLeft(text, oneSpace))
}
