package csfixer

import (
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/token"
)

// blankEnd gives where the characters that \h has end from a place on.
func (w wordText) blankEnd(i int) int {
	for {
		r, size := w.runeAt(i)
		if size == 0 || !docs.IsBlank(r) {
			return i
		}
		i += size
	}
}

// newlineSize gives how long the \R at a place is.
func (w wordText) newlineSize(i int) int {
	if strings.HasPrefix(w.text[i:], token.TextCRLF) {
		return len(token.TextCRLF)
	}
	if r, size := w.runeAt(i); isLineEnd(r) {
		return size
	}
	return 0
}

// isSpace tells whether a character is \s in a pattern.
func (w wordText) isSpace(r rune) bool {
	return docs.IsSpace(r) && (w.valid || r < utf8.RuneSelf)
}

// withNewlines gives a text with the same end for all of its lines.
func withNewlines(text, newline string) string {
	w, out, kept := newWordText(text), rewrite{src: text}, 0
	for i := 0; i < len(text); {
		if end := w.newlineSize(i); end > 0 {
			out.put(text[kept:i])
			out.put(newline)
			i += end
			kept = i
			continue
		}
		_, size := w.runeAt(i)
		i += size
	}
	out.put(text[kept:])
	return out.text()
}

// withoutTrailingBlanks takes away the blanks that are before the end of a line.
func withoutTrailingBlanks(text string, ends func(w wordText, i int) bool) string {
	w, out, kept := newWordText(text), rewrite{src: text}, 0
	for i := 0; i < len(text); {
		end := w.blankEnd(i)
		if end == i {
			_, size := w.runeAt(i)
			i += size
			continue
		}
		if ends(w, end) {
			out.put(text[kept:i])
			kept = end
		}
		i = end
	}
	out.put(text[kept:])
	return out.text()
}

func beforeNewline(w wordText, i int) bool {
	return i < len(w.text) && w.newlineSize(i) > 0
}

func beforeNewlineOrEnd(w wordText, i int) bool {
	return i == len(w.text) || beforeNewline(w, i)
}
