package mago

import (
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

func (p *printer) program() layout.Doc {
	root := p.Root()
	p.enter(tree.Program, root)
	body := p.printBlockBody(p.run(root, tree.RoleStatement))
	p.leave()
	if p.halted {
		return body
	}
	parts := append(p.List(7), body, layout.TrimNewlines, layout.HardLine)
	if p.scripting {
		if comments := p.danglingComments(offset(len(p.Src)), false); comments != layout.Empty {
			parts = append(parts, layout.HardLine, comments, layout.TrimNewlines, layout.HardLine)
		}
	}
	return p.Sequence(parts...)
}

func (p *printer) statement(n tree.ID) layout.Doc {
	outer := p.terminatesScript
	p.terminatesScript = p.endsScript(n)
	if p.Is(n, tree.ClosingTag) {
		p.terminatesScript = p.isBodyFrame(p.ancestor(0).kind)
	}
	doc := p.print(tree.Statement, n, func() layout.Doc { return p.statementByKind(n) })
	p.terminatesScript = outer
	return doc
}

// isBodyFrame tells whether a node of a kind has a single statement as what it controls.
func (p *printer) isBodyFrame(kind tree.Kind) bool {
	switch kind {
	case tree.IfStatementBody, tree.IfStatementBodyElseIfClause, tree.IfStatementBodyElseClause, tree.WhileBody,
		tree.ForBody, tree.ForeachBody, tree.DeclareBody:
		return true
	default:
		return false
	}
}

func (p *printer) statementByKind(n tree.ID) layout.Doc {
	switch p.Kind(n) {
	case tree.Class, tree.Interface, tree.Trait, tree.Enum:
		return p.printClassLike(n)
	case tree.Function:
		return p.functionLike(n)
	case tree.Block:
		return p.block(n)
	case tree.Use:
		return p.use(n, func() layout.Doc { return p.terminator(p.lastTerminator(n)) })
	case tree.ClosingTag:
		return p.closingTag(n)
	case tree.Noop:
		return p.symbol(token.Semicolon)
	case tree.OpeningTag:
		p.scripting = true
	case tree.Inline, tree.InlineShebang:
		p.scripting = false
	case tree.HaltCompiler:
		p.scripting, p.halted = false, true
	default:
	}
	return p.print(p.Kind(n), n, func() layout.Doc { return p.statementContent(n) })
}

func (p *printer) statementContent(n tree.ID) layout.Doc {
	switch p.Kind(n) {
	case tree.OpeningTag:
		return p.Text(token.TextOpenTag)
	case tree.Inline, tree.InlineShebang:
		return p.inline(n)
	case tree.EchoTag:
		return p.echoTag(n)
	case tree.Declare:
		return p.declare(n)
	case tree.Namespace:
		return p.namespace(n)
	case tree.If:
		return p.ifStatement(n)
	case tree.Switch:
		return p.switchStatement(n)
	case tree.While:
		return p.whileLoop(n)
	case tree.DoWhile:
		return p.doWhile(n)
	case tree.For:
		return p.forLoop(n)
	case tree.Foreach:
		return p.foreachLoop(n)
	case tree.Break, tree.Continue:
		return p.jump(n)
	case tree.Try:
		return p.try(n)
	case tree.Label:
		return p.Group(p.identifier(p.Get(n, tree.RoleName)), p.symbol(token.Colon))
	default:
		return p.simpleStatement(n)
	}
}

// simpleStatement prints a statement of a keyword, what is behind it, and a terminator.
func (p *printer) simpleStatement(n tree.ID) layout.Doc {
	keyword, terminator := p.Get(n, tree.RoleKeyword), p.lastTerminator(n)
	contents := p.List(8)
	switch p.Kind(n) {
	case tree.ExpressionStatement:
		contents = append(contents, p.expression(p.Get(n, tree.RoleExpression)))
		end := p.terminator(terminator)
		if chain := p.takeChain(); chain.group != 0 {
			contents = append(contents, p.danglingSemicolon(chain))
		}
		return p.Sequence(append(contents, end)...)
	case tree.Return:
		return p.returnStatement(n)
	case tree.Echo:
		contents = append(contents, p.keywordValues(keyword, p.nodes(n, tree.RoleValue))...)
		if !p.endsWithSemicolon(terminator) {
			contents = append(contents, layout.SoftLine)
		}
	case tree.Constant:
		if attributes := p.attributeLists(n); attributes != layout.Empty {
			contents = append(contents, attributes, layout.HardLine)
		}
		contents = p.commaSeparated(append(contents, p.keyword(keyword)), p.nodes(n, tree.RoleItem), p.constantItem)
	case tree.Global:
		contents = p.commaSeparated(append(contents, p.keyword(keyword)), p.nodes(n, tree.RoleVariable), p.variable)
	case tree.Static:
		contents = p.commaSeparated(append(contents, p.keyword(keyword)), p.nodes(n, tree.RoleItem), p.staticItem)
	case tree.Unset:
		contents = append(contents, p.keyword(keyword), p.symbol(token.LeftParen))
		contents = append(p.appendUnsetValues(contents, p.nodes(n, tree.RoleValue)), p.symbol(token.RightParen))
	case tree.Goto:
		contents = append(contents, p.keyword(keyword), layout.Space, p.identifier(p.Get(n, tree.RoleLabel)))
	case tree.HaltCompiler:
		contents = append(contents, p.keyword(keyword), p.symbol(token.LeftParen), p.symbol(token.RightParen))
	default:
		panic(p.Kind(n))
	}
	return p.Group(append(contents, p.terminator(terminator))...)
}

func (p *printer) appendUnsetValues(contents []layout.Doc, values []tree.ID) []layout.Doc {
	if len(values) == 0 {
		return contents
	}
	printed, comma := p.Join(layout.CommaLine, p.each(values, p.expression)...), layout.Empty
	if p.hasCommaInCalls() {
		comma = p.IfBreak(p.symbol(token.Comma), layout.Empty)
	}
	return append(contents, p.Indent(layout.SoftLine, printed, comma), layout.SoftLine)
}

func (p *printer) returnStatement(n tree.ID) layout.Doc {
	contents := append(p.List(5), p.keyword(p.Get(n, tree.RoleKeyword)))
	if value := p.Get(n, tree.RoleValue); value != tree.None {
		if p.isHeredocAfterLineComment(p.Start(value)) {
			contents = append(contents, p.Indent(layout.HardLine, p.returnValue(value)))
		} else {
			contents = append(contents, layout.Space, p.returnValue(value))
		}
	}
	terminator := p.terminator(p.lastTerminator(n))
	chain := p.takeChain()
	if chain.group != 0 {
		contents = append(contents, p.danglingSemicolon(chain))
	}
	return p.GroupOf(layout.Group{ID: chain.group}, append(contents, terminator)...)
}

// takeChain gives the chain of members that ends the statement, if its semicolon goes on the next line.
func (p *printer) takeChain() chainContext {
	chain := p.chain
	p.chain = chainContext{}
	if !p.set.MethodChainSemicolonOnNextLine {
		return chainContext{}
	}
	return chain
}

// danglingSemicolon prints what goes before the terminator behind a chain of members. A closing tag
// stays the terminator.
func (p *printer) danglingSemicolon(chain chainContext) layout.Doc {
	line := layout.HardLine
	if !p.scripting {
		line = p.Sequence(layout.HardLine, p.symbol(token.Semicolon), layout.HardLine)
	}
	if chain.mustBreak {
		return line
	}
	return p.IfBreakOf(chain.group, line, layout.Empty)
}

func (p *printer) endsWithSemicolon(terminator tree.ID) bool {
	return p.Token(p.Children(terminator)[0]) == token.Semicolon
}

func (p *printer) terminator(n tree.ID) layout.Doc {
	comments := p.commentsBeforeTerminator(p.Start(n))
	return p.print(tree.Terminator, n, func() layout.Doc {
		parts := p.Children(n)
		tag := parts[0]
		if !p.Is(parts[len(parts)-1], tree.ClosingTag) {
			return p.surround(layout.Empty, p.symbol(token.Semicolon), comments)
		}
		closing := p.closingTag(tag)
		if p.scripting {
			return p.surround(layout.Empty, p.symbol(token.Semicolon), comments)
		}
		separator := layout.SoftSpace
		if comments != layout.Empty && p.startsLine(p.Start(tag)) {
			separator = layout.HardLine
		}
		return p.surround(comments, p.Sequence(separator, closing), layout.Empty)
	})
}

func (p *printer) constantItem(n tree.ID) layout.Doc {
	return p.print(tree.ConstantItem, n, func() layout.Doc {
		return p.assigned(n, p.identifier(p.Get(n, tree.RoleName)))
	})
}

func (p *printer) staticItem(n tree.ID) layout.Doc {
	return p.print(tree.StaticItem, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc {
			variable := p.variable(p.Get(n, tree.RoleVariable))
			if p.Is(n, tree.StaticAbstractItem) {
				return variable
			}
			return p.Group(variable, layout.Space, p.symbol(token.Equals), layout.Space, p.expression(p.Get(n, tree.RoleValue)))
		})
	})
}

