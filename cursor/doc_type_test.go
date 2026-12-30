package cursor_test

import (
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	docTypeCases = "doc_types.txt"
	docVar       = "/** @var "
	errDocType   = "%q: got %q, %v, want %q, %v"
	errTag       = "%q is given twice or is no tag"
	errTypeWord  = "%q is no type"
)

func TestDocType(t *testing.T) {
	for _, c := range casefile.Fixed(t, docTypeCases, 3) {
		wantOK := casefile.Bool(t, c[1])
		if partial, ok := cursor.DocTypeAt(c[0]); partial != c[2] || ok != wantOK {
			t.Errorf(errDocType, c[0], partial, ok, c[2], wantOK)
		}
	}
}

func TestTypeWords(t *testing.T) {
	for _, word := range phpdoc.TypeWords() {
		text := docVar + word + token.TextBlockCommentEnd
		phpdoc.Inspect(func(doc *phpdoc.Doc) {
			if doc.Parse(text, ast.Span{End: uint32(len(text))}); len(doc.Errors) > 0 || doc.Tags[0].Type.IsNil() {
				t.Errorf(errTypeWord, word)
			}
		})
	}
}

func TestWrittenTags(t *testing.T) {
	given := map[string]bool{}
	for tag := range phpdoc.WrittenTags() {
		text := token.TextDocCommentStart + tag + token.TextBlockCommentEnd
		phpdoc.Inspect(func(doc *phpdoc.Doc) {
			doc.Parse(text, ast.Span{End: uint32(len(text))})
			if len(doc.Tags) != 1 || doc.Tags[0].Kind.Written() != tag || given[tag] {
				t.Errorf(errTag, tag)
			}
		})
		given[tag] = true
	}
}
