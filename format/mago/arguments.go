package mago

import (
	"slices"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

// printedArguments are the parts of a list of arguments.
type printedArguments struct {
	nodes elements
	docs  []layout.Doc
	// open and closing are the parentheses with the comments at them.
	open, closing layout.Doc
	// dangling has the comments behind the last argument.
	dangling layout.Doc
}

func (p *printer) argument(n tree.ID) layout.Doc {
	return p.print(tree.PartialArgument, n, func() layout.Doc {
		return p.print(p.Kind(n), n, func() layout.Doc { return p.argumentContent(n) })
	})
}

func (p *printer) argumentContent(n tree.ID) layout.Doc {
	switch p.Kind(n) {
	case tree.PlaceholderArgument:
		return p.symbol(token.Question)
	case tree.VariadicPlaceholderArgument:
		return p.symbol(token.Ellipsis)
	case tree.NamedPlaceholderArgument:
		return p.Group(p.identifier(p.Get(n, tree.RoleName)), p.symbol(token.Colon), layout.Space, p.symbol(token.Question))
	case tree.NamedArgument:
		table := p.arguments.namedTable
		p.arguments.namedTable = 0
		start, end := layout.Empty, layout.Empty
		if table != 0 {
			start, end = p.Column(layout.Column{Table: table}), p.Column(layout.Column{Table: table, Index: 1})
		}
		return p.Group(start, p.identifier(p.Get(n, tree.RoleName)), end, p.symbol(token.Colon), layout.Space,
			p.expression(p.argumentValue(n)))
	default:
		if p.Has(n, tree.RoleVariadic) {
			return p.Group(p.symbol(token.Ellipsis), p.expression(p.argumentValue(n)))
		}
		return p.Group(p.expression(p.argumentValue(n)))
	}
}

// argumentList prints the arguments of an attribute or a partial application.
func (p *printer) argumentList(n tree.ID, forAttribute bool) layout.Doc {
	if arguments := p.argumentsIn(n); arguments.len() == 1 && p.Is(arguments.at(0), tree.VariadicPlaceholderArgument) {
		return p.Text(callableArguments)
	}
	return p.listOfArguments(n, forAttribute, true)
}

func (p *printer) memberArgumentList(n tree.ID, canExpandFirstOrLast bool) layout.Doc {
	return p.listOfArguments(n, false, canExpandFirstOrLast)
}

func (p *printer) listOfArguments(n tree.ID, forAttribute, canExpand bool) layout.Doc {
	a := printedArguments{nodes: p.argumentsIn(n)}
	closing := p.Get(n, tree.RoleClose)
	open, commented := p.openArguments(n, a.nodes)
	a.open = open
	if !commented && p.set.InlineSingleBreakingValueArgument && p.isInlineValue(a.nodes) {
		value := p.argument(a.nodes.at(0))
		return p.Sequence(a.open, value, p.punctuation(closing))
	}
	if a.nodes.len() == 0 {
		a.dangling = p.danglingComments(p.End(n), true)
		a.closing = p.punctuation(closing)
		return p.Sequence(a.open, p.closeArguments(a, layout.Empty))
	}

	breaksAll := commented || p.breaksAllArguments(n, forAttribute)
	inline := !commented && p.inlinesArguments(a.nodes)
	expandFirst := canExpand && !commented && p.expandsFirstArgument(n, false)
	expandLast := canExpand && !commented && p.expandsLastArgument(n, false)
	breaksLate := !commented && p.breaksLate(a.nodes)
	expanding := !breaksAll && !inline
	a.docs = p.printArguments(a.nodes, expanding && expandFirst, expanding && expandLast)
	a.dangling = p.danglingComments(p.End(n), true)
	a.closing = p.punctuation(closing)

	switch {
	case breaksAll:
		return p.brokenOut(a)
	case breaksLate:
		return p.lateBreaking(a)
	case inline:
		return p.Group(a.open, p.Group(p.Join(p.Text(commaSpace), a.docs...)), p.closeArguments(a, layout.Empty))
	case expandFirst:
		return p.expandedFirst(a)
	case expandLast:
		return p.expandedLast(a)
	}
	id := p.NextID()
	return p.GroupOf(layout.Group{ID: id},
		a.open,
		p.IndentIfBreak(id, layout.SoftLine, p.separated(a.nodes, a.docs, layout.Line)),
		p.IfBreak(p.trailingComma(), layout.Empty),
		p.closeArguments(a, layout.SoftLine),
	)
}

// openArguments prints the opening parenthesis and tells whether comments are at the arguments that
// end the line.
func (p *printer) openArguments(list tree.ID, arguments elements) (open layout.Doc, commented bool) {
	parenthesis := p.Get(list, tree.RoleOpen)
	open = p.symbol(token.LeftParen)
	if comments := p.trailingComments(p.Span(parenthesis)); comments != layout.Empty {
		open, commented = p.Sequence(open, comments), true
	}
	if arguments.len() == 0 {
		return open, commented
	}
	first := arguments.at(0)
	if comments := p.danglingBetween(p.End(parenthesis), p.Start(first)); comments != layout.Empty {
		open, commented = p.Sequence(open, comments), true
	}
	if commented {
		return open, true
	}
	for i := range arguments.len() - 1 {
		if p.hasComment(p.Span(arguments.at(i)), trailingComment|lineComment) {
			return open, true
		}
	}
	value := p.argumentValue(first)
	return open, value != tree.None && p.hasInnerLineComment(p.End(parenthesis), p.firstToken(value))
}

// firstToken gives where an expression starts within parentheses, also when those are what is called.
func (p *printer) firstToken(n tree.ID) uint32 {
	for {
		inner := p.unwrap(n)
		if p.Is(inner, tree.FunctionCall) {
			if function := p.Get(inner, tree.RoleFunction); p.Is(function, tree.Parenthesized) {
				n = function
				continue
			}
		}
		return p.Start(inner)
	}
}

func (p *printer) printArguments(arguments elements, expandFirst, expandLast bool) []layout.Doc {
	table := layout.GroupID(0)
	if p.set.AlignNamedArguments && arguments.len() > 1 && arguments.all(p.isNamed) {
		table = p.NextID()
	}
	docs := p.List(arguments.len())
	for i := range arguments.len() {
		outer := p.arguments
		p.arguments.namedTable = table
		if expandFirst && i == 0 {
			p.arguments.expandFirst = true
		} else if expandLast && i == arguments.len()-1 {
			p.arguments.expandLast = true
		}
		docs = append(docs, p.argument(arguments.at(i)))
		p.arguments.expandFirst, p.arguments.expandLast = outer.expandFirst, outer.expandLast
	}
	p.arguments.namedTable = 0
	return docs
}

// separated prints arguments with a comma and a line between them.
func (p *printer) separated(arguments elements, docs []layout.Doc, line layout.Doc) layout.Doc {
	parts := p.List(4 * len(docs))
	for i, doc := range docs {
		parts = append(parts, doc)
		if i == arguments.len()-1 {
			break
		}
		parts = append(parts, p.symbol(token.Comma))
		if p.isNextLineEmpty(arguments.at(i)) {
			parts = append(parts, p.Sequence(layout.BreakParent, layout.HardLine, layout.HardLine))
		} else {
			parts = append(parts, line)
		}
	}
	return p.Sequence(parts...)
}

// hasCommaInCalls tells whether the last argument of a call on several lines gets a comma.
func (p *printer) hasCommaInCalls() bool {
	return p.set.TrailingCommaInArguments.Or(p.set.TrailingComma)
}

func (p *printer) trailingComma() layout.Doc {
	if p.hasCommaInCalls() {
		return p.symbol(token.Comma)
	}
	return layout.Empty
}

func (p *printer) closeArguments(a printedArguments, line layout.Doc) layout.Doc {
	if a.dangling != layout.Empty {
		line = p.Clone(a.dangling)
	}
	return p.Sequence(line, p.Clone(a.closing))
}

func (p *printer) brokenOut(a printedArguments) layout.Doc {
	return p.GroupOf(layout.Group{Mode: layout.Force},
		a.open,
		p.Indent(layout.HardLine, p.Group(p.separated(a.nodes, a.docs, layout.HardLine)), p.trailingComma()),
		p.closeArguments(a, layout.HardLine),
	)
}

// brokenOutCopy is brokenOut for a list that is printed in another way too.
func (p *printer) brokenOutCopy(a printedArguments) layout.Doc {
	docs := p.List(len(a.docs))
	for _, doc := range a.docs {
		docs = append(docs, p.Clone(doc))
	}
	a.docs, a.open = docs, p.Clone(a.open)
	return p.brokenOut(a)
}

func (p *printer) lateBreaking(a printedArguments) layout.Doc {
	value, id := a.docs[0], p.NextID()
	broken := p.GroupOf(layout.Group{ID: id},
		p.Clone(a.open),
		p.IndentIfBreak(id, layout.SoftLine, p.Group(p.Clone(value))),
		p.IfBreak(p.trailingComma(), layout.Empty),
		p.closeArguments(a, layout.SoftLine),
	)
	return p.IfBreak(broken, p.Group(a.open, value, p.closeArguments(a, layout.SoftLine)))
}

func (p *printer) expandedFirst(a printedArguments) layout.Doc {
	first, last := a.docs[0], a.docs[len(a.docs)-1]
	if p.WillBreak(last) {
		return p.brokenOut(a)
	}
	expanded := func() layout.Doc {
		return p.Sequence(p.Clone(a.open), p.GroupOf(layout.Group{Mode: layout.Force}, p.Clone(first)), p.Text(commaSpace),
			p.Clone(last), p.closeArguments(a, layout.SoftLine))
	}
	if p.WillBreak(first) {
		return p.Group(p.GroupOf(layout.Group{States: []layout.Doc{p.brokenOutCopy(a)}}, expanded()))
	}
	return p.Group(p.GroupOf(layout.Group{States: []layout.Doc{expanded(), p.brokenOutCopy(a)}},
		p.Clone(a.open), p.Clone(first), p.Text(commaSpace), p.Clone(last), p.closeArguments(a, layout.SoftLine)))
}

func (p *printer) expandedLast(a printedArguments) layout.Doc {
	count := len(a.docs) - 1
	if slices.ContainsFunc(a.docs[:count], p.WillBreak) || p.hasEmptyLineBetween(a.nodes) {
		return p.brokenOut(a)
	}
	before := p.List(2*count + 1)
	for _, doc := range a.docs[:count] {
		before = append(before, p.Clone(doc), layout.CommaLine)
	}
	return p.Group(p.GroupOf(layout.Group{States: []layout.Doc{p.brokenOutCopy(a)}},
		p.Clone(a.open),
		p.Sequence(before...),
		p.GroupOf(layout.Group{Mode: layout.Force}, p.Clone(a.docs[count])),
		p.closeArguments(a, layout.SoftLine),
	))
}

// hasEmptyLineBetween tells whether an empty line is between two arguments before the last.
func (p *printer) hasEmptyLineBetween(arguments elements) bool {
	for i := range arguments.len() - 2 {
		if p.isNextLineEmpty(arguments.at(i)) {
			return true
		}
	}
	return false
}

func (p *printer) breaksAllArguments(list tree.ID, forAttributes bool) bool {
	arguments := p.argumentsIn(list)
	count := arguments.len()
	if count == 0 {
		return false
	}
	if p.set.AlwaysBreakNamedArgumentsList && (!forAttributes || p.set.AlwaysBreakAttributeNamedArgumentLists) &&
		arguments.all(p.isNamed) {
		return true
	}
	if p.set.PreserveBreakingArgumentList && p.hasNewlineWithin(p.Start(list), p.Start(arguments.at(0))) {
		return true
	}
	if count > 1 {
		return arguments.any(p.wrapsArrowFunction)
	}
	value := p.argumentValue(arguments.at(0))
	return value != tree.None && p.operandsWidth(value) > p.set.PrintWidth+p.set.TabWidth
}

// wrapsArrowFunction tells whether an argument is a call with an arrow function of which the body gets
// parentheses when it breaks.
func (p *printer) wrapsArrowFunction(argument tree.ID) bool {
	call := p.argumentValue(argument)
	if call == tree.None || !tree.IsCall(p.Kind(call)) {
		return false
	}
	arguments := p.argumentsOf(call)
	if arguments.len() != 1 {
		return false
	}
	function := p.argumentValue(arguments.at(0))
	if !p.Is(function, tree.ArrowFunction) {
		return false
	}
	body := p.unwrap(p.Get(function, tree.RoleExpression))
	first, second := p.Get(body, tree.RoleLeft), p.Get(body, tree.RoleRight)
	switch p.Kind(body) {
	case tree.Conditional:
		first, second = p.Get(body, tree.RoleThen), p.Get(body, tree.RoleElse)
		if first == tree.None || p.Is(first, tree.Conditional) || p.Is(second, tree.Conditional) {
			return true
		}
	case tree.Binary:
	default:
		return false
	}
	return p.isExpandable(first, false) || p.isExpandable(second, false)
}

// breaksLate tells whether the only argument is an arrow function that is short enough to go on a line
// of its own.
func (p *printer) breaksLate(arguments elements) bool {
	if arguments.len() != 1 {
		return false
	}
	argument := arguments.at(0)
	function := p.argumentValue(argument)
	if !p.Is(function, tree.ArrowFunction) || !p.isPositional(argument) && p.hasCommentAround(argument) {
		return false
	}
	body := p.Get(function, tree.RoleExpression)
	return p.isSimple(body) || tree.IsCall(p.Kind(body)) && p.argumentsOf(body).all(p.isSimplePositional)
}

func (p *printer) isSimplePositional(argument tree.ID) bool {
	return p.isPositional(argument) && p.isSimple(p.argumentValue(argument))
}

func (p *printer) isInlineValue(arguments elements) bool {
	return arguments.len() == 1 && p.isSimplePositional(arguments.at(0)) && !p.hasCommentAround(arguments.at(0))
}

// inlinesArguments tells whether the arguments stay on the line of the parentheses while they break
// themselves.
func (p *printer) inlinesArguments(arguments elements) bool {
	count := arguments.len()
	if count > 2 || arguments.any(p.hasCommentAround) {
		return false
	}
	first := p.argumentValue(arguments.at(0))
	if first == tree.None {
		return false
	}
	if count == 1 {
		return p.hugs(first, false)
	}
	second := p.argumentValue(arguments.at(1))
	if second == tree.None {
		return false
	}
	breaksSecond := p.isBreaking(second, false)
	if breaksSecond && p.isBreaking(first, false) {
		return true
	}
	return p.isSimpleOnOneLine(first) && (breaksSecond || p.couldExpand(second, false) ||
		tree.IsCall(p.Kind(second)) && p.argumentsOf(second).len() > 1)
}

func (p *printer) expandsFirstArgument(list tree.ID, nested bool) bool {
	arguments := p.argumentsIn(list)
	if arguments.len() != 2 || arguments.any(p.hasCommentAround) {
		return false
	}
	first, second := p.argumentValue(arguments.at(0)), p.argumentValue(arguments.at(1))
	return first != tree.None && second != tree.None &&
		p.couldExpand(first, nested) && p.isShortArgument(second) && !p.couldExpand(second, nested)
}

func (p *printer) expandsLastArgument(list tree.ID, nested bool) bool {
	arguments := p.argumentsIn(list)
	count := arguments.len()
	if count == 0 || p.hasCommentAround(arguments.last()) {
		return false
	}
	last := p.argumentValue(arguments.last())
	if last == tree.None || !p.couldExpand(last, nested) {
		return false
	}
	if count == 1 || p.hasCommentAround(arguments.at(count-2)) {
		return true
	}
	before := p.argumentValue(arguments.at(count - 2))
	if before == tree.None || groupKind(p.Kind(before)) == groupKind(p.Kind(last)) {
		return false
	}
	return count != 2 || !p.isArrayWithClosure(last, before) && !p.isArrayWithClosure(before, last)
}

func (p *printer) isArrayWithClosure(array, closure tree.ID) bool {
	return isArray(p.Kind(array)) && p.Is(closure, tree.Closure) && !p.Has(closure, tree.RoleUseClause)
}

// groupKind gives the wrapper that mago has around expressions of some kinds, and else the kind.
func groupKind(kind tree.Kind) tree.Kind {
	switch {
	case tree.IsLiteral(kind):
		return tree.Literal
	case tree.IsCompositeString(kind):
		return tree.CompositeString
	case tree.IsVariable(kind):
		return tree.Variable
	case tree.IsIdentifier(kind):
		return tree.Identifier
	case tree.IsYield(kind):
		return tree.Yield
	case tree.IsConstruct(kind):
		return tree.Construct
	case tree.IsCall(kind):
		return tree.Call
	case tree.IsPartialApplication(kind):
		return tree.PartialApplication
	case tree.IsAccess(kind):
		return tree.Access
	case isClassWord(kind):
		return tree.Keyword
	default:
		return kind
	}
}

// isShortArgument tells whether an argument is likely to be short behind one that breaks.
func (p *printer) isShortArgument(n tree.ID) bool {
	for {
		switch p.Kind(n) {
		case tree.Parenthesized:
			n = p.unwrap(n)
			continue
		case tree.UnaryPrefix:
			if !isCast(p.operatorToken(n)) {
				n = p.Get(n, tree.RoleOperand)
				continue
			}
		case tree.Assignment:
			if p.operatorToken(n) == token.Equals && p.isSimple(p.Get(n, tree.RoleLeft)) {
				n = p.Get(n, tree.RoleRight)
				continue
			}
		case tree.Binary:
			return p.isSimpleArgument(p.Get(n, tree.RoleLeft), 1) && p.isSimpleArgument(p.Get(n, tree.RoleRight), 1)
		default:
		}
		if kind := p.Kind(n); kind == tree.Instantiation || tree.IsCall(kind) {
			return p.argumentsOf(n).len() < 2
		}
		return p.isSimpleArgument(n, argumentDepth)
	}
}
