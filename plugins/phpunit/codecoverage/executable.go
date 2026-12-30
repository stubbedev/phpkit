package codecoverage

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const (
	textReturn = string(rune(token.CharCarriageReturn))
	blankLine  = " \t\n\r\v\f"
	trimmed    = " \t\n\r\x00\x0B"
	tableSize  = 2
)

// executables goes through the tree in the order of php-parser, as every node may change what
// was said of its lines before.
type executables struct {
	*file
	visitChild func(ast.Node)
	groups     uint32
	comment    int
	reached    int
	// item is the value of an array item, whose operators decide nothing for Release14.
	item     ast.NodeID
	spreads  int
	hooks    int
	unplaced bool
	opens    []place
	closes   []place
}

type place struct{ line, offset uint32 }

func (x *executables) find() {
	x.visitChild = x.child
	x.nextComment()
	if shebang := x.tree.Shebang; shebang.End > shebang.Start {
		x.open(shebang)
		x.cover(shebang)
	}
	x.statements(x.tree.Program().Stmts(), 0, true)
	x.dropEmptyLines()
	if x.release != Release12 {
		x.dropMatchEnds()
	}
	for i := range x.lines {
		if x.lines[i].marks&isUnset != 0 {
			x.lines[i].group = 0
		}
	}
}

func (x *executables) nextComment() {
	for x.comment < len(x.tokens) && !x.comments(x.comment) {
		x.comment++
	}
}

// open is for each node of php-parser, which takes the comments before it.
func (x *executables) open(span ast.Span) {
	if !x.unplaced {
		start, end := &x.lines[x.startLine(span)], &x.lines[x.endLine(span)]
		if start.marks&hasStart == 0 || span.Start > start.rightmost {
			start.rightmost, start.marks = span.Start, start.marks|hasStart
		}
		if end.marks&hasEnd == 0 || span.End < end.leftmost {
			end.leftmost, end.marks = span.End, end.marks|hasEnd
		}
	}
	x.takeComments(x.tokenAt(span.Start))
}

func (x *executables) takeComments(first int) {
	previous := x.reached
	x.reached = first
	if x.comment == len(x.tokens) || x.comment <= previous || x.comment >= first {
		return
	}
	from := first
	for from > previous && (x.comments(from-1) || x.tokens[from-1].Kind == token.Whitespace) {
		from--
	}
	for ; from < first; from++ {
		if x.comments(from) {
			x.noteComment(x.spanOf(from))
		}
	}
	for x.comment < first {
		x.comment++
		x.nextComment()
	}
}

func (x *executables) noteComment(span ast.Span) {
	number := x.startLine(span)
	x.mark(number, number+uint32(strings.Count(span.Text(x.src), token.TextNewline)), isComment)
	if x.lines[number].group == 0 {
		return
	}
	for start := span.Start; ; number++ {
		end := strings.IndexByte(x.src[start:span.End], token.CharNewline)
		if end < 0 {
			x.lines[number].comment, x.lines[number].marks = ast.Span{Start: start, End: span.End}, x.lines[number].marks|hasComment
			return
		}
		x.lines[number].comment, x.lines[number].marks = ast.Span{Start: start, End: start + uint32(end)}, x.lines[number].marks|hasComment
		start += uint32(end) + 1
	}
}

func (x *executables) group() uint32 {
	x.groups++
	return x.groups
}

// run says that lines run together.
func (x *executables) run(from, to uint32) { x.runAs(from, to, x.group()) }

func (x *executables) runAs(from, to, group uint32) {
	for number := from; number <= to; number++ {
		x.lines[number].group = group
		if x.hooks == 0 {
			x.lines[number].marks |= isOperator
		}
	}
}

// cover says that the lines of a node run together, unless it starts on a line of another one.
func (x *executables) cover(span ast.Span) {
	from := x.startLine(span)
	if x.lines[from].group != 0 {
		return
	}
	group := x.group()
	for number := from; number <= x.endLine(span); number++ {
		x.lines[number].group = group
	}
}

