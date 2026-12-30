package csfixer

import (
	"regexp"
	"sync"
)

const (
	patternVarOrder = patternAnyCase + "(@(?:type|var)" + patternSpace + "*)(\\$" + patternNotSpace + "+)(" + patternBlank +
		"+)([^$](?:[^<" + patternSpaces + "]|<[^>]*>)*)(" + patternSpace + "|\\*)"
	varTypeFirst      = "${1}${4}${3}${2}${5}"
	varAnnotationText = "@var"
	typeAnnotation    = "@type"
)

var varOrder = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(patternVarOrder) })

type phpdocVarOrder struct{ onKind }

func (phpdocVarOrder) fix(f *file) {
	f.eachDoc(func(doc string) string {
		if !containsFold(doc, varAnnotationText) && !containsFold(doc, typeAnnotation) {
			return doc
		}
		return varOrder().ReplaceAllString(doc, varTypeFirst)
	})
}
