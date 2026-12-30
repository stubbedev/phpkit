package tree

import "github.com/stubbedev/phpkit/token"

// expression reads one expression, which is then the last node of the stack.
func (p *Parser) expression(role Role) { p.expressionAt(BindLowest, role) }

func (p *Parser) expressionAt(least Precedence, role Role) {
	p.operand(least)
	p.continuation(least)
	p.as(role)
}

func (p *Parser) expressionOrReference(role Role) {
	if p.is(token.Ampersand) {
		p.prefixed(role)
		return
	}
	p.expression(role)
}

func (p *Parser) prefixed(role Role) {
	mark := p.mark()
	least := PrefixPrecedence(p.kind())
	p.leaf(UnaryPrefixOperator, RoleOperator)
	p.expressionAt(least, RoleOperand)
	p.close(UnaryPrefix, role, mark)
}

// value is an expression as an element of a list.
func (p *Parser) value() { p.expression(RoleValue) }

// continuation reads the operators after the expression on top of the stack.
func (p *Parser) continuation(least Precedence) {
	isClass := least == BindInstanceOf || least == BindNew
	for {
		next := p.kind()
		if !isClass && next != token.LeftParen && next != token.DoubleColon && IsIdentifier(p.tree.Kind(p.top())) {
			p.as(RoleName)
			p.close(ConstantAccess, NoRole, p.mark()-1)
		}
		if after := postfix[next]; after != BindLowest {
			if after < least || next == token.LeftBrace && p.version >= token.PHP80 {
				return
			}
			p.postfix(least)
			continue
		}
		between := InfixPrecedence(next)
		if between == BindLowest || least == BindInstanceOf || between < least ||
			between == least && between.Associativity() == LeftAssociative {
			return
		}
		if !p.extendAssignment(between) {
			p.infix()
		}
	}
}

// extendAssignment reads what follows $a && $b = 1 as part of the assignment if it binds tighter than
// the operator before that.
func (p *Parser) extendAssignment(between Precedence) bool {
	t := &p.tree
	binary := p.top()
	if !t.Is(binary, Binary) {
		return false
	}
	last := t.nodes[binary].first + t.nodes[binary].count - 1
	right := t.children[last]
	if !t.Is(right, Assignment) || between <= InfixPrecedence(t.Token(t.Get(binary, RoleOperator))) {
		return false
	}
	p.stack[len(p.stack)-1] = right
	p.infix()
	extended := p.top()
	p.stack[len(p.stack)-1] = binary
	p.replaceLast(binary, extended)
	return true
}

// replaceLast puts another node in the place of the last child.
func (p *Parser) replaceLast(parent, child ID) {
	t := &p.tree
	of := &t.nodes[parent]
	slot := &t.children[of.first+of.count-1]
	t.nodes[child].role = t.nodes[*slot].role
	t.nodes[child].parent = parent
	*slot = child
	of.end = t.nodes[child].end
}

func (p *Parser) infix() {
	mark := p.mark() - 1
	k := p.kind()
	switch {
	case k == token.Question:
		p.as(RoleCondition)
		p.leaf(Token, RoleQuestion)
		if !p.is(token.Colon) {
			p.expression(RoleThen)
		}
		p.punctuation(token.Colon, RoleColon)
		p.expressionAt(BindConditional, RoleElse)
		p.close(Conditional, NoRole, mark)
	case k == token.Pipe:
		p.as(RoleLeft)
		p.leaf(Token, RoleOperator)
		p.expressionAt(BindPipe, RoleRight)
		p.close(Pipe, NoRole, mark)
	case k.IsAssignment():
		p.leaf(AssignmentOperator, RoleOperator)
		if k == token.Equals && p.is(token.Ampersand) {
			p.prefixed(RoleRight)
		} else {
			p.expressionAt(BindAssignment, RoleRight)
		}
		p.assign(mark)
	default:
		p.as(RoleLeft)
		p.leaf(BinaryOperator, RoleOperator)
		p.expressionAt(InfixPrecedence(k), RoleRight)
		p.close(Binary, NoRole, mark)
	}
}

