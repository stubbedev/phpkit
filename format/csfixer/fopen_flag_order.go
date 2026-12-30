package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

type fopenFlagOrder struct{ onAll }

func (fopenFlagOrder) fix(f *file) {
	f.eachFopenMode(func(mode string) string {
		flags := make([]string, 0, len(mode))
		for mode != token.TextNone {
			size := 1
			if strings.HasPrefix(mode[1:], fopenUpdates) {
				size++
			}
			flags = append(flags, mode[:size])
			mode = mode[size:]
		}
		slices.SortFunc(flags, func(a, b string) int {
			return cmp.Or(cmp.Compare(fopenFlagRank(a), fopenFlagRank(b)), strings.Compare(a, b))
		})
		return strings.Join(flags, token.TextNone)
	})
}

// fopenFlagRank puts b last, and t before it.
func fopenFlagRank(flag string) int {
	switch flag {
	case fopenBinary:
		return 2
	case fopenText:
		return 1
	default:
		return 0
	}
}
