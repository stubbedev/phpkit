package hostfs_test

import (
	"maps"
	"testing"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/hostfs"
)

// TestByPath tells of the same path twice and lets another one take its memory, as a walk does.
func TestByPath(t *testing.T) {
	var asked hostfs.ByPath[hostfs.Accesses]
	told := []byte(phpFile)
	for _, by := range []hostfs.Access{hostfs.Look, hostfs.List} {
		of, _ := asked.Of(memory.BorrowString(told))
		*of |= by.Alone()
	}
	clear(told)
	want := map[string]hostfs.Accesses{phpFile: hostfs.Look.Alone() | hostfs.List.Alone()}
	if got := maps.Collect(asked.All()); !maps.Equal(got, want) {
		t.Errorf(errAsked, got, want)
	}
	if _, known := asked.Place(phpFile); !known {
		t.Errorf(errAsked, nil, want)
	}
}
