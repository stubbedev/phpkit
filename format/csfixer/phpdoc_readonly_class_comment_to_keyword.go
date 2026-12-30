package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type phpdocReadonlyClassCommentToKeyword struct{ onKind }

var documentedModifiers = tokens.SetOf(token.Abstract, token.Final, token.Private, token.Public, token.Protected, token.Readonly)

func (phpdocReadonlyClassCommentToKeyword) fix(f *file) {
	if f.Version < token.PHP82 {
		return
	}
	for i := range f.Len() {
		if !f.At(i).Is(token.DocComment) {
			continue
		}
		b := docs.Parse(f.At(i).Text)
		tags := b.Tagged(token.TextReadonly)
		if len(tags) == 0 {
			continue
		}
		class, isReadonly := f.Next(i), false
		for ; f.At(class).In(documentedModifiers); class = f.Next(class) {
			isReadonly = isReadonly || f.At(class).Is(token.Readonly)
		}
		if !f.At(class).Is(token.Class) {
			continue
		}
		if !isReadonly {
			f.Insert(class, tokens.Of(token.Readonly), tokens.Space(oneSpace))
		}
		for _, a := range tags {
			a.Remove()
		}
		if text := b.String(); text != token.TextNone {
			f.SetText(i, text)
		} else {
			f.ClearMerging(i)
		}
	}
}
