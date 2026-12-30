package session

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	inheritTag   = "inheritdoc"
	inheritsText = "{" + phpdoc.TextTagMark + inheritTag + "}"
	paragraph    = "\n\n"
)

// Documentation is what docblocks say about a symbol in words. Its types are those that the
// declaration has, which codex gives.
type Documentation struct {
	// Text is the summary and the description, or what the @var, @param, @property or @method
	// says that a property or magic member is documented by.
	Text string
	// Tags are the tags in their order, and after them those of the parameters, the return
	// value and what is thrown that only a declaration above has.
	Tags []DocumentedTag
}

// DocumentedTag is a tag of a docblock. Name is as written, without its @. About is the
// variable without $, or the method, that the tag is about.
type DocumentedTag struct {
	Kind  phpdoc.TagKind
	Name  string
	About string
	Text  string
}

// inheritedTags are those that say of a method what holds for one that overrides it.
var inheritedTags = [...]phpdoc.TagKind{phpdoc.TagParam, phpdoc.TagReturn, phpdoc.TagThrows}

type documenting struct {
	s    *Session
	in   Declarations
	seen map[Location]bool
}

// Documentation gives what docblocks say about a class, function, constant or member. A member
// has what it does not say itself from those it overrides or implements, and where it writes
// {@inheritDoc}. What PHP itself declares has no words. A parameter is among the tags of its
// function. Files that are not analysed are read again, whose error it gives.
func (s *Session) Documentation(of Symbol) (found Documentation, err error) {
	s.Read(func(in Declarations) {
		d := documenting{s: s, in: in, seen: map[Location]bool{}}
		found, err = d.of(d.declarations(of))
	})
	if err != nil {
		return Documentation{}, fmt.Errorf(errDocs, of.Name, err)
	}
	return found, nil
}

// declarations gives where a symbol is declared, and after it the declarations it inherits from.
func (d documenting) declarations(of Symbol) (at []Location) {
	add := func(l Location) {
		if !d.seen[l] {
			d.seen[l] = true
			at = append(at, l)
		}
	}
	if of.Kind == SymbolVariable {
		return nil
	}
	if own, ok := declaredIn(of, d.in); ok {
		add(own)
	}
	class := of.Class
	if of.Kind == SymbolClass {
		class = of.Name
	}
	k, ok := d.in.Class(class)
	if !ok {
		return at
	}
	for above := range k.Ancestors() {
		if of.Kind == SymbolClass {
			add(Location{Path: above.File().Path(), Span: above.NameSpan()})
			continue
		}
		if parent, ok := d.in.Class(above.Name()); ok {
			if look, ok := declares(parent, of); ok && look.Visibility() != symbols.Private {
				add(memberAt(look.Member()))
			}
		}
	}
	return at
}

func (d documenting) of(at []Location) (Documentation, error) {
	if len(at) == 0 {
		return Documentation{}, nil
	}
	own, err := d.at(at[0])
	if err != nil || !own.wanting() {
		return own.said, err
	}
	above, err := d.of(at[1:])
	if err != nil {
		return Documentation{}, err
	}
	return own.with(above), nil
}

// comment is what one docblock says.
type comment struct {
	said Documentation
	// member tells that a declaration without words has those from above.
	member bool
	asks   bool
}

func (c comment) wanting() bool { return c.member || c.asks }

func (c comment) with(above Documentation) Documentation {
	out := c.said
	switch at := strings.Index(strings.ToLower(out.Text), inheritsText); {
	case at >= 0:
		out.Text = strings.TrimSpace(out.Text[:at] + above.Text + out.Text[at+len(inheritsText):])
	case out.Text == token.TextNone:
		out.Text = above.Text
	}
	if !c.member {
		return out
	}
	for _, tag := range above.Tags {
		has := func(own DocumentedTag) bool { return own.Kind == tag.Kind && own.About == tag.About }
		if slices.Contains(inheritedTags[:], tag.Kind) && !slices.ContainsFunc(c.said.Tags, has) {
			out.Tags = append(out.Tags, tag)
		}
	}
	return out
}

