package session

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
)

// CodebaseOf gives the codebase that the analyzers of the session ask.
func CodebaseOf(s *Session) *codex.Codebase { return s.codebase }

// AsksLookedAt is how many asks it takes to tell what the first of a chain of files
// reaches, each of which asked for the one before it.
func AsksLookedAt(files int) (reached, looked int) {
	var a askedFor
	a.reset()
	for by := 1; by < files; by++ {
		a[analyzer.AskBodies].add(ask{of: uint32(by - 1), by: uint32(by)})
	}
	first := reach{seen: map[uint32]struct{}{}}
	first.add(0)
	a.restOn(&first)
	return len(first.files), a[analyzer.AskBodies].looked
}

// Waits tells whether an update waits for those that read.
func (s *Session) Waits() bool {
	s.gate.mu.Lock()
	defer s.gate.mu.Unlock()
	return s.gate.waiting > 0
}