// assign makes an assignment of the last three nodes. PHP assigns to a variable only, so in !$a = 1 and
// $a && $b = 1 it is the last operand that is assigned to.
func (p *Parser) assign(mark int) {
	t := &p.tree
	whole := p.stack[mark]
	parent, target := None, whole
	for p.bindsLooser(target) {
		of := &t.nodes[target]
		parent, target = target, t.children[of.first+of.count-1]
	}
	role := t.Role(target)
	p.stack[mark] = target
	t.nodes[target].role = RoleLeft
	p.close(Assignment, role, mark)
	if parent == None {
		return
	}
	assignment := p.top()
	p.stack[mark] = whole
	of := &t.nodes[parent]
	t.children[of.first+of.count-1] = assignment
	t.nodes[assignment].parent = parent
	for n := parent; n != None; n = t.Parent(n) {
		t.nodes[n].end = t.End(assignment)
		if n == whole {
			return
		}
	}
}

// bindsLooser tells whether an assignment after an expression belongs to the last operand of that.
func (p *Parser) bindsLooser(n ID) bool {
	switch p.tree.Kind(n) {
	case Conditional, Clone:
		return true
	case UnaryPrefix:
		return PrefixPrecedence(p.tree.Token(p.tree.Get(n, RoleOperator))) != BindStep
	case Binary:
		return InfixPrecedence(p.tree.Token(p.tree.Get(n, RoleOperator))) > BindAssignment
	}
	return false
}

func (p *Parser) postfix(least Precedence) {
	mark := p.mark() - 1
	switch p.kind() {
	case token.LeftParen:
		p.as(RoleFunction)
		p.call(FunctionCall, FunctionPartialApplication, mark)
	case token.LeftBracket, token.LeftBrace:
		p.subscript(mark)
	case token.DoubleColon:
		p.as(RoleClass)
		p.leaf(Token, RoleDoubleColon)
		p.selector()
		switch {
		case least < BindCall && p.is(token.LeftParen):
			p.call(StaticMethodCall, StaticMethodPartialApplication, mark)
		case IsVariable(p.tree.Kind(p.top())):
			p.close(StaticPropertyAccess, NoRole, mark)
		default:
			p.close(ClassConstantAccess, NoRole, mark)
		}
	case token.ObjectOperator:
		p.member(PropertyAccess, MethodCall, MethodPartialApplication, least, mark)
	case token.NullsafeObjectOperator:
		p.member(NullSafePropertyAccess, NullSafeMethodCall, NullSafeMethodCall, least, mark)
	default:
		p.as(RoleOperand)
		p.leaf(UnaryPostfixOperator, RoleOperator)
		p.close(UnaryPostfix, NoRole, mark)
	}
}

func (p *Parser) member(access, call, partial Kind, least Precedence, mark int) {
	p.as(RoleObject)
	p.leaf(Token, RoleArrow)
	p.selector()
	if least < BindCall && p.is(token.LeftParen) {
		p.call(call, partial, mark)
		return
	}
	p.close(access, NoRole, mark)
}

func (p *Parser) call(call, partial Kind, mark int) {
	if p.arguments() {
		call = partial
	}
	p.close(call, NoRole, mark)
}

// selector is the name of a member.
func (p *Parser) selector() {
	switch p.kind() {
	case token.Variable, token.Dollar, token.DollarOpenCurlyBraces:
		p.variable(RoleSelector)
	case token.LeftBrace:
		mark := p.mark()
		p.leaf(Token, RoleOpen)
		p.expression(RoleExpression)
		p.punctuation(token.RightBrace, RoleClose)
		p.close(ClassLikeMemberExpressionSelector, RoleSelector, mark)
	default:
		p.localIdentifier(RoleSelector)
	}
}

func (p *Parser) subscript(mark int) {
	p.as(RoleObject)
	end := token.RightBracket
	if p.is(token.LeftBrace) {
		end = token.RightBrace
	}
	p.leaf(Token, RoleOpen)
	if p.is(end) {
		p.leaf(Token, RoleClose)
		p.close(ArrayAppend, NoRole, mark)
		return
	}
	if p.inSimple {
		p.simpleIndex()
	} else {
		p.expression(RoleIndex)
	}
	p.punctuation(end, RoleClose)
	p.close(ArrayAccess, NoRole, mark)
}