func (x *executables) statements(list ast.Nodes[ast.Stmt], from int, block bool) {
	x.each(list, from, block, func(st ast.Stmt) {
		if body, is := ast.As[ast.Block](st); is {
			x.open(body.Span())
			x.cover(body.Span())
			x.body(body)
			return
		}
		x.visit(st.Node())
	}, func(at ast.Span) {
		placed := x.unplaced
		x.unplaced = true
		if at.Start == at.End {
			x.takeComments(x.tokenAt(at.Start))
		} else {
			x.open(at)
		}
		x.unplaced = placed
	})
}

func (x *executables) body(block ast.Block) {
	x.statements(block.Stmts(), x.tokenAt(block.Span().Start)+1, true)
}

func (x *executables) child(n ast.Node) {
	switch n.Kind() {
	case ast.KindBlock:
		x.body(ast.Narrow[ast.Block](n))
	case ast.KindModifier:
	default:
		x.visit(n)
	}
}

func (x *executables) children(n ast.Node) { ast.Children(n, x.visitChild) }

func (x *executables) visit(n ast.Node) {
	span := n.Span()
	switch n.Kind() {
	case ast.KindArgList:
		x.arguments(ast.Narrow[ast.ArgList](n))
		return
	case ast.KindArrayItem:
		x.arrayItem(ast.Narrow[ast.ArrayItem](n))
		return
	case ast.KindNop:
		if at := x.tokenAt(span.Start); at < len(x.tokens) {
			if _, commented := x.commentBefore(at); commented {
				x.takeComments(at)
			}
		}
		return
	}
	item := x.item == n.ID() && x.release != Release12
	x.item = 0
	x.open(span)
	switch n.Kind() {
	case ast.KindLiteral:
		if isText(n) {
			x.dropInside(span)
		}
	case ast.KindStringPart:
		x.dropInside(span)
	case ast.KindInterpolatedString:
		x.interpolated(ast.Narrow[ast.InterpolatedString](n))
	case ast.KindAttribute:
		x.mark(x.startLine(span), x.endLine(span), isUnset)
		x.children(n)
	case ast.KindInterfaceDecl:
		x.mark(x.startLine(span), x.endLine(span), isUnset)
		x.children(n)
		x.closeMembers(span)
	case ast.KindNamespace:
		x.namespace(ast.Narrow[ast.Namespace](n))
	case ast.KindDeclare, ast.KindDeclareDirective, ast.KindLabel, ast.KindVariable, ast.KindVariableVariable, ast.KindConstFetch, ast.KindMagicConst,
		ast.KindThrow, ast.KindParam, ast.KindName, ast.KindIdentifier, ast.KindIdentifierExpr, ast.KindUse, ast.KindUseItem, ast.KindEnumCase,
		ast.KindConstItem, ast.KindNamedType, ast.KindNullableType, ast.KindUnionType, ast.KindIntersectionType:
		x.children(n)
	case ast.KindSwitch:
		x.switches(ast.Narrow[ast.Switch](n))
	case ast.KindTry:
		x.try(ast.Narrow[ast.Try](n))
	case ast.KindMatch:
		x.match(ast.Narrow[ast.Match](n))
	case ast.KindEnumDecl, ast.KindTraitDecl, ast.KindClassDecl:
		x.dropMembers(n)
		x.children(n)
		x.closeMembers(span)
	case ast.KindFunctionDecl:
		x.function(n, ast.Narrow[ast.FunctionDecl](n).Params(), ast.Narrow[ast.FunctionDecl](n).Body())
	case ast.KindMethod:
		x.method(ast.Narrow[ast.Method](n))
	case ast.KindClosure:
		x.function(n, ast.Nodes[ast.Param]{}, ast.Narrow[ast.Closure](n).Body())
	case ast.KindPropertyHook:
		x.hook(ast.Narrow[ast.PropertyHook](n))
	case ast.KindTernary:
		x.ternary(ast.Narrow[ast.Ternary](n), item)
	case ast.KindIf:
		x.conditional(ast.Narrow[ast.If](n))
	case ast.KindExprStmt:
		x.expression(ast.Narrow[ast.ExprStmt](n))
	default:
		x.runs(n, item)
	}
}

