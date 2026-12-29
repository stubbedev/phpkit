package analyzer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgFailingArgument = "argument $%s of %s is %s, for which every call fails: %s in %s"

	demandNesting = 4

	needsMethod    = "%s() is called on it"
	needsProperty  = "$%s is written on it"
	needsCallable  = "it is called"
	needsClass     = "it is used as a class"
	needsObject    = "it is cloned"
	needsThrowable = "it is thrown"
	needsNumber    = "%s takes numbers"
	needsBits      = "%s takes numbers or strings"
	needsNoArray   = "%s takes no array beside a number"
	needsItems     = "it is written to as an array"
	needsOffsets   = "it is read as an array"
	needsKey       = "it is used as a key"
	needsText      = "it is converted to a string"
	needsIterable  = "it is unpacked"
	needsNative    = "$%s of %s takes %s"
)

// demand is what a value must be for the code that takes it not to throw an Error.
type demand uint8

const (
	demandMethod demand = iota
	demandNullOrMethod
	demandProperty
	demandCallable
	demandClass
	demandObject
	demandThrowable
	demandNumber
	demandBits
	demandStep
	demandNoArray
	demandItems
	demandOffsets
	demandKey
	demandText
	demandIterable
	demandNative
)

var demandTexts = [...]string{
	demandMethod: needsMethod, demandNullOrMethod: needsMethod, demandProperty: needsProperty,
	demandCallable: needsCallable, demandClass: needsClass, demandObject: needsObject, demandThrowable: needsThrowable,
	demandNumber: needsNumber, demandBits: needsBits, demandStep: needsBits, demandNoArray: needsNoArray,
	demandItems: needsItems, demandOffsets: needsOffsets, demandKey: needsKey, demandText: needsText,
	demandIterable: needsIterable, demandNative: needsNative,
}

// demanded is what every run of a body asks of a parameter before anything else can end it.
type demanded struct {
	param string
	what  demand
	// name is the member or the operator that asks it.
	name string
	// taken are the values that a parameter of a native type takes, and by whom.
	taken  types.Type
	native types.Type
	taker  string
	// in is the function that has the code which asks it.
	in string
}

func (d *demanded) text() string {
	text := demandTexts[d.what]
	switch d.what {
	case demandNative:
		return fmt.Sprintf(text, d.name, d.taker, d.native)
	case demandMethod, demandNullOrMethod, demandProperty, demandNumber, demandBits, demandStep, demandNoArray:
		return fmt.Sprintf(text, d.name)
	}
	return text
}

// tellsFailing tells whether calls are reported that fail within what they call, which neither
// PHPStan nor Psalm does.
func (a *Analyzer) tellsFailing() bool {
	return a.reports(codes(FailingArgument)) && (a.infersUndeclared() || a.enabled.has(UnprovenOffset)) && a.cb.Version() >= token.PHP80
}

// failingArguments reports what a call passes that its body surely throws an Error for.
func (a *Analyzer) failingArguments(d declared, c callee, args []argument, at ast.Span) {
	if len(c.params) == 0 || !a.tellsFailing() || a.catching() || spreads(args) || a.cb.Builtin(d.member.File()) {
		return
	}
	mark := len(a.pairs)
	defer func() { a.pairs = a.pairs[:mark] }()
	matched := a.pair(c, args)
	for _, p := range c.params {
		if p.flags&(symbols.ByRef|symbols.Variadic) != 0 {
			continue
		}
		passed, place := certain(a.expand(p.def)), at
		if i := slices.IndexFunc(matched, func(m pairing) bool { return m.param.name == p.name }); i >= 0 {
			passed, place = matched[i].arg.valued, matched[i].arg.span
		}
		if passed.doubted || passed.typ.IsNil() || isUnknown(passed.typ) || !p.native.IsNil() && !a.check.Contains(p.native, passed.typ) {
			continue
		}
		if first := a.surelyRefused(a.demandsOf(d), p.name, passed); first != nil && a.runsBody(d) {
			a.breach(FailingArgument, place, msgFailingArgument, p.name, c.subject, passed.typ, first.text(), first.in)
		}
	}
}

