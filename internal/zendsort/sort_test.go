package zendsort_test

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/zendsort"
)

const (
	casesFile    = "usort.txt"
	separator    = ","
	lastToken    = "p"
	barrierToken = "o"
	errOrder     = "%s: got %v, want %v"
)

type element struct {
	index int
	token string
}

func compareUnstable(a, b element) int {
	switch {
	case a.token == lastToken:
		return 1
	case b.token == lastToken:
		return -1
	case a.token == barrierToken || b.token == barrierToken:
		return 0
	}
	x, _ := strconv.Atoi(a.token)
	y, _ := strconv.Atoi(b.token)
	return cmp.Compare(x, y)
}

func compareStable(a, b element) int {
	if c := compareUnstable(a, b); c != 0 {
		return c
	}
	return cmp.Compare(a.index, b.index)
}

func TestSortMatchesUsort(t *testing.T) {
	for _, c := range casefile.Fixed(t, casesFile, 2) {
		tokens := strings.Split(c[0], separator)
		elements := make([]element, len(tokens))
		for i, tok := range tokens {
			elements[i] = element{index: i, token: tok}
		}
		zendsort.Sort(elements, compareStable)
		got := make([]string, len(elements))
		for i, e := range elements {
			got[i] = strconv.Itoa(e.index)
		}
		if want := strings.Split(c[1], separator); !slices.Equal(got, want) {
			t.Errorf(errOrder, c[0], got, want)
		}
	}
}
