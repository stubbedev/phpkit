package session_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	paddedBy    = 1 << 16
	unpackedOf  = 4
	errUnpacked = "%d bytes were allocated to look into %d files with %d bytes"
)

// TestSearchesUnpackTextsIntoTheSameRoom looks into files that have a lot of text for a name that none has.
func TestSearchesUnpackTextsIntoTheSameRoom(t *testing.T) {
	_, s := openAt(t, answeringRoot, analyzer.Configure(analyzer.DefaultLevel))
	var padded []plugins.Source
	for _, path := range s.Files() {
		src, err := s.Source(path)
		if err != nil {
			t.Fatal(err)
		}
		padded = append(padded, plugins.Source{Path: path, Src: src + strings.Repeat(token.TextNewline, paddedBy)})
	}
	if _, err := s.Update(padded, nil); err != nil {
		t.Fatal(err)
	}
	look := func() {
		if _, err := s.References(t.Context(), session.SearchNaming, session.Symbol{Kind: session.SymbolClass, Name: renamedTo}); err != nil {
			t.Fatal(err)
		}
	}
	look()
	size := uint64(len(padded) * paddedBy)
	padded = nil
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	look()
	runtime.ReadMemStats(&after)
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > size/unpackedOf {
		t.Errorf(errUnpacked, allocated, len(s.Files()), size)
	}
}
