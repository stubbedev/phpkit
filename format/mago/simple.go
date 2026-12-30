package mago

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	// manyElements is from how many elements on an array goes on lines of its own as an argument.
	manyElements = 4
	// operatorWidth is what an operator counts for with the spaces around it.
	operatorWidth = 3
	// argumentDepth is how deep calls may be in an argument that is simple.
	argumentDepth = 2
)

const (
	aroundComment  = leadingComment | trailingComment
	carriageReturn = string(rune(token.CharCarriageReturn))
)

// elements are the children of a list in brackets: the elements with a comma behind each, but for the
// last.
type elements []tree.ID

func (e elements) len() int { return (len(e) - 1) / 2 }

func (e elements) at(i int) tree.ID { return e[1+2*i] }

func (e elements) last() tree.ID { return e.at(e.len() - 1) }

func (e elements) any(holds func(tree.ID) bool) bool {
	for i := range e.len() {
		if holds(e.at(i)) {
			return true
		}
	}
	return false
}

func (e elements) all(holds func(tree.ID) bool) bool {
	return !e.any(func(n tree.ID) bool { return !holds(n) })
}

// argumentsIn gives the arguments of a list, which there are none of without one.
func (p *printer) argumentsIn(list tree.ID) elements {
	if list == tree.None {
		return nil
	}
	return p.Children(list)
}

func (p *printer) argumentsOf(call tree.ID) elements {
	return p.argumentsIn(p.Get(call, tree.RoleArguments))
}

// argumentValue gives the expression of an argument, which a placeholder has none of.
func (p *printer) argumentValue(argument tree.ID) tree.ID { return p.Get(argument, tree.RoleValue) }

func (p *printer) isNamed(argument tree.ID) bool { return p.Is(argument, tree.NamedArgument) }

func (p *printer) isPositional(argument tree.ID) bool { return p.Is(argument, tree.PositionalArgument) }

func (p *printer) operatorToken(n tree.ID) token.Kind { return p.Token(p.Get(n, tree.RoleOperator)) }

func (p *printer) isConcatenation(n tree.ID) bool {
	return p.Is(n, tree.Binary) && p.operatorToken(n) == token.Dot
}

func isCast(k token.Kind) bool { return k >= token.IntCast && k <= token.VoidCast }

func isClassWord(k tree.Kind) bool {
	return k == tree.StaticExpression || k == tree.SelfExpression || k == tree.ParentExpression
}

func isArray(k tree.Kind) bool { return k == tree.Array || k == tree.LegacyArray }

// leftSide gives the expression that another one starts with.
func (p *printer) leftSide(n tree.ID) tree.ID {
	switch p.Kind(n) {
	case tree.Binary, tree.Assignment:
		return p.Get(n, tree.RoleLeft)
	case tree.UnaryPostfix:
		return p.Get(n, tree.RoleOperand)
	case tree.Conditional:
		return p.Get(n, tree.RoleCondition)
	case tree.FunctionCall, tree.FunctionPartialApplication:
		return p.Get(n, tree.RoleFunction)
	case tree.StaticMethodCall, tree.StaticMethodPartialApplication, tree.StaticPropertyAccess, tree.ClassConstantAccess:
		return p.Get(n, tree.RoleClass)
	case tree.ArrayAccess, tree.ArrayAppend, tree.PropertyAccess, tree.NullSafePropertyAccess, tree.MethodCall,
		tree.NullSafeMethodCall, tree.MethodPartialApplication:
		return p.Get(n, tree.RoleObject)
	default:
		return tree.None
	}
}

func isCallKind(k tree.Kind) bool { return tree.IsCall(k) || tree.IsPartialApplication(k) }

// isCallee tells whether the node being printed is what is called, or whose method is.
func (p *printer) isCallee() bool {
	expression, call := p.ancestor(1), p.ancestor(2)
	return expression.kind == tree.Expression && isCallKind(call.kind) && p.leftSide(call.node) == expression.node
}

func (p *printer) isInCall() bool { return isCallKind(p.ancestor(2).kind) }

func (p *printer) hasNewlineWithin(start, end uint32) bool {
	return strings.ContainsAny(p.Src[start:end], token.TextCRLF)
}

func (p *printer) hasNewlineIn(n tree.ID) bool { return p.hasNewlineWithin(p.Start(n), p.End(n)) }

// replaceLineEnds prints a text with a document in place of the end of each line.
func (p *printer) replaceLineEnds(text string, separator layout.Doc) layout.Doc {
	if !strings.ContainsAny(text, token.TextCRLF) {
		return p.Text(text)
	}
	ends := strings.Count(text, token.TextNewline) + strings.Count(text, carriageReturn)
	parts := p.List(2*ends + 1)
	for {
		at := strings.IndexAny(text, token.TextCRLF)
		if at < 0 {
			return p.Sequence(append(parts, p.Text(text))...)
		}
		parts = append(parts, p.Text(text[:at]), separator)
		text = withoutLineStart(text[at:])
	}
}

