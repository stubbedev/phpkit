package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocToReturnType struct {
	onAny
	phpdocToType
}

func newPhpdocToReturnType(o *options) fixer {
	return phpdocToReturnType{onAny(tokens.Functions), newPhpdocToType(o, codeReturnType, valueResource, token.TextNull)}
}

var (
	untypedMethods   = []string{token.TextConstructor, token.TextDestructor, token.TextCloneMethod}
	bodyOrEndOrArrow = bodyOrEnd.With(token.DoubleArrow)
)

func (r phpdocToReturnType) fix(f *file) {
	var added []tokens.Slice
	f.eachDocumented(untypedMethods, func(function, doc int, own []string) {
		returns := f.tagsAt(doc, docs.TagReturn)
		if len(returns) != 1 {
			return
		}
		t, ok := r.typeOf(f, returns[0], doc)
		if !ok || slices.Contains(own, t.name) {
			return
		}
		end := f.BlockEnd(f.NextOf(function, leftParen))
		if _, typed := f.signatureEnd(f.NextOf(end, bodyOrEndOrArrow)); typed || !r.fits(f, t) {
			return
		}
		added = append(added, tokens.Slice{Index: end + 1, Tokens: returnType(f.tokensOfType(t)...)})
	})
	f.InsertAll(added)
}
