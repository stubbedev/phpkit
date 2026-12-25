package codex

import (
	"iter"

	"github.com/stubbedev/phpkit/types"
)

type Accessor uint8

const (
	NoAccessor Accessor = iota
	Getter
	Setter
)

type Code struct {
	Member
	Accessor Accessor
}

func (c Code) Throws() iter.Seq[types.Type] {
	return func(yield func(types.Type) bool) {
		d := c.signature()
		thrown, byGetter := d.throws, uint32(d.throwsOfGetter)
		switch c.Accessor {
		case Getter:
			thrown.count = byGetter
		case Setter:
			thrown.first, thrown.count = thrown.first+byGetter, thrown.count-byGetter
		}
		c.f.typeList(thrown)(yield)
	}
}
