package tree

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

func (p *Parser) statement(role Role) {
	mark := p.mark()
	switch k := p.kind(); k {
	case token.InlineHTML:
		kind := Inline
		if t := p.tokens[p.at]; t.Start == 0 && t.End == shebangLine(p.tree.Src) {
			kind = InlineShebang
		}
		p.leaf(kind, role)
	case token.OpenTag:
		p.leaf(OpeningTag, role)
	case token.CloseTag:
		p.leaf(ClosingTag, role)
	case token.Semicolon:
		p.leaf(Noop, role)
	case token.OpenTagWithEcho:
		p.leaf(Token, RoleOpen)
		p.values()
		p.finish(EchoTag, role, mark)
	case token.Echo:
		p.leaf(Keyword, RoleKeyword)
		p.values()
		p.finish(Echo, role, mark)
	case token.Declare:
		p.declare(role)
	case token.Namespace:
		p.namespace(role)
	case token.Use:
		p.leaf(Keyword, RoleKeyword)
		p.useItems()
		p.finish(Use, role, mark)
	case token.Return:
		p.jump(Return, RoleValue, role)
	case token.Break:
		p.jump(Break, RoleLevel, role)
	case token.Continue:
		p.jump(Continue, RoleLevel, role)
	case token.Goto:
		p.leaf(Keyword, RoleKeyword)
		p.localIdentifier(RoleLabel)
		p.finish(Goto, role, mark)
	case token.Global:
		p.leaf(Keyword, RoleKeyword)
		p.separated((*Parser).globalVariable, token.Semicolon, token.CloseTag)
		p.finish(Global, role, mark)
	case token.Unset:
		p.leaf(Keyword, RoleKeyword)
		p.enclosed(token.LeftParen, token.RightParen, (*Parser).value)
		p.finish(Unset, role, mark)
	case token.HaltCompiler:
		p.leaf(Keyword, RoleKeyword)
		p.punctuation(token.LeftParen, RoleOpen)
		p.punctuation(token.RightParen, RoleClose)
		p.finish(HaltCompiler, role, mark)
	case token.LeftBrace:
		p.block(role)
	case token.If:
		p.ifStatement(role)
	case token.Switch:
		p.switchStatement(role)
	case token.While:
		p.leaf(Keyword, RoleKeyword)
		p.condition(RoleCondition)
		p.loopBody(WhileColonDelimitedBody, token.EndWhile)
		p.close(While, role, mark)
	case token.Do:
		p.leaf(Keyword, RoleKeyword)
		p.statement(RoleStatement)
		p.keyword(token.While, RoleOtherKeyword)
		p.condition(RoleCondition)
		p.finish(DoWhile, role, mark)
	case token.For:
		p.forStatement(role)
	case token.Foreach:
		p.foreachStatement(role)
	case token.Try:
		p.tryStatement(role)
	case token.Attribute, token.Class, token.Interface, token.Trait, token.Enum, token.Const, token.Function,
		token.Abstract, token.Final, token.Readonly, token.Static:
		p.declaration(role)
	default:
		if isWord(k) && p.peek(1) == token.Colon {
			p.leaf(LocalIdentifier, RoleName)
			p.leaf(Token, RoleColon)
			p.close(Label, role, mark)
			return
		}
		p.expressionStatement(role, mark)
	}
}

// finish reads the terminator of a statement and closes it.
func (p *Parser) finish(kind Kind, role Role, mark int) {
	p.terminator()
	p.close(kind, role, mark)
}

func (p *Parser) expressionStatement(role Role, mark int) {
	p.expression(RoleExpression)
	p.finish(ExpressionStatement, role, mark)
}

func (p *Parser) values() { p.separated((*Parser).value, token.Semicolon, token.CloseTag) }

func (p *Parser) globalVariable() { p.variable(RoleVariable) }

func (p *Parser) jump(kind Kind, value, role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	if !p.isTerminator() {
		p.expression(value)
	}
	p.finish(kind, role, mark)
}

func (p *Parser) block(role Role) {
	mark := p.mark()
	p.punctuation(token.LeftBrace, RoleOpen)
	p.statementsUntil(token.RightBrace)
	p.leaf(Token, RoleClose)
	p.close(Block, role, mark)
}

func (p *Parser) statementsUntil(ends ...token.Kind) {
	for !slices.Contains(ends, p.kind()) {
		p.statement(RoleStatement)
	}
}

