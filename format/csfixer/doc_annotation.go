package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// hasAttribute tells whether one of the attributes written together with the one at a place is of one of
// the classes.
func (f *file) hasAttribute(i int, classes ...string) bool {
	for _, group := range f.AttributeGroups(i) {
		for _, a := range group.Attributes {
			full := f.Resolve(a.Name, a.Start, tokens.ImportClass)
			if slices.ContainsFunc(classes, func(class string) bool { return token.EqualFoldASCII(full, class) }) {
				return true
			}
		}
	}
	return false
}

// annotate adds a tag to the docblock of the declaration at a place, or a docblock with it when there is
// none. One with a tag of those that prevent it stays as it is.
func (f *file) annotate(i int, tag string, preventing ...string) {
	doc := f.methodDoc(i)
	if !f.At(doc).Is(token.DocComment) {
		f.insertDoc(doc, tag)
		return
	}
	b := docs.Parse(f.At(doc).Text)
	if len(b.Tagged(preventing...)) > 0 {
		return
	}
	if len(b.Tagged(tag)) == 0 {
		b.MakeMultiLine(f.DetectIndent(f.NextNonSpace(doc)), f.Newline)
	}
	line := docs.Line(f.DetectIndent(doc) + docTagStart + tag + f.Newline)
	b.Lines = slices.Insert(b.Lines, len(b.Lines)-1, line)
	f.SetText(doc, b.String())
}

// insertDoc puts a docblock with a tag before the first token after a place that says something.
func (f *file) insertDoc(after int, tag string) {
	indent := f.DetectIndent(f.NextNonSpace(after))
	text := strings.Join([]string{
		token.TextDocCommentStart,
		indent + docTagStart + tag,
		indent + docCommentClose,
	}, f.Newline)
	at := f.Next(after)
	f.Insert(at, docComment(text), tokens.Space(f.Newline+indent))
	before := f.At(at - 1)
	if before.Is(token.Whitespace) {
		return
	}
	space := f.Newline
	if !before.Is(token.OpenTag) {
		space += f.Newline
	}
	f.Insert(at, tokens.Space(space+f.DetectIndent(at)))
}
