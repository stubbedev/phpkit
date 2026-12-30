package lexer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	lastSegmentCases = "last_segments.txt"
	namespaceCases   = "namespaces.txt"
	isLabelCases     = "is_label.txt"
	errLastSegment   = "LastSegment(%q) = %q, want %q"
	errNamespace     = "Namespace(%q) = %q, want %q"
	errIsLabel       = "IsLabel(%q) = %t, want %t"
)

func TestLastSegment(t *testing.T) {
	for _, c := range casefile.Fixed(t, lastSegmentCases, 2) {
		name, want := c[0], c[1]
		if got := LastSegment(name); got != want {
			t.Errorf(errLastSegment, name, got, want)
		}
	}
}

func TestNamespace(t *testing.T) {
	for _, c := range casefile.Fixed(t, namespaceCases, 2) {
		if got := Namespace(c[0]); got != c[1] {
			t.Errorf(errNamespace, c[0], got, c[1])
		}
	}
}

func TestIsLabel(t *testing.T) {
	for _, c := range casefile.Fixed(t, isLabelCases, 2) {
		s, want := c[0], casefile.Bool(t, c[1])
		if got := IsLabel(s); got != want {
			t.Errorf(errIsLabel, s, got, want)
		}
	}
}
