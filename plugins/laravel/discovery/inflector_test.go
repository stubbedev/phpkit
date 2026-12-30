package discovery_test

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
)

const (
	defaultTableCases = "default_tables.txt"
	errDefaultTable   = "DefaultTable(%q) = %q, %v; want %q"
)

func TestDefaultTableNamesTheTableAsLaravelDoes(t *testing.T) {
	for _, c := range casefile.Fixed(t, defaultTableCases, 2) {
		if got, ok := discovery.DefaultTable(c[0]); !ok || got != c[1] {
			t.Errorf(errDefaultTable, c[0], got, ok, c[1])
		}
	}
}