// arguments reads a list and tells whether it has placeholders and so makes a closure of the call.
func (p *Parser) arguments() (isPartial bool) {
	mark := p.mark()
	p.partialArguments()
	for _, n := range p.tree.Children(p.stack[mark]) {
		isPartial = isPartial || isPlaceholder(p.tree.Kind(n))
	}
	if !isPartial {
		p.tree.nodes[p.stack[mark]].kind = ArgumentList
	}
	return isPartial
}

func isPlaceholder(k Kind) bool {
	return k == PlaceholderArgument || k == NamedPlaceholderArgument || k == VariadicPlaceholderArgument
}

func (p *Parser) partialArguments() {
	mark := p.mark()
	p.enclosed(token.LeftParen, token.RightParen, (*Parser).argument)
	p.close(PartialArgumentList, RoleArguments, mark)
}

func (p *Parser) argument() {
	mark := p.mark()
	switch {
	case p.is(token.Question):
		p.leaf(PlaceholderArgument, RoleArgument)
	case p.is(token.Ellipsis) && (p.peek(1) == token.Comma || p.peek(1) == token.RightParen):
		p.leaf(VariadicPlaceholderArgument, RoleArgument)
	case isWord(p.kind()) && p.peek(1) == token.Colon:
		p.leaf(LocalIdentifier, RoleName)
		p.leaf(Token, RoleColon)
		if p.is(token.Question) {
			p.leaf(Token, RoleQuestion)
			p.close(NamedPlaceholderArgument, RoleArgument, mark)
			return
		}
		p.expression(RoleValue)
		p.close(NamedArgument, RoleArgument, mark)
	default:
		p.optional(token.Ellipsis, Token, RoleVariadic)
		p.expression(RoleValue)
		p.close(PositionalArgument, RoleArgument, mark)
	}
}

// operand reads an expression up to its first operator.
func (p *Parser) operand(least Precedence) {
	mark := p.mark()
	next := p.peek(1)
	switch k := p.kind(); k {
	case token.Variable, token.Dollar, token.DollarOpenCurlyBraces:
		p.variable(NoRole)
	case token.IntegerLiteral:
		p.leaf(LiteralInteger, NoRole)
	case token.FloatLiteral:
		p.leaf(numberKind(p.text()), NoRole)
	case token.ConstantString:
		p.leaf(LiteralString, NoRole)
	case token.Identifier:
		p.leaf(wordKind(p.text(), next, least), NoRole)
	case token.DoubleQuote:
		p.interpolated()
	case token.Backtick:
		p.shellExecute()
	case token.StartHeredoc:
		p.document()
	case token.At, token.Bang, token.Tilde, token.Minus, token.Plus, token.Increment, token.Decrement,
		token.IntCast, token.FloatCast, token.StringCast, token.ArrayCast, token.ObjectCast, token.BoolCast,
		token.UnsetCast, token.VoidCast:
		p.prefixed(NoRole)
	case token.LeftParen:
		p.leaf(Token, RoleOpen)
		p.expression(RoleExpression)
		p.punctuation(token.RightParen, RoleClose)
		p.close(Parenthesized, NoRole, mark)
	case token.LeftBracket:
		p.enclosed(token.LeftBracket, token.RightBracket, (*Parser).element)
		p.close(Array, NoRole, mark)
	case token.Array:
		p.leaf(Keyword, RoleKeyword)
		p.enclosed(token.LeftParen, token.RightParen, (*Parser).element)
		p.close(LegacyArray, NoRole, mark)
	case token.List:
		p.leaf(Keyword, RoleKeyword)
		p.enclosed(token.LeftParen, token.RightParen, (*Parser).element)
		p.close(List, NoRole, mark)
	case token.Attribute, token.Function, token.Fn:
		p.attributes()
		p.closure(NoRole, mark)
	case token.Static:
		if next == token.Function || next == token.Fn {
			p.closure(NoRole, mark)
		} else {
			p.leaf(StaticExpression, NoRole)
		}
	case token.New:
		if next == token.Class || next == token.Attribute || next != token.Static && isModifier(next) {
			p.anonymousClass()
			return
		}
		p.leaf(Keyword, RoleKeyword)
		p.expressionAt(BindNew, RoleClass)
		if p.is(token.LeftParen) {
			p.enclosed(token.LeftParen, token.RightParen, (*Parser).argument)
			p.close(ArgumentList, RoleArguments, mark+2)
		}
		p.close(Instantiation, NoRole, mark)
	case token.Clone:
		p.clone()
	case token.Match:
		p.match()
	case token.Throw:
		p.leaf(Keyword, RoleKeyword)
		p.expression(RoleExpression)
		p.close(Throw, NoRole, mark)
	case token.Yield:
		p.yield()
	case token.Isset:
		p.leaf(Keyword, RoleKeyword)
		p.enclosed(token.LeftParen, token.RightParen, (*Parser).value)
		p.close(IssetConstruct, NoRole, mark)
	case token.Empty:
		p.constructInParentheses(EmptyConstruct)
	case token.Eval:
		p.constructInParentheses(EvalConstruct)
	case token.Print:
		p.construct(PrintConstruct, BindPrint)
	case token.Include:
		p.construct(IncludeConstruct, BindLowest)
	case token.IncludeOnce:
		p.construct(IncludeOnceConstruct, BindLowest)
	case token.Require:
		p.construct(RequireConstruct, BindLowest)
	case token.RequireOnce:
		p.construct(RequireOnceConstruct, BindLowest)
	case token.Exit:
		p.exit()
	case token.ClassConst, token.DirConst, token.FileConst, token.FunctionConst, token.LineConst,
		token.MethodConst, token.NamespaceConst, token.PropertyConst, token.TraitConst:
		p.leaf(MagicConstant, NoRole)
	case token.NameQualified, token.NameFullyQualified, token.NameRelative, token.Enum, token.Readonly:
		p.identifier(NoRole)
	default:
		p.fail()
	}
}

