package csfixer

import (
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	replacedBy        = "%s: %q by %q"
	replacedTwice     = "%s: %q by %q, which is replaced as well"
	quoteStop         = 0x01
	afterInlineTag    = token.TextBlanks + inlineTagEnd
	annotationQuotes  = "\"'"
	startsOfTagChange = annotationQuotes + phpdoc.TextTagMark
)

// tagPlaces is where a tag is given another name.
type tagPlaces uint8

const (
	tagsInline tagPlaces = iota
	tagsOfAnnotations
	tagsAnywhere
)

type tagName struct{ from, to string }

type phpdocTagRename struct {
	onKind
	places  tagPlaces
	anyCase bool
	names   []tagName
}

func newPhpdocTagRename(o *options) fixer {
	r := phpdocTagRename{onKind: onDoc, anyCase: !o.flag(optionCaseSensitive, false)}
	annotations, inline := o.flag(optionFixAnnotation, true), o.flag(optionFixInline, true)
	switch {
	case annotations && inline:
		r.places = tagsAnywhere
	case annotations:
		r.places = tagsOfAnnotations
	}
	r.names = o.tagNames(nil, r.anyCase)
	return r
}

func newPhpdocNoAliasTag(o *options) fixer {
	return phpdocTagRename{onKind: onDoc, places: tagsOfAnnotations, names: o.tagNames(aliasTags, false)}
}

var aliasTags = []tagName{
	{docs.TagPropertyRead, docs.TagProperty},
	{docs.TagPropertyWrite, docs.TagProperty},
	{docs.TagType, docs.TagVar},
	{tagLink, tagSee},
}

func (o *options) tagNames(otherwise []tagName, anyCase bool) []tagName {
	table := o.table(optionReplacements)
	if table == nil {
		return otherwise
	}
	var names []tagName
	for _, from := range o.tableNames(optionReplacements) {
		name, ok := table[from].(string)
		if !ok {
			o.refuse(replacedBy, optionReplacements, from, table[from])
			continue
		}
		names = append(names, tagName{from, name})
	}
	return o.checkedTagNames(optionReplacements, names, anyCase)
}

// checkedTagNames gives those of the names that an option has which can replace another, each once.
func (o *options) checkedTagNames(option string, given []tagName, anyCase bool) []tagName {
	var names []tagName
	to := map[string]string{}
	for _, n := range given {
		if n.to == token.TextNone || docs.HasSpace(n.to) || strings.Contains(n.to, token.TextBlockCommentEnd) {
			o.refuse(replacedBy, option, n.from, n.to)
			continue
		}
		from := strings.Trim(n.from, tokens.Blanks)
		if anyCase {
			from = token.ToLowerASCII(from)
		}
		if was, twice := to[from]; !twice {
			names = append(names, tagName{from, n.to})
		} else if was != n.to {
			o.refuse(replacedBy, option, from, n.to)
		}
		to[from] = n.to
	}
	for _, n := range names {
		if next, ok := to[n.to]; ok && next != n.to {
			o.refuse(replacedTwice, option, n.from, n.to)
		}
	}
	return names
}

func (r phpdocTagRename) fix(f *file) {
	if len(r.names) > 0 {
		f.eachDoc(r.rename)
	}
}

func (r phpdocTagRename) rename(doc string) string {
	var out strings.Builder
	done := 0
	for at := 0; at < len(doc); {
		next := strings.IndexAny(doc[at:], startsOfTagChange)
		if next < 0 {
			break
		}
		at += next
		if doc[at] != token.CharAt {
			at = r.skipQuoted(doc, at)
			continue
		}
		at++
		if n, ok := r.nameAt(doc, at); ok {
			out.WriteString(doc[done:at])
			out.WriteString(n.to)
			at += len(n.from)
			done = at
		}
	}
	if done == 0 {
		return doc
	}
	out.WriteString(doc[done:])
	return out.String()
}

// skipQuoted goes from a quote after the last one that is like it, as the pattern of PHP CS Fixer
// takes all between them for quoted. Those around inline tags count for nothing.
func (r phpdocTagRename) skipQuoted(doc string, at int) int {
	if r.places == tagsInline {
		return at + 1
	}
	rest, _, _ := strings.Cut(doc[at+1:], string(rune(quoteStop)))
	return at + 1 + strings.LastIndexByte(rest, doc[at]) + 1
}

func (r phpdocTagRename) nameAt(doc string, at int) (tagName, bool) {
	inBraces := at > 1 && doc[at-2] == token.CharLeftBrace
	if r.places == tagsInline && !inBraces || r.places == tagsOfAnnotations && inBraces {
		return tagName{}, false
	}
	for _, n := range r.names {
		rest := doc[at:]
		if r.anyCase && !token.HasPrefixFold(rest, n.from) || !r.anyCase && !strings.HasPrefix(rest, n.from) {
			continue
		}
		if r.mayEnd(n.from, rest[len(n.from):]) {
			return n, true
		}
	}
	return tagName{}, false
}

func (r phpdocTagRename) mayEnd(name, rest string) bool {
	switch r.places {
	case tagsInline:
		return rest != token.TextNone && strings.IndexByte(afterInlineTag, rest[0]) >= 0
	case tagsOfAnnotations:
		return !strings.HasPrefix(rest, inlineTagEnd)
	default:
		first, _ := utf8.DecodeRuneInString(name)
		last, _ := utf8.DecodeLastRuneInString(name)
		next, _ := utf8.DecodeRuneInString(rest)
		return isWordRune(first) && isWordRune(last) != isWordRune(next)
	}
}
