package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocToParamType struct {
	onAny
	phpdocToType
}

func newPhpdocToParamType(o *options) fixer {
	return phpdocToParamType{
		onAny(tokens.Functions),
		newPhpdocToType(o, codeParamType, valueResource, token.TextStatic, token.TextVoid),
	}
}

var (
	methodsWithoutParameters = []string{token.TextCloneMethod, token.TextDestructor}
	parameterStarts          = tokens.SetOf(token.LeftParen, token.Comma)
)

func (r phpdocToParamType) fix(f *file) {
	var added []tokens.Slice
	f.eachDocumented(methodsWithoutParameters, func(function, doc int, own []string) {
		of := len(added)
		for _, a := range f.tagsAt(doc, docs.TagParam) {
			t, ok := r.typeOf(f, a, doc)
			if !ok || slices.Contains(own, t.name) {
				continue
			}
			at := f.untypedParameter(function, a.Variable())
			if at == tokens.None || !r.fits(f, t) {
				continue
			}
			added = append(added[:of], slices.DeleteFunc(added[of:], func(s tokens.Slice) bool { return s.Index == at })...)
			added = append(added, tokens.Slice{Index: at, Tokens: append(f.tokensOfType(t), tokens.Space(oneSpace))})
		}
	})
	f.InsertAll(added)
}

// untypedParameter gives where the type of a parameter goes that has none, or None.
func (f *file) untypedParameter(function int, name string) int {
	open := f.NextOf(function, leftParen)
	end := f.BlockEnd(open)
	for i := open + 1; i < end; i++ {
		if t := f.At(i); !t.Is(token.Variable) || t.Text != name {
			continue
		}
		before := f.Prev(i)
		if f.At(before).IsAmpersand() {
			i = before
			before = f.Prev(i)
		}
		if f.At(before).In(parameterStarts) {
			return i
		}
		return tokens.None
	}
	return tokens.None
}
