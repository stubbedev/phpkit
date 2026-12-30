package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noRedundantReadonlyProperty struct{ onKind }

func (noRedundantReadonlyProperty) fix(f *file) {
	if f.Version < token.PHP82 {
		return
	}
	for _, e := range f.Elements() {
		if e.Kind != tokens.ElementProperty && e.Kind != tokens.ElementPromoted ||
			f.ClassModifiers(e.Class).Readonly == tokens.None {
			continue
		}
		if readonly := f.elementHead(e).readonly; readonly != tokens.None {
			f.RemoveSpaceAfter(readonly, tokens.Blanks)
			f.Clear(readonly)
		}
	}
}