// surelyRefused gives what fails first for a value, if something does whatever its declared
// types and the items that it was read from let it be.
func (a *Analyzer) surelyRefused(demands []demanded, param string, passed valued) *demanded {
	first := a.firstRefused(demands, param, passed.typ)
	if first == nil {
		return nil
	}
	for possible := range a.whichever(passed.typ, passed.overflows&overflowsTyped != 0, passed.missable) {
		if a.firstRefused(demands, param, possible) == nil {
			return nil
		}
	}
	if passed.certain() || passed.native.IsNil() {
		return first
	}
	for possible := range a.whichever(passed.native, passed.overflows&overflowsNatively != 0, passed.missable) {
		if a.firstRefused(demands, param, possible) == nil {
			return nil
		}
	}
	return first
}

// firstRefused gives what fails first for a value, if something does for all that it may be.
func (a *Analyzer) firstRefused(demands []demanded, param string, passed types.Type) *demanded {
	var first *demanded
	fails := a.allOf(passed, func(atom types.Type) bool {
		at := slices.IndexFunc(demands, func(d demanded) bool { return d.param == param && a.refuses(&d, atom) })
		if at >= 0 && first == nil {
			first = &demands[at]
		}
		return at >= 0
	})
	if !fails {
		return nil
	}
	return first
}

// runsBody tells whether a call runs this very body and no other.
func (a *Analyzer) runsBody(d declared) bool {
	m := d.member
	if m.Origin() != codex.Declared || m.Flags()&symbols.Abstract != 0 {
		return false
	}
	if d.kind == FunctionCall {
		return a.cb.OnlyFunction(m.Name())
	}
	return !d.among && runsDeclared(d) && d.look.Declaring().Kind() != symbols.Interface && a.inheritsCertainly(d)
}

func (a *Analyzer) refuses(d *demanded, atom types.Type) bool {
	switch {
	case isNull(atom):
		return a.refusesNullFor(d)
	case isArray(atom):
		return a.refusesArrayFor(d, atom)
	case isBoolean(atom), isNumber(atom):
		return a.refusesScalarFor(d, atom)
	case stringLike(atom):
		return a.refusesStringFor(d, atom)
	case atom.Kind() == types.KindNamed:
		return a.refusesObjectFor(d, atom)
	}
	return false
}

func (a *Analyzer) refusesNullFor(d *demanded) bool {
	switch d.what {
	case demandMethod, demandProperty, demandCallable, demandClass, demandObject, demandThrowable, demandIterable:
		return true
	case demandNative:
		return a.check.Disjoint(d.taken, a.arena.Null())
	}
	return false
}

func (a *Analyzer) refusesArrayFor(d *demanded, atom types.Type) bool {
	switch d.what {
	case demandItems, demandOffsets, demandText, demandIterable, demandCallable:
		return false
	case demandNative:
		return !a.anyOf(d.taken, takesArrays) && a.check.Disjoint(d.taken, atom)
	}
	return true
}

func (a *Analyzer) refusesScalarFor(d *demanded, atom types.Type) bool {
	switch d.what {
	case demandNumber, demandBits, demandStep, demandNoArray, demandOffsets, demandKey, demandText:
		return false
	case demandItems:
		return isNumber(atom) || atom.Kind() == types.KindTrue
	case demandNative:
		return a.check.Disjoint(d.taken, atom)
	}
	return true
}

func (a *Analyzer) refusesStringFor(d *demanded, atom types.Type) bool {
	switch d.what {
	case demandMethod, demandNullOrMethod, demandProperty, demandObject, demandThrowable, demandIterable:
		return true
	case demandNumber:
		return atom.Kind() == types.KindClassStringLit || atom.Kind() == types.KindStringLit && !startsNumber(atom.Literal())
	case demandNative:
		return !a.anyOf(d.taken, func(taken types.Type) bool { return taken.Kind() == types.KindCallable }) && a.check.Disjoint(d.taken, atom)
	}
	return false
}

// startsNumber tells whether PHP finds a number in a string, for which it only warns where more
// follows.
func startsNumber(text string) bool {
	return lexer.LeadingNumber(lexer.TrimNumericSpace(text)) != token.TextNone
}

