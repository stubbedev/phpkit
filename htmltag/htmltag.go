// Package htmltag reads the tags of the HTML that a file has around its PHP.
package htmltag

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

// NamePattern is a regular expression for the name of a tag.
const NamePattern = `[a-zA-Z][-.:\w]*`

const (
	comment = `<!--(?s:.*?)-->`
	tag     = comment + `|<(/?)(` + NamePattern + `)((?:[^<>"']|"[^"]*"|'[^']*')*?)(/?)>`

	closingGroup, nameGroup, emptyGroup = 1, 2, 4

	area, base, br, col, embed   = "area", "base", "br", "col", "embed"
	hr, img, input, link, meta   = "hr", "img", "input", "link", "meta"
	source, param, track, wbreak = "source", "param", "track", "wbr"
)

var tags = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(tag) })

// voids are the elements that HTML gives no end tag.
var voids = [...]string{area, base, br, col, embed, hr, img, input, link, meta, param, source, track, wbreak}

type Kind uint8

const (
	Start Kind = iota
	End
	// Empty is of an element that has no end tag, as <br> or <x-cart/>.
	Empty
)

// Tag is one by where its name is.
type Tag struct {
	Name ast.Span
	Kind Kind
}

// Pair has where the names of a start tag and of its end tag are.
type Pair struct{ Start, End ast.Span }

// In gives the tags of a file in their order, also those with PHP in them, but none of an HTML
// comment.
func In(tree *ast.File, src string) (found []Tag) {
	for _, m := range tags().FindAllStringSubmatchIndex(outside(tree, src), -1) {
		if m[2*nameGroup] < 0 {
			continue
		}
		t := Tag{Name: ast.Span{Start: uint32(m[2*nameGroup]), End: uint32(m[2*nameGroup+1])}}
		switch {
		case m[2*closingGroup] < m[2*closingGroup+1]:
			t.Kind = End
		case m[2*emptyGroup] < m[2*emptyGroup+1] || slices.Contains(voids[:], token.ToLowerASCII(t.Name.Text(src))):
			t.Kind = Empty
		}
		found = append(found, t)
	}
	return found
}

// outside gives the text outside of PHP at its place, with spaces for the PHP.
func outside(tree *ast.File, src string) string {
	var out strings.Builder
	out.Grow(len(src))
	blank := func(to uint32) {
		for out.Len() < int(to) {
			out.WriteByte(token.CharSpace)
		}
	}
	for _, t := range tree.Tokens(nil, src) {
		if t.Kind == token.InlineHTML {
			blank(t.Start)
			out.WriteString(t.Text(src))
		}
	}
	blank(uint32(len(src)))
	return out.String()
}

// PairAt gives the pair of tags one of which has its name at an offset, or ending there.
func PairAt(tree *ast.File, src string, off uint32) (Pair, bool) {
	at := func(name ast.Span) bool { return name.Start <= off && off <= name.End }
	var open []ast.Span
	for _, t := range In(tree, src) {
		switch t.Kind {
		case Start:
			open = append(open, t.Name)
		case End:
			for i, start := range slices.Backward(open) {
				if start.Text(src) != t.Name.Text(src) {
					continue
				}
				if at(start) || at(t.Name) {
					return Pair{Start: start, End: t.Name}, true
				}
				open = open[:i]
				break
			}
		case Empty:
		}
	}
	return Pair{}, false
}