// withoutLineStart gives a text without the line end that it starts with.
func withoutLineStart(text string) string {
	if rest, isPair := strings.CutPrefix(text, token.TextCRLF); isPair {
		return rest
	}
	return text[1:]
}

func (p *printer) documentWidth(doc layout.Doc) int { return p.Width(doc) }

// hugs tells whether an expression goes in brackets without line ends around it.
func (p *printer) hugs(n tree.ID, inArrowFunction bool) bool {
	switch p.Kind(n) {
	case tree.Parenthesized:
		return p.hugs(p.Get(n, tree.RoleExpression), inArrowFunction)
	case tree.UnaryPrefix:
		return p.hugs(p.Get(n, tree.RoleOperand), inArrowFunction)
	default:
	}
	if p.hasComment(p.Span(n), aroundComment) {
		return false
	}
	if p.isBreaking(n, inArrowFunction) {
		return true
	}
	switch kind := p.Kind(n); {
	case kind == tree.ClassConstantAccess:
		return false
	case tree.IsAccess(kind):
		return !p.isInChain(n)
	case tree.IsCall(kind):
		return !p.isInChain(n) && p.hugsArguments(n)
	case kind == tree.ArrowFunction:
		return !inArrowFunction && p.hugs(p.Get(n, tree.RoleExpression), true)
	case kind == tree.Binary:
		return p.hugsBinary(n, inArrowFunction)
	case kind == tree.Instantiation:
		return p.hugsInstantiation(n, inArrowFunction)
	default:
		return false
	}
}

func (p *printer) hugsArguments(call tree.ID) bool {
	arguments := p.argumentsOf(call)
	if arguments.len() != 1 {
		return arguments.len() > 1
	}
	value := p.argumentValue(arguments.at(0))
	return !tree.IsCall(p.Kind(value)) || p.argumentsOf(value).len() > 0
}

func (p *printer) hugsBinary(n tree.ID, inArrowFunction bool) bool {
	left, right := p.Get(n, tree.RoleLeft), p.Get(n, tree.RoleRight)
	concatenates := p.isConcatenation(n)
	if concatenates && (p.isConcatenation(left) || p.isConcatenation(right)) {
		return false
	}
	simpleLeft, simpleRight := p.isSimple(left), p.isSimple(right)
	if simpleLeft && simpleRight {
		return true
	}
	if !concatenates || tree.IsCall(p.Kind(left)) || tree.IsCall(p.Kind(right)) {
		return false
	}
	return simpleLeft && p.hugs(right, inArrowFunction) || simpleRight && p.hugs(left, inArrowFunction)
}

func (p *printer) hugsInstantiation(n tree.ID, inArrowFunction bool) bool {
	arguments := p.argumentsOf(n)
	count := arguments.len()
	if !tree.IsIdentifier(p.Kind(p.Get(n, tree.RoleClass))) || count == 0 {
		return false
	}
	if count == 1 {
		value := p.argumentValue(arguments.at(0))
		return p.isPositional(arguments.at(0)) && (p.Is(value, tree.Instantiation) || p.hugs(value, inArrowFunction))
	}
	return arguments.all(p.isNamed) ||
		count < manyElements && arguments.all(func(argument tree.ID) bool {
			return p.isPositional(argument) && p.isSimple(p.argumentValue(argument))
		})
}

// isBreaking tells whether an expression has brackets that it can break in.
func (p *printer) isBreaking(n tree.ID, inArrowFunction bool) bool {
	switch p.Kind(n) {
	case tree.Parenthesized:
		return p.isBreaking(p.Get(n, tree.RoleExpression), inArrowFunction)
	case tree.UnaryPrefix:
		return p.isBreaking(p.Get(n, tree.RoleOperand), inArrowFunction)
	case tree.ArrowFunction:
		return !inArrowFunction && p.isBreaking(p.Get(n, tree.RoleExpression), true)
	case tree.Instantiation, tree.FunctionCall, tree.MethodCall, tree.NullSafeMethodCall, tree.StaticMethodCall:
		return p.breaksAllArguments(p.Get(n, tree.RoleArguments), false)
	default:
		return p.isBracketed(n)
	}
}

func (p *printer) isBracketed(n tree.ID) bool {
	return p.In(n, tree.Array, tree.LegacyArray, tree.List, tree.Closure, tree.AnonymousClass, tree.Match)
}

