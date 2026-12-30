package csfixer

import (
	"iter"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/token"
)

// wordText is a text that patterns of PHP CS Fixer look for words in. They read it as UTF-8 when it is
// that, and otherwise as bytes of which only those of ASCII are in words.
type wordText struct {
	text  string
	valid bool
}

func newWordText(text string) wordText {
	return wordText{text: text, valid: utf8.ValidString(text)}
}

func (w wordText) runeAt(i int) (rune, int) {
	if i < len(w.text) && w.text[i] >= utf8.RuneSelf && w.valid {
		return utf8.DecodeRuneInString(w.text[i:])
	}
	if i < len(w.text) {
		return rune(w.text[i]), 1
	}
	return utf8.RuneError, 0
}

func (w wordText) isLetterOrDigit(r rune) bool {
	if r < utf8.RuneSelf {
		return token.IsLetterASCII(byte(r)) || token.IsDigit(byte(r))
	}
	return w.valid && (unicode.IsLetter(r) || unicode.IsNumber(r))
}

func (w wordText) isWord(r rune) bool {
	return r == token.CharUnderscore || w.isLetterOrDigit(r) || w.valid && unicode.In(r, unicode.Mn, unicode.Pc)
}

// wordEnd gives where the characters that \w has end from a place on.
func (w wordText) wordEnd(i int) int {
	for {
		r, size := w.runeAt(i)
		if size == 0 || !w.isWord(r) {
			return i
		}
		i += size
	}
}

// nameStarts gives the places where a name may start: those with neither a letter, a digit, a _, a $ nor
// a \ before them.
func (w wordText) nameStarts() iter.Seq[int] {
	return func(yield func(int) bool) {
		starts := true
		for i := 0; i < len(w.text); {
			if starts && !yield(i) {
				return
			}
			r, size := w.runeAt(i)
			starts = !strings.ContainsRune(notBeforeName, r) && !w.isLetterOrDigit(r)
			i += size
		}
	}
}

// hasNameAt tells whether the name, in any case, is what is at a place, and not the start of a longer one.
func (w wordText) hasNameAt(i int, name string) bool {
	end, ok := w.foldedEnd(i, name)
	if !ok {
		return false
	}
	after, size := w.runeAt(end)
	return size == 0 || after != token.CharUnderscore && !w.isLetterOrDigit(after)
}

func (w wordText) foldedEnd(i int, name string) (int, bool) {
	for at := 0; at < len(name); {
		r, size := w.runeAt(i)
		if size == 0 {
			return i, false
		}
		of, width := rune(name[at]), 1
		if w.valid {
			of, width = utf8.DecodeRuneInString(name[at:])
		}
		if r != of && !w.foldsTo(r, of) {
			return i, false
		}
		i += size
		at += width
	}
	return i, true
}

func (w wordText) foldsTo(a, b rune) bool {
	if !w.valid {
		return a < utf8.RuneSelf && b < utf8.RuneSelf && token.LowerASCII(byte(a)) == token.LowerASCII(byte(b))
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}

const notBeforeName = `$_\`
