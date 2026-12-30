package csfixer

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagCoversNothing = "coversNothing"
	tagDataProvider  = "dataProvider"

	patternTagStart      = "\\*" + patternSpace + "*" + phpdoc.TextTagMark
	patternOptionalTypes = patternSpace + "+(?:(?s:.+)" + patternSpace + "+)?"
	patternPropertyName  = patternOptionalTypes + "\\$(" + patternNotSpace + "+)(?s:.*)"
	patternMethodName    = patternOptionalTypes + "((?s:.+))\\((?s:.*)"
	patternTagValue      = patternSpace + "+(.+)"
	firstGroup           = "${1}"
)

var (
	propertyTags  = []string{docs.TagProperty, docs.TagPropertyRead, docs.TagPropertyWrite}
	sortableTags  = append([]string{tagAuthor, valueCovers, tagCoversNothing, tagDataProvider, valueDepends, valueGroup, tagInternal, docs.TagMethod, valueMixin, valueRequires, docs.TagThrows, tagUses}, propertyTags...)
	defaultSorted = []string{valueCovers}
)

// sortedTag is a tag whose annotations are sorted by what the pattern takes out of each.
type sortedTag struct {
	name  string
	value func() *regexp.Regexp
}

type phpdocOrderByValue struct {
	onAll
	tags []sortedTag
}

func newPhpdocOrderByValue(o *options) fixer {
	r := phpdocOrderByValue{onAll: onAll{token.Class, token.DocComment}}
	for _, tag := range o.texts(optionAnnotations, defaultSorted, sortableTags) {
		pattern := patternTagStart + token.ToLowerASCII(tag)
		switch {
		case slices.Contains(propertyTags, tag):
			pattern += patternPropertyName
		case tag == docs.TagMethod:
			pattern += patternMethodName
		default:
			pattern += patternTagValue
		}
		r.tags = append(r.tags, sortedTag{tag, sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })})
	}
	return r
}

func (r phpdocOrderByValue) fix(f *file) {
	f.eachDoc(func(doc string) string {
		for _, tag := range r.tags {
			if hasTagTwice(doc, phpdoc.TextTagMark+tag.name) {
				doc = tag.sort(doc)
			}
		}
		return doc
	})
}

// hasTagTwice tells whether a docblock has a tag with white space after it, and later again.
func hasTagTwice(doc, tag string) bool {
	last := tokens.None
	first := tokens.None
	for at := 0; ; at++ {
		next := strings.Index(doc[at:], tag)
		if next < 0 {
			return first != tokens.None && last > first
		}
		at += next
		end := at + len(tag)
		if end == len(doc) || !docs.IsSpaceAt(doc, end) {
			continue
		}
		last = at
		if first == tokens.None {
			first = end + 1
		}
	}
}

// annotationValue is an annotation as it is written, with what it is sorted by.
type annotationValue struct{ value, text string }

func compareAnnotations(a, b annotationValue) int {
	return strings.Compare(a.value, b.value)
}

// sort puts the annotations in order. Of those with the same value it keeps the last.
func (t sortedTag) sort(doc string) string {
	b := docs.Parse(doc)
	annotations := b.Tagged(t.name)
	values := make([]annotationValue, 0, len(annotations))
	for _, a := range annotations {
		text := a.String()
		v := annotationValue{t.value().ReplaceAllString(token.ToLowerASCII(strings.Trim(text, tokens.Blanks)), firstGroup), text}
		if at := slices.IndexFunc(values, func(o annotationValue) bool { return o.value == v.value }); at >= 0 {
			values[at] = v
			continue
		}
		values = append(values, v)
	}
	if slices.IsSortedFunc(values, compareAnnotations) {
		return doc
	}
	slices.SortFunc(values, compareAnnotations)
	dropped := len(annotations) - len(values)
	for i, a := range slices.Backward(annotations) {
		if i < dropped {
			b.Lines = slices.Delete(b.Lines, a.Start, a.End+1)
			continue
		}
		b.Lines = slices.Replace(b.Lines, a.Start, a.End+1, docs.Line(values[i-dropped].text))
	}
	return b.String()
}
