package frozentest

import (
	"testing"

	memory "github.com/stubbedev/memory-go"
)

const ownPages = 8<<10 + 1

// Copy returns a copy of data that faults when written to.
func Copy(tb testing.TB, data []byte) []byte {
	tb.Helper()
	l := new(memory.Local)
	tb.Cleanup(func() {
		if err := l.Close(); err != nil {
			tb.Error(err)
		}
	})
	s, err := memory.MakeSlice[byte](l, max(len(data), ownPages))
	if err != nil {
		tb.Fatal(err)
	}
	copy(s.Elems(), data)
	if err := memory.FreezeSlice(l, s); err != nil {
		tb.Fatal(err)
	}
	return s.Elems()[:len(data):len(data)]
}
