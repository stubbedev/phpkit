package changes

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	tagAuthor     = "author"
	tagCategory   = "category"
	tagCopyright  = "copyright"
	tagExample    = "example"
	tagInheritDoc = "inheritdoc"
	tagLicense    = "license"
	tagLink       = "link"
	tagPackage    = "package"
	tagSee        = "see"
	tagSubpackage = "subpackage"
	tagTodo       = "todo"
	tagUses       = "uses"
	tagVersion    = "version"
)

// proseTags only tell people something. Any other that is not known may be read by a tool.
var proseTags = map[string]struct{}{
	tagAuthor: {}, tagCategory: {}, tagCopyright: {}, tagExample: {}, tagInheritDoc: {}, tagLicense: {}, tagLink: {},
	tagPackage: {}, tagSee: {}, tagSubpackage: {}, tagTodo: {}, tagUses: {}, tagVersion: {},
}

// doc writes the tags of a comment, in whatever order they are, without their descriptions and those
// that repeat a type of the code.
func (w *writer) doc(at ast.Span) {
	var doc phpdoc.Doc
	doc.Parse(w.Src, at)
	resolved := map[uint32]writtenName{}
	for name := range doc.Names() {
		if text := name.Text(); !token.IsBuiltinType(text, token.Latest) {
			resolved[name.Span().Start] = writtenName{name.Span().End, w.nameIn(token.TextNamespaceSeparator + names.Key(names.Class, w.Names.Class(text, at.End)))}
		}
	}
	var tags []string
	for i := range doc.Tags {
		tag := &doc.Tags[i]
		if !tag.Kind.Modelled() {
			if _, prose := proseTags[token.ToLowerASCII(tag.Name.Text(w.Src))]; tag.Kind == phpdoc.TagOther && !prose {
				tags = append(tags, w.unspaced(tag.Span, nil))
			}
			continue
		}
		if at == w.of.doc && w.repeats(tag, resolved) {
			continue
		}
		said := tag.Span
		if tag.Description != (ast.Span{}) {
			said.End = tag.Description.Start
		}
		tags = append(tags, w.unspaced(said, resolved))
	}
	slices.Sort(tags)
	for _, tag := range slices.Compact(tags) {
		w.write(tag)
	}
}

// repeats tells whether a tag gives the type that the code has there.
func (w *writer) repeats(tag *phpdoc.Tag, resolved map[uint32]writtenName) bool {
	native := token.TextNone
	switch tag.Kind {
	case phpdoc.TagParam:
		native = tag.VariableName(w.Src)
	case phpdoc.TagReturn:
		native = token.TextReturn
	case phpdoc.TagVar:
		native = token.TextVar
	}
	typ, ok := w.of.natives[native]
	if !ok || typ.IsNil() || tag.Type.IsNil() {
		return false
	}
	return w.unspaced(tag.Type.Span(), resolved) == w.unspaced(typ.Span(), w.written)
}

// unspaced gives a text without white space and the asterisks that lines begin with, and with full
// names.
func (w *writer) unspaced(at ast.Span, resolved map[uint32]writtenName) string {
	var b strings.Builder
	begins := false
	for i := at.Start; i < at.End; i++ {
		if name, ok := resolved[i]; ok && name.end <= at.End && name.end > i {
			b.WriteString(w.nameIn(name.text))
			i, begins = name.end-1, false
			continue
		}
		switch c := w.Src[i]; {
		case token.IsLineBreak(c):
			begins = true
		case strings.IndexByte(token.TextSpaces, c) >= 0, begins && c == token.CharAsterisk:
		default:
			begins = false
			b.WriteByte(c)
		}
	}
	return b.String()
}