// declaration reads what can have attributes or modifiers before it, and an expression that starts with
// a word of these.
func (p *Parser) declaration(role Role) {
	mark := p.mark()
	p.attributes()
	hasAttributes := p.mark() > mark
	next := p.peek(1)
	switch k := p.kind(); {
	case k == token.Interface, k == token.Trait, k == token.Enum, k == token.Class:
		p.classLike(role, mark)
	case k == token.Const:
		p.leaf(Keyword, RoleKeyword)
		p.separated((*Parser).constantItem, token.Semicolon, token.CloseTag)
		p.finish(Constant, role, mark)
		if hasAttributes {
			p.startAfter(RoleAttribute)
		}
	case k == token.Function && next != token.LeftParen &&
		(next != token.Ampersand || p.peek(2) != token.LeftParen):
		p.function(role, mark)
	case k == token.Function, k == token.Fn, k == token.Static && (next == token.Function || next == token.Fn):
		p.closure(NoRole, mark)
		p.continuation(BindLowest)
		p.as(RoleExpression)
		p.finish(ExpressionStatement, role, mark)
	case k == token.Static && next == token.Variable:
		p.leaf(Keyword, RoleKeyword)
		p.separated((*Parser).staticItem, token.Semicolon, token.CloseTag)
		p.finish(Static, role, mark)
	case isModifier(k) && !continuesName(next):
		p.modifiers()
		p.classLike(role, mark)
	default:
		p.expressionStatement(role, mark)
	}
}

// continuesName tells whether a word before a token is the start of an expression.
func continuesName(k token.Kind) bool {
	switch k {
	case token.DoubleColon, token.LeftParen, token.ObjectOperator, token.NullsafeObjectOperator, token.LeftBracket:
		return true
	}
	return false
}

func (p *Parser) constantItem() { p.nameAndValue(ConstantItem) }

func (p *Parser) nameAndValue(kind Kind) {
	mark := p.mark()
	p.localIdentifier(RoleName)
	p.punctuation(token.Equals, RoleEquals)
	p.expression(RoleValue)
	p.close(kind, RoleItem, mark)
}

func (p *Parser) staticItem() { p.variableItem(StaticAbstractItem, StaticConcreteItem) }

func (p *Parser) variableItem(abstract, concrete Kind) {
	mark := p.mark()
	p.directVariable(RoleVariable)
	if !p.is(token.Equals) {
		p.close(abstract, RoleItem, mark)
		return
	}
	p.leaf(Token, RoleEquals)
	p.expression(RoleValue)
	p.close(concrete, RoleItem, mark)
}

func (p *Parser) declare(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.enclosed(token.LeftParen, token.RightParen, (*Parser).declareItem)
	p.loopBody(DeclareColonDelimitedBody, token.EndDeclare)
	p.close(Declare, role, mark)
}

func (p *Parser) declareItem() { p.nameAndValue(DeclareItem) }

func (p *Parser) namespace(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	if !p.isTerminator() && !p.is(token.LeftBrace) {
		p.identifier(RoleName)
	}
	if p.is(token.LeftBrace) {
		p.block(RoleBody)
	} else {
		body := p.mark()
		p.terminator()
		p.statementsUntil(token.Namespace, token.Invalid)
		p.close(NamespaceImplicitBody, RoleBody, body)
	}
	p.close(Namespace, role, mark)
}

func (p *Parser) useItems() {
	mark := p.mark()
	isTyped := p.isUseType()
	if isTyped {
		p.leaf(UseType, RoleType)
	}
	if p.peek(1) != token.NamespaceSeparator {
		p.useItem()
		for p.is(token.Comma) {
			p.leaf(Token, RoleComma)
			p.useItem()
		}
		kind := UseItemSequence
		if isTyped {
			kind = TypedUseItemSequence
		}
		p.close(kind, RoleItem, mark)
		return
	}
	p.identifier(RoleNamespace)
	p.leaf(Token, RoleSeparator)
	if isTyped {
		p.enclosed(token.LeftBrace, token.RightBrace, (*Parser).useItem)
		p.close(TypedUseItemList, RoleItem, mark)
		return
	}
	p.enclosed(token.LeftBrace, token.RightBrace, (*Parser).maybeTypedUseItem)
	p.close(MixedUseItemList, RoleItem, mark)
}

func (p *Parser) isUseType() bool { return p.is(token.Function) || p.is(token.Const) }

func (p *Parser) maybeTypedUseItem() {
	mark := p.mark()
	if p.isUseType() {
		p.leaf(UseType, RoleType)
	}
	p.useItem()
	p.close(MaybeTypedUseItem, RoleItem, mark)
}

func (p *Parser) useItem() {
	mark := p.mark()
	p.identifier(RoleName)
	if p.is(token.As) {
		alias := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.localIdentifier(RoleName)
		p.close(UseItemAlias, RoleAlias, alias)
	}
	p.close(UseItem, RoleItem, mark)
}

