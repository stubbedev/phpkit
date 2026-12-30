package mago

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/mago/internal/layout"
	"github.com/stubbedev/phpkit/format/mago/internal/tree"
	"github.com/stubbedev/phpkit/token"
)

const (
	builderVariable   = "$builder"
	addPrefix         = "add"
	withPrefix        = "with"
	builderLinks      = 3
	manyLinks         = 6
	manyLinksScore    = 3
	inConditionScore  = 3
	shortName         = 2
	shortChain        = 2
	threeLetters      = 3
	longVariable      = 5
	linksOfOneBreak   = 3
	noFluentStart     = -1
	outerExpression   = 2
	outerStatement    = 3
	usualThreshold    = 4
	shortThreshold    = 5
	nameThreshold     = 6
	callThreshold     = 2
	functionThreshold = 3
)

// memberChain is a chain of member accesses and calls.
type memberChain struct {
	// base is what the first member is of, without parentheses.
	base tree.ID
	// links are the accesses and calls from the first on.
	links []tree.ID
}

func (p *printer) isObjectCall(n tree.ID) bool {
	return p.In(n, tree.MethodCall, tree.NullSafeMethodCall)
}

func (p *printer) isPropertyLink(n tree.ID) bool {
	return p.In(n, tree.PropertyAccess, tree.NullSafePropertyAccess)
}

func (p *printer) isObjectMember(n tree.ID) bool { return p.isObjectCall(n) || p.isPropertyLink(n) }

func (p *printer) collectChain(n tree.ID) (memberChain, bool) {
	from := len(p.links)
	base := p.unwrap(n)
	for p.isObjectMember(base) {
		p.links = append(p.links, base)
		base = p.unwrap(p.leftSide(base))
	}
	if len(p.links) == from {
		return memberChain{}, false
	}
	if p.Is(base, tree.StaticMethodCall) {
		p.links = append(p.links, base)
		base = p.unwrap(p.leftSide(base))
	}
	links := p.links[from:len(p.links):len(p.links)]
	slices.Reverse(links)
	return memberChain{base: base, links: links}, true
}

// isInChain tells whether an expression is printed as a chain.
func (p *printer) isInChain(n tree.ID) bool {
	from := len(p.links)
	chain, isChain := p.collectChain(n)
	chainable := isChain && p.isChainable(chain)
	p.links = p.links[:from]
	return chainable
}

func (p *printer) isChainable(c memberChain) bool {
	if p.hasCommentInChain(c) || p.set.PreserveBreakingMemberAccessChain && p.isBroken(c) {
		return true
	}
	return p.chainScore(c) >= p.chainThreshold(c)
}

// chainScore tells how much a chain asks for lines of its own.
func (p *printer) chainScore(c memberChain) int {
	score, alwaysSimple := p.baseScore(c)
	countsSimple := true
	for _, link := range c.links {
		if p.isPropertyLink(link) {
			score++
			continue
		}
		if name := p.Get(link, tree.RoleSelector); p.Is(name, tree.LocalIdentifier) {
			switch length := len(p.source(name)); {
			case length <= shortName:
				score -= 2
			case length == threeLetters:
				score--
			}
		}
		if arguments := p.argumentsOf(link); (countsSimple || alwaysSimple) && p.breaksInArguments(arguments) {
			score++
		} else {
			score += 2
			countsSimple = false
		}
	}
	if len(c.links) >= manyLinks {
		score += manyLinksScore
	}
	if p.inCondition {
		score -= inConditionScore
	}
	return max(score, 0)
}

func (p *printer) baseScore(c memberChain) (score int, alwaysSimple bool) {
	arguments := p.argumentsOf(c.base)
	switch p.Kind(c.base) {
	case tree.Instantiation:
		short := len(c.links) <= shortChain && !slices.ContainsFunc(c.links, func(link tree.ID) bool {
			return p.argumentsOf(link).any(func(argument tree.ID) bool { return p.breaksInChain(argument, false) })
		})
		if !short || !p.breaksReceiver(c.base) {
			score = 2
		}
	case tree.FunctionCall:
		if arguments.len() != 1 {
			break
		}
		if p.isStringWord(p.argumentValue(arguments.at(0))) {
			alwaysSimple = true
			if len(c.links) <= shortChain {
				score = -1
			}
		} else if p.breaksInChain(arguments.at(0), true) {
			score = -1
		}
	default:
	}
	return score, alwaysSimple
}

