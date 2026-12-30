// Package links finds what a file leads to: web addresses, and the files that it includes.
package links

import (
	"cmp"
	"regexp"
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

// webAddress leaves the punctuation out that ends the sentence around an address.
const (
	notInAddress = "\\s\"'<>\\\\{}|^`"
	webAddress   = "https?://[^" + notInAddress + "]*[^" + notInAddress + `.,;:!?()\[\]]`
)

var addresses = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(webAddress) })

// Link is a place that leads to something. One to an included file has the include, of which
// session.Inspection.Included gives the file, and the span of its operand. For one without it the
// text at the span is the web address.
type Link struct {
	Span    ast.Span
	Include ast.Include
}

// Of gives the web addresses in the comments and strings of a file and outside of PHP, and what it
// includes, in the order of the source.
func Of(tree *ast.File, src string) (found []Link) {
	for _, t := range tree.Tokens(nil, src) {
		if t.Kind != token.Comment && t.Kind != token.DocComment && !t.Kind.IsText() {
			continue
		}
		for _, m := range addresses().FindAllStringIndex(t.Text(src), -1) {
			found = append(found, Link{Span: ast.Span{Start: t.Start + uint32(m[0]), End: t.Start + uint32(m[1])}})
		}
	}
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if include, ok := ast.As[ast.Include](n); ok && !ast.IsMissing(include.Operand()) {
			found = append(found, Link{Span: include.Operand().Span(), Include: include})
		}
		return true
	})
	slices.SortStableFunc(found, func(x, y Link) int { return cmp.Compare(x.Span.Start, y.Span.Start) })
	return found
}
