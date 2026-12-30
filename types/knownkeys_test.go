package types_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	knownKeysCases = "known_keys.txt"
	knownKeyLine   = "%s: %s %t"
)

func TestKnownKeys(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Read(t, knownKeysCases) {
		var got []string
		for key := range types.KnownKeys(mustConvert(t, a, c[0])) {
			got = append(got, fmt.Sprintf(knownKeyLine, key.Name, key.Value, key.Optional))
		}
		if !slices.Equal(got, c[1:]) {
			t.Errorf(errClassesIn, c[0], got, c[1:])
		}
	}
}