func (a *Analyzer) refusesObjectFor(d *demanded, atom types.Type) bool {
	k, ok := a.classNamed(atom.Class())
	if !ok || !a.cb.OnlyClass(k.Name()) || a.inheritsUnknown(k) || a.implementsUnknown(k) {
		return false
	}
	switch d.what {
	case demandNumber, demandBits, demandStep, demandNoArray:
		return k.Decl().Kind() == symbols.Class && a.onlyWritten(k)
	case demandKey:
		return true
	}
	if !atom.Instance() && !final(k.Decl()) && k.Decl().Kind() != symbols.Enum {
		return false
	}
	switch d.what {
	case demandMethod, demandNullOrMethod:
		return lacksMethod(k, d.name) && lacksMethod(k, token.TextCall)
	case demandCallable:
		return !strings.EqualFold(k.Name(), token.TextClosure) && lacksMethod(k, token.TextInvoke)
	case demandItems, demandOffsets:
		return a.check.Disjoint(atom, a.arena.Named(token.TextArrayAccess, types.Exact))
	case demandText:
		return lacksMethod(k, token.TextToString) && a.onlyWritten(k)
	case demandIterable:
		return a.check.Disjoint(atom, a.arena.Named(token.TextTraversable, types.Exact))
	case demandNative:
		converts := a.anyOf(d.taken, isString) && (!lacksMethod(k, token.TextToString) || !a.onlyWritten(k))
		return !converts && a.check.Disjoint(d.taken, atom)
	}
	return false
}

func lacksMethod(k codex.Class, name string) bool {
	_, found := k.Method(name)
	return !found
}

// onlyWritten tells whether a class and all above it are written in PHP. PHP itself lets the
// objects of some of its own classes be numbers or strings.
func (a *Analyzer) onlyWritten(k codex.Class) bool {
	if a.cb.Builtin(k.Decl().File()) {
		return false
	}
	for above := range k.Ancestors() {
		if above.Kind() == symbols.Class && a.cb.Builtin(above.File()) {
			return false
		}
	}
	return true
}

// demandsKey is a body as a class runs it.
type demandsKey struct {
	class  string
	member codex.Member
	// cut tells that it leads back to itself, or too deep, so that it holds for who asked first.
	cut bool
}

// demandsOf gives what a body asks of its parameters. That of bodies which call each other is
// worked out again by each who asks, as it is left out where it leads back.
func (a *Analyzer) demandsOf(d declared) []demanded {
	a.readsTwin(d.member.File())
	return a.demandsWithin(d, nil)
}

func (a *Analyzer) demandsWithin(d declared, outer *demandWalk) []demanded {
	key := demandsKey{member: d.member}
	if d.kind != FunctionCall {
		key.class = d.class.Name()
	}
	if known, ok := a.demands[key]; ok {
		return known
	}
	if known, ok := a.demands[demandsKey{class: key.class, member: key.member, cut: true}]; ok && outer == nil {
		return known
	}
	site, ok := a.siteOf(d)
	if !ok {
		a.demands[key] = nil
		return nil
	}
	w := &demandWalk{a: a, site: site, body: d, outer: outer}
	if generates(site.body) == generatorNo {
		for p := range d.member.Params() {
			if p.Flags()&(symbols.ByRef|symbols.Variadic) == 0 {
				w.live = append(w.live, p.Name())
			}
		}
		w.stmts(ast.Narrow[ast.Block](site.body).Stmts())
	}
	if key.cut = w.cut; !w.cut || outer == nil {
		a.demands[key] = w.found
	} else {
		outer.cut = true
	}
	return w.found
}

// demandWalk goes through what every run of a body does, in that order, up to where the first
// run may end or go another way.
type demandWalk struct {
	a     *Analyzer
	site  bodySite
	body  declared
	outer *demandWalk
	live  []string
	found []demanded
	// cut tells that something was left out for how deep it lies.
	cut bool
}

func (w *demandWalk) leadsBack(m codex.Member) bool {
	depth := 0
	for at := w; at != nil; at = at.outer {
		if depth++; at.body.member == m || depth == demandNesting {
			return true
		}
	}
	return false
}

func (w *demandWalk) stmts(stmts ast.Nodes[ast.Stmt]) bool {
	for _, s := range stmts.All() {
		if !w.stmt(s) {
			return false
		}
	}
	return true
}

