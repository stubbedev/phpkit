package consteval

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	urlAllocCases = "url_allocs.txt"
	urlAllocRuns  = 100
	errURLAllocs  = "parse_url(%q) allocates %v times, parse_url(%q) %v"
)

func TestParseURLWithoutPortAllocatesNoMore(t *testing.T) {
	allocs := func(url string) float64 {
		args := []Value{StringValue(url)}
		parse := parseURL(token.Latest)
		return testing.AllocsPerRun(urlAllocRuns, func() { parse(args) })
	}
	for _, c := range casefile.Fixed(t, urlAllocCases, 2) {
		withPort, withoutPort := c[0], c[1]
		if with, without := allocs(withPort), allocs(withoutPort); without > with {
			t.Errorf(errURLAllocs, withoutPort, without, withPort, with)
		}
	}
}
