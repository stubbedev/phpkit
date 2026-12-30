package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type alignMultilineComment struct {
	onAny
	allMultiline bool
}

func newAlignMultilineComment(o *options) fixer {
	kinds := tokens.Comments
	of := o.choice(optionCommentType, valuePhpdocsOnly, valuePhpdocsOnly, valuePhpdocsLike, valueAllMultiline)
	if of == valuePhpdocsOnly {
		kinds = tokens.SetOf(token.DocComment)
	}
	return alignMultilineComment{onAny: onAny(kinds), allMultiline: of == valueAllMultiline}
}

func (r alignMultilineComment) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.In(tokens.Set(r.onAny)) || tokens.Newlines(t.Text) == 0 {
			continue
		}
		indent, ok := f.commentIndent(i)
		if !ok || t.Is(token.Comment) && !r.allMultiline && !isDocLike(t.Text) {
			continue
		}
		f.SetText(i, f.alignStars(t, indent))
	}
}

// commentIndent gives the blanks that are before the comment at a place on its line, and false when
// something else is there.
func (f *file) commentIndent(i int) (string, bool) {
	i--
	space := token.TextNone
	if t := f.At(i); t.IsWhitespace() {
		space = t.Text
		i--
	}
	if tag := f.At(i); tag.Is(token.OpenTag) {
		space = tag.Text[len(strings.TrimRight(tag.Text, tokens.Blanks)):] + space
	}
	body := strings.TrimSuffix(space, token.TextNewline)
	if at := strings.LastIndexAny(body, lineEnds); at >= 0 {
		return body[at+1:], true
	}
	return token.TextNone, body != space
}

// isDocLike tells whether each line but the first starts with a *.
func isDocLike(comment string) bool {
	for i := 0; i < len(comment); {
		size := tokens.NewlineSize(comment[i:])
		if size == 0 {
			i++
			continue
		}
		i += size
		if tokens.NewlineSize(comment[i:]) > 0 {
			return false
		}
		if at := docs.SkipSpaces(comment, i); at < len(comment) && comment[at] != token.CharAsterisk {
			return false
		}
	}
	return true
}

func (f *file) alignStars(comment tokens.Token, indent string) string {
	var out strings.Builder
	rest := comment.Text
	for first := true; ; first = false {
		end := strings.IndexAny(rest, lineEnds)
		line := rest
		if end >= 0 {
			line = rest[:end]
		}
		if !first {
			out.WriteString(f.Newline)
			line = alignStar(line, indent, comment.Is(token.DocComment))
		}
		out.WriteString(line)
		if end < 0 {
			return out.String()
		}
		rest = rest[end+tokens.NewlineSize(rest[end:]):]
	}
}

func alignStar(line, indent string, isDoc bool) string {
	text := strings.TrimLeft(line, tokens.Blanks)
	switch {
	case strings.IndexByte(text, token.CharAsterisk) == 0:
		return indent + oneSpace + text
	case !isDoc:
		return line
	case text == token.TextNone:
		return indent + docLineStart
	default:
		return indent + docLineText + text
	}
}
