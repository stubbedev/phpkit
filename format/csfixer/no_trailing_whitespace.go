package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noTrailingWhitespace struct{ always }

func (noTrailingWhitespace) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		t := f.At(i)
		if t.Is(token.OpenTag) {
			f.trimOpenTag(i)
			continue
		}
		if !t.IsWhitespace() {
			continue
		}
		if tokens.Newlines(t.Text) == 0 && f.Has(i+1) {
			continue
		}
		before := f.At(i - 1)
		f.SetText(i, trimLines(t.Text, before.Is(token.OpenTag) && tokens.Newlines(before.Text) > 0))
	}
}

func (f *file) trimOpenTag(i int) {
	tag, next := f.At(i).Text, f.At(i+1)
	if !next.Is(token.Whitespace) || strings.TrimRight(tag, token.TextBlanks) == tag {
		return
	}
	size := tokens.NewlineSize(next.Text)
	if size == 0 {
		return
	}
	f.SetText(i, tag[:len(tag)-1]+next.Text[:size])
	f.EnsureSpaceAt(i+1, 0, next.Text[size:])
}

// trimLines takes the blanks away from the end of what is before the first end of a line and between
// others, unless all of it is blank. The first line stays when keepFirst.
func trimLines(space string, keepFirst bool) string {
	out := rewrite{src: space}
	for first := true; space != token.TextNone; first = false {
		end := strings.IndexAny(space, lineEnds)
		if end < 0 {
			end = len(space)
		}
		line := space[:end]
		if trimmed := strings.TrimRight(line, token.TextBlanks); first && !keepFirst || trimmed != token.TextNone {
			line = trimmed
		}
		breaks := len(space) - len(strings.TrimLeft(space[end:], lineEnds))
		out.put(line)
		out.put(space[end:breaks])
		space = space[breaks:]
	}
	return out.text()
}
