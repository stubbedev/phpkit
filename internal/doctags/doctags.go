// Package doctags gives the tags of doc comments as those who run tests read them: a name and the
// rest of its line.
package doctags

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

// Of gives the tags of a doc comment. It parses into the doc that it is given.
func Of(into *phpdoc.Doc, src string, doc ast.Span) iter.Seq2[string, string] {
	return func(yield func(name, value string) bool) {
		into.Parse(src, doc)
		for i := range into.Tags {
			name := into.Tags[i].Name
			line, _, _ := strings.Cut(src[name.End:doc.End-uint32(len(token.TextBlockCommentEnd))], token.TextNewline)
			if !yield(name.Text(src), strings.TrimSpace(line)) {
				return
			}
		}
	}
}

// At gives the tags of the doc comment of the declaration that is written at span.
func At(into *phpdoc.Doc, file tests.File, span ast.Span) iter.Seq2[string, string] {
	var doc ast.Span
	ast.Covering(file.Tree, span, func(n ast.Node) bool {
		if found := ast.DocOf(n); n.Span() == span && found != (ast.Span{}) {
			doc = found
		}
		return true
	})
	if doc == (ast.Span{}) {
		return func(func(string, string) bool) {}
	}
	return Of(into, file.Src, doc)
}