func (x *executables) runs(n ast.Node, item bool) {
	span := n.Span()
	switch n.Kind() {
	case ast.KindElseIf:
		start := x.startLine(ast.Narrow[ast.ElseIf](n).Cond().Span())
		x.run(start, start)
	case ast.KindFor:
		x.counts(ast.Narrow[ast.For](n))
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](n)
		x.run(x.startLine(loop.Subject().Span()), x.endLine(loop.Value().Span()))
	case ast.KindWhile:
		x.runSpan(ast.Narrow[ast.While](n).Cond().Span())
	case ast.KindDoWhile:
		x.runSpan(ast.Narrow[ast.DoWhile](n).Cond().Span())
	case ast.KindCatch:
		types := ast.Narrow[ast.Catch](n).Types()
		x.run(x.startLine(types.At(0).Span()), x.endLine(types.At(types.Len()-1).Span()))
	case ast.KindArrowFunction:
		body := ast.Narrow[ast.ArrowFunction](n).Body().Span()
		if from := max(x.startLine(span)+1, x.startLine(body)); x.endLine(body) >= from {
			x.run(from, x.endLine(body))
		}
	case ast.KindBinary:
		x.binary(ast.Narrow[ast.Binary](n), item)
		return
	case ast.KindNew:
		x.calls(span)
		x.instantiates(ast.Narrow[ast.New](n))
		return
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		x.calls(span)
	case ast.KindClone:
		if ast.Narrow[ast.Clone](n).Args().IsNil() {
			x.cover(span)
		} else {
			x.calls(span)
		}
	case ast.KindExit:
		x.cover(span)
		if args := ast.Narrow[ast.Exit](n).Args(); !args.IsNil() && args.Args().Len() > 0 {
			x.visit(args.Args().At(0).Value().Node())
		}
		return
	default:
		x.cover(span)
	}
	x.children(n)
}

func (x *executables) runSpan(span ast.Span) { x.run(x.startLine(span), x.endLine(span)) }

func (x *executables) calls(span ast.Span) {
	group := x.lines[x.startLine(span)].group
	if group == 0 {
		group = x.group()
	}
	x.runAs(x.startLine(span), x.endLine(span), group)
}

func isText(n ast.Node) bool {
	literal, is := ast.As[ast.Literal](n)
	if !is {
		return n.Kind() == ast.KindInterpolatedString && !holdsCode(ast.Narrow[ast.InterpolatedString](n))
	}
	return !isNumber(literal)
}

func isNumber(literal ast.Literal) bool {
	switch literal.Token() {
	case token.IntegerLiteral, token.NumString, token.FloatLiteral:
		return true
	}
	return false
}

func holdsCode(text ast.InterpolatedString) bool {
	if text.Token() != token.StartHeredoc {
		return true
	}
	for _, part := range text.Parts().All() {
		if part.Kind() != ast.KindStringPart {
			return true
		}
	}
	return false
}

func (x *executables) dropInside(span ast.Span) {
	for number := x.startLine(span) + 1; number < x.endLine(span); number++ {
		x.lines[number].group = 0
	}
}

func (x *executables) interpolated(text ast.InterpolatedString) {
	switch {
	case !holdsCode(text):
		x.dropInside(text.Span())
		return
	case text.Token() == token.Backtick:
		x.cover(text.Span())
	}
	x.children(text.Node())
}

func (x *executables) arguments(list ast.ArgList) {
	x.children(list.Node())
	if list.RestPlaceholder() {
		dots := x.spanOf(x.before(x.tokenAt(list.Span().End - 1)))
		x.open(dots)
		x.cover(dots)
	}
}

func (x *executables) arrayItem(item ast.ArrayItem) {
	if item.Value().IsNil() {
		return
	}
	if item.Unpack() {
		x.spreads++
		defer func() { x.spreads-- }()
	}
	x.open(item.Span())
	x.cover(item.Span())
	if key := item.Key(); !key.IsNil() {
		x.visit(key.Node())
	}
	x.visitItem(item.Value())
}

func (x *executables) visitItem(value ast.Expr) {
	x.item = value.ID()
	x.visit(value.Node())
}

