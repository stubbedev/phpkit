package branches

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Find lists the units, branches and outcomes of a file. Constant expressions have none, as they
// are not code of their own.
func Find(tree *ast.File, src string) Table {
	f := &finder{version: tree.Version, src: src}
	f.enter = f.node
	program := tree.Program().Node()
	f.found.Units = append(f.found.Units, Unit{Span: ast.Span{End: uint32(len(src))}, Node: program.ID(), Kind: UnitFile})
	ast.Children(program, f.enter)
	return f.found
}

type finder struct {
	version  token.Version
	src      string
	enter    func(ast.Node)
	found    Table
	bodies   []uint32
	tokens   []lexer.Token
	unit     uint32
	class    ast.NodeID
	constant bool
}

func (f *finder) node(n ast.Node) {
	switch n.Kind() {
	case ast.KindClassDecl:
		f.classDecl(ast.Narrow[ast.ClassDecl](n))
		return
	case ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		f.members(n)
		return
	case ast.KindFunctionDecl:
		f.within(UnitFunction, n, ast.Narrow[ast.FunctionDecl](n).Body().Node())
		return
	case ast.KindMethod:
		f.within(UnitMethod, n, ast.Narrow[ast.Method](n).Body().Node())
		return
	case ast.KindPropertyHook:
		f.within(UnitHook, n, ast.Narrow[ast.PropertyHook](n).Body())
		return
	case ast.KindClosure:
		f.within(UnitClosure, n, ast.Narrow[ast.Closure](n).Body().Node())
		return
	case ast.KindArrowFunction:
		f.within(UnitArrowFunction, n, ast.Narrow[ast.ArrowFunction](n).Body().Node())
		return
	case ast.KindAttributeGroup, ast.KindClassConst, ast.KindEnumCase, ast.KindConst, ast.KindPropertyItem:
		f.constants(n, f.enter)
		return
	case ast.KindParam:
		f.param(ast.Narrow[ast.Param](n))
		return
	}
	if !f.constant {
		f.branch(n)
	}
	ast.Children(n, f.enter)
}

func (f *finder) constants(n ast.Node, visit func(ast.Node)) {
	outer := f.constant
	f.constant = true
	ast.Children(n, visit)
	f.constant = outer
}

func (f *finder) param(param ast.Param) {
	outer, value := f.constant, param.Default().ID()
	ast.Children(param.Node(), func(child ast.Node) {
		f.constant = outer || child.ID() == value
		f.node(child)
	})
	f.constant = outer
}

func (f *finder) members(class ast.Node) {
	outer := f.class
	f.class = class.ID()
	ast.Children(class, f.enter)
	f.class = outer
}

func (f *finder) classDecl(class ast.ClassDecl) {
	args := class.Args()
	if args.IsNil() {
		f.members(class.Node())
		return
	}
	f.node(args.Node())
	outer := f.class
	f.class = class.Node().ID()
	ast.Children(class.Node(), func(child ast.Node) {
		if child.ID() != args.ID() {
			f.node(child)
		}
	})
	f.class = outer
}

func (f *finder) within(kind UnitKind, n, body ast.Node) {
	unit, class, constant := f.unit, f.class, f.constant
	if !body.IsNil() {
		f.unit = uint32(len(f.found.Units))
		f.constant = false
		of := Unit{Span: n.Span(), Node: n.ID(), Parent: unit, Kind: kind}
		if kind == UnitMethod || kind == UnitHook {
			of.Class = class
		}
		f.found.Units = append(f.found.Units, of)
	}
	ast.Children(n, f.enter)
	f.unit, f.constant = unit, constant
}

func (f *finder) add(kind Kind, node ast.NodeID, span ast.Span, outcomes ...OutcomeKind) {
	span = f.trimmed(span)
	f.found.Branches = append(f.found.Branches, Branch{Span: span, Node: node, Unit: f.unit, outcomes: uint32(len(f.found.Outcomes)), Kind: kind})
	for _, outcome := range outcomes {
		f.outcome(outcome, 0, span)
	}
}

