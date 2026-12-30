package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/token"
)

func newPhpdocAnnotationRemove(o *options) fixer {
	tags := o.texts(optionAnnotations, nil, nil)
	if o.flag(optionCaseSensitive, true) {
		return phpdocTagRemove{onDoc, taggedWith(tags...)}
	}
	lower := make([]string, len(tags))
	for i, tag := range tags {
		lower[i] = token.ToLowerASCII(tag)
	}
	return phpdocTagRemove{onDoc, func(a *docs.Annotation) bool {
		return slices.Contains(lower, token.ToLowerASCII(a.Tag()))
	}}
}
