package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type modernSerializationMethods struct{ onAny }

const serializedData = token.TextVariablePrefix + "data"

type methodOfClass struct {
	class int
	name  string
}

func (modernSerializationMethods) fix(f *file) {
	names := map[methodOfClass]int{}
	for _, e := range f.Elements() {
		if e.Kind == tokens.ElementMethod {
			name := f.Next(e.Index)
			names[methodOfClass{e.Class, f.At(name).Text}] = name
		}
	}
	var inserts []tokens.Slice
	for method, name := range names {
		switch method.name {
		case token.TextSleep:
			if _, ok := names[methodOfClass{method.class, token.TextSerializeMethod}]; !ok {
				f.Set(name, tokens.Name(token.TextSerializeMethod))
			}
		case token.TextWakeup:
			if _, ok := names[methodOfClass{method.class, token.TextUnserializeMethod}]; !ok {
				f.Set(name, tokens.Name(token.TextUnserializeMethod))
				inserts = append(inserts, tokens.Slice{Index: f.NextOf(name, leftParen) + 1, Tokens: []tokens.Token{
					{Kind: tokens.ArrayTypeHint, Text: token.TextArray},
					tokens.Space(oneSpace),
					{Kind: token.Variable, Text: serializedData},
				}})
			}
		}
	}
	f.InsertAll(inserts)
}
