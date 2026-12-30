package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type generalAttributeRemove struct {
	onKind
	names []string
}

func newGeneralAttributeRemove(o *options) fixer {
	return generalAttributeRemove{onKind(token.Attribute), o.texts(optionAttributes, nil, nil)}
}

func (r generalAttributeRemove) fix(f *file) {
	for i := f.NextOf(0, attributes); i != tokens.None; i = f.NextOf(i, attributes) {
		group := f.AttributeGroup(i)
		i = group.End
		left := len(group.Attributes)
		for _, a := range group.Attributes {
			if !slices.Contains(r.names, f.ResolveAttribute(a.Name, a.Start)) {
				continue
			}
			left--
			f.ClearRange(a.Start, a.End)
			if after := f.NextNonEmpty(a.End); f.At(after).Is(token.Comma) {
				f.Clear(after)
			}
		}
		if left == 0 {
			f.ClearRange(group.Start, group.End)
			continue
		}
		if last := f.Prev(group.Close); f.At(last).Is(token.Comma) {
			f.Clear(last)
		}
	}
}
