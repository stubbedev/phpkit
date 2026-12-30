package format

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/token"
)

const docLine = " * "

// EndedAt gives the outermost statement or declaration that the text up to an offset ended, as a
// brace or semicolon does that was just typed: the part to format then, by EditsIn. There is none in
// a file with errors.
func EndedAt(tree *ast.File, off uint32) (ended ast.Span, ok bool) {
	if off == 0 || len(tree.Errors) > 0 {
		return ended, false
	}
	ast.Covering(tree, ast.Span{Start: off - 1, End: off}, func(n ast.Node) bool {
		if n.Kind() != ast.KindProgram && n.Span().End == off {
			ended, ok = n.Span(), true
		}
		return !ok
	})
	return ended, ok
}

// ContinueDoc starts the line that an offset is on as one of the docblock around it, once a line
// break was typed there. It changes nothing outside of a docblock and on a line that has its *.
func ContinueDoc(tree *ast.File, src string, off uint32) ast.TextEdits {
	doc, ok := cursor.DocAt(tree, off)
	if !ok {
		return nil
	}
	start := uint32(strings.LastIndexByte(src[:off], token.CharNewline) + 1)
	line, _, _ := strings.Cut(src[start:], token.TextNewline)
	if start <= doc.Doc.Start || strings.IndexByte(line, token.CharAsterisk) >= 0 {
		return nil
	}
	return ast.TextEdits{{Span: ast.Span{Start: start, End: off}, Text: phpedit.Indentation(src, doc.Doc.Start) + docLine}}
}
