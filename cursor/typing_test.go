package cursor_test

import (
	"testing"

	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	typingCases = "typing.txt"
	docTagCases = "doc_tags.txt"
	noAccess    = "-"
	errTyping   = "%s: %q after %v, called %v"
	errDocTag   = "%s: %q, %v, want %q"
)

func TestTypingAt(t *testing.T) {
	for _, c := range casefile.Fixed(t, typingCases, 4) {
		_, src, off := cursorTree(t, c[0])
		is := cursor.TypingAt(src, off)
		access := noAccess
		if is.Access != token.Invalid {
			access = is.Access.Text()
		}
		if is.Span.Text(src) != c[1] || access != c[2] || is.Called != casefile.Bool(t, c[3]) {
			t.Errorf(errTyping, c[0], is.Span.Text(src), is.Access, is.Called)
		}
	}
}

func TestDocTagAt(t *testing.T) {
	for _, c := range casefile.Fixed(t, docTagCases, 2) {
		tree, src, off := cursorTree(t, c[0])
		if at, ok := cursor.DocTagAt(tree, src, off); at.Text(src) != c[1] || ok != (c[1] != token.TextNone) {
			t.Errorf(errDocTag, c[0], at.Text(src), ok, c[1])
		}
	}
}
