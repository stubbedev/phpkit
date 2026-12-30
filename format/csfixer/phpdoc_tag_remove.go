package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/token"
)

// phpdocTagRemove takes annotations that are of no use out of docblocks.
type phpdocTagRemove struct {
	onKind
	useless func(a *docs.Annotation) bool
}

// taggedWith tells of an annotation whether its tag is one of some.
func taggedWith(tags ...string) func(a *docs.Annotation) bool {
	return func(a *docs.Annotation) bool { return slices.Contains(tags, a.Tag()) }
}

func (r phpdocTagRemove) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.Is(token.DocComment) {
			continue
		}
		b := docs.Parse(t.Text)
		for _, a := range b.Annotations() {
			if r.useless(a) {
				a.Remove()
			}
		}
		if text := b.String(); text != token.TextNone {
			f.SetText(i, text)
		} else {
			f.ClearMerging(i)
		}
	}
}
