package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
)

const leastTagsInOrder = 2

type phpdocOrder struct {
	onKind
	tags []string
}

func newPhpdocOrder(o *options) fixer {
	order := o.texts(optionOrder, []string{docs.TagParam, docs.TagThrows, docs.TagReturn}, nil)
	if sorted := slices.Sorted(slices.Values(order)); len(order) < leastTagsInOrder || len(slices.Compact(sorted)) < len(order) {
		o.refuse(optionIs, optionOrder, order)
	}
	r := phpdocOrder{onKind: onDoc}
	for _, tag := range order {
		r.tags = append(r.tags, tag)
		for _, prefix := range [...]string{phpstanPrefix, psalmPrefix} {
			if !slices.Contains(order, prefix+tag) {
				r.tags = append(r.tags, prefix+tag)
			}
		}
	}
	return r
}

func (r phpdocOrder) fix(f *file) {
	last := len(r.tags) - 1
	f.eachDocBlock(func(b *docs.Block) {
		if len(b.Tagged(r.tags...)) < leastTagsInOrder {
			return
		}
		for i := range last - 1 {
			moveBehind(b, r.tags[i], r.tags[i+1:])
		}
		moveBefore(b, r.tags[last], r.tags[:last])
	})
}

// moveBehind puts the annotations with some tags that are before the last one with a tag behind it.
func moveBehind(b *docs.Block, tag string, others []string) {
	of := b.Tagged(tag)
	if len(of) == 0 {
		return
	}
	end := of[len(of)-1].End
	moved := false
	for _, other := range b.Tagged(others...) {
		if other.Start < end {
			b.Lines[end] += docs.Line(other.String())
			other.Remove()
			moved = true
		}
	}
	if moved {
		*b = *docs.Parse(b.String())
	}
}

// moveBefore puts the annotations with some tags that are behind the first one with a tag before it.
func moveBefore(b *docs.Block, tag string, others []string) {
	of := b.Tagged(tag)
	if len(of) == 0 {
		return
	}
	start := of[0].Start
	for _, other := range slices.Backward(b.Tagged(others...)) {
		if other.End > start {
			b.Lines[start] = docs.Line(other.String()) + b.Lines[start]
			other.Remove()
		}
	}
}
