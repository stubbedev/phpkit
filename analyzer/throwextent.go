package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// ThrowsExtent tells how much of what may leave a body Result.Throws knows.
type ThrowsExtent uint8

const (
	// ThrowsOpen is for code that runs something of which nothing says what it throws.
	ThrowsOpen ThrowsExtent = iota
	// ThrowsStated is for code where all that runs says what it throws: by throwing it, by a
	// @throws tag, or as a builtin. An Error may be missing that PHP raises itself, such as a
	// TypeError for a value that a tag promised to be another, and what the destructor throws
	// of an object that is let go and not known, for which Uses has a UseRelease.
	ThrowsStated
	// ThrowsAll is for code that PHP's own types show to throw nothing else, whatever tags say.
	// An error handler or a signal handler that throws is not counted.
	ThrowsAll
)

const (
	textThrowsOpen   = "open"
	textThrowsStated = "stated"
	textThrowsAll    = "all"
)

func (x ThrowsExtent) String() string {
	return [...]string{ThrowsOpen: textThrowsOpen, ThrowsStated: textThrowsStated, ThrowsAll: textThrowsAll}[x]
}

// Throws gives the classes of what may leave a function, method, closure or hook, by the ID
// of its body: what it throws, what its calls declare and the errors that PHP is known to
// raise in it, less what it catches. A TypeError for its own arguments belongs to its caller.
func (r Result) Throws(body ast.NodeID) (classes []string, extent ThrowsExtent) {
	if r.inspection == nil {
		return nil, ThrowsOpen
	}
	found, _ := r.inspection.called(body)
	extent = ThrowsAll
	known := false
	for _, c := range r.inspection.callees[found.first:found.last] {
		switch c.kind {
		case bodyThrowsOpen:
			extent = ThrowsOpen
		case bodyThrowsStated:
			extent, known = min(extent, ThrowsStated), true
		case bodyThrowsAll:
			known = true
		case bodyThrows:
			classes = append(classes, r.inspection.arena.TextAt(c.class))
		}
	}
	if !known {
		extent = ThrowsOpen
	}
	return classes, extent
}

// followsThrows tells whether to keep what each part of the code may throw.
func (a *Analyzer) followsThrows() bool {
	return a.rec != nil || a.enabled.intersects(throwPointCodes)
}

// noteLeaving notes what may be thrown here besides the points that reports follow.
func (a *Analyzer) noteLeaving(thrown types.Type) {
	if a.rec == nil || a.quiet > 0 || a.flow.unreached {
		return
	}
	for atom := range thrown.Atoms() {
		if atom.Kind() != types.KindNever && atom.Kind() != types.KindVoid && !isWarning(atom) && !a.catchesAround(atom) {
			a.rec.leaving = append(a.rec.leaving, atom)
		}
	}
}

func (a *Analyzer) noteAnythingLeaving() {
	if a.rec != nil {
		a.noteLeaving(a.arena.Named(token.TextThrowable, types.Exact))
	}
}

// noteLeavingFrom notes what code may throw that PHP calls itself.
func (a *Analyzer) noteLeavingFrom(c codex.Code) {
	switch {
	case a.rec == nil || a.cb.Builtin(c.File()):
	case !tagged(c):
		a.noteAnythingLeaving()
	default:
		for t := range c.Throws() {
			a.noteLeaving(a.expand(a.arena.Import(t)))
		}
	}
}

// dropsThrows forgets what a branch throws that only tags show never to run, but for Throws.
func (a *Analyzer) dropsThrows(f throwFrame, natively bool) {
	if a.rec != nil && !natively {
		for _, p := range a.flow.points[f.from:] {
			a.noteLeaving(p.typ)
		}
		if a.flow.anything {
			a.noteAnythingLeaving()
		}
		f.leaving = len(a.rec.leaving)
	}
	a.closeThrows(f)
}

// bodyEnd is how a body ends: whether control falls off its end, and whether it lets go of
// objects whose destructors are not known.
type bodyEnd struct{ falls, released bool }

// notesThrown notes what leaves a body that ends here.
func (a *Analyzer) notesThrown(body ast.Node, f throwFrame, end bodyEnd) {
	if a.rec == nil {
		return
	}
	defer a.leavesUse(a.entersUse(body.ID()))
	for _, p := range a.flow.points[f.from:] {
		a.noteEscaping(p.typ)
	}
	for _, t := range a.rec.leaving[f.leaving:] {
		a.noteEscaping(t)
	}
	switch q := (quietCode{a: a, end: end, from: f}); {
	case a.flow.anything:
		a.noteUnknown(bodyThrowsOpen)
	case q.raisesNothingElse(body):
		a.noteUnknown(bodyThrowsAll)
	default:
		a.noteUnknown(bodyThrowsStated)
	}
}