func (x *executables) namespace(namespace ast.Namespace) {
	from := x.tokenAt(namespace.Span().Start)
	if name := namespace.Name(); !name.IsNil() {
		x.visit(name.Node())
		from = x.tokenAt(name.Span().End - 1)
	}
	if namespace.Braced() {
		x.statements(namespace.Stmts(), x.after(from)+1, true)
	}
}

func (x *executables) expression(st ast.ExprStmt) {
	value := st.Expr()
	switch {
	case value.Kind() == ast.KindThrow:
		end := x.endLine(ast.Narrow[ast.Throw](value).Operand().Span())
		x.run(end, end)
	case x.release == Release12 || !x.doesNothing(value):
		x.cover(st.Span())
	}
	x.children(st.Node())
}

func (x *executables) doesNothing(value ast.Expr) bool {
	if constant, is := ast.As[ast.ConstFetch](value); is {
		return token.IsSpecialConstant(lexer.TrimLeadingSeparator(constant.Span().Text(x.src)))
	}
	return value.Kind() == ast.KindLiteral || isText(value.Node())
}

func (x *executables) conditional(st ast.If) {
	start := x.startLine(st.Cond().Span())
	x.run(start, start)
	x.visit(st.Cond().Node())
	x.child(st.Then().Node())
	for _, other := range st.ElseIfs().All() {
		x.visit(other.Node())
	}
	if otherwise := st.Else(); !otherwise.IsNil() {
		x.open(x.withKeyword(otherwise.Span()))
		x.child(otherwise.Node())
	}
}

// withKeyword is the span of a block with the `else` or `finally` before it.
func (x *executables) withKeyword(block ast.Span) ast.Span {
	return ast.Span{Start: x.tokens[x.before(x.tokenAt(block.Start))].Start, End: block.End}
}

func (x *executables) try(st ast.Try) {
	x.body(st.Body())
	for _, caught := range st.Catches().All() {
		x.visit(caught.Node())
	}
	if finally := st.Finally(); !finally.IsNil() {
		x.open(x.withKeyword(finally.Span()))
		x.body(finally)
	}
}

func (x *executables) switches(st ast.Switch) {
	x.visit(st.Subject().Node())
	for _, one := range st.Cases().All() {
		x.open(one.Span())
		head := x.tokenAt(one.Span().Start)
		if condition := one.Cond(); !condition.IsNil() {
			x.lines[x.startLine(condition.Span())].group = x.group()
			x.visit(condition.Node())
			head = x.tokenAt(condition.Span().End - 1)
		}
		x.statements(one.Stmts(), x.after(head)+1, false)
	}
}

func (x *executables) counts(loop ast.For) {
	var first, last ast.Expr
	for _, part := range [...]ast.Nodes[ast.Expr]{loop.Init(), loop.Cond(), loop.Loop()} {
		if part.Len() == 0 {
			continue
		}
		if first.IsNil() {
			first = part.At(0)
		}
		last = part.At(part.Len() - 1)
	}
	if !first.IsNil() {
		x.run(x.startLine(first.Span()), x.endLine(last.Span()))
	}
}

func (x *executables) ternary(n ast.Ternary, item bool) {
	then, otherwise := n.Then(), n.Else()
	inItem := item && x.spreads == 0
	if start := x.startLine(n.Span()); !inItem && (x.spreads == 0 || x.release == Release12) {
		for _, side := range [...]ast.Expr{then, otherwise} {
			if !side.IsNil() && start != x.endLine(side.Span()) {
				x.runSpan(side.Span())
			}
		}
	}
	x.visit(n.Cond().Node())
	for _, side := range [...]ast.Expr{then, otherwise} {
		switch {
		case side.IsNil():
		case inItem:
			x.visitItem(side)
		default:
			x.visit(side.Node())
		}
	}
}

func (x *executables) binary(n ast.Binary, item bool) {
	span := n.Span()
	if n.Op() != token.Coalesce {
		x.cover(span)
		x.children(n.Node())
		return
	}
	end := x.endLine(span)
	broken := x.startLine(span) != end
	if broken && !item {
		x.run(end, end)
	}
	x.visit(n.Left().Node())
	if broken && item {
		x.visitItem(n.Right())
		return
	}
	x.visit(n.Right().Node())
}

