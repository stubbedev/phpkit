package csfixer

import (
	"regexp"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noSuperfluousElseif struct{ onAny }

const patternLastLine = `((?:\r\n|[\n\v\f\r])[^\n]*)\n?$`

var (
	elseKinds = tokens.SetOf(token.Else, token.ElseIf)
	lastLine  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternLastLine) })
)

func (noSuperfluousElseif) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if f.isElseif(i) && f.isSuperfluousElse(i) {
			f.elseifToIf(i)
		}
	}
}

func (f *file) isElseif(i int) bool {
	t := f.At(i)
	return t.Is(token.ElseIf) || t.Is(token.Else) && f.At(f.Next(i)).Is(token.If)
}

func (f *file) elseifToIf(i int) {
	if f.At(i).Is(token.Else) {
		f.ClearMerging(i)
	} else {
		f.Set(i, tokens.Of(token.If))
	}
	line := f.lineStartBefore(i)
	if line == token.TextNone {
		return
	}
	switch before := f.At(i - 1); {
	case !before.IsWhitespace():
		f.Insert(i, tokens.Space(line))
	case !strings.ContainsAny(before.Text, lineEnds):
		f.Set(i-1, tokens.Space(line))
	}
}

// lineStartBefore gives the last end of a line in white space before a place, with the blanks after it.
func (f *file) lineStartBefore(i int) string {
	for i--; i > 0; i-- {
		if !f.At(i).Is(token.Whitespace) {
			continue
		}
		if line := lastLine().FindStringSubmatch(f.At(i).Text); line != nil {
			return line[1]
		}
	}
	return token.TextNone
}
