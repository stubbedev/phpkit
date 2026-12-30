package types_test

import (
	"slices"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	classesInCases = "classes_in.txt"
	errClassesIn   = "%s: %q, want %q"
)

func TestClassesIn(t *testing.T) {
	a := types.NewArena()
	for _, c := range casefile.Read(t, classesInCases) {
		in := types.ClassesIn(mustConvert(t, a, c[0]))
		if got := slices.Collect(in); !slices.Equal(got, c[1:]) {
			t.Errorf(errClassesIn, c[0], got, c[1:])
		}
		for first := range in {
			if first != c[1] {
				t.Errorf(errClassesIn, c[0], first, c[1])
			}
			break
		}
	}
}