// stmt tells whether what comes next surely runs too.
func (w *demandWalk) stmt(s ast.Stmt) bool {
	if s.IsNil() {
		return true
	}
	switch s.Kind() {
	case ast.KindExprStmt:
		return w.expr(ast.Narrow[ast.ExprStmt](s).Expr())
	case ast.KindBlock:
		return w.stmts(ast.Narrow[ast.Block](s).Stmts())
	case ast.KindNop, ast.KindInlineHTML:
		return true
	case ast.KindEcho:
		for _, e := range ast.Narrow[ast.Echo](s).Exprs().All() {
			if !w.expr(e) || !w.text(e) {
				return false
			}
		}
		return true
	case ast.KindReturn:
		w.expr(ast.Narrow[ast.Return](s).Value())
	case ast.KindIf:
		return w.branches(ast.Narrow[ast.If](s))
	case ast.KindStatic:
		return w.kept(ast.Narrow[ast.Static](s))
	case ast.KindUnset:
		return w.unset(ast.Narrow[ast.Unset](s))
	case ast.KindWhile:
		w.expr(ast.Narrow[ast.While](s).Cond())
	case ast.KindDoWhile:
		w.stmt(ast.Narrow[ast.DoWhile](s).Body())
	case ast.KindForeach:
		w.expr(ast.Narrow[ast.Foreach](s).Subject())
	case ast.KindSwitch:
		w.expr(ast.Narrow[ast.Switch](s).Subject())
	case ast.KindFor:
		w.loop(ast.Narrow[ast.For](s))
	}
	return false
}

func (w *demandWalk) loop(loop ast.For) {
	if w.every(loop.Init()) {
		w.every(loop.Cond())
	}
}

func (w *demandWalk) every(exprs ast.Nodes[ast.Expr]) bool {
	for _, e := range exprs.All() {
		if !w.expr(e) {
			return false
		}
	}
	return true
}

func (w *demandWalk) branches(s ast.If) bool {
	if !w.expr(s.Cond()) {
		return false
	}
	runsOn := w.aside(func() bool { return w.stmt(s.Then()) })
	for _, other := range s.ElseIfs().All() {
		runsOn = w.aside(func() bool { return w.expr(other.Cond()) && w.stmt(other.Body()) }) && runsOn
	}
	return w.aside(func() bool { return w.stmt(s.Else()) }) && runsOn
}

// aside goes through what only some runs do, of which nothing is asked of all.
func (w *demandWalk) aside(run func() bool) bool {
	mark := len(w.found)
	runsOn := run()
	w.found = w.found[:mark]
	return runsOn
}

func (w *demandWalk) unset(s ast.Unset) bool {
	for _, e := range s.Vars().All() {
		if e.Kind() != ast.KindVariable {
			return false
		}
		w.replaced(e)
	}
	return true
}

// kept goes past static variables, one of which may have the name of a parameter.
func (w *demandWalk) kept(s ast.Static) bool {
	for _, v := range s.Vars().All() {
		if !w.aside(func() bool { return w.expr(v.Default()) }) {
			return false
		}
		w.replaced(v.Var().Expr())
	}
	return true
}

func (w *demandWalk) nameOf(e ast.Expr) string {
	v, ok := ast.As[ast.Variable](e)
	if !ok {
		return token.TextNone
	}
	return ast.VariableName(w.site.src.Text, v)
}

func (w *demandWalk) replaced(target ast.Expr) {
	if v, ok := root(target); ok {
		name := ast.VariableName(w.site.src.Text, v)
		w.live = slices.DeleteFunc(w.live, func(live string) bool { return live == name })
	}
}

// asks notes what is asked of a value, if that is what the call passed for a parameter.
func (w *demandWalk) asks(e ast.Expr, d demanded) {
	name := w.nameOf(e)
	if name == token.TextNone || !slices.Contains(w.live, name) {
		return
	}
	d.param = name
	if d.in == token.TextNone {
		d.in = w.body.described()
	}
	w.found = append(w.found, d)
}

