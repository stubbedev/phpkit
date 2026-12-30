package tree

import "github.com/stubbedev/phpkit/token"

// hintWords are the types with a name of their own that PHP reads as an identifier.
var hintWords = [...]struct {
	text string
	kind Kind
}{
	{token.TextNull, HintNull},
	{token.TextTrue, HintTrue},
	{token.TextFalse, HintFalse},
	{token.TextSelf, HintSelf},
	{token.TextParent, HintParent},
	{token.TextVoid, HintVoid},
	{token.TextNever, HintNever},
	{token.TextFloat, HintFloat},
	{token.TextBool, HintBool},
	{token.TextInt, HintInt},
	{token.TextString, HintString},
	{token.TextObject, HintObject},
	{token.TextMixed, HintMixed},
	{token.TextIterable, HintIterable},
}

func (p *Parser) isHint() bool {
	switch k := p.kind(); k {
	case token.Question, token.LeftParen, token.Array, token.Callable, token.Static, token.Enum:
		return true
	default:
		return isName(k) && k != token.Namespace
	}
}

func (p *Parser) optionalHint() {
	if p.isHint() {
		p.hint(RoleHint)
	}
}

// hint reads a type. What follows an operator is one type, so A|B|C is A|(B|C).
func (p *Parser) hint(role Role) {
	mark := p.mark()
	p.hintOperand(role)
	kind := UnionHint
	switch {
	case p.is(token.BitwiseOr):
	case p.is(token.Ampersand) && !endsHint(p.peek(1)):
		kind = IntersectionHint
	default:
		return
	}
	p.as(RoleLeft)
	p.leaf(Token, RoleOperator)
	p.hint(RoleRight)
	p.close(kind, role, mark)
}

// endsHint tells whether an ampersand before a token is that of a parameter by reference.
func endsHint(k token.Kind) bool {
	return k == token.Variable || k == token.Ellipsis || k == token.Ampersand
}

func (p *Parser) hintOperand(role Role) {
	mark := p.mark()
	switch p.kind() {
	case token.Question:
		p.leaf(Token, RoleQuestion)
		p.hint(RoleHint)
		p.close(NullableHint, role, mark)
	case token.LeftParen:
		p.leaf(Token, RoleOpen)
		p.hint(RoleHint)
		p.punctuation(token.RightParen, RoleClose)
		p.close(ParenthesizedHint, role, mark)
	case token.Array:
		p.leaf(HintArray, role)
	case token.Callable:
		p.leaf(HintCallable, role)
	case token.Static:
		p.leaf(HintStatic, role)
	case token.Identifier:
		p.leaf(hintKind(p.text()), role)
	default:
		p.identifier(role)
	}
}

func hintKind(name string) Kind {
	for _, w := range hintWords {
		if token.EqualFoldASCII(name, w.text) {
			return w.kind
		}
	}
	return LocalIdentifier
}
