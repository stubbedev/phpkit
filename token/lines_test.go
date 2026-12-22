package token

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	lineBreakCases = "line_breaks.txt"
	lineCountCases = "line_counts.txt"
	errLineBreak   = "%q: %d %d, want %d %d"
	errLineCount   = "%q: %d lines, want %d"
)

func TestLineBreak(t *testing.T) {
	for _, c := range casefile.Fixed(t, lineBreakCases, 3) {
		s, wantAt, wantNext := c[0], casefile.Int(t, c[1]), casefile.Int(t, c[2])
		if at, next := LineBreak(s); at != wantAt || next != wantNext {
			t.Errorf(errLineBreak, s, at, next, wantAt, wantNext)
		}
	}
}

func TestNumLines(t *testing.T) {
	for _, c := range casefile.Fixed(t, lineCountCases, 2) {
		if got, want := NumLines(c[0]), casefile.Int(t, c[1]); got != want {
			t.Errorf(errLineCount, c[0], got, want)
		}
	}
}
