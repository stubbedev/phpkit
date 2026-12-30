package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const separatedTagSpecials = "_\\-"

type phpdocSeparation struct {
	onKind
	groups       [][]string
	skipUnlisted bool
}

func newPhpdocSeparation(o *options) fixer {
	return phpdocSeparation{
		onKind:       onDoc,
		groups:       o.tagGroups(),
		skipUnlisted: o.flag(optionSkipUnlistedAnnotations, false),
	}
}

func (o *options) tagGroups() [][]string {
	v, given := o.value(optionGroups)
	if !given {
		return defaultTagGroups
	}
	list, ok := v.([]any)
	if !ok {
		o.refuse(optionIs, optionGroups, v)
		return nil
	}
	seen := map[string]bool{}
	groups := make([][]string, len(list))
	for i, item := range list {
		tags, ok := item.([]any)
		if !ok {
			o.refuse(optionIs, optionGroups, v)
			return nil
		}
		for _, item := range tags {
			tag, ok := item.(string)
			if !ok || seen[tag] {
				o.refuse(optionIs, optionGroups, v)
				return nil
			}
			seen[tag] = true
			groups[i] = append(groups[i], tag)
		}
	}
	return groups
}

func (r phpdocSeparation) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) {
		separateDescription(b.Lines)
		r.separateAnnotations(b)
	})
}

func separateDescription(lines []docs.Line) {
	for i, l := range lines {
		if l.HasTag() {
			return
		}
		if l.IsUseful() && i+1 < len(lines) && lines[i+1].HasTag() {
			lines[i] = l.WithBlank()
			return
		}
	}
}

func (r phpdocSeparation) separateAnnotations(b *docs.Block) {
	all := b.Annotations()
	for i := 1; i < len(all); i++ {
		end, start := all[i-1].End, all[i].Start
		switch relation := r.relate(separatedTag(all[i-1]), separatedTag(all[i])); {
		case relation == tagsTogether:
			clear(b.Lines[end+1 : start])
		case relation == tagsUnlisted && r.skipUnlisted:
		case end == start-1:
			b.Lines[end] = b.Lines[end].WithBlank()
		default:
			clear(b.Lines[end+1 : start-1])
		}
	}
}

// tagRelation is what the groups say about two tags that follow each other.
type tagRelation uint8

const (
	tagsUnlisted tagRelation = iota
	tagsTogether
	tagsApart
)

func (r phpdocSeparation) relate(first, second string) tagRelation {
	if first == token.TextNone || second == token.TextNone {
		return tagsUnlisted
	}
	if first == second {
		return tagsTogether
	}
	for _, group := range r.groups {
		hasFirst := slices.ContainsFunc(group, func(pattern string) bool { return matchesTag(pattern, first) })
		hasSecond := slices.ContainsFunc(group, func(pattern string) bool { return matchesTag(pattern, second) })
		switch {
		case hasFirst && hasSecond:
			return tagsTogether
		case hasFirst || hasSecond:
			return tagsApart
		}
	}
	return tagsUnlisted
}

// separatedTag gives the name of the first tag that white space, a ( or the end follows. It may have
// a namespace.
func separatedTag(a *docs.Annotation) string {
	text := a.String()
	for {
		_, rest, found := strings.Cut(text, phpdoc.TextTagMark)
		if !found {
			return token.TextNone
		}
		end := 0
		for end < len(rest) && (token.IsLetterASCII(rest[end]) || token.IsDigit(rest[end]) || strings.IndexByte(separatedTagSpecials, rest[end]) >= 0) {
			end++
		}
		if end > 0 && (end == len(rest) || rest[end] == token.CharLeftParen || docs.IsSpaceAt(rest, end)) {
			return rest[:end]
		}
		text = rest
	}
}

// matchesTag tells whether a tag is one that a pattern gives, in which * stands for any text.
func matchesTag(pattern, tag string) bool {
	parts := strings.Split(pattern, phpdoc.TextWildcard)
	rest, ok := strings.CutPrefix(tag, parts[0])
	if len(parts) == 1 || !ok {
		return ok && rest == token.TextNone
	}
	for _, part := range parts[1 : len(parts)-1] {
		if _, rest, ok = strings.Cut(rest, part); !ok {
			return false
		}
	}
	return strings.HasSuffix(rest, parts[len(parts)-1])
}