func (p *printer) declare(n tree.ID) layout.Doc {
	return p.GroupOf(layout.Group{Mode: layout.Force}, p.keyword(p.Get(n, tree.RoleKeyword)), p.symbol(token.LeftParen),
		p.Join(p.Text(commaSpace), p.each(p.nodes(n, tree.RoleItem), p.declareItem)...), p.symbol(token.RightParen),
		p.body(tree.DeclareBody, p.Get(n, tree.RoleBody)))
}

func (p *printer) declareItem(n tree.ID) layout.Doc {
	return p.print(tree.DeclareItem, n, func() layout.Doc {
		space := layout.Empty
		if p.set.SpaceAroundAssignmentInDeclare {
			space = layout.Space
		}
		return p.Sequence(p.identifier(p.Get(n, tree.RoleName)), space, p.symbol(token.Equals), space,
			p.expression(p.Get(n, tree.RoleValue)))
	})
}

func (p *printer) namespace(n tree.ID) layout.Doc {
	parts := append(p.List(8), p.keyword(p.Get(n, tree.RoleKeyword)))
	if name := p.Get(n, tree.RoleName); name != tree.None {
		parts = append(parts, layout.Space, p.identifier(name))
	}
	body := p.Get(n, tree.RoleBody)
	if p.Is(body, tree.Block) {
		return p.Sequence(append(parts, layout.Space, p.block(body))...)
	}
	p.terminatesScript = false
	parts = append(parts, p.terminator(p.Get(body, tree.RoleTerminator)))
	if p.scripting {
		parts = append(parts, layout.HardLine, layout.HardLine)
	}
	return p.Sequence(append(parts, p.statementSequence(p.run(body, tree.RoleStatement))...)...)
}