func (p *printer) breaksInArguments(arguments elements) bool {
	if arguments.len() == 1 {
		return p.breaksInChain(arguments.at(0), true)
	}
	return arguments.all(p.isNamed) &&
		arguments.any(func(argument tree.ID) bool { return p.breaksInChain(argument, false) })
}

// breaksInChain tells whether an argument breaks by itself, not only as the source does.
func (p *printer) breaksInChain(argument tree.ID, inArrowFunction bool) bool {
	value := p.argumentValue(argument)
	kind := p.Kind(p.unwrap(value))
	return (!p.set.PreserveBreakingArgumentList || !tree.IsCall(kind) && kind != tree.Instantiation ||
		p.isExpandable(value, false)) && p.isBreaking(value, inArrowFunction)
}

// breaksReceiver tells whether the arguments of an instantiation do not go on one line.
func (p *printer) breaksReceiver(n tree.ID) bool {
	list := p.Get(n, tree.RoleArguments)
	arguments := p.argumentsIn(list)
	if arguments.len() == 0 {
		return false
	}
	if p.breaksAllArguments(list, false) {
		return true
	}
	class, classOK := p.widthOf(p.Get(n, tree.RoleClass), chainWidth)
	width, argumentsOK := p.argumentsWidth(arguments, chainWidth)
	return classOK && argumentsOK && len(token.TextNew)+len(oneSpace)+class+width > p.set.PrintWidth
}

func (p *printer) chainThreshold(c memberChain) int {
	last := c.links[len(c.links)-1]
	arguments := p.argumentsOf(last)
	switch kind := p.Kind(c.base); {
	case kind == tree.FunctionCall:
		given := p.argumentsOf(c.base)
		if given.len() != 1 || !p.isObjectCall(last) || arguments.len() == 0 {
			return usualThreshold
		}
		if p.Is(p.Get(c.base, tree.RoleFunction), tree.LocalIdentifier) && p.isSimplePositional(given.at(0)) {
			return functionThreshold
		}
		return callThreshold
	case kind == tree.DirectVariable:
		switch {
		case !p.isObjectCall(last) || arguments.len() > 1:
			return nameThreshold
		case layout.Width(p.source(c.base)) > longVariable:
			return usualThreshold
		}
		return shortThreshold
	case tree.IsIdentifier(kind), kind == tree.ConstantAccess, kind == tree.Instantiation:
		return nameThreshold
	default:
		return usualThreshold
	}
}

func (p *printer) startsStatic(c memberChain) bool { return p.Is(c.links[0], tree.StaticMethodCall) }

// linkGap gives the start and the end of what is between a link and what is before it.
func (p *printer) linkGap(c memberChain, i int) (start, end uint32) {
	before := c.base
	if i > 0 {
		before = c.links[i-1]
	}
	return p.End(before), p.Start(p.memberOperator(c.links[i]))
}

func (p *printer) isGapBroken(c memberChain, i int) bool { return p.hasNewlineWithin(p.linkGap(c, i)) }

// anyGap tells whether a condition holds for what is before the operator of a link, or, from the second
// link on, for what is behind it.
func (p *printer) anyGap(c memberChain, holds func(start, end uint32) bool) bool {
	for i, link := range c.links {
		if holds(p.linkGap(c, i)) ||
			i > 0 && holds(p.End(p.memberOperator(link)), p.Start(p.Get(link, tree.RoleSelector))) {
			return true
		}
	}
	return false
}

func (p *printer) hasCommentInChain(c memberChain) bool {
	return p.anyGap(c, func(start, end uint32) bool { return p.hasInnerComment(between(start, end)) })
}

// hasBreakingComment tells whether a comment in a chain is one that ends the line.
func (p *printer) hasBreakingComment(c memberChain) bool {
	return p.anyGap(c, func(start, end uint32) bool {
		return p.hasCommentWithin(start, end, func(comment tree.Comment) bool {
			return !comment.IsBlock || p.hasNewlineWithin(start, comment.End)
		})
	})
}

func (p *printer) breaksAfterFirst(c memberChain) bool {
	for i := 1; i < len(c.links); i++ {
		if p.isGapBroken(c, i) {
			return true
		}
	}
	return false
}

// isBroken tells whether the source has enough of the links on lines of their own.
func (p *printer) isBroken(c memberChain) bool {
	count, broken := len(c.links), 0
	if p.inlinesFirst(c) {
		count--
	}
	for i := range c.links {
		if p.isGapBroken(c, i) {
			broken++
		}
	}
	return broken > 0 && (broken >= count || broken > 1 || count > linksOfOneBreak)
}

