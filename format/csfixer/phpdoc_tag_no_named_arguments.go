package csfixer

import (
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	noNamedArguments        = phpdoc.TextTagMark + tagNoNamedArguments
	patternNoNamedArguments = noNamedArguments + ".*" + patternNewline
	patternReference        = "\\\\[$\\\\]|\\$\\{[0-9]{1,2}\\}|[$\\\\][0-9]{1,2}"
	referencesToMatch       = "0${}\\"
	attributeClass          = "Attribute"
	leastTokensOfDoc        = 2
)

var (
	noNamedArgumentsLine   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternNoNamedArguments) })
	replacementReference   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternReference) })
	attributeClassModifier = tokens.SetOf(token.Final, token.Readonly)
)

type phpdocNoNamedArguments struct {
	onAny
	line        string
	ofAttribute bool
	preventing  []string
}

func newPhpdocNoNamedArguments(o *options) fixer {
	r := phpdocNoNamedArguments{
		onAny:       onAny(tokens.Classy),
		line:        strings.TrimRight(noNamedArguments+oneSpace+o.text(optionDescription, token.TextNone), tokens.Blanks),
		ofAttribute: o.flag(optionFixAttribute, true),
		preventing:  []string{tagNoNamedArguments},
	}
	if !o.flag(optionFixInternal, true) {
		r.preventing = append(r.preventing, tagInternal)
	}
	return r
}

func (r phpdocNoNamedArguments) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).IsClassy() || f.At(f.Prev(i)).Is(token.New) || !r.ofAttribute && f.isAttributeClass(i) {
			continue
		}
		f.annotate(i, tagNoNamedArguments, r.preventing...)
		doc := f.PrevOf(i+leastTokensOfDoc, tokens.SetOf(token.DocComment))
		f.SetText(doc, noNamedArgumentsLine().ReplaceAllStringFunc(f.At(doc).Text, func(was string) string {
			return r.describe(was) + f.Newline
		}))
	}
}

// describe gives the line in place of another. The tool has the description as what a pattern is replaced
// with, so that $0 in it is the line that was there, $1 is nothing and \$ is $.
func (r phpdocNoNamedArguments) describe(was string) string {
	return replacementReference().ReplaceAllStringFunc(r.line, func(reference string) string {
		switch {
		case !strings.ContainsFunc(reference, unicode.IsDigit):
			return reference[1:]
		case strings.Trim(reference, referencesToMatch) == token.TextNone:
			return was
		default:
			return token.TextNone
		}
	})
}

// isAttributeClass tells whether the class at a place may be used as an attribute.
func (f *file) isAttributeClass(class int) bool {
	i := f.Prev(class)
	for f.At(i).In(attributeClassModifier) {
		i = f.Prev(i)
	}
	return f.At(i).Is(tokens.AttributeClose) && f.hasAttribute(f.BlockStart(i), attributeClass)
}
