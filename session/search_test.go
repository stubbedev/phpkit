package session_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	paddedBy      = 1 << 16
	unpackedOf    = 4
	crateClass    = `Answering\Crate`
	crateFunction = `Answering\crated`
	errUnpacked   = "%d bytes were allocated to ask %v of %d files with %d bytes"
)

// padded opens a project with a lot of text behind the code of each file.
func padded(t *testing.T, dir string) (s *session.Session, size uint64) {
	t.Helper()
	_, s = openAt(t, dir, analyzer.Configure(analyzer.DefaultLevel))
	var set []plugins.Source
	for _, path := range s.Files() {
		src, err := s.Source(path)
		if err != nil {
			t.Fatal(err)
		}
		set = append(set, plugins.Source{Path: path, Src: src + strings.Repeat(token.TextNewline, paddedBy)})
	}
	if _, err := s.Update(set, nil); err != nil {
		t.Fatal(err)
	}
	return s, uint64(len(set) * paddedBy)
}

// allocated gives how much it takes to ask something again once nobody has the texts any more.
func allocated(t *testing.T, ask func() error) uint64 {
	t.Helper()
	if err := ask(); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := ask(); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestSearchesKeepTheTextsPacked asks for a name that no file has, and renames what few files name.
func TestSearchesKeepTheTextsPacked(t *testing.T) {
	phpref.SkipPooledAllocs(t)
	s, size := padded(t, answeringRoot)
	for of, ask := range map[session.Symbol]func(session.Symbol) error{
		{Kind: session.SymbolClass, Name: renamedTo}: func(of session.Symbol) error {
			_, err := s.References(t.Context(), session.SearchNaming, of)
			return err
		},
		{Kind: session.SymbolClass, Name: crateClass}: func(of session.Symbol) error {
			_, err := s.Rename(t.Context(), session.SearchNaming, renamedTo, of)
			return err
		},
		{Kind: session.SymbolFunction, Name: crateFunction}: func(of session.Symbol) error {
			_, err := s.Rename(t.Context(), session.SearchNaming, renamedTo, of)
			return err
		},
	} {
		if took := allocated(t, func() error { return ask(of) }); took > size/unpackedOf {
			t.Errorf(errUnpacked, took, of, len(s.Files()), size)
		}
	}
}
