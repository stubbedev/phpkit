package layout

import (
	"strings"
	"unicode"

	"github.com/stubbedev/phpkit/token"
)

const (
	textTab           = "\t"
	textComma         = ","
	lineEnds          = token.TextNewline + "\r"
	variationText     = '\ufe0e'
	variationEmoji    = '\ufe0f'
	zeroWidthJoiner   = '\u200d'
	threeColumns      = '\u17d8'
	firstSkinTone     = '\U0001f3fb'
	lastSkinTone      = '\U0001f3ff'
	nameOfGod         = "الله"
	oneColumn         = "_"
	khmerJoiner       = '\u17d2'
	firstKhmer        = '\u1780'
	lastKhmer         = '\u17af'
	emojiWidth        = 2
	threeColumnsWidth = 3
)

func isPlain(s string) bool {
	for i := range len(s) {
		if s[i] < token.CharSpace || s[i] > token.CharTilde {
			return false
		}
	}
	return true
}

func IsBlank(c byte) bool { return c == token.CharSpace || c == token.CharTab }

func IsSpace(c byte) bool { return IsBlank(c) || token.IsLineBreak(c) }

func hasLineBreak(s string) bool { return strings.ContainsAny(s, lineEnds) }

// Width gives how many columns the last line of a text takes, as the crate unicode-width counts them.
func Width(s string) int {
	if isPlain(s) {
		return len(s)
	}
	s = s[strings.LastIndexAny(s, lineEnds)+1:]
	if isPlain(s) {
		return len(s)
	}
	if strings.Contains(s, nameOfGod) {
		s = strings.ReplaceAll(s, nameOfGod, oneColumn)
	}
	width, last, joins, afterLam := 0, 0, false, false
	previous := unicode.ReplacementChar
	for _, r := range s {
		size := widthOf(r)
		switch {
		case r == variationEmoji && unicode.Is(widened, previous), isTone(r) && unicode.Is(toned, previous):
			width += emojiWidth - last
			last = emojiWidth
		case r == variationText && unicode.Is(narrowed, previous):
			width += 1 - last
			last = 1
		case joins && last == emojiWidth && unicode.Is(joined, r),
			previous == khmerJoiner && r >= firstKhmer && r <= lastKhmer,
			afterLam && unicode.Is(alef, r):
		case size > 0:
			width += size
			last = size
		}
		if joins = r == zeroWidthJoiner; !joins {
			previous = r
		}
		afterLam = unicode.Is(lam, r) || afterLam && unicode.In(r, unicode.Mn, unicode.Me)
	}
	return width
}

// lam and alef have the Arabic letters that are written as one sign when an alef follows a lam.
var (
	lam = &unicode.RangeTable{R16: []unicode.Range16{
		{Lo: 0x0644, Hi: 0x0644, Stride: 1},
		{Lo: 0x06b5, Hi: 0x06b8, Stride: 1},
		{Lo: 0x076a, Hi: 0x076a, Stride: 1},
		{Lo: 0x08a6, Hi: 0x08a6, Stride: 1},
		{Lo: 0x08c7, Hi: 0x08c7, Stride: 1},
	}}
	alef = &unicode.RangeTable{R16: []unicode.Range16{
		{Lo: 0x0622, Hi: 0x0623, Stride: 1},
		{Lo: 0x0625, Hi: 0x0627, Stride: 2},
		{Lo: 0x0671, Hi: 0x0673, Stride: 1},
		{Lo: 0x0675, Hi: 0x0675, Stride: 1},
		{Lo: 0x0773, Hi: 0x0774, Stride: 1},
	}}
)

func isTone(r rune) bool { return r >= firstSkinTone && r <= lastSkinTone }

func widthOf(r rune) int {
	switch {
	case r == threeColumns:
		return threeColumnsWidth
	case unicode.Is(zeroWidth, r):
		return 0
	case unicode.Is(doubleWidth, r):
		return emojiWidth
	default:
		return 1
	}
}

// ColumnAfter gives the column behind a text that starts at one, with the stops of its tabs.
func ColumnAfter(s string, column, tabWidth int) int {
	if at := strings.LastIndexAny(s, lineEnds); at >= 0 {
		s, column = s[at+1:], 0
	}
	for {
		before, rest, found := strings.Cut(s, textTab)
		column += Width(before)
		if !found {
			return column
		}
		if tabWidth > 0 {
			column += tabWidth - column%tabWidth
		}
		s = rest
	}
}
