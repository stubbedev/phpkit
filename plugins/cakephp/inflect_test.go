package cakephp

import (
	"os"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/token"
)

const (
	singularWords = "testdata/singular.txt"
	msgSingularOf = "singular(%q) = %q, want %q"
	msgClassNamed = "classify(%q) = %q, want %q"
)

// The file holds what Inflector::singularize() and Inflector::classify() of the
// underscored word give.
func TestWordsAreInflectedAsCakeDoes(t *testing.T) {
	lines, err := os.ReadFile(singularWords)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(lines)), token.TextNewline) {
		words := strings.Fields(line)
		if got := singular(words[0]); got != words[1] {
			t.Errorf(msgSingularOf, words[0], got, words[1])
		}
		if got := classify(underscore(words[0])); got != words[2] {
			t.Errorf(msgClassNamed, words[0], got, words[2])
		}
	}
}