// expr tells whether what comes after an expression surely runs too.
func (w *demandWalk) expr(e ast.Expr) bool {
	if e.IsNil() {
		return true
	}
	switch e.Kind() {
	case ast.KindLiteral, ast.KindVariable, ast.KindConstFetch, ast.KindMagicConst, ast.KindIdentifierExpr, ast.KindStringPart, ast.KindArrowFunction:
		return true
	case ast.KindClosure:
		return w.closure(ast.Narrow[ast.Closure](e))
	case ast.KindInterpolatedString:
		return w.interpolated(ast.Narrow[ast.InterpolatedString](e))
	case ast.KindUnary:
		return w.unary(ast.Narrow[ast.Unary](e))
	case ast.KindPostfix:
		p := ast.Narrow[ast.Postfix](e)
		return w.step(p.Operand(), p.Op())
	case ast.KindBinary:
		return w.binary(ast.Narrow[ast.Binary](e))
	case ast.KindAssign:
		return w.assign(ast.Narrow[ast.Assign](e))
	case ast.KindTernary:
		return w.ternary(ast.Narrow[ast.Ternary](e))
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](e)
		return w.expr(c.Operand()) && (c.Token() != token.StringCast || w.text(c.Operand()))
	case ast.KindIsset:
		return onlyVariables(ast.Narrow[ast.Isset](e).Vars())
	case ast.KindEmpty:
		return ast.Narrow[ast.Empty](e).Operand().Kind() == ast.KindVariable
	case ast.KindInstanceOf:
		in := ast.Narrow[ast.InstanceOf](e)
		return w.expr(in.Operand()) && in.Class().Kind() == ast.KindConstFetch
	case ast.KindArray:
		return w.array(ast.Narrow[ast.Array](e))
	case ast.KindArrayDimFetch:
		return w.item(ast.Narrow[ast.ArrayDimFetch](e))
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](e)
		return w.expr(p.Object()) && w.ownProperty(p)
	case ast.KindClassConstFetch:
		_, owned := w.site.owner()
		c, known := codex.ClassOf(ast.Narrow[ast.ClassConstFetch](e).Class(), w.site.src)
		return owned && known && c.Late == types.Static
	case ast.KindMethodCall:
		w.methodCall(ast.Narrow[ast.MethodCall](e))
	case ast.KindStaticCall:
		c := ast.Narrow[ast.StaticCall](e)
		if w.expr(c.Class()) {
			w.asks(c.Class(), demanded{what: demandClass})
			w.called(e.Node(), c.Args())
		}
	case ast.KindNew:
		if n := ast.Narrow[ast.New](e); n.Anonymous().IsNil() && w.expr(n.Class()) {
			w.asks(n.Class(), demanded{what: demandClass})
			w.called(e.Node(), n.Args())
		}
	case ast.KindCall:
		return w.call(ast.Narrow[ast.Call](e))
	case ast.KindClone:
		c := ast.Narrow[ast.Clone](e)
		if w.expr(c.Operand()) {
			w.asks(c.Operand(), demanded{what: demandObject})
		}
	case ast.KindThrow:
		t := ast.Narrow[ast.Throw](e)
		if w.expr(t.Operand()) {
			w.asks(t.Operand(), demanded{what: demandThrowable})
		}
	case ast.KindPrint:
		p := ast.Narrow[ast.Print](e)
		return w.expr(p.Operand()) && w.text(p.Operand())
	case ast.KindMatch:
		w.expr(ast.Narrow[ast.Match](e).Subject())
	case ast.KindInclude:
		w.expr(ast.Narrow[ast.Include](e).Operand())
	}
	return false
}

func onlyVariables(exprs ast.Nodes[ast.Expr]) bool {
	for _, e := range exprs.All() {
		if e.Kind() != ast.KindVariable {
			return false
		}
	}
	return true
}

func (w *demandWalk) closure(c ast.Closure) bool {
	for _, use := range c.Uses().All() {
		if use.ByRef() {
			w.replaced(use.Var().Expr())
		}
	}
	return true
}

func (w *demandWalk) interpolated(s ast.InterpolatedString) bool {
	for _, part := range s.Parts().All() {
		if !w.expr(part) || !w.text(part) {
			return false
		}
	}
	return true
}

// text asks for what PHP converts to a string, and tells whether no code runs for that.
func (w *demandWalk) text(e ast.Expr) bool {
	w.asks(e, demanded{what: demandText})
	return w.scalar(e)
}

