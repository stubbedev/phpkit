package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocTrimBlankLines struct{ onKind }

func (phpdocTrimBlankLines) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) {
		lines := b.Lines
		last := len(lines) - 1
		if summary := b.SummaryEnd(); summary >= 0 {
			after := slices.IndexFunc(lines[summary+1:], func(l docs.Line) bool { return l.HasTag() || l.IsUseful() || l.IsEnd() })
			removeRepeatedBlanks(lines, summary, summary+1+after)
			tag := firstTagOrEnd(lines)
			if end := lastUseful(lines, tag); end >= 0 && end != summary && tag != last {
				removeRepeatedBlanks(lines, end, tag)
			}
		}
		if end := lastUseful(lines, last); end >= 0 {
			removeRepeatedBlanks(lines, firstTagOrEnd(lines), end)
		}
	})
}

func firstTagOrEnd(lines []docs.Line) int {
	if at := slices.IndexFunc(lines, docs.Line.HasTag); at >= 0 {
		return at
	}
	return len(lines) - 1
}

// lastUseful gives the place of the last line before another that says anything, or None.
func lastUseful(lines []docs.Line, before int) int {
	for i := before - 1; i >= 0; i-- {
		if lines[i].IsUseful() {
			return i
		}
	}
	return tokens.None
}

func removeRepeatedBlanks(lines []docs.Line, from, to int) {
	isBlank := func(l docs.Line) bool { return !l.IsEnd() && !l.IsUseful() }
	for i := from + 1; i < to; i++ {
		if isBlank(lines[i]) && isBlank(lines[i+1]) {
			lines[i] = token.TextNone
		}
	}
}