func (f *finder) outcome(kind OutcomeKind, arm int, span ast.Span) {
	f.found.Outcomes = append(f.found.Outcomes, Outcome{Span: f.trimmed(span), Branch: uint32(len(f.found.Branches) - 1), Arm: uint32(arm), Kind: kind})
}

// trimmed leaves out the line break that is part of a closing tag.
func (f *finder) trimmed(span ast.Span) ast.Span {
	end := span.End
	for end > span.Start && token.IsLineBreak(f.src[end-1]) {
		end--
	}
	if end != span.End && strings.HasSuffix(f.src[span.Start:end], token.TextCloseTag) {
		span.End = end
	}
	return span
}

func (f *finder) branch(n ast.Node) {
	switch n.Kind() {
	case ast.KindIf:
		f.condition(KindIf, n, ast.Narrow[ast.If](n).Cond())
	case ast.KindElseIf:
		f.condition(KindElseIf, n, ast.Narrow[ast.ElseIf](n).Cond())
	case ast.KindTernary:
		if ast.Narrow[ast.Ternary](n).Then().IsNil() {
			f.add(KindShortTernary, n.ID(), n.Span(), TernaryValue, TernaryFallback)
			return
		}
		f.add(KindTernary, n.ID(), n.Span(), IfTrue, IfFalse)
	case ast.KindBinary:
		f.binary(ast.Narrow[ast.Binary](n))
	case ast.KindAssign:
		if ast.Narrow[ast.Assign](n).Op() == token.CoalesceEqual {
			f.add(KindCoalesceAssign, n.ID(), n.Span(), CoalesceValue, CoalesceFallback)
		}
	case ast.KindIsset:
		vars := ast.Narrow[ast.Isset](n).Vars()
		for i := range max(vars.Len()-1, 0) {
			f.add(KindIsset, vars.At(i).ID(), ast.Span{Start: vars.At(0).Span().Start, End: vars.At(i + 1).Span().End}, Evaluate, ShortCircuit)
		}
	case ast.KindPropertyFetch:
		if ast.Narrow[ast.PropertyFetch](n).Nullsafe() {
			f.add(KindNullsafeProperty, n.ID(), n.Span(), NullsafeValue, NullsafeNull)
		}
	case ast.KindMethodCall:
		if ast.Narrow[ast.MethodCall](n).Nullsafe() {
			f.add(KindNullsafeMethodCall, n.ID(), n.Span(), NullsafeValue, NullsafeNull)
		}
	case ast.KindForeach:
		f.add(KindForeach, n.ID(), n.Span(), LoopEnter, LoopSkip, LoopBack, LoopExit, LoopZero, LoopAgain)
	case ast.KindFor:
		conditions := ast.Narrow[ast.For](n).Cond()
		f.preTested(KindFor, n, conditions.Len() == 0 || f.holds(conditions.At(conditions.Len()-1)))
	case ast.KindWhile:
		f.preTested(KindWhile, n, f.holds(ast.Narrow[ast.While](n).Cond()))
	case ast.KindDoWhile:
		f.add(KindDoWhile, n.ID(), n.Span(), LoopBack, LoopExit, LoopAgain)
	case ast.KindMatch:
		f.match(ast.Narrow[ast.Match](n))
	case ast.KindSwitch:
		f.switches(ast.Narrow[ast.Switch](n))
	case ast.KindTry:
		f.finally(ast.Narrow[ast.Try](n))
	case ast.KindCatch:
		f.add(KindCatch, n.ID(), n.Span())
		for arm, class := range ast.Narrow[ast.Catch](n).Types().All() {
			f.outcome(Catch, arm, class.Span())
		}
	}
}

func (f *finder) condition(kind Kind, n ast.Node, condition ast.Expr) {
	f.add(kind, n.ID(), condition.OuterSpan(), IfTrue, IfFalse)
}

func (f *finder) binary(n ast.Binary) {
	var kind Kind
	switch n.Op() {
	case token.Coalesce:
		f.add(KindCoalesce, n.ID(), n.Span(), CoalesceValue, CoalesceFallback)
		return
	case token.BooleanAnd:
		kind = KindAnd
	case token.BooleanOr:
		kind = KindOr
	case token.And:
		kind = KindLogicalAnd
	case token.Or:
		kind = KindLogicalOr
	default:
		return
	}
	f.add(kind, n.ID(), n.Span(), Evaluate, ShortCircuit)
}

