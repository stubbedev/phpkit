package syntax

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	componentOpen   = "<twig:"
	componentClose  = "</twig:"
	componentMarks  = "-:.@"
	selfClosing     = "/>"
	quoteDouble     = `"`
	quoteSingle     = "'"
	attributeName   = "name"
	blockContent    = "content"
	openBlock       = tagOpen + blank + tagBlock
	openEmbed       = tagOpen + blank + tagEmbed
	markupBlock     = componentOpen + tagBlock
	tagComponent    = "component"
	tagEndComponent = "endcomponent"
	tagProps        = "props"
)

// impliesNothing are the marks that stand in the tag of a component without being content of it.
var impliesNothing = [...]string{CommentOpen, openBlock, openEmbed, markupBlock, componentClose}

// Components reads a template for the tags that components stand for.
func Components(src string, own Additions) (found []naming.Tag) {
	if own.Components == nil || !strings.Contains(src, componentOpen) && !strings.Contains(src, tagComponent) {
		return nil
	}
	r := reader{src: src, own: own, components: &found}
	r.read()
	return found
}

func (r *reader) found(tag naming.Tag) {
	if r.components != nil {
		*r.components = append(*r.components, tag)
	}
}

// markup reads a tag of HTML if it is of a component, or of a block that one is given.
func (r *reader) markup() {
	rest := r.src[r.pos:]
	if strings.HasPrefix(rest, componentClose) {
		r.pos += len(componentClose)
		r.componentName()
		if r.pos < len(r.src) && r.src[r.pos] == token.CharGreaterThan {
			r.pos++
		}
		r.exit()
		return
	}
	if !strings.HasPrefix(rest, componentOpen) {
		r.pos++
		return
	}
	r.pos += len(componentOpen)
	tag := naming.Tag{At: r.componentName()}
	named, closed := r.attributes(&tag)
	name := tag.At.Text(r.src)
	if name == tagBlock {
		if named.Start != named.End {
			r.gives(naming.Block, lexeme{from: int(named.Start), to: int(named.End)})
		}
		r.enter()
		return
	}
	r.found(tag)
	if !closed {
		r.componentOf(name)
		r.scope.implicit = true
	}
}

// implies notes the block that a component is given by what stands in its tag outside of any, up to
// some length from here on.
func (r *reader) implies(length int) {
	if !r.scope.implicit || r.parts == nil {
		return
	}
	at := r.pos + length - len(strings.TrimLeft(r.src[r.pos:r.pos+length], spaces))
	rest := r.src[at:]
	if at == r.pos+length && slices.ContainsFunc(impliesNothing[:], func(mark string) bool { return strings.HasPrefix(rest, mark) }) {
		return
	}
	part := &r.parts[r.scope.part]
	part.Given = append(part.Given, naming.GivenWithin{Kind: naming.Block, Text: blockContent, At: ast.Span{Start: uint32(at), End: uint32(at)}})
	r.scope.implicit = false
}

func (r *reader) componentName() ast.Span {
	from := r.pos
	for r.pos < len(r.src) && (lexer.IsLabelChar(r.src[r.pos]) || strings.IndexByte(componentMarks, r.src[r.pos]) >= 0) {
		r.pos++
	}
	return ast.Span{Start: uint32(from), End: uint32(r.pos)}
}

// attributes reads up to the end of a tag, and gives the text of the attribute with the name of a block,
// and whether the tag has no closing one.
func (r *reader) attributes(tag *naming.Tag) (named ast.Span, closed bool) {
	for r.pos < len(r.src) {
		rest := r.src[r.pos:]
		switch {
		case rest[0] == token.CharGreaterThan:
			r.pos++
			return named, false
		case strings.HasPrefix(rest, selfClosing):
			r.pos += len(selfClosing)
			return named, true
		case strings.HasPrefix(rest, echoOpen):
			tag.More = append(tag.More, r.passed())
		case rest[0] == token.CharHash:
			r.pos += lineEnd(rest)
		default:
			if text, ok := r.attribute(tag); ok {
				named = text
			}
		}
	}
	return named, true
}