func (a *Analyzer) noteEscaping(thrown types.Type) {
	for atom := range thrown.Atoms() {
		switch {
		case atom.Kind() == types.KindNever:
		case atom.Kind() != types.KindNamed || token.EqualFoldASCII(atom.Class(), token.TextThrowable):
			a.noteUnknown(bodyThrowsOpen)
		default:
			a.noteUse(bodyThrows, atom.Class(), token.TextNone)
		}
	}
}

// quietCode proves from native types alone that code raises no error that is not noted.
type quietCode struct {
	a    *Analyzer
	end  bodyEnd
	from throwFrame
	// overflows tells that an integer may have become a float, which some types refuse.
	overflows bool
	// refuses tells that a type is there to refuse a float.
	refuses bool
}

func (q *quietCode) raisesNothingElse(body ast.Node) bool {
	fn := q.a.fn.member
	if fn == (codex.Member{}) || q.a.inClosure() || q.end.released || q.end.falls && !q.returnsNothing() {
		return false
	}
	for p := range fn.Params() {
		if p.Flags()&symbols.ByRef != 0 {
			return false
		}
	}
	return q.quiet(body) && (!q.overflows || !q.refuses)
}

// lists tells whether an error is among what is known to leave.
func (q *quietCode) lists(class string) bool {
	is := func(t types.Type) bool { return t.Kind() == types.KindNamed && t.Class() == class }
	return slices.ContainsFunc(q.a.rec.leaving[q.from.leaving:], is) ||
		slices.ContainsFunc(q.a.flow.points[q.from.from:], func(p throwPoint) bool { return is(p.typ) })
}

func (q *quietCode) returnsNothing() bool {
	native := q.a.fn.member.Native()
	return native.IsNil() || native.Kind() == types.KindVoid
}

func (q *quietCode) native(e ast.Expr) types.Type {
	n := q.a.rec.nodes[e.ID()].native
	if n == 0 {
		return types.Type{}
	}
	return q.a.rec.arena.Type(n)
}

func (q *quietCode) holds(e ast.Expr, is func(types.Type) bool) bool {
	t := q.native(e)
	return !t.IsNil() && !slices.ContainsFunc(slices.Collect(t.Atoms()), func(atom types.Type) bool { return !is(atom) })
}

func isPlainValue(atom types.Type) bool { return isScalar(atom) || isNull(atom) }

func (q *quietCode) parts(n ast.Node) bool {
	quiet := true
	ast.Children(n, func(c ast.Node) { quiet = quiet && q.quiet(c) })
	return quiet
}

func (q *quietCode) quiet(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindLiteral, ast.KindMagicConst, ast.KindVariable, ast.KindNop, ast.KindInlineHTML, ast.KindBreak, ast.KindContinue,
		ast.KindClosure, ast.KindArrowFunction, ast.KindStringPart:
		return true
	case ast.KindConstFetch:
		return q.holds(ast.Narrow[ast.Expr](n), isBooleanOrNull)
	case ast.KindBlock, ast.KindExprStmt, ast.KindIf, ast.KindElseIf, ast.KindWhile, ast.KindDoWhile, ast.KindFor, ast.KindTernary, ast.KindIsset, ast.KindEmpty:
		return q.parts(n)
	case ast.KindEcho, ast.KindPrint, ast.KindInterpolatedString, ast.KindCast:
		return q.each(n, isPlainValue)
	case ast.KindReturn:
		return q.returns(ast.Narrow[ast.Return](n))
	case ast.KindThrow:
		return q.makes(ast.Narrow[ast.Throw](n).Operand())
	case ast.KindBinary:
		return q.binary(ast.Narrow[ast.Binary](n))
	case ast.KindUnary:
		u := ast.Narrow[ast.Unary](n)
		return (u.Op() == token.Bang || u.Op() == token.At || q.computes(u.Operand())) && q.parts(n)
	case ast.KindMatch:
		return (q.lists(token.TextUnhandledMatch) || hasDefault(ast.Narrow[ast.Match](n))) && q.parts(n)
	case ast.KindMatchArm:
		return q.parts(n)
	case ast.KindPostfix:
		return q.computes(ast.Narrow[ast.Postfix](n).Operand())
	case ast.KindAssign:
		return q.assigns(ast.Narrow[ast.Assign](n))
	}
	return false
}