func (p *printer) isExpandable(n tree.ID, withCalls bool) bool {
	switch kind := p.Kind(n); {
	case kind == tree.Parenthesized, kind == tree.Throw:
		return p.isExpandable(p.Get(n, tree.RoleExpression), withCalls)
	case tree.IsYield(kind):
		key, value := p.Get(n, tree.RoleKey), p.Get(n, tree.RoleValue)
		return key != tree.None && p.isExpandable(key, withCalls) || value != tree.None && p.isExpandable(value, withCalls)
	case kind == tree.UnaryPrefix:
		return p.isExpandable(p.Get(n, tree.RoleOperand), withCalls)
	case kind == tree.Instantiation, tree.IsCall(kind):
		return withCalls || p.argumentsOf(n).any(func(argument tree.ID) bool {
			return p.isExpandable(p.argumentValue(argument), withCalls)
		})
	default:
		return tree.IsPartialApplication(kind) || p.isBracketed(n)
	}
}

func isWordOrValue(kind tree.Kind) bool {
	return isClassWord(kind) || tree.IsIdentifier(kind) || tree.IsVariable(kind) || kind == tree.MagicConstant ||
		kind == tree.ConstantAccess || kind == tree.ClassConstantAccess
}

// isSimple tells whether an expression has only words, values and operators.
func (p *printer) isSimple(n tree.ID) bool {
	switch kind := p.Kind(n); kind {
	case tree.Parenthesized:
		return p.isSimple(p.Get(n, tree.RoleExpression))
	case tree.UnaryPrefix:
		return p.isSimple(p.Get(n, tree.RoleOperand))
	case tree.Binary:
		return p.isSimple(p.Get(n, tree.RoleLeft)) && p.isSimple(p.Get(n, tree.RoleRight))
	default:
		return tree.IsLiteral(kind) || isWordOrValue(kind)
	}
}

func (p *printer) isSimpleOnOneLine(n tree.ID) bool {
	switch kind := p.Kind(n); {
	case kind == tree.Parenthesized:
		return p.isSimpleOnOneLine(p.Get(n, tree.RoleExpression))
	case kind == tree.UnaryPrefix:
		return p.isSimpleOnOneLine(p.Get(n, tree.RoleOperand))
	case kind == tree.Binary:
		return p.isSimpleOnOneLine(p.Get(n, tree.RoleLeft)) && p.isSimpleOnOneLine(p.Get(n, tree.RoleRight))
	case kind == tree.LiteralString:
		value, valid := lexer.Unquote(p.source(n))
		return (!valid || layout.Width(value) < p.set.PrintWidth) && !p.hasNewlineIn(n)
	case kind == tree.ArrayAccess:
		return p.isSimpleOnOneLine(p.Get(n, tree.RoleObject)) && p.isSimpleOnOneLine(p.Get(n, tree.RoleIndex))
	case tree.IsCall(kind):
		return p.argumentsOf(n).len() == 0 && p.isSimpleOnOneLine(p.leftSide(n)) &&
			(kind == tree.FunctionCall || p.Is(p.Get(n, tree.RoleSelector), tree.LocalIdentifier))
	default:
		return tree.IsLiteral(kind) || isWordOrValue(kind)
	}
}

func (p *printer) isStringWord(n tree.ID) bool {
	kind := p.Kind(n)
	return isClassWord(kind) || p.In(n, tree.MagicConstant, tree.LocalIdentifier, tree.DirectVariable) ||
		kind == tree.ConstantAccess && p.Is(p.Get(n, tree.RoleName), tree.LocalIdentifier)
}

// isSimpleArgument tells whether an argument is short to read, with calls in calls up to a depth.
func (p *printer) isSimpleArgument(n tree.ID, depth int) bool {
	if tree.IsLiteral(p.Kind(n)) || p.isStringWord(n) {
		return true
	}
	switch kind := p.Kind(n); {
	case kind == tree.Parenthesized:
		return p.isSimpleArgument(p.Get(n, tree.RoleExpression), depth)
	case kind == tree.UnaryPrefix:
		operator := p.operatorToken(n)
		return operator != token.Increment && operator != token.Decrement && !isCast(operator) &&
			p.isSimpleArgument(p.Get(n, tree.RoleOperand), depth)
	case isArray(kind):
		return p.hasSimpleElements(n, depth)
	case tree.IsCompositeString(kind):
		return kind != tree.DocumentString && p.hasSimpleParts(n, depth)
	case tree.IsCall(kind):
		return p.isSimpleArgument(p.leftSide(n), depth) && p.hasSimpleArguments(n, depth)
	case kind == tree.Instantiation:
		return p.isSimpleArgument(p.Get(n, tree.RoleClass), depth) && p.hasSimpleArguments(n, depth)
	case tree.IsAccess(kind):
		return p.isSimpleArgument(p.leftSide(n), depth)
	case kind == tree.ArrayAccess:
		return p.isSimpleArgument(p.Get(n, tree.RoleObject), depth) && p.isSimpleArgument(p.Get(n, tree.RoleIndex), depth)
	default:
		return false
	}
}