// at reads the docblock of a declaration.
func (d documenting) at(l Location) (out comment, err error) {
	if l.Path == builtins.Path {
		return comment{}, nil
	}
	if f, err := d.s.file(l.Path); err == nil {
		return documented(f.input.Tree, f.input.Src, l.Span), nil
	}
	src, declared := d.s.declared[l.Path]
	if !declared {
		if src, err = hostfs.ReadString(d.s.host, l.Path); errors.Is(err, fs.ErrNotExist) {
			return comment{}, nil
		}
		if err != nil {
			return comment{}, hostfs.ReadError(l.Path, err)
		}
	}
	err = parser.Inspect(src, d.s.version, func(tree *ast.File) { out = documented(tree, src, l.Span) })
	return out, err
}

// documented reads what the docblock says of the declaration that has its name at a place.
func documented(tree *ast.File, src string, name ast.Span) (out comment) {
	var declared, within ast.Node
	ast.Covering(tree, name, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethod, ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindProperty,
			ast.KindClassConst, ast.KindEnumCase, ast.KindConst, ast.KindParam:
			within, declared = declared, n
		}
		return true
	})
	phpdoc.Inspect(func(doc *phpdoc.Doc) {
		if declared.IsNil() {
			out = magicMember(tree, src, name, doc)
			return
		}
		at := ast.DocOf(declared)
		if at != (ast.Span{}) {
			doc.Parse(src, at)
			out = said(doc, src)
		}
		if declared.Kind() == ast.KindParam && out.said.Text == token.TextNone {
			out.said.Text = parameterText(within, src, name.Text(src), doc)
		}
	})
	switch declared.Kind() {
	case ast.KindMethod, ast.KindProperty, ast.KindClassConst, ast.KindParam:
		out.member = true
	}
	return out
}

// parameterText gives what the docblock of a constructor says of a property it declares.
func parameterText(constructor ast.Node, src, name string, doc *phpdoc.Doc) string {
	if constructor.IsNil() || ast.DocOf(constructor) == (ast.Span{}) {
		return token.TextNone
	}
	doc.Parse(src, ast.DocOf(constructor))
	for tag := range doc.TagsOf(phpdoc.TagParam) {
		if tag.VariableName(src) == name {
			return strings.TrimSpace(doc.Prose(tag.Description))
		}
	}
	return token.TextNone
}

// magicMember reads what the tag says that declares a member in the docblock of its class.
func magicMember(tree *ast.File, src string, name ast.Span, doc *phpdoc.Doc) (out comment) {
	for at := range tree.Docs() {
		if !at.Doc.Covers(name) {
			continue
		}
		doc.Parse(src, at.Doc)
		for i := range doc.Tags {
			if tag := &doc.Tags[i]; tag.Span.Covers(name) {
				out.said.Text = strings.TrimSpace(doc.Prose(tag.Description))
			}
		}
	}
	return out
}

func said(doc *phpdoc.Doc, src string) (out comment) {
	parts := [...]string{strings.TrimSpace(doc.Prose(doc.Summary)), strings.TrimSpace(doc.Prose(doc.Description))}
	out.said.Text = strings.TrimSpace(strings.Join(parts[:], paragraph))
	out.asks = strings.Contains(strings.ToLower(out.said.Text), inheritsText)
	valued := token.TextNone
	for i := range doc.Tags {
		tag := &doc.Tags[i]
		text := strings.TrimSpace(doc.Prose(tag.Description))
		name := tag.Name.Text(src)
		if strings.EqualFold(name, inheritTag) {
			out.asks = true
			continue
		}
		about := tag.VariableName(src)
		switch tag.Kind {
		case phpdoc.TagVar:
			valued = text
		case phpdoc.TagMethod:
			about = tag.Ident.Text(src)
		}
		out.said.Tags = append(out.said.Tags, DocumentedTag{Kind: tag.Kind, Name: name, About: about, Text: text})
	}
	if out.said.Text == token.TextNone {
		out.said.Text = valued
	}
	return out
}