// scalar tells whether an expression surely gives neither an object nor an array.
func (w *demandWalk) scalar(e ast.Expr) bool {
	switch e.Kind() {
	case ast.KindLiteral, ast.KindStringPart, ast.KindInterpolatedString, ast.KindIsset, ast.KindEmpty, ast.KindInstanceOf, ast.KindMagicConst:
		return true
	case ast.KindUnary:
		return ast.Narrow[ast.Unary](e).Op() == token.Bang
	case ast.KindCast:
		c := ast.Narrow[ast.Cast](e).Token()
		return c == token.StringCast || c == token.IntCast || c == token.BoolCast || c == token.FloatCast
	case ast.KindBinary:
		switch ast.Narrow[ast.Binary](e).Op() {
		case token.Dot, token.IsIdentical, token.IsNotIdentical, token.IsEqual, token.IsNotEqual, token.LessThan, token.GreaterThan, token.IsSmallerOrEqual, token.IsGreaterOrEqual:
			return true
		}
	case ast.KindVariable:
		p, ok := parameterNamed(w.body.member, w.nameOf(e))
		return ok && slices.Contains(w.live, p.Name()) && !p.Native().IsNil() && w.a.allOf(p.Native(), isPlainScalar)
	}
	return false
}

func isPlainScalar(t types.Type) bool { return isNull(t) || isScalar(t) }

func (w *demandWalk) unary(u ast.Unary) bool {
	switch op := u.Op(); op {
	case token.Increment, token.Decrement:
		return w.step(u.Operand(), op)
	case token.Plus, token.Minus:
		if !w.expr(u.Operand()) {
			return false
		}
		w.asks(u.Operand(), demanded{what: demandNumber, name: op.Text()})
		return true
	case token.Tilde:
		if !w.expr(u.Operand()) {
			return false
		}
		w.asks(u.Operand(), demanded{what: demandBits, name: op.Text()})
		return true
	case token.Bang, token.At:
		return w.expr(u.Operand())
	}
	return false
}

func (w *demandWalk) step(e ast.Expr, op token.Kind) bool {
	if e.Kind() != ast.KindVariable {
		return false
	}
	w.asks(e, demanded{what: demandStep, name: op.Text()})
	w.replaced(e)
	return true
}

func (w *demandWalk) binary(b ast.Binary) bool {
	op := b.Op()
	switch op {
	case token.BooleanAnd, token.BooleanOr, token.And, token.Or:
		return w.expr(b.Left()) && w.aside(func() bool { return w.expr(b.Right()) })
	case token.Coalesce:
		return b.Left().Kind() == ast.KindVariable && w.aside(func() bool { return w.expr(b.Right()) })
	}
	return w.expr(b.Left()) && w.expr(b.Right()) && w.operation(op, b.Left(), b.Right())
}

func (w *demandWalk) operation(op token.Kind, l, r ast.Expr) bool {
	number := demanded{what: demandNumber, name: op.Text()}
	switch op {
	case token.Minus, token.Asterisk, token.Slash, token.Percent, token.Pow, token.ShiftLeft, token.ShiftRight:
		w.asks(l, number)
		w.asks(r, number)
	case token.Plus:
		w.added(l, r)
		w.added(r, l)
	case token.Ampersand, token.BitwiseOr, token.BitwiseXor:
		bits := demanded{what: demandBits, name: op.Text()}
		w.asks(l, bits)
		w.asks(r, bits)
	case token.Dot:
		plain := w.text(l)
		return w.text(r) && plain
	case token.IsIdentical, token.IsNotIdentical, token.Xor:
	case token.IsEqual, token.IsNotEqual, token.LessThan, token.GreaterThan, token.IsSmallerOrEqual, token.IsGreaterOrEqual, token.Spaceship:
		return w.scalar(l) && w.scalar(r)
	default:
		return false
	}
	return true
}

// added asks for a number where the other side of a plus is no array.
func (w *demandWalk) added(e, other ast.Expr) {
	if w.scalar(other) {
		w.asks(e, demanded{what: demandNumber, name: token.Plus.Text()})
	}
}

func (w *demandWalk) ternary(t ast.Ternary) bool {
	return w.expr(t.Cond()) && w.aside(func() bool { return w.expr(t.Then()) }) && w.aside(func() bool { return w.expr(t.Else()) })
}