func (x *executables) instantiates(n ast.New) {
	class := n.Anonymous()
	if class.IsNil() {
		x.children(n.Node())
		return
	}
	x.open(class.Span())
	x.dropMembers(class.Node())
	args := class.Args()
	ast.Children(class.Node(), func(child ast.Node) {
		if child.ID() != args.ID() {
			x.child(child)
		}
	})
	x.closeMembers(class.Span())
	if !args.IsNil() {
		x.arguments(args)
	}
}

// closeMembers takes the comments between the last member of a class and its closing brace.
func (x *executables) closeMembers(class ast.Span) {
	if comment, commented := x.commentBefore(x.tokenAt(class.End - 1)); commented {
		x.takeComments(comment + 1)
	}
}

// dropMembers says that the declarations of a class run nothing, except for its methods and the
// hooks of its properties, of which each says so for itself.
func (x *executables) dropMembers(class ast.Node) {
	ast.Children(class, func(child ast.Node) {
		if member, is := memberSpan(child); is {
			x.dropDeclared(child, member)
		}
	})
}

func memberSpan(n ast.Node) (ast.Span, bool) {
	switch n.Kind() {
	case ast.KindMethod, ast.KindProperty, ast.KindClassConst, ast.KindEnumCase, ast.KindTraitUse:
		return n.Span(), true
	}
	return ast.Span{}, false
}

func (x *executables) dropDeclared(member ast.Node, span ast.Span) {
	var hooks ast.Nodes[ast.PropertyHook]
	if property, is := ast.As[ast.Property](member); is && x.release != Release12 {
		hooks = property.Hooks()
	}
	for number := x.startLine(span); number <= x.endLine(span); number++ {
		if x.inHook(hooks, number) {
			continue
		}
		x.drop(number)
		if member.Kind() != ast.KindMethod {
			x.lines[number].marks |= isUnset
		}
	}
}

func (x *executables) inHook(hooks ast.Nodes[ast.PropertyHook], number uint32) bool {
	for _, hook := range hooks.All() {
		body, is := ast.As[ast.Block](hook.Body())
		if !is {
			continue
		}
		for _, st := range body.Stmts().All() {
			if st.Kind() != ast.KindNop && x.startLine(st.Span()) <= number && number <= x.endLine(st.Span()) {
				return true
			}
		}
	}
	return false
}

func (x *executables) drop(number uint32) {
	x.lines[number].group = 0
	x.lines[number].marks &^= isOperator
}

func (x *executables) method(method ast.Method) {
	for _, modifier := range method.Modifiers().All() {
		if modifier.Token() != token.Abstract {
			continue
		}
		if x.release != Release12 {
			x.mark(x.startLine(method.Span()), x.endLine(method.Span()), isUnset)
		}
		x.children(method.Node())
		return
	}
	x.function(method.Node(), method.Params(), method.Body())
}

func (x *executables) function(n ast.Node, params ast.Nodes[ast.Param], body ast.Block) {
	x.dropParams(params, x.endLine(n.Span()))
	empty := true
	if !body.IsNil() {
		statements := 0
		x.each(body.Stmts(), x.tokenAt(body.Span().Start)+1, true, func(st ast.Stmt) {
			empty = false
			for number := x.startLine(st.Span()); number <= x.endLine(st.Span()); number++ {
				x.drop(number)
			}
		}, func(ast.Span) { statements++ })
		empty = empty && statements < 2
	}
	from, to := x.startLine(n.Span()), x.endLine(n.Span())
	if empty && (from != to || x.lines[from].group == 0) {
		x.run(to, to)
	}
	x.children(n)
}

func (x *executables) dropParams(params ast.Nodes[ast.Param], last uint32) {
	for _, param := range params.All() {
		for number := x.startLine(param.Span()); number <= x.endLine(param.Span()); number++ {
			if number != last {
				x.lines[number].marks |= isUnset
			}
		}
	}
}

