package ast

import (
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	linesSource      = "ab\ncd\n\nef"
	lineBreaksSource = "a\rb\r\nc\n\rd"
	utf16Source      = "aé😀b\nx\r\ny"
	errPosition      = "%d: %d:%d, want %v"
	errLineStarts    = "line starts of %q: %v, want %v"
	errEndOfLine     = "end of line %d: %d, want %d"
	errEmptySource   = "empty source has one line, got %v"
	errOffset        = "%d:%d: %d %v, want %d %v"
	errUTFPosition   = "UTF-%d position of %d: %d:%d, want %d:%d"
	errUTFOffset     = "UTF-%d offset of %d:%d: %d %v, want %d %v"
)

func TestLinesPosition(t *testing.T) {
	lines := NewLines(linesSource)
	for offset, want := range map[uint32][2]int{0: {0, 0}, 2: {0, 2}, 3: {1, 0}, 5: {1, 2}, 6: {2, 0}, 7: {3, 0}, 9: {3, 2}} {
		if line, col := lines.Position(offset); [2]int{line, col} != want {
			t.Errorf(errPosition, offset, line, col, want)
		}
	}
	src := lineBreaksSource
	if got, want := NewLines(src), (Lines{0, 2, 5, 7, 8}); !slices.Equal(got, want) {
		t.Errorf(errLineStarts, src, got, want)
	}
	for line, want := range []uint32{1, 3, 6, 7, 9} {
		if got, _ := NewLines(src).Offset(src, line, 99); got != want {
			t.Errorf(errEndOfLine, line, got, want)
		}
	}
	if got := NewLines(token.TextNone); len(got) != 1 {
		t.Errorf(errEmptySource, got)
	}
}

func TestLinesOffsetStaysOnItsLine(t *testing.T) {
	src := linesSource
	lines := NewLines(src)
	for _, c := range []struct {
		line, col int
		want      uint32
		inside    bool
	}{
		{0, 0, 0, true},
		{0, 2, 2, true},
		{0, 9, 2, true},
		{1, 1, 4, true},
		{2, 5, 6, true},
		{3, 9, 9, true},
		{4, 0, 9, false},
		{-1, 0, 0, false},
		{0, -1, 0, false},
	} {
		if got, inside := lines.Offset(src, c.line, c.col); got != c.want || inside != c.inside {
			t.Errorf(errOffset, c.line, c.col, got, inside, c.want, c.inside)
		}
	}
}

func TestLinesInUnits(t *testing.T) {
	src := utf16Source
	lines := NewLines(src)
	for bits, as := range map[int]struct {
		position func(string, uint32) (int, int)
		offset   func(string, int, int) (uint32, bool)
		// wide is how many units the character outside of the basic plane has.
		wide int
	}{
		16: {lines.UTF16Position, lines.UTF16Offset, 2},
		32: {lines.UTF32Position, lines.UTF32Offset, 1},
	} {
		for _, c := range []struct {
			offset    uint32
			line, col int
		}{
			{0, 0, 0},
			{1, 0, 1},
			{3, 0, 2},
			{7, 0, 2 + as.wide},
			{8, 0, 3 + as.wide},
			{9, 1, 0},
			{10, 1, 1},
			{12, 2, 0},
		} {
			if line, col := as.position(src, c.offset); line != c.line || col != c.col {
				t.Errorf(errUTFPosition, bits, c.offset, line, col, c.line, c.col)
			}
			if off, inside := as.offset(src, c.line, c.col); off != c.offset || !inside {
				t.Errorf(errUTFOffset, bits, c.line, c.col, off, inside, c.offset, true)
			}
		}
		for _, c := range []struct {
			line, col int
			want      uint32
			inside    bool
		}{
			{0, 99, 8, true},
			{1, 99, 10, true},
			{3, 0, uint32(len(src)), false},
			{-1, 0, 0, false},
		} {
			if off, inside := as.offset(src, c.line, c.col); off != c.want || inside != c.inside {
				t.Errorf(errUTFOffset, bits, c.line, c.col, off, inside, c.want, c.inside)
			}
		}
	}
	if off, inside := lines.UTF16Offset(src, 0, 3); off != 3 || !inside {
		t.Errorf(errUTFOffset, 16, 0, 3, off, inside, 3, true)
	}
}