func (w *demandWalk) array(a ast.Array) bool {
	for _, item := range a.Items().All() {
		if item.IsNil() || !w.expr(item.Key()) || !w.expr(item.Value()) {
			return false
		}
		switch {
		case item.ByRef():
			w.replaced(item.Value())
		case item.Unpack():
			w.asks(item.Value(), demanded{what: demandIterable})
			return false
		case !item.Key().IsNil():
			w.asks(item.Key(), demanded{what: demandKey})
		}
	}
	return true
}

func (w *demandWalk) item(d ast.ArrayDimFetch) bool {
	if d.Dim().IsNil() || !w.expr(d.Array()) || !w.expr(d.Dim()) {
		return false
	}
	w.asks(d.Array(), demanded{what: demandOffsets})
	p, ok := parameterNamed(w.body.member, w.nameOf(d.Array()))
	return ok && slices.Contains(w.live, p.Name()) && p.Native().Kind() == types.KindArray
}

// ownProperty tells whether a property is one that the class declares, so that no code runs to
// read or write it.
func (w *demandWalk) ownProperty(p ast.PropertyFetch) bool {
	owner, owned := w.site.owner()
	name, named := codex.PropertyName(p, w.site.src.Text)
	if !owned || !named || !codex.IsThis(p.Object(), w.site.src.Text) {
		return false
	}
	look, found := owner.class.Property(name)
	return found && !hasHooks(look.Member())
}

func (w *demandWalk) assign(as ast.Assign) bool {
	target := as.Target()
	if as.ByRef() {
		w.replaced(as.Value())
		w.replaced(target)
		return target.Kind() == ast.KindVariable && as.Value().Kind() == ast.KindVariable
	}
	if op := compoundOps[as.Op()]; op != 0 {
		runsOn := target.Kind() == ast.KindVariable && op != token.Coalesce && w.expr(as.Value()) && w.operation(op, target, as.Value())
		w.replaced(target)
		return runsOn
	}
	if as.Op() != token.Equals {
		w.replaced(target)
		return false
	}
	switch target.Kind() {
	case ast.KindVariable:
		runsOn := w.expr(as.Value())
		w.replaced(target)
		return runsOn
	case ast.KindPropertyFetch:
		return w.written(ast.Narrow[ast.PropertyFetch](target), as.Value())
	case ast.KindArrayDimFetch:
		return w.itemWritten(ast.Narrow[ast.ArrayDimFetch](target), as.Value())
	}
	return false
}

func (w *demandWalk) written(p ast.PropertyFetch, value ast.Expr) bool {
	name, named := codex.PropertyName(p, w.site.src.Text)
	if !named || p.Object().Kind() != ast.KindVariable || !w.expr(value) {
		return false
	}
	w.asks(p.Object(), demanded{what: demandProperty, name: name})
	return w.ownProperty(p)
}

func (w *demandWalk) itemWritten(d ast.ArrayDimFetch, value ast.Expr) bool {
	if d.Array().Kind() != ast.KindVariable || !w.expr(d.Dim()) || !w.expr(value) {
		return false
	}
	w.asks(d.Array(), demanded{what: demandItems})
	w.replaced(d.Array())
	return false
}

func (w *demandWalk) methodCall(c ast.MethodCall) {
	name, named := codex.MemberName(c.Name(), w.site.src.Text)
	if !named || !w.expr(c.Object()) {
		return
	}
	what := demandMethod
	if c.Nullsafe() {
		what = demandNullOrMethod
	}
	w.asks(c.Object(), demanded{what: what, name: name})
	if !c.Nullsafe() {
		w.called(c.Node(), c.Args())
	}
}

func (w *demandWalk) call(c ast.Call) bool {
	if c.Callee().Kind() != ast.KindConstFetch {
		if w.expr(c.Callee()) {
			w.asks(c.Callee(), demanded{what: demandCallable})
		}
		return false
	}
	return w.called(c.Node(), c.Args())
}