func hasDefault(m ast.Match) bool {
	for _, arm := range m.Arms().All() {
		if arm.Conds().Len() == 0 {
			return true
		}
	}
	return false
}

func (q *quietCode) each(n ast.Node, is func(types.Type) bool) bool {
	quiet := true
	ast.Children(n, func(c ast.Node) {
		if e, ok := ast.As[ast.Expr](c); ok && c.Kind() != ast.KindStringPart {
			quiet = quiet && q.holds(e, is)
		}
		quiet = quiet && q.quiet(c)
	})
	return quiet
}

func (q *quietCode) returns(r ast.Return) bool {
	declared := q.a.fn.member.Native()
	switch {
	case r.Value().IsNil():
		return q.returnsNothing()
	case declared.IsNil() || declared.Kind() == types.KindMixed:
		return q.quiet(r.Value().Node())
	}
	accepted := q.a.arena.Import(declared)
	q.refuses = q.refuses || !q.a.check.Contains(accepted, q.a.arena.Float())
	given := q.native(r.Value())
	return !given.IsNil() && q.a.check.Contains(accepted, q.a.arena.Import(given)) && q.quiet(r.Value().Node())
}

// makes tells whether an exception is made that no code of the project constructs.
func (q *quietCode) makes(e ast.Expr) bool {
	n, ok := ast.As[ast.New](e)
	if !ok || !n.Anonymous().IsNil() {
		return false
	}
	r, ok := codex.ClassOf(n.Class(), q.a.src)
	if !ok {
		return false
	}
	k, ok := q.a.classNamed(r.Name)
	if !ok || k.Decl().Flags()&symbols.Abstract != 0 || !q.a.check.Contains(q.a.arena.Named(token.TextThrowable, types.Exact), q.a.arena.Named(k.Name(), types.Exact)) {
		return false
	}
	look, ok := k.Method(token.TextConstructor)
	if !ok || !q.a.cb.Builtin(look.Member().File()) {
		return false
	}
	for i, arg := range n.Args().Args().All() {
		p, ok := memberParam(look.Member(), i, token.TextNone)
		given := q.native(arg.Value())
		if !ok || arg.Unpack() || !arg.Name().IsNil() || given.IsNil() || !q.a.check.Contains(q.a.arena.Import(p.Native()), q.a.arena.Import(given)) || !q.quiet(arg.Value().Node()) {
			return false
		}
	}
	return true
}

func (q *quietCode) binary(b ast.Binary) bool {
	switch op := b.Op(); {
	case op == token.BooleanAnd, op == token.BooleanOr, op == token.And, op == token.Or, op == token.Xor,
		op == token.IsIdentical, op == token.IsNotIdentical, op == token.Coalesce:
		return q.parts(b.Expr().Node())
	case op == token.Dot, comparisonOperators[op], op == token.IsEqual, op == token.IsNotEqual:
		return q.each(b.Expr().Node(), isPlainValue)
	case op == token.Plus, op == token.Minus, op == token.Asterisk:
		q.overflows = true
		return q.each(b.Expr().Node(), isNumber)
	case op == token.Slash:
		return q.each(b.Expr().Node(), isNumber) && (q.holds(b.Right(), nonZero) || q.lists(token.TextDivisionByZero))
	case op == token.Percent:
		return q.each(b.Expr().Node(), isInt) && (q.holds(b.Right(), nonZero) || q.lists(token.TextDivisionByZero))
	case op == token.ShiftLeft, op == token.ShiftRight:
		return q.each(b.Expr().Node(), isInt) && (q.holds(b.Right(), nonNegative) || q.lists(token.TextArithmeticError))
	}
	return false
}

func (q *quietCode) computes(operand ast.Expr) bool {
	q.overflows = true
	return operand.Kind() != ast.KindArrayDimFetch && q.holds(operand, isNumber) && q.quiet(operand.Node())
}

// assigns takes a write to a variable that holds no object before, whose destructor would run.
func (q *quietCode) assigns(as ast.Assign) bool {
	return as.Op() == token.Equals && !as.ByRef() && as.Target().Kind() == ast.KindVariable && q.quiet(as.Value().Node())
}
