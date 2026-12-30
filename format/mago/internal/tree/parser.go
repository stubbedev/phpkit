package tree

import (
	"fmt"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/internal/syntax"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const errUnexpected = "the formatter cannot place %q"

// Parser makes trees. It reuses its memory: a tree holds until the next one is made.
type Parser struct {
	tree    Tree
	raw     []lexer.Token
	between []lexer.Token
	tokens  []lexer.Token
	at      int
	// stack has the nodes that are not yet in another.
	stack []ID
	// inSimple is set within an interpolation without braces, where an index is a bare word or number.
	inSimple bool
	version  token.Version
}

// Parse gives the tree of a file. The error is an *ast.SyntaxError if PHP cannot parse it.
func Parse(path, src string, version token.Version) (*Tree, error) {
	return new(Parser).Parse(path, src, version)
}

// unexpected is the panic with which the parser leaves a source that it cannot read.
type unexpected struct{ at lexer.Token }

// Parse is Parse in the memory of the last tree, which must no longer be used.
func (p *Parser) Parse(path, src string, version token.Version) (tree *Tree, err error) {
	if err := syntax.Check(path, src, version); err != nil {
		return nil, err
	}
	p.tree.reset(src)
	p.version, p.at, p.stack, p.inSimple = version, 0, p.stack[:0], false
	p.lex(version)
	defer func() {
		switch stop := recover().(type) {
		case nil:
		case unexpected:
			tree, err = nil, ast.Error{
				Start:   stop.at.Start,
				End:     stop.at.End,
				Message: fmt.Sprintf(errUnexpected, stop.at.Text(src)),
			}.In(path, src)
		default:
			panic(stop)
		}
	}()
	p.program()
	return &p.tree, nil
}

func (p *Parser) program() {
	for p.kind() != token.Invalid {
		p.statement(RoleStatement)
	}
	t := &p.tree
	root := &t.nodes[t.Root()]
	root.first, root.count = uint32(len(t.children)), uint32(len(p.stack))
	if len(p.stack) > 0 {
		root.start = t.Start(p.stack[0])
		root.end = t.End(p.top())
	}
	p.adopt(t.Root(), 0)
}

func (p *Parser) fail() { panic(unexpected{p.tokens[p.at]}) }

func (p *Parser) kind() token.Kind { return p.tokens[p.at].Kind }

func (p *Parser) peek(n int) token.Kind { return p.tokens[min(p.at+n, len(p.tokens)-1)].Kind }

func (p *Parser) is(k token.Kind) bool { return p.kind() == k }

func (p *Parser) text() string { return p.tokens[p.at].Text(p.tree.Src) }

func (p *Parser) mark() int { return len(p.stack) }

func (p *Parser) top() ID { return p.stack[len(p.stack)-1] }

// as gives the last node a role.
func (p *Parser) as(role Role) { p.tree.nodes[p.top()].role = role }

func (p *Parser) add(n node) {
	p.stack = append(p.stack, ID(len(p.tree.nodes)))
	p.tree.nodes = append(p.tree.nodes, n)
}

// leaf makes a node of the current token.
func (p *Parser) leaf(kind Kind, role Role) {
	t := p.tokens[p.at]
	if t.Kind == token.Invalid {
		p.fail()
	}
	p.at++
	p.add(node{kind: kind, role: role, token: t.Kind, start: t.Start, end: t.End})
}

func (p *Parser) expect(k token.Kind, kind Kind, role Role) {
	if !p.is(k) {
		p.fail()
	}
	p.leaf(kind, role)
}

func (p *Parser) punctuation(k token.Kind, role Role) { p.expect(k, Token, role) }

func (p *Parser) keyword(k token.Kind, role Role) { p.expect(k, Keyword, role) }

func (p *Parser) optional(k token.Kind, kind Kind, role Role) {
	if p.is(k) {
		p.leaf(kind, role)
	}
}

// close makes a node of all since the mark.
func (p *Parser) close(kind Kind, role Role, mark int) {
	if mark == len(p.stack) {
		p.fail()
	}
	t := &p.tree
	id := ID(len(t.nodes))
	t.nodes = append(t.nodes, node{
		kind:  kind,
		role:  role,
		start: t.Start(p.stack[mark]),
		end:   t.End(p.top()),
		first: uint32(len(t.children)),
		count: uint32(len(p.stack) - mark),
	})
	p.adopt(id, mark)
	p.stack = append(p.stack, id)
}

func (p *Parser) adopt(parent ID, mark int) {
	for _, child := range p.stack[mark:] {
		p.tree.nodes[child].parent = parent
	}
	p.tree.children = append(p.tree.children, p.stack[mark:]...)
	p.stack = p.stack[:mark]
}

// startAfter lets the last node start where mago has it start: at its first child without the role.
func (p *Parser) startAfter(role Role) {
	for _, child := range p.tree.Children(p.top()) {
		if p.tree.Role(child) != role {
			p.tree.nodes[p.top()].start = p.tree.Start(child)
			return
		}
	}
}

// separated reads elements with commas between them until an end that is not consumed.
func (p *Parser) separated(element func(*Parser), ends ...token.Kind) {
	for !slices.Contains(ends, p.kind()) {
		element(p)
		if !p.is(token.Comma) {
			return
		}
		p.leaf(Token, RoleComma)
	}
}

// enclosed reads elements with commas between them and the brackets around them.
func (p *Parser) enclosed(open, end token.Kind, element func(*Parser)) {
	p.punctuation(open, RoleOpen)
	p.separated(element, end)
	p.punctuation(end, RoleClose)
}

func (p *Parser) terminator() {
	mark := p.mark()
	if p.is(token.Semicolon) {
		p.leaf(Token, NoRole)
	} else {
		p.expect(token.CloseTag, ClosingTag, NoRole)
		if p.is(token.OpenTag) {
			p.leaf(OpeningTag, NoRole)
		}
	}
	p.close(Terminator, RoleTerminator, mark)
}

func (p *Parser) isTerminator() bool { return p.is(token.Semicolon) || p.is(token.CloseTag) }

func (p *Parser) identifier(role Role) {
	switch p.kind() {
	case token.NameFullyQualified:
		p.leaf(FullyQualifiedIdentifier, role)
	case token.NameQualified, token.NameRelative:
		p.leaf(QualifiedIdentifier, role)
	default:
		p.localIdentifier(role)
	}
}

func isWord(k token.Kind) bool { return k.IsSemiReserved() || k == token.HaltCompiler }

func (p *Parser) localIdentifier(role Role) {
	if !isWord(p.kind()) {
		p.fail()
	}
	p.leaf(LocalIdentifier, role)
}

func (p *Parser) directVariable(role Role) { p.expect(token.Variable, DirectVariable, role) }

func (p *Parser) variable(role Role) {
	mark := p.mark()
	switch p.kind() {
	case token.Variable:
		p.leaf(DirectVariable, role)
	case token.DollarOpenCurlyBraces:
		p.leaf(Token, RoleOpen)
		p.indirectVariable(role, mark)
	default:
		p.punctuation(token.Dollar, RoleOpen)
		if p.is(token.LeftBrace) {
			p.tree.nodes[p.top()].end = p.tokens[p.at].End
			p.at++
			p.indirectVariable(role, mark)
			return
		}
		p.variable(RoleVariable)
		p.close(NestedVariable, role, mark)
	}
}

func (p *Parser) indirectVariable(role Role, mark int) {
	if p.is(token.StringVarname) {
		name := p.mark()
		p.leaf(LocalIdentifier, RoleExpression)
		if p.is(token.LeftBracket) {
			p.subscript(name)
			p.as(RoleExpression)
		}
	} else {
		p.expression(RoleExpression)
	}
	p.punctuation(token.RightBrace, RoleClose)
	p.close(IndirectVariable, role, mark)
}

func (p *Parser) attributes() {
	for p.is(token.Attribute) {
		mark := p.mark()
		p.enclosed(token.Attribute, token.RightBracket, (*Parser).attribute)
		p.close(AttributeList, RoleAttribute, mark)
	}
}

func (p *Parser) attribute() {
	mark := p.mark()
	p.identifier(RoleName)
	if p.is(token.LeftParen) {
		p.partialArguments()
	}
	p.close(Attribute, RoleItem, mark)
}

func (p *Parser) modifiers() {
	for isModifier(p.kind()) {
		p.leaf(Modifier, RoleModifier)
	}
}

func isModifier(k token.Kind) bool {
	switch k {
	case token.Public, token.Protected, token.Private, token.PublicSet, token.ProtectedSet, token.PrivateSet,
		token.Static, token.Final, token.Abstract, token.Readonly:
		return true
	}
	return false
}