func (p *printer) isSimpleWithin(n tree.ID, depth int) bool {
	return depth > 1 && p.isSimpleArgument(n, depth-1)
}

func (p *printer) hasSimpleArguments(call tree.ID, depth int) bool {
	arguments := p.argumentsOf(call)
	return arguments.len() <= depth && arguments.all(func(argument tree.ID) bool {
		return p.isSimpleWithin(p.argumentValue(argument), depth)
	})
}

func (p *printer) hasSimpleElements(array tree.ID, depth int) bool {
	for element := range p.All(array, tree.RoleElement) {
		if p.Is(element, tree.MissingArrayElement) {
			continue
		}
		key := p.Get(element, tree.RoleKey)
		if key != tree.None && !p.isSimpleWithin(key, depth) || !p.isSimpleWithin(p.Get(element, tree.RoleValue), depth) {
			return false
		}
	}
	return true
}

func (p *printer) hasSimpleParts(text tree.ID, depth int) bool {
	for part := range p.All(text, tree.RolePart) {
		if p.Is(part, tree.LiteralStringPart) {
			if p.hasNewlineIn(part) {
				return false
			}
		} else if !p.isSimpleArgument(p.partExpression(part), depth) {
			return false
		}
	}
	return true
}

// partExpression gives the expression of a part of a string, which may have braces around it.
func (p *printer) partExpression(part tree.ID) tree.ID {
	if p.Is(part, tree.BracedExpressionStringPart) {
		return p.Get(part, tree.RoleExpression)
	}
	return part
}

// couldExpand tells whether an argument can go on over several lines while those around it stay on one.
func (p *printer) couldExpand(value tree.ID, nested bool) bool {
	switch kind := p.Kind(value); {
	case kind == tree.Array:
		return p.couldExpandArray(value)
	case kind == tree.LegacyArray, kind == tree.List:
		return p.Has(value, tree.RoleElement)
	case kind == tree.AnonymousClass, kind == tree.Closure:
		return true
	case kind == tree.Match:
		return p.Has(value, tree.RoleArm)
	case kind == tree.Binary:
		return p.couldExpand(p.Get(value, tree.RoleLeft), nested)
	case kind == tree.ArrowFunction:
		return p.couldExpandBody(p.unwrap(p.Get(value, tree.RoleExpression)))
	case kind == tree.Instantiation:
		return tree.IsIdentifier(p.Kind(p.Get(value, tree.RoleClass))) && p.argumentsOf(value).len() > 0 &&
			p.couldExpandArguments(value)
	case kind == tree.LiteralString:
		return p.hasNewlineIn(value)
	case tree.IsCompositeString(kind):
		for part := range p.All(value, tree.RolePart) {
			if p.Is(part, tree.LiteralStringPart) && p.hasNewlineIn(part) {
				return true
			}
		}
		return false
	default:
		return !nested && tree.IsCall(kind) && p.couldExpandArguments(value)
	}
}

func (p *printer) couldExpandArray(array tree.ID) bool {
	if p.Count(array, tree.RoleElement) >= manyElements {
		return true
	}
	for element := range p.All(array, tree.RoleElement) {
		switch p.Kind(element) {
		case tree.KeyValueArrayElement:
			return true
		case tree.ValueArrayElement, tree.VariadicArrayElement:
			if !p.isSimpleOnOneLine(p.Get(element, tree.RoleValue)) {
				return true
			}
		default:
		}
	}
	return false
}

func (p *printer) couldExpandBody(body tree.ID) bool {
	switch kind := p.Kind(body); {
	case tree.IsCall(kind):
		return true
	case kind == tree.Conditional:
		return p.Has(body, tree.RoleThen)
	default:
		return p.isBreaking(body, true)
	}
}

func (p *printer) couldExpandArguments(call tree.ID) bool {
	list := p.Get(call, tree.RoleArguments)
	if arguments := p.argumentsIn(list); arguments.len() == 1 {
		return p.couldExpand(p.argumentValue(arguments.at(0)), true)
	}
	return p.breaksAllArguments(list, false) || p.expandsFirstArgument(list, true) || p.expandsLastArgument(list, true)
}

func (p *printer) hasCommentAround(n tree.ID) bool { return p.hasComment(p.Span(n), aroundComment) }

func between(start, end uint32) ast.Span { return ast.Span{Start: start, End: end} }