func (p *printer) chainWidth(c memberChain, by measure) (int, bool) {
	total, ok := p.widthOf(c.base, by)
	for _, link := range c.links {
		if !ok {
			return 0, false
		}
		var width int
		width, ok = p.linkWidth(link, by)
		total += width
	}
	return total, ok
}

func (p *printer) exceedsWidth(c memberChain) bool {
	width, ok := p.chainWidth(c, chainWidth)
	return ok && width > p.set.PrintWidth
}

func (p *printer) exceedsLine(c memberChain) bool {
	width, ok := p.chainWidth(c, operatorsWidth)
	if !ok {
		return false
	}
	start := p.Start(c.base)
	line := strings.LastIndexAny(p.Src[:start], token.TextCRLF) + 1
	return layout.Width(p.Src[line:start])+width > p.set.PrintWidth
}

func (p *printer) hasBreakBeforeTerminator(c memberChain) bool {
	statement := p.parent()
	if statement.kind == tree.Assignment {
		if p.ancestor(outerExpression).kind != tree.Expression {
			return false
		}
		statement = p.ancestor(outerStatement)
	}
	if statement.kind != tree.ExpressionStatement && statement.kind != tree.Return {
		return false
	}
	terminator := p.Get(statement.node, tree.RoleTerminator)
	return p.hasNewlineWithin(p.End(c.links[len(c.links)-1]), p.Start(terminator))
}

// hasBreakingArguments tells whether one of many calls has an argument that is not simple.
func (p *printer) hasBreakingArguments(c memberChain) bool {
	calls, breaks := 0, false
	for _, link := range c.links {
		if p.isPropertyLink(link) {
			continue
		}
		calls++
		breaks = breaks || p.argumentsOf(link).any(func(argument tree.ID) bool {
			return !p.isSimpleArgument(p.argumentValue(argument), argumentDepth)
		})
	}
	return calls > shortChain && breaks
}

func (p *printer) mustBreak(c memberChain) bool {
	preserves := p.set.PreserveBreakingMemberAccessChain
	return preserves && p.hasBreakBeforeTerminator(c) || p.hasBreakingComment(c) ||
		p.startsStatic(c) && len(c.links) >= manyLinks || p.breaksByBase(c) || preserves && p.isBroken(c)
}

func (p *printer) breaksByBase(c memberChain) bool {
	switch p.Kind(c.base) {
	case tree.Instantiation:
		return !slices.ContainsFunc(c.links, func(link tree.ID) bool { return !p.isObjectCall(link) }) &&
			slices.ContainsFunc(c.links, func(link tree.ID) bool { return p.argumentsOf(link).len() > 0 })
	case tree.DirectVariable:
		return p.source(c.base) == thisVariable && len(c.links) >= manyLinks || p.isBuilder(c)
	default:
		return false
	}
}

func (p *printer) isBuilder(c memberChain) bool {
	return len(c.links) >= builderLinks && token.EqualFoldASCII(p.source(c.base), builderVariable) &&
		!slices.ContainsFunc(c.links, func(link tree.ID) bool {
			return !p.isObjectCall(link) ||
				!p.hasNameWithPrefix(link, addPrefix) && !p.hasNameWithPrefix(link, withPrefix)
		})
}

// fluentStart gives the link from which on calls stay on the line of the properties before them, or
// noFluentStart.
func (p *printer) fluentStart(c memberChain) int {
	start, callsOfFirst, patterns := noFluentStart, 0, 0
	for i := 0; i < len(c.links); {
		from := i
		for i < len(c.links) && p.isPropertyLink(c.links[i]) {
			i++
		}
		if i == from {
			i++
			continue
		}
		calls := i
		for i < len(c.links) && p.isObjectCall(c.links[i]) {
			i++
		}
		if i == calls {
			continue
		}
		if patterns == 0 {
			start, callsOfFirst = from, i-calls
		}
		patterns++
	}
	if patterns > 1 || patterns == 1 && start > 0 && callsOfFirst == 1 {
		return start
	}
	return noFluentStart
}

