package tree

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// lookahead is how far the parser looks beyond the current token.
const lookahead = 2

// lex gives the parser the tokens that mago reads: the line end after a closing tag is text, yield from
// is two words, and a name with separators is one token in every version. Comments go to the tree.
func (p *Parser) lex(version token.Version) {
	src := p.tree.Src
	p.raw = lexer.AppendSyntax(p.raw[:0], src, version)
	p.tokens = p.tokens[:0]
	for i := range p.raw {
		t := p.raw[i]
		switch t.Kind {
		case token.Comment, token.DocComment:
			p.comment(t, i+1 < len(p.raw) && p.raw[i+1].Kind == token.CloseTag)
		case token.OpenTag:
			t.End = t.Start + uint32(len(token.TextOpenTag))
			p.push(t)
		case token.CloseTag:
			p.closeTag(t)
		case token.InlineHTML:
			p.html(t)
		case token.YieldFrom:
			p.yieldFrom(t, version)
		case token.NamespaceSeparator, token.Identifier, token.Namespace:
			p.name(t, version)
		default:
			t.Kind = t.Kind.Canonical()
			p.push(t)
		}
	}
	end := uint32(len(src))
	for range lookahead + 1 {
		p.push(lexer.Token{Start: end, End: end})
	}
}

func (p *Parser) push(t lexer.Token) { p.tokens = append(p.tokens, t) }

func (p *Parser) comment(t lexer.Token, beforeTag bool) {
	text := t.Text(p.tree.Src)
	c := Comment{
		Start:   t.Start,
		End:     t.End,
		IsBlock: strings.HasPrefix(text, token.TextBlockCommentStart),
		IsHash:  text[0] == token.CharHash,
	}
	if !c.IsBlock {
		trimmed := strings.TrimRight(text, token.TextCRLF)
		if last := len(trimmed) - 1; beforeTag && last > 0 && isBlank(trimmed[last]) {
			trimmed = trimmed[:last]
		}
		c.End = t.Start + uint32(len(trimmed))
	}
	p.tree.Comments = append(p.tree.Comments, c)
}

func (p *Parser) closeTag(t lexer.Token) {
	end := t.End
	t.End = t.Start + uint32(len(token.TextCloseTag))
	p.push(t)
	if t.End < end {
		p.push(lexer.Token{Kind: token.InlineHTML, Start: t.End, End: end})
	}
}

func (p *Parser) html(t lexer.Token) {
	if last := len(p.tokens) - 1; last >= 0 && p.tokens[last].Kind == token.InlineHTML {
		p.tokens[last].End = t.End
		return
	}
	if line := shebangLine(p.tree.Src); t.Start == 0 && line > 0 && line < t.End {
		p.push(lexer.Token{Kind: token.InlineHTML, End: line})
		t.Start = line
	}
	p.push(t)
}

// shebangLine is the length of the first line with its end if it names an interpreter, and else 0.
func shebangLine(src string) uint32 {
	if !strings.HasPrefix(src, token.TextShebang) {
		return 0
	}
	return uint32(strings.IndexByte(src, token.CharNewline) + 1)
}

func (p *Parser) yieldFrom(t lexer.Token, version token.Version) {
	yield := lexer.Token{Kind: token.Yield, Start: t.Start, End: t.Start + uint32(len(token.TextYield))}
	from := lexer.Token{Kind: token.YieldFrom, Start: t.End - uint32(len(token.TextFrom)), End: t.End}
	p.between = lexer.AppendSyntaxCode(p.between[:0], p.tree.Src[yield.End:from.Start], version)
	for _, c := range p.between {
		c.Start += yield.End
		c.End += yield.End
		p.comment(c, false)
	}
	p.push(yield)
	p.push(from)
}

// name joins the parts of a name, which are tokens of their own before PHP 8.
func (p *Parser) name(t lexer.Token, version token.Version) {
	last := len(p.tokens) - 1
	if version >= token.PHP80 || last < 0 {
		p.push(t)
		return
	}
	before := &p.tokens[last]
	switch {
	case t.Kind == token.NamespaceSeparator:
	case before.Kind != token.NamespaceSeparator:
	case last > 0 && isName(p.tokens[last-1].Kind) && p.tokens[last-1].End == before.Start:
		p.tokens = p.tokens[:last]
		p.tokens[last-1].Kind = qualified(p.tokens[last-1].Kind)
		p.tokens[last-1].End = t.End
		return
	default:
		before.Kind = token.NameFullyQualified
		before.End = t.End
		return
	}
	p.push(t)
}

func isName(k token.Kind) bool {
	switch k {
	case token.Identifier, token.Namespace, token.NameQualified, token.NameFullyQualified, token.NameRelative:
		return true
	}
	return false
}

func qualified(k token.Kind) token.Kind {
	switch k {
	case token.Identifier:
		return token.NameQualified
	case token.Namespace:
		return token.NameRelative
	}
	return k
}

func isBlank(c byte) bool { return strings.IndexByte(token.TextSpaces, c) >= 0 }
