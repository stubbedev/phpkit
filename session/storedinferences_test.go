package session_test

import (
	"bytes"
	"testing"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/session"
)

const (
	wordSize           = 8
	errNothingInferred = "nothing that is inferred of %s was stored"
	errInferredApart   = "what is inferred of %s is stored otherwise once it was read"
)

func encodedInferences(t *testing.T, i *analyzer.Inferences) []byte {
	t.Helper()
	stored := i.Stored()
	words := make([]uint64, stored.EncodedSize()/wordSize+1)
	to := bytes.NewBuffer(memory.BorrowBytes(words)[:0])
	if err := stored.Encode(to); err != nil {
		t.Fatal(err)
	}
	return to.Bytes()
}

// TestStoredInferencesAreTheSame reads what is stored of the inferences and stores that again.
func TestStoredInferencesAreTheSame(t *testing.T) {
	for _, dir := range [...]string{untyped, answeringRoot} {
		_, s := openAt(t, dir, provingConfig())
		cb, versions := session.CodebaseOf(s), map[string]*codex.File{}
		for _, path := range s.Files() {
			if err := s.Issues(path, func(string, []analyzer.Issue) {}); err != nil {
				t.Fatal(err)
			}
			versions[path] = cb.FileVersion(path).Scan
		}
		stored := encodedInferences(t, s.Inferences())
		if len(stored) == len(encodedInferences(t, analyzer.NewInferences())) {
			t.Errorf(errNothingInferred, dir)
		}
		read := analyzer.InferencesFrom(stored, func(path string) *codex.File { return versions[path] })
		if !bytes.Equal(encodedInferences(t, read), stored) {
			t.Errorf(errInferredApart, dir)
		}
	}
}
