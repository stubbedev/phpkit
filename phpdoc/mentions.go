package phpdoc

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagSee    = TextTagMark + "see"
	tagLink   = TextTagMark + "link"
	tagUses   = TextTagMark + "uses"
	tagUsedBy = TextTagMark + "used-by"
	tagCovers = TextTagMark + "covers"
)

var mentioning = [...]string{tagSee, tagLink, tagUses, tagUsedBy, tagCovers}

// Mention is what a tag like @see or {@link} points at: a class, with Member one of its members,
// which has its $ if it is a property, or else a function. Nothing tells whether that exists.
type Mention struct {
	Name, Member ast.Span
	Call         bool
}

// Mentions gives what the comment at a place of src points at with @see, @link, @uses, @used-by
// and @covers, also within its prose.
func Mentions(src string, comment ast.Span) iter.Seq[Mention] {
	return func(yield func(Mention) bool) {
		text := comment.Text(src)
		for at := 0; ; {
			next := strings.IndexByte(text[at:], token.CharAt)
			if next < 0 {
				return
			}
			at += next
			start, ok := pointsFrom(text[at:])
			if !ok {
				at++
				continue
			}
			at += start
			if m, ok := mentionAt(src[:comment.End], comment.Start+uint32(at)); ok && !yield(m) {
				return
			}
		}
	}
}

// pointsFrom tells where that starts which a tag points at.
func pointsFrom(text string) (int, bool) {
	for _, tag := range mentioning {
		rest, ok := strings.CutPrefix(text, tag)
		if named := strings.TrimLeft(rest, token.TextSpaces); ok && len(named) < len(rest) {
			return len(text) - len(named), true
		}
	}
	return 0, false
}

func mentionAt(src string, at uint32) (Mention, bool) {
	name := nameAt(src, at)
	m := Mention{Name: name}
	end := name.End
	if rest, ok := strings.CutPrefix(src[end:], token.TextDoubleColon); ok {
		end += uint32(len(token.TextDoubleColon))
		from := end
		if strings.HasPrefix(rest, token.TextVariablePrefix) {
			from += uint32(len(token.TextVariablePrefix))
		}
		member := nameAt(src, from)
		if member.Start == member.End {
			return m, false
		}
		m.Member, end = ast.Span{Start: end, End: member.End}, member.End
	}
	m.Call = strings.HasPrefix(src[end:], token.TextLeftParen)
	return m, name.Start < name.End && (end == uint32(len(src)) || src[end] != token.CharColon)
}

// nameAt gives a name at a place, which may have namespaces.
func nameAt(src string, at uint32) ast.Span {
	end := at
	for end < uint32(len(src)) && (lexer.IsLabelChar(src[end]) || src[end] == token.CharBackslash) {
		end++
	}
	return ast.Span{Start: at, End: end}
}