// attribute reads one, and gives its text if it is the name of a block.
func (r *reader) attribute(tag *naming.Tag) (text ast.Span, named bool) {
	computed := r.src[r.pos] == token.CharColon
	if computed {
		r.pos++
	}
	name := r.componentName()
	if r.pos == len(r.src) {
		tag.Awaited = name
	}
	if name.Start == name.End {
		if !computed {
			blank := strings.IndexByte(spaces, r.src[r.pos]) >= 0
			if r.pos++; blank && r.pos == len(r.src) {
				tag.Awaited = ast.Span{Start: uint32(r.pos), End: uint32(r.pos)}
			}
		}
		return ast.Span{}, false
	}
	v := naming.TagVariable{Name: name.Text(r.src), Type: (*types.Arena).True}
	if rest := r.src[r.pos:]; len(rest) > 2 && rest[0] == token.CharEquals && strings.IndexByte(token.TextQuotes, rest[1]) >= 0 {
		r.pos += 2
		quote := quoteDouble
		if rest[1] != token.CharDoubleQuote {
			quote = quoteSingle
		}
		if computed && rest[2] != rest[1] {
			r.text(r.pos)
			r.word(token.OpenTag, r.pos, r.pos)
			r.closing, r.braces = quote, 0
			v.At, v.Type = r.subject(), nil
		} else {
			from := r.pos
			v.At, v.Type = r.quoted(quote)
			text, named = ast.Span{Start: uint32(from), End: uint32(r.pos - 1)}, v.Name == attributeName
		}
	}
	tag.Passed = append(tag.Passed, v)
	return text, named
}

// quoted reads a text up to its quote. An echo that is all of it passes its value as it is.
func (r *reader) quoted(quote string) (ast.Span, func(*types.Arena) types.Type) {
	if strings.HasPrefix(r.src[r.pos:], echoOpen) {
		at := r.passed()
		if strings.HasPrefix(r.src[r.pos:], quote) {
			r.pos++
			return at, nil
		}
	}
	for r.pos < len(r.src) {
		switch r.src[r.pos] {
		case quote[0]:
			r.pos++
			return ast.Span{}, anyText
		case token.CharLeftBrace:
			if r.code() {
				continue
			}
		}
		r.pos++
	}
	return ast.Span{}, anyText
}

func anyText(dst *types.Arena) types.Type { return dst.String(0) }

// passed reads an echo whose value is given to a component.
func (r *reader) passed() ast.Span {
	r.text(r.pos)
	r.begin(token.OpenTag, echoClose)
	return r.subject()
}

// subject reads the expression of an opened tag, as the subject of a switch without cases.
func (r *reader) subject() ast.Span {
	r.imply(token.Switch, token.LeftParen)
	if l := r.peek(); l.form == formSpread {
		r.pos = l.to
	}
	at := r.located()
	r.imply(token.RightParen, token.Colon, token.EndSwitch)
	r.end()
	r.html = r.pos
	return at
}

// located reads an expression and tells where it is.
func (r *reader) located() ast.Span {
	begun := len(r.tokens)
	r.expression(bindsLowest)
	if len(r.tokens) == begun {
		return ast.Span{}
	}
	return ast.Span{Start: r.tokens[begun].Start, End: r.tokens[len(r.tokens)-1].End}
}

// ofComponents reads a tag that the components add to the language, if it is one.
func (r *reader) ofComponents(l lexeme) bool {
	switch r.textOf(l) {
	case tagComponent:
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen)
		r.component()
		r.imply(token.RightParen)
	case tagEndComponent:
		r.exit()
		r.skip()
	case tagProps:
		r.use(token.TemplateTag, l)
		r.imply(token.LeftParen, token.LeftBracket)
		r.props()
		r.imply(token.RightBracket, token.RightParen)
	default:
		return false
	}
	return true
}

func (r *reader) component() {
	var tag naming.Tag
	switch name := r.peek(); name.form {
	case formName:
		r.takeText(name)
		tag.At = name.span()
	case formString:
		r.take(name)
		tag.At = ast.Span{Start: uint32(name.from) + 1, End: uint32(name.to) - 1}
	default:
		tag.At = name.span()
	}
	if r.is(wordWith) {
		r.pos = r.peek().to
		r.imply(token.Comma)
		tag.More = append(tag.More, r.located())
	}
	r.found(tag)
	r.componentOf(tag.At.Text(r.src))
	r.skip()
}

// props reads the variables that a template takes, of which some have a default.
func (r *reader) props() {
	for {
		name := r.peek()
		if name.form != formName {
			return
		}
		r.takeText(name)
		if l := r.peek(); l.form == formAssign {
			r.takeAs(token.DoubleArrow, l)
			r.expression(bindsLowest)
		}
		if !r.accept(formComma) {
			return
		}
	}
}