func (p *printer) printChain(c memberChain) layout.Doc {
	parts := p.List(len(c.links) + 4)
	base := p.chainBase(c)
	if p.hasParensInChain(c) {
		parts = append(parts, p.symbol(token.LeftParen), base, p.symbol(token.RightParen))
	} else {
		parts = append(parts, base)
	}
	fluent, breaks, id := p.fluentStart(c), p.mustBreak(c), p.NextID()
	inline := p.inlinePrefix(c)
	for _, link := range c.links[:inline] {
		parts = append(parts, p.chainLink(link, layout.Empty)...)
	}
	line := layout.SoftLine
	if breaks {
		line = layout.HardLine
	}
	resets := false
	for i := inline; i < len(c.links); i++ {
		link, start := c.links[i], layout.Empty
		if fluent == noFluentStart || i < fluent || resets || i == 0 || p.hasInnerComment(between(p.linkGap(c, i))) {
			start, resets = line, false
		}
		content := p.chainLink(link, start)
		if breaks {
			parts = append(parts, p.Indent(content...))
		} else {
			parts = append(parts, p.IndentIfBreak(id, content...))
		}
		if !p.isPropertyLink(link) && i+1 < len(c.links) && p.isPropertyLink(c.links[i+1]) {
			resets = true
		}
	}
	if (breaks || p.hasBreakingArguments(c)) &&
		(p.parent().kind != tree.Binary || p.set.PreserveBreakingMemberAccessChain) {
		parts = append(parts, layout.BreakParent)
	}
	if p.endsStatement() {
		p.chain = chainContext{group: id, mustBreak: breaks}
	}
	return p.GroupOf(layout.Group{ID: id}, parts...)
}

func (p *printer) chainLink(link tree.ID, start layout.Doc) []layout.Doc {
	parts := p.List(4)
	parts = append(parts, start, p.accessOperator(p.memberOperator(link)))
	parts = append(parts, p.memberSelector(p.Get(link, tree.RoleSelector)))
	if list := p.Get(link, tree.RoleArguments); list != tree.None {
		arguments := p.memberArgumentList(list, true)
		parts = append(parts, p.Group(arguments, p.trailingComments(p.Span(list))))
	}
	return parts
}

// chainBase prints what a chain starts with inside of the first link, as it needs parentheses by that.
func (p *printer) chainBase(c memberChain) layout.Doc {
	first := c.links[0]
	inAccess := p.isPropertyLink(first) && !p.Is(c.base, tree.Instantiation)
	if inAccess {
		p.enter(tree.Access, first)
	}
	p.enter(p.Kind(first), first)
	base := p.expression(c.base)
	p.leave()
	if inAccess {
		p.leave()
	}
	return base
}

// hasParensInChain tells whether the parentheses around the base of a chain are not printed with it.
func (p *printer) hasParensInChain(c memberChain) bool {
	if p.isPropertyLink(c.links[0]) {
		return p.Is(c.base, tree.Instantiation) && p.instantiationNeedsParens(c.base)
	}
	return p.calleeNeedsParens(c.base, false) || p.startsStatic(c) && p.Is(c.base, tree.ConstantAccess)
}

// inlinePrefix tells how many links stay on the line of the base.
func (p *printer) inlinePrefix(c memberChain) int {
	if !p.inlinesFirst(c) {
		return 0
	}
	if p.set.MethodChainBreakingStyle != ChainNextLine && p.isPropertyLink(c.links[0]) &&
		(!p.set.PreserveBreakingMemberAccessChain || p.set.PreserveBreakingMemberAccessChainFirstMethodOnSameLine) {
		for i, link := range c.links {
			if !p.isPropertyLink(link) {
				return i + 1
			}
		}
	}
	return 1
}

func (p *printer) inlinesFirst(c memberChain) bool {
	if p.hasInnerComment(between(p.linkGap(c, 0))) {
		return false
	}
	if p.isObjectCall(c.links[0]) {
		if p.set.PreserveBreakingMemberAccessChain {
			return p.inlinesPreserved(c)
		}
		if p.set.FirstMethodChainOnNewLine {
			return false
		}
	}
	if p.fluentStart(c) == 0 {
		return false
	}
	return p.set.MethodChainBreakingStyle != ChainNextLine || p.startsStatic(c) ||
		p.Is(c.base, tree.DirectVariable) && p.source(c.base) == thisVariable
}

// inlinesPreserved tells whether the first call stays on the line of its object in a chain that breaks
// as the source does.
func (p *printer) inlinesPreserved(c memberChain) bool {
	if !p.set.PreserveBreakingMemberAccessChainFirstMethodOnSameLine {
		return false
	}
	if len(c.links) > 1 && p.isGapBroken(c, 0) || p.breaksAfterFirst(c) || p.exceedsLine(c) {
		return true
	}
	return !p.isGapBroken(c, 0) && !p.exceedsWidth(c)
}
