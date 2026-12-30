package csfixer

import (
	"strings"
	"unicode"

	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

type phpdocToComment struct {
	onKind
	ignored           map[string]bool
	allowBeforeReturn bool
}

func newPhpdocToComment(o *options) fixer {
	r := phpdocToComment{onKind: onDoc, ignored: map[string]bool{}}
	for _, tag := range o.texts(optionIgnoredTags, nil, nil) {
		r.ignored[token.ToLowerASCII(tag)] = true
	}
	r.allowBeforeReturn = o.flag(optionAllowBeforeReturnStatement, false)
	return r
}

func (r phpdocToComment) fix(f *file) {
	for i := range f.Len() {
		doc := f.At(i)
		if !doc.Is(token.DocComment) || f.IsHeaderComment(i) || r.allowBeforeReturn && f.IsBeforeReturn(i) ||
			f.IsBeforeStructure(i) || r.hasIgnoredTag(doc.Text) {
			continue
		}
		text := strings.TrimLeft(doc.Text, token.TextBlockCommentStart)
		f.Set(i, doc.WithKind(token.Comment).WithText(token.TextBlockCommentStart+text))
	}
}

func (r phpdocToComment) hasIgnoredTag(doc string) bool {
	if len(r.ignored) == 0 {
		return false
	}
	for {
		_, rest, found := strings.Cut(doc, phpdoc.TextTagMark)
		if !found {
			return false
		}
		if r.ignored[token.ToLowerASCII(tagWord(rest))] {
			return true
		}
		doc = rest
	}
}

const tagWordJoins = "\\-"

// tagWord gives the letters, digits, _, \ and - that a text starts with up to the last end of a word.
func tagWord(text string) string {
	end := strings.IndexFunc(text, func(r rune) bool {
		return r > unicode.MaxASCII || !isWordRune(r) && !strings.ContainsRune(tagWordJoins, r)
	})
	if end < 0 {
		end = len(text)
	}
	if wordEnd(text, end) > end {
		return text[:strings.LastIndexAny(text[:end], tagWordJoins)+1]
	}
	return strings.TrimRight(text[:end], tagWordJoins)
}
