package csfixer

import (
	"regexp"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpUnitFqcnAnnotation struct{ onAll }

const (
	phpUnitQualifiedTag = `(?m)^([\s\v\x{85}\p{Z}]*\*[\s\v\x{85}\p{Z}]*@(?:expectedException|covers|coversDefaultClass|uses)[\t\p{Zs}]+)([\pL\pN_].*)$`
	selfMember          = token.TextSelf + token.TextDoubleColon
	staticMember        = token.TextStatic + token.TextDoubleColon
)

var findPhpUnitClassTag = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(phpUnitQualifiedTag) })

func (phpUnitFqcnAnnotation) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		start := open
		if doc := f.PrevOf(open, tokens.SetOf(token.DocComment)); doc != tokens.None {
			start = doc
		}
		for i := start; i < end; i++ {
			if t := f.At(i); t.Is(token.DocComment) {
				f.SetText(i, qualifyTestedClasses(t.Text))
			}
		}
	})
}

func qualifyTestedClasses(doc string) string {
	var out strings.Builder
	last := 0
	for _, m := range findPhpUnitClassTag().FindAllStringSubmatchIndex(doc, -1) {
		name := m[4]
		if strings.HasPrefix(doc[name:], selfMember) || strings.HasPrefix(doc[name:], staticMember) {
			continue
		}
		out.WriteString(doc[last:name])
		out.WriteString(token.TextNamespaceSeparator)
		last = name
	}
	out.WriteString(doc[last:])
	return out.String()
}