func (f *finder) preTested(kind Kind, n ast.Node, always bool) {
	if always {
		f.add(kind, n.ID(), n.Span(), LoopBack, LoopExit, LoopAgain)
		return
	}
	f.add(kind, n.ID(), n.Span(), LoopBack, LoopExit, LoopZero, LoopAgain)
}

// holds tells whether a condition is written as one that never fails.
func (f *finder) holds(condition ast.Expr) bool {
	switch condition.Kind() {
	case ast.KindConstFetch:
		return token.EqualFoldASCII(lexer.TrimLeadingSeparator(condition.Span().Text(f.src)), token.TextTrue)
	case ast.KindLiteral:
		evaluator := consteval.New(f.src, nil, consteval.Options{})
		is, known := evaluator.Eval(condition).BoolCast()
		return known && is
	}
	return false
}

func (f *finder) match(n ast.Match) {
	f.add(KindMatch, n.ID(), n.Span())
	fallback := false
	for i, arm := range n.Arms().All() {
		f.outcome(MatchArm, i, arm.Span())
		fallback = fallback || arm.Conds().Len() == 0
	}
	if !fallback {
		f.outcome(MatchNoArm, 0, n.Span())
	}
}

func (f *finder) switches(n ast.Switch) {
	f.add(KindSwitch, n.ID(), n.Span())
	cases := n.Cases()
	f.bodies = AppendBodies(f.bodies[:0], cases)
	arm, last, otherwise := 0, 0, n.Span()
	for i, one := range cases.All() {
		if one.Cond().IsNil() {
			otherwise = one.Span()
			continue
		}
		if i < last {
			continue
		}
		body := f.bodies[i]
		first := slices.Index(f.bodies, body)
		last = len(f.bodies) - 1
		for f.bodies[last] != body {
			last--
		}
		last++
		f.outcome(SwitchCase, arm, ast.Span{Start: cases.At(first).Span().Start, End: cases.At(last - 1).Span().End})
		arm++
	}
	f.outcome(SwitchDefault, 0, otherwise)
}

// AppendBodies gives for each case of a switch the case whose statements run for it, which is
// their number when there are none.
func AppendBodies(dst []uint32, cases ast.Nodes[ast.Case]) []uint32 {
	from := len(dst)
	dst = slices.Grow(dst, cases.Len())[:from+cases.Len()]
	body := uint32(cases.Len())
	for i := cases.Len() - 1; i >= 0; i-- {
		for _, st := range cases.At(i).Stmts().All() {
			if Runs(st) {
				body = uint32(i)
				break
			}
		}
		dst[from+i] = body
	}
	return dst
}

// Runs tells whether PHP compiles a statement to anything.
func Runs(st ast.Stmt) bool {
	switch st.Kind() {
	case ast.KindNop, ast.KindLabel:
		return false
	case ast.KindBlock:
		for _, inner := range ast.Narrow[ast.Block](st).Stmts().All() {
			if Runs(inner) {
				return true
			}
		}
		return false
	}
	return true
}

func (f *finder) finally(n ast.Try) {
	block := n.Finally()
	if block.IsNil() {
		return
	}
	f.add(KindFinally, n.ID(), n.Span())
	before := n.Body().Span().End
	if catches := n.Catches(); catches.Len() > 0 {
		before = catches.At(catches.Len() - 1).Span().End
	}
	span := ast.Span{Start: before + f.leading(before, block.Span().Start), End: block.Span().End}
	f.outcome(Finally, 0, span)
	f.outcome(FinallyException, 0, span)
}

// leading gives how much white space and comments code starts with.
func (f *finder) leading(from, to uint32) uint32 {
	f.tokens = lexer.AppendLexCode(f.tokens[:0], f.src[from:to], f.version)
	for _, t := range f.tokens {
		if t.Kind != token.Whitespace && t.Kind != token.Comment && t.Kind != token.DocComment {
			return t.Start
		}
	}
	return 0
}
