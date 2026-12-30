package tree

import "github.com/stubbedev/phpkit/token"

func (p *Parser) function(role Role, mark int) {
	p.keyword(token.Function, RoleKeyword)
	p.optional(token.Ampersand, Token, RoleByRef)
	p.localIdentifier(RoleName)
	p.parameters()
	p.returnHint()
	p.block(RoleBody)
	p.close(Function, role, mark)
}

// closure reads a function without a name whose attributes are since the mark.
func (p *Parser) closure(role Role, mark int) {
	p.optional(token.Static, Keyword, RoleStatic)
	isArrow := p.is(token.Fn)
	if !isArrow && !p.is(token.Function) {
		p.fail()
	}
	p.leaf(Keyword, RoleKeyword)
	p.optional(token.Ampersand, Token, RoleByRef)
	p.parameters()
	if isArrow {
		p.returnHint()
		p.punctuation(token.DoubleArrow, RoleArrow)
		p.expression(RoleExpression)
		p.close(ArrowFunction, role, mark)
		return
	}
	if p.is(token.Use) {
		clause := p.mark()
		p.leaf(Keyword, RoleKeyword)
		p.enclosed(token.LeftParen, token.RightParen, (*Parser).closureVariable)
		p.close(ClosureUseClause, RoleUseClause, clause)
	}
	p.returnHint()
	p.block(RoleBody)
	p.close(Closure, role, mark)
}

func (p *Parser) closureVariable() {
	mark := p.mark()
	p.optional(token.Ampersand, Token, RoleByRef)
	p.directVariable(RoleVariable)
	p.close(ClosureUseClauseVariable, RoleVariable, mark)
}

func (p *Parser) returnHint() {
	if p.is(token.Colon) {
		p.colonHint(FunctionLikeReturnTypeHint, RoleReturnHint)
	}
}

func (p *Parser) colonHint(kind Kind, role Role) {
	mark := p.mark()
	p.leaf(Token, RoleColon)
	p.hint(RoleHint)
	p.close(kind, role, mark)
}

func (p *Parser) parameters() {
	mark := p.mark()
	p.enclosed(token.LeftParen, token.RightParen, (*Parser).parameter)
	p.close(FunctionLikeParameterList, RoleParameters, mark)
}

func (p *Parser) parameter() {
	mark := p.mark()
	p.attributes()
	p.modifiers()
	p.optionalHint()
	startsWithReference := p.mark() == mark && p.is(token.Ampersand) && p.peek(1) == token.Ellipsis
	p.optional(token.Ampersand, Token, RoleByRef)
	p.optional(token.Ellipsis, Token, RoleVariadic)
	p.directVariable(RoleVariable)
	if p.is(token.Equals) {
		value := p.mark()
		p.leaf(Token, RoleEquals)
		p.expression(RoleValue)
		p.close(FunctionLikeParameterDefaultValue, RoleDefault, value)
	}
	if p.is(token.LeftBrace) {
		p.hooks()
	}
	p.close(FunctionLikeParameter, RoleParameter, mark)
	if startsWithReference {
		p.startAfter(RoleByRef)
	}
}

func (p *Parser) classLike(role Role, mark int) {
	kind := Class
	switch p.kind() {
	case token.Interface:
		kind = Interface
	case token.Trait:
		kind = Trait
	case token.Enum:
		kind = Enum
	case token.Class:
	default:
		p.fail()
	}
	p.leaf(Keyword, RoleKeyword)
	p.localIdentifier(RoleName)
	if p.is(token.Colon) {
		p.colonHint(EnumBackingTypeHint, RoleHint)
	}
	p.classBody()
	p.close(kind, role, mark)
}

func (p *Parser) anonymousClass() {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.attributes()
	p.modifiers()
	p.keyword(token.Class, RoleOtherKeyword)
	if p.is(token.LeftParen) {
		p.partialArguments()
	}
	p.classBody()
	p.close(AnonymousClass, NoRole, mark)
}

// classBody reads what a class extends and implements, and its members.
func (p *Parser) classBody() {
	p.inheritance(token.Extends, Extends, RoleExtends)
	p.inheritance(token.Implements, Implements, RoleImplements)
	p.punctuation(token.LeftBrace, RoleOpen)
	for !p.is(token.RightBrace) {
		p.classMember()
	}
	p.leaf(Token, RoleClose)
}

func (p *Parser) inheritance(k token.Kind, kind Kind, role Role) {
	if !p.is(k) {
		return
	}
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.separated((*Parser).typeName, token.LeftBrace)
	p.close(kind, role, mark)
}

func (p *Parser) typeName() { p.identifier(RoleType) }

