package codecoverage

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	attributeIgnore = `PHPUnit\Framework\Attributes\CodeCoverageIgnore`
	tagIgnore       = phpdoc.TextTagMark + "codeCoverageIgnore"
	tagIgnoreStart  = tagIgnore + "Start"
	tagIgnoreEnd    = tagIgnore + "End"
	tagDeprecated   = phpdoc.TextTagMark + "deprecated"
	lineTagSpace    = string(rune(token.CharSpace))
	commentEdges    = token.TextPathSeparator + trimmed
)

func (f *file) findIgnored(resolved *names.Table) {
	f.ignoreMarked()
	var visit func(n, parent ast.Node)
	visit = func(n, parent ast.Node) {
		switch n.Kind() {
		case ast.KindAttributeGroup:
			ast.Children(n, func(attribute ast.Node) {
				f.attribute(ast.Narrow[ast.Attribute](attribute), parent, resolved)
				ast.Children(attribute, func(child ast.Node) { visit(child, attribute) })
			})
			return
		case ast.KindInterfaceDecl:
			if f.release == Release12 {
				f.head(n, ast.Narrow[ast.InterfaceDecl](n).Name())
				break
			}
			f.mark(f.startLine(n.Span()), f.endLine(n.Span()), isUncoverable)
		case ast.KindClassDecl:
			if name := ast.Narrow[ast.ClassDecl](n).Name(); !name.IsNil() {
				f.head(n, name)
				f.tagged(n)
			}
		case ast.KindTraitDecl:
			f.head(n, ast.Narrow[ast.TraitDecl](n).Name())
			f.tagged(n)
		case ast.KindEnumDecl, ast.KindMethod, ast.KindFunctionDecl:
			f.tagged(n)
		}
		ast.Children(n, func(child ast.Node) { visit(child, n) })
	}
	visit(f.tree.Program().Node(), ast.Node{})
}

// ignoreMarked finds the comments that leave out a line, or those between two of them.
func (f *file) ignoreMarked() {
	from := uint32(0)
	for at := range f.tokens {
		if !f.comments(at) {
			continue
		}
		number := f.startLine(f.spanOf(at))
		switch f.annotation(at) {
		case tagIgnore:
			f.mark(number, number, isIgnored)
		case tagIgnoreStart:
			from = number
		case tagIgnoreEnd:
			if from == 0 {
				from = number
			}
			f.mark(from, number, isIgnored)
		}
	}
}

func (f *file) annotation(at int) string {
	text := f.spanOf(at).Text(f.src)
	if f.release != Release12 {
		return strings.Trim(text, commentEdges)
	}
	annotation, line := strings.CutPrefix(strings.Trim(text, trimmed), token.TextLineComment)
	if !line {
		return token.TextNone
	}
	return strings.TrimPrefix(annotation, lineTagSpace)
}

func (f *file) head(n ast.Node, name ast.Identifier) {
	for _, number := range [...]uint32{f.startLine(n.Span()), f.startLine(name.Span())} {
		f.mark(number, number, isUncoverable)
	}
}

func (f *file) attribute(attribute ast.Attribute, of ast.Node, resolved *names.Table) {
	name := attribute.Name()
	for _, number := range [...]uint32{f.startLine(attribute.Span()), f.startLine(name.Span())} {
		f.mark(number, number, isUncoverable)
	}
	if is, _ := resolved.Lookup(name.ID()); is.Name == attributeIgnore {
		f.mark(f.startLine(of.Span()), f.endLine(of.Span()), isIgnored)
		return
	}
	f.tagged(attribute.Node())
}

// docBefore gives the doc comment right before a node, which is where php-parser looks. PHP itself
// also takes one after an attribute or a modifier.
func (f *file) docBefore(n ast.Node) string {
	for at := f.tokenAt(n.Span().Start) - 1; at >= 0 && (f.comments(at) || f.tokens[at].Kind == token.Whitespace); at-- {
		if f.tokens[at].Kind == token.DocComment {
			return f.spanOf(at).Text(f.src)
		}
	}
	return token.TextNone
}

func (f *file) tagged(n ast.Node) {
	doc := f.docBefore(n)
	if strings.Contains(doc, tagIgnore) {
		f.mark(f.startLine(n.Span()), f.endLine(n.Span()), isIgnored)
	}
	if strings.Contains(doc, tagDeprecated) {
		f.mark(f.startLine(n.Span()), f.endLine(n.Span()), isDeprecated)
	}
}
