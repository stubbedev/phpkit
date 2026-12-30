package csfixer

import (
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	patternInlineStart = patternAnyCase + "(?:@\\{+|\\{+" + patternBlank + "*@)" + patternBlank + "*("
	patternInlineEnd   = ")([^}\\p{L}\\p{N}\\p{Mn}\\p{Pc}][^}]*)?\\}+"
	inlineTagStart     = "{" + phpdoc.TextTagMark
	inlineTagEnd       = "}"
)

var inlineTags = []string{tagExample, tagID, tagInternal, tagInheritdoc, tagInheritdocs, tagLink, tagSource, tagTableOfContents, tagTutorial}

type phpdocInlineTagNormalizer struct {
	onKind
	tags *regexp.Regexp
}

func newPhpdocInlineTagNormalizer(o *options) fixer {
	r := phpdocInlineTagNormalizer{onKind: onDoc}
	if tags := o.texts(optionTags, inlineTags, nil); len(tags) > 0 {
		r.tags = regexp.MustCompile(patternInlineStart + anyText(tags) + patternInlineEnd)
	}
	return r
}

// anyText gives a pattern for one of some texts.
func anyText(texts []string) string {
	quoted := make([]string, len(texts))
	for i, t := range texts {
		quoted[i] = regexp.QuoteMeta(t)
	}
	return strings.Join(quoted, patternOr)
}

func (r phpdocInlineTagNormalizer) fix(f *file) {
	if r.tags == nil {
		return
	}
	f.eachDoc(func(doc string) string {
		if strings.IndexByte(doc, token.CharLeftBrace) < 0 {
			return doc
		}
		return replaceGroups(r.tags, doc, func(groups []string) string {
			text := strings.Trim(groups[2], tokens.Blanks)
			if text != token.TextNone {
				text = oneSpace + text
			}
			return inlineTagStart + groups[1] + text + inlineTagEnd
		})
	})
}