func (p *Parser) classMember() {
	mark := p.mark()
	p.attributes()
	hasAttributes := p.mark() > mark
	p.modifiers()
	switch p.kind() {
	case token.Const:
		p.leaf(Keyword, RoleKeyword)
		if p.peek(1) != token.Equals {
			p.hint(RoleHint)
		}
		p.separated((*Parser).classConstantItem, token.Semicolon, token.CloseTag)
		p.finish(ClassLikeConstant, RoleMember, mark)
		if hasAttributes {
			p.startAfter(RoleAttribute)
		}
	case token.Function:
		p.method(mark)
	case token.Case:
		p.leaf(Keyword, RoleKeyword)
		p.caseItem()
		p.finish(EnumCase, RoleMember, mark)
	case token.Use:
		p.traitUse()
	default:
		p.property(mark)
	}
}

func (p *Parser) classConstantItem() { p.nameAndValue(ClassLikeConstantItem) }

func (p *Parser) caseItem() {
	if p.peek(1) == token.Equals {
		p.nameAndValue(EnumCaseBackedItem)
		return
	}
	mark := p.mark()
	p.localIdentifier(RoleName)
	p.close(EnumCaseUnitItem, RoleItem, mark)
}

func (p *Parser) method(mark int) {
	p.leaf(Keyword, RoleKeyword)
	p.optional(token.Ampersand, Token, RoleByRef)
	p.localIdentifier(RoleName)
	p.parameters()
	p.returnHint()
	if p.isTerminator() {
		p.finish(MethodAbstractBody, RoleBody, p.mark())
	} else {
		p.block(RoleBody)
	}
	p.close(Method, RoleMember, mark)
}

func (p *Parser) property(mark int) {
	p.optional(token.Var, Keyword, RoleVar)
	p.optionalHint()
	p.propertyItem()
	if p.is(token.LeftBrace) {
		p.hooks()
		p.close(HookedProperty, RoleMember, mark)
		return
	}
	if p.is(token.Comma) {
		p.leaf(Token, RoleComma)
		p.separated((*Parser).propertyItem)
	}
	p.finish(PlainProperty, RoleMember, mark)
}

func (p *Parser) propertyItem() { p.variableItem(PropertyAbstractItem, PropertyConcreteItem) }

func (p *Parser) hooks() {
	mark := p.mark()
	p.leaf(Token, RoleOpen)
	for !p.is(token.RightBrace) {
		p.hook()
	}
	p.leaf(Token, RoleClose)
	p.close(PropertyHookList, RoleHooks, mark)
}

func (p *Parser) hook() {
	mark := p.mark()
	p.attributes()
	p.modifiers()
	p.optional(token.Ampersand, Token, RoleByRef)
	p.localIdentifier(RoleName)
	if p.is(token.LeftParen) {
		p.parameters()
	}
	body := p.mark()
	switch p.kind() {
	case token.Semicolon:
		p.leaf(Token, RoleTerminator)
		p.close(PropertyHookAbstractBody, RoleBody, body)
	case token.DoubleArrow:
		p.leaf(Token, RoleArrow)
		p.expression(RoleExpression)
		p.punctuation(token.Semicolon, RoleTerminator)
		p.close(PropertyHookConcreteExpressionBody, RoleBody, body)
	default:
		p.block(RoleBody)
	}
	p.close(PropertyHook, RoleHook, mark)
}

func (p *Parser) traitUse() {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.separated((*Parser).traitName, token.LeftBrace, token.Semicolon, token.CloseTag)
	specification := p.mark()
	if p.isTerminator() {
		p.finish(TraitUseAbstractSpecification, RoleSpecification, specification)
	} else {
		p.punctuation(token.LeftBrace, RoleOpen)
		for !p.is(token.RightBrace) {
			p.adaptation()
		}
		p.leaf(Token, RoleClose)
		p.close(TraitUseConcreteSpecification, RoleSpecification, specification)
	}
	p.close(TraitUse, RoleMember, mark)
}

func (p *Parser) traitName() { p.identifier(RoleTrait) }

func (p *Parser) adaptation() {
	mark := p.mark()
	if p.peek(1) == token.DoubleColon {
		p.identifier(RoleTrait)
		p.leaf(Token, RoleDoubleColon)
		p.localIdentifier(RoleName)
		p.close(TraitUseAbsoluteMethodReference, RoleReference, mark)
	} else {
		p.localIdentifier(RoleReference)
	}
	if p.is(token.InsteadOf) {
		p.leaf(Keyword, RoleOtherKeyword)
		p.separated((*Parser).traitName, token.Semicolon, token.CloseTag)
		p.finish(TraitUsePrecedenceAdaptation, RoleAdaptation, mark)
		return
	}
	p.keyword(token.As, RoleAs)
	if isModifier(p.kind()) {
		p.leaf(Modifier, RoleModifier)
	}
	if !p.isTerminator() {
		p.localIdentifier(RoleAlias)
	}
	p.finish(TraitUseAliasAdaptation, RoleAdaptation, mark)
}
