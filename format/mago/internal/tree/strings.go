package tree

import (
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

func (p *Parser) interpolated() {
	mark := p.mark()
	p.prefix()
	p.leaf(Token, RoleOpen)
	p.parts(token.DoubleQuote)
	p.punctuation(token.DoubleQuote, RoleClose)
	p.close(InterpolatedString, NoRole, mark)
}

// prefix makes a node of the b before a string, and leaves the rest of the token.
func (p *Parser) prefix() {
	t := &p.tokens[p.at]
	if token.LowerASCII(p.tree.Src[t.Start]) != token.CharLowerB {
		return
	}
	p.add(node{kind: Keyword, role: RolePrefix, start: t.Start, end: t.Start + 1})
	t.Start++
}

func (p *Parser) shellExecute() {
	mark := p.mark()
	p.leaf(Token, RoleOpen)
	p.parts(token.Backtick)
	p.punctuation(token.Backtick, RoleClose)
	p.close(ShellExecuteString, NoRole, mark)
}

// parts reads the text and the interpolations of a string. Before an interpolation there is always a
// text, be it an empty one.
func (p *Parser) parts(end token.Kind) {
	for !p.is(end) {
		if p.is(token.EncapsedAndWhitespace) {
			p.leaf(LiteralStringPart, RolePart)
		} else {
			p.emptyPart()
		}
		if !p.is(end) {
			p.interpolation()
		}
	}
}

func (p *Parser) emptyPart() {
	at := p.tokens[p.at].Start
	p.add(node{kind: LiteralStringPart, role: RolePart, start: at, end: at})
}

func (p *Parser) document() {
	mark := p.mark()
	end := p.tokens[p.at+lexer.LiteralEnd(p.tokens[p.at:], 0)].Text(p.tree.Src)
	indent := len(end) - len(strings.TrimLeft(end, token.TextBlanks))
	p.prefix()
	p.leaf(Token, RoleOpen)
	for !p.is(token.EndHeredoc) {
		if !p.is(token.EncapsedAndWhitespace) || !p.lines(indent) {
			if p.is(token.EndHeredoc) {
				break
			}
			p.emptyPart()
		}
		if !p.is(token.EndHeredoc) {
			p.interpolation()
		}
	}
	p.leaf(Token, RoleClose)
	p.close(DocumentString, NoRole, mark)
}

// lines makes a part of each line of a text in a heredoc, without the indentation of the closing label
// and without the line end before that. It tells whether the last one is up to the end of the text.
func (p *Parser) lines(indent int) (isOpen bool) {
	src := p.tree.Src
	t := p.tokens[p.at]
	p.at++
	at, end := int(t.Start), int(t.End)
	if p.is(token.EndHeredoc) {
		end = at + len(withoutLineEnd(src[at:end]))
	}
	for at < end {
		if isLineEnd(src[at-1]) {
			for stop := min(at+indent, end); at < stop && strings.IndexByte(token.TextBlanks, src[at]) >= 0; {
				at++
			}
		}
		next := at + lineLength(src[at:end])
		isOpen = at < next && !isLineEnd(src[next-1])
		if at < next {
			p.add(node{kind: LiteralStringPart, role: RolePart, token: t.Kind, start: uint32(at), end: uint32(next)})
		}
		at = next
	}
	return isOpen
}

func isLineEnd(c byte) bool { return c == token.CharNewline || c == token.CharCarriageReturn }

// lineLength is the length of the first line with its end.
func lineLength(text string) int {
	i := strings.IndexAny(text, token.TextCRLF)
	switch {
	case i < 0:
		return len(text)
	case strings.HasPrefix(text[i:], token.TextCRLF):
		return i + len(token.TextCRLF)
	}
	return i + 1
}

func withoutLineEnd(text string) string {
	if before, ok := strings.CutSuffix(text, token.TextCRLF); ok {
		return before
	}
	if last := len(text) - 1; isLineEnd(text[last]) {
		return text[:last]
	}
	return text
}

func (p *Parser) interpolation() {
	switch p.kind() {
	case token.CurlyOpen:
		mark := p.mark()
		p.leaf(Token, RoleOpen)
		outer := p.inSimple
		p.inSimple = false
		p.expression(RoleExpression)
		p.inSimple = outer
		p.punctuation(token.RightBrace, RoleClose)
		p.close(BracedExpressionStringPart, RolePart, mark)
	case token.Variable:
		p.inSimple = true
		p.expression(RolePart)
		p.inSimple = false
	default:
		p.variable(RolePart)
	}
}

// simpleIndex reads the index of an interpolation without braces: a variable, an integer, or else a key
// that is a string, as 01 and -0 are.
func (p *Parser) simpleIndex() {
	mark := p.mark()
	switch p.kind() {
	case token.Variable:
		p.leaf(DirectVariable, RoleIndex)
	case token.Minus:
		p.leaf(UnaryPrefixOperator, RoleOperator)
		number := p.tokens[p.at]
		minus := p.tree.Start(p.top())
		if isInteger(p.tree.Src[minus:number.End]) {
			p.leaf(LiteralInteger, RoleOperand)
			p.close(UnaryPrefix, RoleIndex, mark)
			return
		}
		p.stack = p.stack[:mark]
		p.leaf(LocalIdentifier, RoleIndex)
		p.tree.nodes[p.top()].start = minus
	case token.NumString:
		if isInteger(p.text()) {
			p.leaf(LiteralInteger, RoleIndex)
		} else {
			p.leaf(LocalIdentifier, RoleIndex)
		}
	default:
		p.localIdentifier(RoleIndex)
	}
}

// isInteger tells whether PHP takes a key for the integer that it writes the same way.
func isInteger(text string) bool {
	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return false
	}
	var buffer [20]byte
	return string(strconv.AppendInt(buffer[:0], number, 10)) == text
}