func (x *executables) hook(hook ast.PropertyHook) {
	if x.release == Release12 {
		x.cover(hook.Span())
		x.children(hook.Node())
		return
	}
	x.dropParams(hook.Params(), x.endLine(hook.Span()))
	if body, is := ast.As[ast.Block](hook.Body()); is {
		x.each(body.Stmts(), x.tokenAt(body.Span().Start)+1, true, func(st ast.Stmt) {
			for number := x.startLine(st.Span()); number <= x.endLine(st.Span()); number++ {
				x.lines[number].group = 0
			}
		}, func(at ast.Span) {
			for number := x.startLine(at); number <= x.endLine(at); number++ {
				x.lines[number].group = 0
			}
		})
	}
	x.hooks++
	x.children(hook.Node())
	x.hooks--
}

func (x *executables) match(n ast.Match) {
	arms := n.Arms()
	for _, arm := range arms.All() {
		x.runSpan(arm.Body().Span())
	}
	table := x.release != Release12 && usesTable(arms)
	if x.release != Release12 && arms.Len() > 0 {
		x.matchEnds(n, table)
	}
	x.visit(n.Subject().Node())
	for _, arm := range arms.All() {
		x.open(arm.Span())
		x.cover(arm.Span())
		for _, condition := range arm.Conds().All() {
			x.unplaced = table
			x.visit(condition.Node())
			x.unplaced = false
		}
		x.visit(arm.Body().Node())
	}
}

func (x *executables) matchEnds(n ast.Match, table bool) {
	arms, span := n.Arms(), n.Span()
	from, first := x.startLine(span), x.startLine(arms.At(0).Span())
	to, last := x.endLine(span), x.endLine(arms.At(arms.Len()-1).Span())
	if from < first && !table && mayRunNothing(n.Subject(), x.src) {
		x.opens = append(x.opens, place{line: from, offset: span.Start})
		x.mark(from+1, first-1, isUnset)
	}
	if to > last {
		x.closes = append(x.closes, place{line: to, offset: span.End})
		x.mark(last+1, to-1, isUnset)
	}
}

func usesTable(arms ast.Nodes[ast.MatchArm]) bool {
	conditions := 0
	for _, arm := range arms.All() {
		for _, condition := range arm.Conds().All() {
			if !isTableKey(condition) {
				return false
			}
			conditions++
		}
	}
	return conditions >= tableSize
}

func isTableKey(condition ast.Expr) bool {
	if sign, is := ast.As[ast.Unary](condition); is && (sign.Op() == token.Minus || sign.Op() == token.Plus) {
		number, is := ast.As[ast.Literal](sign.Operand())
		return is && isInt(number)
	}
	if literal, is := ast.As[ast.Literal](condition); is {
		return literal.Token() != token.FloatLiteral
	}
	return isText(condition.Node())
}

func isInt(literal ast.Literal) bool {
	return literal.Token() == token.IntegerLiteral || literal.Token() == token.NumString
}

// mayRunNothing is for what PHP reads without an opcode of its own.
func mayRunNothing(subject ast.Expr, src string) bool {
	switch subject.Kind() {
	case ast.KindVariable:
		return ast.VariableName(src, ast.Narrow[ast.Variable](subject)) != token.TextThis
	case ast.KindConstFetch, ast.KindClassConstFetch, ast.KindLiteral:
		return true
	}
	return isText(subject.Node())
}

func (x *executables) dropEmptyLines() {
	around := trimmed
	if x.release == Release12 {
		around = blankLine
	}
	number := 0
	for text := range strings.SplitSeq(x.src, token.TextNewline) {
		number++
		if number == len(x.lines) {
			return
		}
		at := &x.lines[number]
		commented := at.marks&hasComment != 0 && strings.Trim(text, around) == strings.Trim(at.comment.Text(x.src), around)
		if commented || strings.Trim(text, blankLine) == token.TextNone {
			at.group = 0
		}
	}
}

// dropMatchEnds leaves out the first and last line of a match where nothing else is on them.
func (x *executables) dropMatchEnds() {
	for _, at := range x.opens {
		if on := &x.lines[at.line]; on.marks&hasEnd == 0 || on.leftmost > at.offset {
			on.marks |= isUnset
		}
	}
	for _, at := range x.closes {
		if on := &x.lines[at.line]; on.marks&hasStart == 0 || on.rightmost < at.offset {
			on.marks |= isUnset
		}
	}
}
