package csfixer

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagTypeAnnotation = "annotation"
	tagTypeInline     = "inline"
	patternAnyTag     = patternAnyCase + "\\{?@(?:"
)

var annotationTags = []string{
	tagAPI, tagAuthor, tagCopyright, tagDeprecated, tagExample, token.TextGlobal, tagInheritdoc,
	tagInternal, tagLicense, docs.TagMethod, tagPackage, docs.TagParam, docs.TagProperty, docs.TagReturn, tagSee,
	token.TextSince, docs.TagThrows, tagTodo, tagUses, docs.TagVar, tagVersion,
}

type phpdocTagType struct {
	onKind
	inline map[string]bool
	tags   *regexp.Regexp
}

func newPhpdocTagType(o *options) fixer {
	r := phpdocTagType{onKind: onDoc, inline: map[string]bool{}}
	table := o.table(optionTags)
	if table == nil {
		for _, tag := range annotationTags {
			r.inline[tag] = false
		}
	}
	for tag, as := range table {
		if as != tagTypeAnnotation && as != tagTypeInline {
			o.refuse(optionIs, tag, as)
		}
		r.inline[token.ToLowerASCII(tag)] = as == tagTypeInline
	}
	if len(r.inline) > 0 {
		tags := make([]string, 0, len(r.inline))
		for tag := range r.inline {
			tags = append(tags, tag)
		}
		r.tags = regexp.MustCompile(patternAnyTag + anyText(tags) + patternGroupEnds)
	}
	return r
}

func (r phpdocTagType) fix(f *file) {
	if r.tags != nil {
		f.eachDoc(r.retype)
	}
}

func (r phpdocTagType) retype(doc string) string {
	uses := r.uses(doc)
	if len(uses) == 0 {
		return doc
	}
	var out strings.Builder
	done := 0
	for i, use := range uses {
		text := doc[use.Start:use.End]
		tag, name := readTag(text)
		inline, known := r.inline[name]
		if !known {
			continue
		}
		after := len(doc)
		if i+1 < len(uses) {
			after = uses[i+1].Start
		}
		before := 0
		if i > 0 {
			before = uses[i-1].End
		}
		switch {
		case inline:
			text = string(rune(token.CharLeftBrace)) + tag + inlineTagEnd
		case !endsInText(doc[before:use.Start]) && !startsWithText(doc[use.End:after]):
			text = tag
		}
		out.WriteString(doc[done:use.Start])
		out.WriteString(text)
		done = use.End
	}
	out.WriteString(doc[done:])
	return out.String()
}

// uses gives where the tags are, each up to the end of the line or of the docblock.
func (r phpdocTagType) uses(doc string) []tokens.Span {
	var uses []tokens.Span
	for at := 0; ; {
		found := r.tags.FindStringIndex(doc[at:])
		if found == nil {
			return uses
		}
		use := tokens.Span{Start: at + found[0], End: tagUseEnd(doc, at+found[1])}
		at += found[1]
		if use.End >= 0 {
			uses = append(uses, use)
			at = use.End
		}
	}
}

func tagUseEnd(doc string, at int) int {
	for ; at < len(doc); at++ {
		if doc[at] == token.CharNewline {
			return at
		}
		if !utf8.RuneStart(doc[at]) || !docs.IsSpaceAt(doc, at) {
			continue
		}
		_, size := utf8.DecodeRuneInString(doc[at:])
		if strings.HasPrefix(doc[at+size:], token.TextBlockCommentEnd) {
			return at
		}
	}
	return tokens.None
}

// readTag gives the tag without any braces around it, and its name in lower case.
func readTag(text string) (tag, name string) {
	if inner, inBraces := strings.CutPrefix(text, string(rune(token.CharLeftBrace))); inBraces {
		if text, inBraces = strings.CutSuffix(inner, inlineTagEnd); !inBraces {
			return token.TextNone, token.TextNone
		}
	}
	for at := len(phpdoc.TextTagMark) + 1; at < len(text); at++ {
		if !utf8.RuneStart(text[at]) || !docs.IsSpaceAt(text, at) {
			continue
		}
		if _, size := utf8.DecodeRuneInString(text[at:]); at+size < len(text) {
			return text, token.ToLowerASCII(text[len(phpdoc.TextTagMark):at])
		}
	}
	return text, token.ToLowerASCII(text[len(phpdoc.TextTagMark):])
}

// endsInText tells whether what is before a tag has a line that starts with something but a tag.
func endsInText(before string) bool {
	before = strings.TrimPrefix(before, token.TextDocCommentStart)
	for first := true; ; first = false {
		if text := lineText(before, !first); isText(before, text) {
			return true
		}
		end := strings.IndexAny(before, lineEnds)
		if end < 0 {
			return false
		}
		before = before[end+tokens.NewlineSize(before[end:]):]
	}
}

// startsWithText tells whether something but a tag comes first on the lines after a tag.
func startsWithText(after string) bool {
	after = strings.TrimSuffix(after, token.TextBlockCommentEnd)
	for {
		end := strings.IndexAny(after, lineEnds)
		if end < 0 {
			return false
		}
		after = after[end+tokens.NewlineSize(after[end:]):]
		if at := lineText(after, true); at < len(after) && tokens.NewlineSize(after[at:]) == 0 {
			return isText(after, at)
		}
	}
}

func isText(s string, at int) bool {
	return at < len(s) && s[at] != token.CharAt && !docs.IsSpaceAt(s, at)
}

// lineText gives where the text of a line starts, after a * that it may start with.
func lineText(line string, mayHaveStar bool) int {
	at := docs.SkipBlanks(line, 0)
	if mayHaveStar && at < len(line) && line[at] == token.CharAsterisk {
		at = docs.SkipBlanks(line, at+1)
	}
	return at
}