func (p *Parser) ifStatement(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.condition(RoleCondition)
	body := p.mark()
	if p.is(token.Colon) {
		p.leaf(Token, RoleColon)
		p.statementsUntil(token.ElseIf, token.Else, token.EndIf)
		for p.is(token.ElseIf) {
			clause := p.mark()
			p.leaf(Keyword, RoleKeyword)
			p.condition(RoleCondition)
			p.punctuation(token.Colon, RoleColon)
			p.statementsUntil(token.ElseIf, token.Else, token.EndIf)
			p.close(IfColonDelimitedBodyElseIfClause, RoleElseIf, clause)
		}
		if p.is(token.Else) {
			clause := p.mark()
			p.leaf(Keyword, RoleKeyword)
			p.punctuation(token.Colon, RoleColon)
			p.statementsUntil(token.EndIf)
			p.close(IfColonDelimitedBodyElseClause, RoleElse, clause)
		}
		p.keyword(token.EndIf, RoleEnd)
		p.finish(IfColonDelimitedBody, RoleBody, body)
		p.close(If, role, mark)
		return
	}
	p.statement(RoleStatement)
	for p.is(token.ElseIf) {
		clause := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.condition(RoleCondition)
		p.statement(RoleStatement)
		p.close(IfStatementBodyElseIfClause, RoleElseIf, clause)
	}
	if p.is(token.Else) {
		clause := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.statement(RoleStatement)
		p.close(IfStatementBodyElseClause, RoleElse, clause)
	}
	p.close(IfStatementBody, RoleBody, body)
	p.close(If, role, mark)
}

// loopBody reads a statement, or statements between a colon and the word that ends them.
func (p *Parser) loopBody(kind Kind, end token.Kind) {
	if !p.is(token.Colon) {
		p.statement(RoleBody)
		return
	}
	mark := p.mark()
	p.leaf(Token, RoleColon)
	p.statementsUntil(end)
	p.leaf(Keyword, RoleEnd)
	p.finish(kind, RoleBody, mark)
}

func (p *Parser) switchStatement(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.condition(RoleExpression)
	body := p.mark()
	if p.is(token.Colon) {
		p.leaf(Token, RoleColon)
		p.cases()
		p.keyword(token.EndSwitch, RoleEnd)
		p.finish(SwitchColonDelimitedBody, RoleBody, body)
	} else {
		p.punctuation(token.LeftBrace, RoleOpen)
		p.cases()
		p.punctuation(token.RightBrace, RoleClose)
		p.close(SwitchBraceDelimitedBody, RoleBody, body)
	}
	p.close(Switch, role, mark)
}

func (p *Parser) cases() {
	if p.isTerminator() {
		p.terminatorBeforeCases()
	}
	for p.is(token.Case) || p.is(token.Default) {
		mark := p.mark()
		kind := SwitchDefaultCase
		if p.is(token.Case) {
			kind = SwitchExpressionCase
		}
		p.leaf(Keyword, RoleKeyword)
		if kind == SwitchExpressionCase {
			p.expression(RoleExpression)
		}
		if !p.is(token.Colon) && !p.is(token.Semicolon) {
			p.fail()
		}
		p.leaf(SwitchCaseSeparator, RoleSeparator)
		p.statementsUntil(token.Case, token.Default, token.EndSwitch, token.RightBrace)
		p.close(kind, RoleCase, mark)
	}
}

// terminatorBeforeCases reads a terminator that may have a line end between its two tags.
func (p *Parser) terminatorBeforeCases() {
	if p.is(token.CloseTag) && p.peek(1) == token.InlineHTML && p.peek(2) == token.OpenTag {
		mark := p.mark()
		p.leaf(ClosingTag, NoRole)
		p.leaf(Token, RoleSeparator)
		p.leaf(OpeningTag, NoRole)
		p.close(Terminator, NoRole, mark)
	} else {
		p.terminator()
	}
	p.as(RoleLeadingTerminator)
}

func (p *Parser) forStatement(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.punctuation(token.LeftParen, RoleOpen)
	p.separated((*Parser).initialization, token.Semicolon)
	p.punctuation(token.Semicolon, RoleSeparator)
	p.separated((*Parser).armCondition, token.Semicolon)
	p.punctuation(token.Semicolon, RoleSeparator)
	p.separated((*Parser).increment, token.RightParen)
	p.punctuation(token.RightParen, RoleClose)
	p.loopBody(ForColonDelimitedBody, token.EndFor)
	p.close(For, role, mark)
}

func (p *Parser) initialization() { p.expression(RoleInitialization) }

func (p *Parser) increment() { p.expression(RoleIncrement) }

func (p *Parser) foreachStatement(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.punctuation(token.LeftParen, RoleOpen)
	p.expression(RoleExpression)
	p.keyword(token.As, RoleAs)
	target := p.mark()
	p.close(p.pairOrValue(ForeachKeyValueTarget, ForeachValueTarget), RoleTarget, target)
	p.punctuation(token.RightParen, RoleClose)
	p.loopBody(ForeachColonDelimitedBody, token.EndForeach)
	p.close(Foreach, role, mark)
}

func (p *Parser) tryStatement(role Role) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.block(RoleBlock)
	for p.is(token.Catch) {
		clause := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.punctuation(token.LeftParen, RoleOpen)
		p.hint(RoleHint)
		p.optional(token.Variable, DirectVariable, RoleVariable)
		p.punctuation(token.RightParen, RoleClose)
		p.block(RoleBlock)
		p.close(TryCatchClause, RoleCatch, clause)
	}
	if p.is(token.Finally) {
		clause := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.block(RoleBlock)
		p.close(TryFinallyClause, RoleFinally, clause)
	}
	p.close(Try, role, mark)
}
