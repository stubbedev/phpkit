package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocTrim struct{ onKind }

func (phpdocTrim) fix(f *file) {
	f.eachDoc(func(doc string) string { return trimDocEnd(trimDocStart(doc)) })
}

// emptyDocLine gives where a line ends that starts at the end of the one before and has at most a *.
func emptyDocLine(s string, i int) int {
	size := tokens.NewlineSize(s[i:])
	if size == 0 {
		return tokens.None
	}
	i = docs.SkipBlanks(s, i+size)
	if i < len(s) && s[i] == token.CharAsterisk && !strings.HasPrefix(s[i:], token.TextBlockCommentEnd) {
		i = docs.SkipBlanks(s, i+1)
	}
	if i < len(s) && tokens.NewlineSize(s[i:]) == 0 {
		return tokens.None
	}
	return i
}

// trimDocStart takes out the lines that say nothing before the first that does. When none does, the last
// one with a * stays.
func trimDocStart(doc string) string {
	start := len(token.TextDocCommentStart)
	keep := start
	for at := start; ; {
		end := emptyDocLine(doc, at)
		if end < 0 {
			return doc[:start] + doc[at:]
		}
		if strings.IndexByte(doc[at:end], token.CharAsterisk) >= 0 {
			keep = at
		}
		if size := tokens.NewlineSize(doc[end:]); strings.HasPrefix(doc[docs.SkipBlanks(doc, end+size):], token.TextBlockCommentEnd) {
			return doc[:start] + doc[keep:]
		}
		at = end
	}
}

// trimDocEnd takes out the lines that say nothing after the last that does. When none does, the first
// one with a * stays.
func trimDocEnd(doc string) string {
	last := strings.LastIndexAny(doc, lineEnds)
	if last < 0 || doc[docs.SkipBlanks(doc, last+1):] != token.TextBlockCommentEnd {
		return doc
	}
	last = lineBreakStart(doc, last)
	keep := last
	for end := last; ; {
		start := strings.LastIndexAny(doc[:end], lineEnds)
		if start < 0 {
			return doc[:keep] + doc[last:]
		}
		start = lineBreakStart(doc, start)
		if emptyDocLine(doc, start) != end {
			return doc[:end] + doc[last:]
		}
		if strings.IndexByte(doc[start:end], token.CharAsterisk) >= 0 {
			keep = end
		}
		end = start
	}
}

// lineBreakStart gives the place of the \r before the \n at a place, or the place when there is none.
func lineBreakStart(doc string, at int) int {
	if doc[at] == token.CharNewline && at > 0 && doc[at-1] == token.CharCarriageReturn {
		return at - 1
	}
	return at
}
