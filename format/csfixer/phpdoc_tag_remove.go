package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/token"
)

// phpdocTagRemove takes annotations with some tags out of docblocks.
type phpdocTagRemove struct {
	onKind
	tags []string
}

func (r phpdocTagRemove) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.DocComment) {
			continue
		}
		b := docs.Parse(t.Text)
		for _, a := range b.Tagged(r.tags...) {
			a.Remove()
		}
		if text := b.String(); text != token.TextNone {
			f.SetText(i, text)
		} else {
			f.ClearMerging(i)
		}
	}
}