// numberKind tells how a number is written: PHP makes a float of an integer that is too large.
func numberKind(text string) Kind {
	isHex := token.HasPrefixFold(text, token.TextHexPrefix)
	for i := range len(text) {
		switch text[i] {
		case token.CharDot:
			return LiteralFloat
		case token.CharLowerE, token.CharUpperE:
			if !isHex {
				return LiteralFloat
			}
		}
	}
	return LiteralInteger
}

// wordKind is what an identifier is as an expression: true is a function in true(), and a class in
// true::A and new true.
func wordKind(word string, next token.Kind, least Precedence) Kind {
	isCall := least != BindNew && next == token.LeftParen
	switch {
	case token.EqualFoldASCII(word, token.TextSelf):
		if !isCall {
			return SelfExpression
		}
		return LocalIdentifier
	case token.EqualFoldASCII(word, token.TextParent):
		if !isCall {
			return ParentExpression
		}
		return LocalIdentifier
	}
	if isCall || least == BindNew || least == BindInstanceOf || postfix[next] >= BindIndex {
		return LocalIdentifier
	}
	switch {
	case token.EqualFoldASCII(word, token.TextTrue):
		return LiteralTrue
	case token.EqualFoldASCII(word, token.TextFalse):
		return LiteralFalse
	case token.EqualFoldASCII(word, token.TextNull):
		return LiteralNull
	}
	return LocalIdentifier
}

func (p *Parser) construct(kind Kind, least Precedence) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.expressionAt(least, RoleValue)
	p.close(kind, NoRole, mark)
}

func (p *Parser) constructInParentheses(kind Kind) {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.punctuation(token.LeftParen, RoleOpen)
	p.expression(RoleValue)
	p.punctuation(token.RightParen, RoleClose)
	p.close(kind, NoRole, mark)
}

func (p *Parser) exit() {
	mark := p.mark()
	kind := ExitConstruct
	if token.EqualFoldASCII(p.text(), token.TextDie) {
		kind = DieConstruct
	}
	p.leaf(Keyword, RoleKeyword)
	if p.is(token.LeftParen) && p.arguments() {
		p.renameToFunction(mark)
		kind = FunctionPartialApplication
	}
	p.close(kind, NoRole, mark)
}

// renameToFunction makes the name of a called function of a keyword.
func (p *Parser) renameToFunction(at int) {
	n := &p.tree.nodes[p.stack[at]]
	n.kind, n.role = LocalIdentifier, RoleFunction
}