// called asks of what a call hands on what the callee asks, and tells whether the callee
// surely returns.
func (w *demandWalk) called(n ast.Node, args ast.ArgList) bool {
	if args.IsNil() || args.RestPlaceholder() {
		return false
	}
	var few [fewTargets]declared
	targets, known := w.a.siteTargets(w.site, n, few[:0])
	if !known || len(targets) != 1 {
		w.arguments(args)
		return false
	}
	d := targets[0]
	d.exact = n.Kind() == ast.KindNew || w.namesOther(n)
	builtin := w.a.cb.Builtin(d.member.File())
	switch {
	case builtin && d.kind == FunctionCall && strings.EqualFold(d.member.Name(), token.TextAssert):
		return false
	case !w.arguments(args):
		return false
	case d.kind == FunctionCall && !w.a.cb.OnlyFunction(d.member.Name()), d.kind != FunctionCall && !w.a.runsBody(d):
		return false
	}
	w.passes(d, args, builtin)
	return builtin && d.kind == FunctionCall && w.returnsQuietly(d, args)
}

func (w *demandWalk) arguments(args ast.ArgList) bool {
	for _, arg := range args.Args().All() {
		if !w.expr(arg.Value()) || arg.Unpack() || arg.Placeholder() {
			return false
		}
	}
	return true
}

// namesOther tells whether a static call names a class other than the one that has the code,
// which may stand for a class below it.
func (w *demandWalk) namesOther(n ast.Node) bool {
	c, ok := ast.As[ast.StaticCall](n)
	if !ok {
		return false
	}
	ref, ok := codex.ClassOf(c.Class(), w.site.src)
	owner, owned := w.site.owner()
	return ok && ref.Late == types.Exact && (!owned || !strings.EqualFold(ref.Name, owner.declaring.Name()))
}

// passes asks of the parameters that are handed on what the callee takes and asks.
func (w *demandWalk) passes(d declared, args ast.ArgList, builtin bool) {
	strict := w.body.file().StrictTypes()
	for i, arg := range args.Args().All() {
		p, ok := memberParam(d.member, i, w.argumentName(arg))
		if !ok || p.Flags()&symbols.Variadic != 0 || !slices.Contains(w.live, w.nameOf(arg.Value())) {
			continue
		}
		native := w.a.paramNative(d, p)
		if !native.IsNil() && !isUnknown(native) {
			w.asks(arg.Value(), demanded{what: demandNative, name: p.Name(), native: native, taken: w.a.takenBy(native, builtin, strict), taker: d.described()})
		}
		if builtin || p.Flags()&symbols.ByRef != 0 || !native.IsNil() && !strict && w.a.anyOf(native, coercesScalars) {
			continue
		}
		if w.leadsBack(d.member) {
			w.cut = true
			continue
		}
		for _, asked := range w.a.demandsWithin(d, w) {
			if asked.param == p.Name() {
				w.asks(arg.Value(), asked)
			}
		}
	}
}

func (d declared) described() string {
	if d.kind == FunctionCall {
		return d.member.Name()
	}
	return subject{class: d.class.Name(), name: d.look.Name()}.String()
}

func (w *demandWalk) argumentName(arg ast.Arg) string {
	if arg.Name().IsNil() {
		return token.TextNone
	}
	return arg.Name().Span().Text(w.site.src.Text)
}

// takenBy gives the values that a parameter takes from code with or without strict types.
func (a *Analyzer) takenBy(native types.Type, builtin, strict bool) types.Type {
	outer := a.strictTypes
	a.strictTypes = strict
	defer func() { a.strictTypes = outer }()
	return a.coercible(native, builtin)
}

// returnsQuietly tells whether a builtin function runs no code of the program and changes
// nothing that is passed.
func (w *demandWalk) returnsQuietly(d declared, args ast.ArgList) bool {
	if pure, _ := w.a.purityOf(d.member, codex.Class{}); !pure {
		return false
	}
	for i, arg := range args.Args().All() {
		p, ok := memberParam(d.member, i, w.argumentName(arg))
		if !ok || p.Flags()&symbols.ByRef != 0 || !w.scalar(arg.Value()) && !w.a.allOf(p.Native(), runsNothing) {
			return false
		}
	}
	return true
}

// runsNothing tells whether no value that a native type takes has code that taking it runs.
func runsNothing(native types.Type) bool {
	return isNull(native) || isBoolean(native) || isNumber(native) || native.Kind() == types.KindArray || native.Kind() == types.KindMixed
}