// clone reads clone $a, and clone($a, ...) which is a call unless it has one plain argument. A comma
// after that one stays with the parentheses, where mago drops it.
func (p *Parser) clone() {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	if !p.is(token.LeftParen) {
		p.expressionAt(BindClone, RoleObject)
		p.close(Clone, NoRole, mark)
		return
	}
	kind := FunctionCall
	if p.arguments() {
		kind = FunctionPartialApplication
	}
	list := p.top()
	if argument := p.tree.Get(list, RoleArgument); p.isPlain(argument) && p.tree.Count(list, RoleArgument) == 1 {
		p.tree.nodes[list].kind = Parenthesized
		expression := p.tree.Get(argument, RoleValue)
		p.tree.nodes[expression].role = RoleExpression
		p.tree.nodes[expression].parent = list
		p.tree.Children(list)[1] = expression
		p.continuation(BindClone)
		p.as(RoleObject)
		p.close(Clone, NoRole, mark)
		return
	}
	p.renameToFunction(mark)
	p.close(kind, NoRole, mark)
}

// isPlain tells whether an argument is no more than an expression.
func (p *Parser) isPlain(argument ID) bool {
	return p.tree.Is(argument, PositionalArgument) && !p.tree.Has(argument, RoleVariadic)
}

func (p *Parser) yield() {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	kind := YieldValue
	switch k := p.kind(); {
	case k == token.YieldFrom:
		p.leaf(Keyword, RoleFrom)
		p.expressionAt(BindYieldFrom, RoleValue)
		kind = YieldFrom
	case endsYield(k):
	default:
		p.expressionAt(BindYield, RoleValue)
		if p.is(token.DoubleArrow) {
			p.as(RoleKey)
			p.leaf(Token, RoleArrow)
			p.expressionAt(BindYield, RoleValue)
			kind = YieldPair
		}
	}
	p.close(kind, NoRole, mark)
}

// endsYield tells whether a yield before a token has no value.
func endsYield(k token.Kind) bool {
	switch k {
	case token.Semicolon, token.CloseTag, token.Comma, token.RightParen, token.RightBracket, token.RightBrace,
		token.Colon, token.DoubleArrow, token.As:
		return true
	case token.Plus, token.Minus:
		return false
	}
	return InfixPrecedence(k) != BindLowest
}

func (p *Parser) element() {
	mark := p.mark()
	switch p.kind() {
	case token.Comma:
		t := p.tokens[p.at]
		p.add(node{kind: MissingArrayElement, role: RoleElement, start: t.Start, end: t.End})
	case token.Ellipsis:
		p.leaf(Token, RoleVariadic)
		p.expression(RoleValue)
		p.close(VariadicArrayElement, RoleElement, mark)
	default:
		p.close(p.pairOrValue(KeyValueArrayElement, ValueArrayElement), RoleElement, mark)
	}
}

// pairOrValue reads a value or a key and a value and gives the kind of it.
func (p *Parser) pairOrValue(pair, value Kind) Kind {
	p.expressionOrReference(RoleValue)
	if !p.is(token.DoubleArrow) {
		return value
	}
	p.as(RoleKey)
	p.leaf(Token, RoleArrow)
	p.expressionOrReference(RoleValue)
	return pair
}

func (p *Parser) match() {
	mark := p.mark()
	p.leaf(Keyword, RoleKeyword)
	p.condition(RoleExpression)
	p.punctuation(token.LeftBrace, RoleBodyOpen)
	p.separated((*Parser).arm, token.RightBrace)
	p.punctuation(token.RightBrace, RoleBodyClose)
	p.close(Match, NoRole, mark)
}

// condition is an expression in the parentheses that belong to a statement.
func (p *Parser) condition(role Role) {
	p.punctuation(token.LeftParen, RoleOpen)
	p.expression(role)
	p.punctuation(token.RightParen, RoleClose)
}

func (p *Parser) arm() {
	mark := p.mark()
	kind := MatchExpressionArm
	if p.is(token.Default) {
		kind = MatchDefaultArm
		p.leaf(Keyword, RoleKeyword)
		p.optional(token.Comma, Token, RoleComma)
	} else {
		p.separated((*Parser).armCondition, token.DoubleArrow)
	}
	p.punctuation(token.DoubleArrow, RoleArrow)
	p.expression(RoleExpression)
	p.close(kind, RoleArm, mark)
}

func (p *Parser) armCondition() { p.expression(RoleCondition) }
