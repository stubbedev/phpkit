package config

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// frame is one run of a body. The code is in the class self, and $this is of the class object.
type frame struct {
	src          *source
	self, object string
	in           consteval.Evaluator
	later        bool
	// bound tells that something else may have given the code its $this, as of a closure.
	bound bool
	// assigns tells that the statement at hand assigns within its expressions, which is then
	// evaluated from the start each time.
	assigns bool
}

func (f *frame) eval(x ast.Expr) consteval.Value {
	if !f.assigns {
		return f.in.Eval(x)
	}
	in := f.in.Fork()
	return in.Eval(x)
}

func (r *reader) options(f *frame) consteval.Options {
	opts := r.env.OptionsWith(f.src.Name, r.functions)
	opts.Self = f.self
	opts.Member = func(m consteval.Member) (consteval.Value, bool) { return r.member(f, m) }
	opts.Keeps = func(call ast.Node, arg int) bool { return r.keeps(f, call, arg) }
	return opts
}

// keeps tells whether all that a call may run takes an argument by value.
func (r *reader) keeps(f *frame, call ast.Node, arg int) bool {
	given := ast.ArgsOf(call).Args().At(arg)
	if given.Unpack() {
		return false
	}
	uses := r.called(f, call)
	for _, use := range uses {
		to, ok := use.Declared(r.code.codebase)
		if !use.Known() || use.Closure != 0 || !ok {
			return false
		}
		at := arg
		for i := range to.Member.NumParams() {
			p := to.Member.Param(i)
			if !given.Name().IsNil() && p.Name() == given.Name().Span().Text(f.src.Src) || p.Flags()&symbols.Variadic != 0 {
				at = i
				break
			}
		}
		if at < to.Member.NumParams() && to.Member.Param(at).Flags()&symbols.ByRef != 0 {
			return false
		}
	}
	return len(uses) > 0
}

func (r *reader) enter(src *source, self, object string, later bool) *frame {
	f := &frame{src: src, self: self, object: object, later: later}
	f.in = consteval.New(src.Src, src.Names, r.options(f))
	return f
}

// fork goes on in a branch or a closure, which leaves the variables of f as they are.
func (r *reader) fork(f *frame) *frame {
	forked := *f
	forked.in = f.in.Fork()
	return &forked
}

// exits are the ways in which control leaves a statement.
type exits uint8

const (
	exitBody exits = 1 << iota
	exitLoop
	exitTurn
)

// outcome is what a statement leaves: stops has the ways of which it takes one for sure, and may
// those that it may take.
type outcome struct{ stops, may exits }

func (o outcome) any() exits { return o.stops | o.may }

func (r *reader) stmts(f *frame, list ast.Nodes[ast.Stmt], sure bool) outcome {
	var out outcome
	for _, s := range list.All() {
		done := r.stmt(f, s, sure && out.may == 0)
		out.may |= done.may
		if done.stops != 0 {
			out.stops = done.stops
			break
		}
	}
	return out
}

func (r *reader) stmt(f *frame, s ast.Stmt, sure bool) outcome {
	n := s.Node()
	switch n.Kind() {
	case ast.KindBlock:
		return r.stmts(f, ast.Narrow[ast.Block](n).Stmts(), sure)
	case ast.KindNamespace:
		return r.stmts(f, ast.Narrow[ast.Namespace](n).Stmts(), sure)
	case ast.KindIf:
		return r.branch(f, ast.Narrow[ast.If](n), sure)
	case ast.KindForeach:
		return r.foreach(f, ast.Narrow[ast.Foreach](n), sure)
	case ast.KindTry:
		return r.try(f, ast.Narrow[ast.Try](n), sure)
	case ast.KindWhile, ast.KindDoWhile, ast.KindFor, ast.KindSwitch, ast.KindDeclare:
		return r.unsure(f, n)
	case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		return outcome{}
	case ast.KindReturn, ast.KindGoto:
		r.exprs(f, n, sure)
		return outcome{stops: exitBody}
	case ast.KindBreak:
		return outcome{stops: left(ast.Narrow[ast.Break](n).Levels(), exitLoop)}
	case ast.KindContinue:
		return outcome{stops: left(ast.Narrow[ast.Continue](n).Levels(), exitTurn)}
	}
	r.exprs(f, n, sure)
	f.in.Exec(s)
	if expr, ok := ast.As[ast.ExprStmt](s); ok && (expr.Expr().Kind() == ast.KindThrow || expr.Expr().Kind() == ast.KindExit) {
		return outcome{stops: exitBody}
	}
	return outcome{}
}

// left gives the ways that a break or continue takes, of which one with a number of levels
// leaves more than the innermost loop.
func left(levels ast.Expr, one exits) exits {
	if levels.IsNil() {
		return one
	}
	return exitBody | exitLoop | exitTurn
}

// unsure goes through a statement of which it is not told what of it runs, or how often.
func (r *reader) unsure(f *frame, n ast.Node) outcome {
	f.in.Forget(n)
	body := r.fork(f)
	var out outcome
	ast.Children(n, func(child ast.Node) { out.may |= r.within(body, child).any() })
	out.may &= exitBody
	return out
}

func (r *reader) within(f *frame, n ast.Node) outcome {
	if c, ok := ast.As[ast.Case](n); ok {
		r.exprs(f, c.Cond().Node(), false)
		return r.stmts(f, c.Stmts(), false)
	}
	if s, ok := ast.As[ast.Stmt](n); ok {
		return r.stmt(f, s, false)
	}
	r.exprs(f, n, false)
	return outcome{}
}

func (r *reader) branch(f *frame, s ast.If, sure bool) outcome {
	type arm struct {
		cond ast.Expr
		body ast.Stmt
	}
	arms := []arm{{s.Cond(), s.Then()}}
	for _, other := range s.ElseIfs().All() {
		arms = append(arms, arm{other.Cond(), other.Body()})
	}
	arms = append(arms, arm{body: s.Else()})
	decided, stops, out := true, exits(0), outcome{}
	stopped := true
	for _, a := range arms {
		truth, known := true, true
		if !a.cond.IsNil() {
			r.exprs(f, a.cond.Node(), sure && decided)
			truth, known = r.truth(f, a.cond)
			r.decided = r.decided || known
		}
		if known && !truth {
			continue
		}
		in, done := f, outcome{}
		if !known || !decided {
			in = r.fork(f)
		}
		if !a.body.IsNil() {
			done = r.stmt(in, a.body, sure && known && decided)
		}
		if known && decided {
			return done
		}
		decided = false
		out.may |= done.any()
		stops |= done.stops
		stopped = stopped && done.stops != 0
		if known {
			break
		}
	}
	f.in.Forget(s.Node())
	if stopped {
		out.stops = stops
	}
	return out
}

// truth decides a condition where it can be told.
func (r *reader) truth(f *frame, x ast.Expr) (truth, known bool) {
	if u, ok := ast.As[ast.Unary](x); ok && u.Op() == token.Bang {
		truth, known = r.truth(f, u.Operand())
		return !truth, known
	}
	if b, ok := ast.As[ast.Binary](x); ok {
		if op := b.Op().Connective(); op != token.Invalid {
			and := op == token.BooleanAnd
			left, leftKnown := r.truth(f, b.Left())
			right, rightKnown := r.truth(f, b.Right())
			if leftKnown && left != and || rightKnown && right != and {
				return !and, true
			}
			return and, leftKnown && rightKnown
		}
	}
	if call, ok := ast.As[ast.MethodCall](x); ok && f.src.Is(call.Name(), cachedMethod) {
		return r.cached, true
	}
	in := f.in.Fork()
	v := in.Eval(x)
	if v.Kind() == consteval.Unknown || v.Kind() == consteval.Array && !v.Complete() {
		return false, false
	}
	return v.BoolCast()
}

func (r *reader) foreach(f *frame, s ast.Foreach, sure bool) outcome {
	r.exprs(f, s.Subject().Node(), sure)
	turns, known := f.in.Iterations(s)
	if !known {
		f.in.Forget(s.Node())
		return outcome{may: r.stmt(r.fork(f), s.Body(), false).any() & exitBody}
	}
	r.decided = true
	var out outcome
	for _, in := range turns {
		turn := *f
		turn.in = in
		done := r.stmt(&turn, s.Body(), sure && out.may == 0)
		if out.may == 0 && done.may == 0 && (done.stops == exitLoop || done.stops == exitBody) {
			out.stops = done.stops & exitBody
			break
		}
		out.may |= done.any() &^ exitTurn
	}
	f.in.Forget(s.Node())
	out.may &= exitBody
	return out
}

// try goes through the body of a try as code that may end anywhere, where something catches
// that.
func (r *reader) try(f *frame, s ast.Try, sure bool) outcome {
	caught := s.Catches().Len() > 0
	out := r.stmts(f, s.Body().Stmts(), sure && !caught)
	if caught {
		f.in.Forget(s.Body().Node())
	}
	for _, c := range s.Catches().All() {
		done := r.stmts(r.fork(f), c.Body().Stmts(), false)
		out.may |= out.stops | done.any()
		if done.stops == 0 {
			out.stops = 0
		}
	}
	f.in.Forget(s.Node())
	if s.Finally().IsNil() {
		return out
	}
	done := r.stmts(f, s.Finally().Stmts(), sure)
	return outcome{stops: out.stops | done.stops, may: out.may | done.may}
}

// ownAssign gives the assignment that a statement is, which its expressions do not see.
func ownAssign(root ast.Node) ast.Node {
	stmt, ok := ast.As[ast.ExprStmt](root)
	if !ok {
		return ast.Node{}
	}
	return stmt.Expr().Node()
}

type event struct {
	node ast.Node
	sure bool
}

// exprs goes through what the expressions of a node run, in the order in which PHP does.
func (r *reader) exprs(f *frame, root ast.Node, sure bool) {
	if root.IsNil() {
		return
	}
	var events []event
	var chosen []ast.Span
	own := ownAssign(root)
	f.assigns = false
	ast.Walk(root, func(n ast.Node) bool {
		at := n.Span()
		always := !slices.ContainsFunc(chosen, func(s ast.Span) bool { return s.Start <= at.Start && at.End <= s.End })
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction:
			events = append(events, event{node: n})
			return false
		case ast.KindClassDecl:
			return false
		case ast.KindTernary:
			t := ast.Narrow[ast.Ternary](n)
			if !t.Then().IsNil() {
				chosen = append(chosen, t.Then().Span())
			}
			chosen = append(chosen, t.Else().Span())
		case ast.KindBinary:
			if b := ast.Narrow[ast.Binary](n); b.Op() == token.Coalesce || b.Op().Connective() != token.Invalid {
				chosen = append(chosen, b.Right().Span())
			}
		case ast.KindMatch:
			for _, arm := range ast.Narrow[ast.Match](n).Arms().All() {
				chosen = append(chosen, arm.Span())
			}
		case ast.KindMethodCall:
			if call := ast.Narrow[ast.MethodCall](n); call.Nullsafe() {
				chosen = append(chosen, at)
			}
			events = append(events, event{n, sure && always})
		case ast.KindAssign:
			if target := ast.Narrow[ast.Assign](n).Target(); n != own && target.Kind() != ast.KindArrayDimFetch {
				f.in.Forget(n)
				f.assigns = true
			}
			events = append(events, event{n, sure && always})
		case ast.KindPostfix, ast.KindUnary:
			f.in.Forget(n)
			f.assigns = true
		case ast.KindCall, ast.KindStaticCall, ast.KindNew, ast.KindInclude, ast.KindEval, ast.KindUnset:
			events = append(events, event{n, sure && always})
		}
		return true
	})
	slices.SortStableFunc(events, func(a, b event) int { return cmp.Compare(a.node.Span().End, b.node.Span().End) })
	for _, e := range events {
		r.event(f, e.node, e.sure)
	}
}

func (r *reader) event(f *frame, n ast.Node, sure bool) {
	switch n.Kind() {
	case ast.KindClosure:
		c := ast.Narrow[ast.Closure](n)
		r.closure(f, c.Params(), func(in *frame) { r.stmts(in, c.Body().Stmts(), false) })
	case ast.KindArrowFunction:
		c := ast.Narrow[ast.ArrowFunction](n)
		r.closure(f, c.Params(), func(in *frame) { r.exprs(in, c.Body().Node(), false) })
	case ast.KindInclude:
		r.include(f, ast.Narrow[ast.Include](n), sure)
	case ast.KindEval:
		r.opens(f, n, token.TextNone, analyzer.Use{Why: analyzer.UnknownCode})
	case ast.KindAssign:
		a := ast.Narrow[ast.Assign](n)
		if dim, ok := ast.As[ast.ArrayDimFetch](a.Target()); ok && r.isConfig(f, dim.Array()) {
			v := consteval.UnknownValue()
			if a.Op() == token.Equals {
				v = f.eval(a.Value())
			}
			r.setKey(f, dim.Dim(), a.Value(), v, sure)
		}
	case ast.KindUnset:
		for _, x := range ast.Narrow[ast.Unset](n).Vars().All() {
			if dim, ok := ast.As[ast.ArrayDimFetch](x); ok && r.isConfig(f, dim.Array()) {
				r.setKey(f, dim.Dim(), x, consteval.Value{}, sure)
			}
		}
	default:
		r.call(f, n, sure)
	}
}

func (r *reader) closure(f *frame, params ast.Nodes[ast.Param], body func(*frame)) {
	in := r.fork(f)
	in.later, in.bound = true, true
	for _, p := range params.All() {
		in.in.Bind(f.src.Variable(p.Var()), consteval.UnknownValue())
	}
	r.lately(func() { body(r.fork(in)) })
}

func (r *reader) include(f *frame, x ast.Include, sure bool) {
	path, ok := f.eval(x.Operand()).Text()
	if !ok {
		r.opens(f, x.Node(), token.TextNone, analyzer.Use{Kind: analyzer.UseInclude, Why: analyzer.UnknownFile})
		return
	}
	r.file(f, r.absolute(path), sure)
}

// file runs the code of a file that is there.
func (r *reader) file(f *frame, path string, sure bool) {
	if !r.exists(path) || r.framework(path) || !r.knowsConfig(path) {
		return
	}
	if r.spent() {
		r.opens(f, f.src.Tree.Program().Node(), token.TextNone, analyzer.Use{Kind: analyzer.UseInclude, Why: analyzer.UnknownFile})
		return
	}
	src, err := r.code.read(path)
	if err != nil {
		r.fail(err)
		return
	}
	r.depth++
	r.runs++
	defer func() { r.depth-- }()
	in := r.enter(src, f.self, f.object, f.later)
	r.stmts(in, src.Tree.Program().Stmts(), sure)
}

func (r *reader) fail(err error) {
	if r.failed == nil {
		r.failed = err
	}
}

// ranBody is a body with the class of its $this.
type ranBody struct {
	path   string
	at     uint32
	object string
}

// run runs the body of a function or method with arguments.
func (r *reader) run(from *frame, at ast.Node, m codex.Member, self, object string, args arguments, sure bool) {
	path := m.File().Path()
	src, err := r.code.read(path)
	if err != nil {
		r.fail(err)
		return
	}
	n, ok := src.declared(m.NameSpan().Start)
	params, body := signature(n)
	if !ok || body.IsNil() {
		return
	}
	key := ranBody{path, m.NameSpan().Start, object}
	if r.idle[key] {
		return
	}
	if r.spent() {
		r.opens(from, at, token.TextNone, analyzer.Use{Class: self, Name: m.Name(), Why: analyzer.UnknownBody})
		return
	}
	r.depth++
	r.runs++
	decided, did := r.decided, r.did
	r.decided = false
	f := r.enter(src, self, object, from.later)
	args.bind(f, params)
	r.stmts(f, body.Stmts(), sure)
	if !r.decided && r.did == did {
		r.idle[key] = true
	}
	r.decided = r.decided || decided
	r.depth--
}

// spent tells that code calls itself without an end that is known, or in more ways than can be
// followed.
func (r *reader) spent() bool { return r.depth >= maxDepth || r.runs >= maxRuns }

func signature(n ast.Node) (ast.Nodes[ast.Param], ast.Block) {
	switch n.Kind() {
	case ast.KindMethod:
		m := ast.Narrow[ast.Method](n)
		return m.Params(), m.Body()
	case ast.KindFunctionDecl:
		fn := ast.Narrow[ast.FunctionDecl](n)
		return fn.Params(), fn.Body()
	}
	return ast.Nodes[ast.Param]{}, ast.Block{}
}

// arguments are what a call gives, by position and by name. The parameters that a call that is
// not known gives are unknown.
type arguments struct {
	values []consteval.Value
	named  map[string]consteval.Value
	partly bool
}

func (f *frame) arguments(list ast.ArgList) arguments {
	var out arguments
	for _, arg := range list.Args().All() {
		switch {
		case arg.Unpack() || arg.Placeholder():
			out.partly = true
		case !arg.Name().IsNil():
			if out.named == nil {
				out.named = map[string]consteval.Value{}
			}
			out.named[arg.Name().Span().Text(f.src.Src)] = f.eval(arg.Value())
		case out.partly:
		default:
			out.values = append(out.values, f.eval(arg.Value()))
		}
	}
	return out
}

func (a arguments) bind(f *frame, params ast.Nodes[ast.Param]) {
	for i, p := range params.All() {
		name := f.src.Variable(p.Var())
		v := consteval.UnknownValue()
		given, ok := a.named[name]
		switch {
		case p.Variadic():
		case i < len(a.values):
			v = a.values[i]
		case ok:
			v = given
		case !a.partly && !p.Default().IsNil():
			v = f.eval(p.Default())
		}
		f.in.Bind(name, v)
	}
}

// unknownKeys gives how the keys of an array begin that are not known.
func (f *frame) unknownKeys(a ast.Array) []string {
	var out []string
	for _, item := range a.Items().All() {
		if item.IsNil() || !item.Unpack() && item.Key().IsNil() {
			continue
		}
		if item.Unpack() {
			out = append(out, token.TextNone)
			continue
		}
		if _, ok := f.eval(item.Key()).StringCast(); !ok {
			out = append(out, f.prefix(item.Key()))
		}
	}
	return out
}

// prefix gives the text that a computed key is known to begin with.
func (f *frame) prefix(x ast.Expr) string {
	if text, ok := f.eval(x).StringCast(); ok {
		return text
	}
	if b, ok := ast.As[ast.Binary](x); ok && b.Op() == token.Dot {
		return f.prefix(b.Left())
	}
	s, ok := ast.As[ast.InterpolatedString](x)
	if !ok {
		return token.TextNone
	}
	var b strings.Builder
	for _, part := range s.Parts().All() {
		text := part.Span().Text(f.src.Src)
		if part.Kind() != ast.KindStringPart {
			var known bool
			if text, known = f.eval(part).StringCast(); !known {
				break
			}
		}
		b.WriteString(text)
	}
	return b.String()
}

// member gives a constant, a property or the result of a call that a body reads.
func (r *reader) member(f *frame, m consteval.Member) (consteval.Value, bool) {
	class := m.Class
	switch {
	case class == token.TextNone || strings.EqualFold(class, token.TextStatic):
		class = f.object
	case strings.EqualFold(class, token.TextSelf):
		class = f.self
	case strings.EqualFold(class, token.TextParent):
		k, _ := r.code.codebase.Class(f.self)
		class = k.Decl().Parent()
	}
	if m.Kind == consteval.MemberConstant && strings.EqualFold(m.Name, token.TextClass) {
		return consteval.StringValue(class), class != token.TextNone
	}
	k, ok := r.code.codebase.Class(class)
	if !ok || r.depth == maxDepth {
		return consteval.Value{}, false
	}
	r.depth++
	defer func() { r.depth-- }()
	switch m.Kind {
	case consteval.MemberConstant:
		if look, ok := k.Constant(m.Name); ok {
			return r.constant(k, look)
		}
	case consteval.MemberProperty, consteval.MemberStaticProperty:
		if look, ok := k.Property(m.Name); ok && !r.assigns(k, m.Name) {
			return r.initial(k, look)
		}
	default:
		if look, ok := k.Method(m.Name); ok && !r.framework(look.Member().File().Path()) {
			return r.result(k, look, arguments{values: slices.Clone(m.Args)})
		}
	}
	return consteval.Value{}, false
}

func (r *reader) constant(k codex.Class, look codex.Lookup) (consteval.Value, bool) {
	m := look.Member()
	if r.code.codebase.Builtin(m.File()) {
		return m.Value().ScalarValue()
	}
	return r.initialOf(k, look, func(n ast.Node) ast.Expr {
		item, _ := ast.As[ast.ConstItem](n)
		return item.Value()
	})
}

func (r *reader) initial(k codex.Class, look codex.Lookup) (consteval.Value, bool) {
	return r.initialOf(k, look, func(n ast.Node) ast.Expr {
		item, _ := ast.As[ast.PropertyItem](n)
		return item.Default()
	})
}

func (r *reader) initialOf(k codex.Class, look codex.Lookup, value func(ast.Node) ast.Expr) (consteval.Value, bool) {
	src, err := r.code.read(look.Member().File().Path())
	if err != nil {
		return consteval.Value{}, false
	}
	n, ok := src.declared(look.Member().NameSpan().Start)
	if !ok {
		return consteval.Value{}, false
	}
	x := value(n)
	if x.IsNil() {
		return consteval.Value{}, false
	}
	f := r.enter(src, r.selfOf(k, look.Declaring()), k.Name(), false)
	return f.eval(x), true
}

// assigns tells whether the code of a class or of what it is built on gives a property another
// value.
func (r *reader) assigns(k codex.Class, property string) bool {
	for above := range k.Ancestors() {
		if r.assignsIn(above, k.Name(), property) {
			return true
		}
	}
	return r.assignsIn(k.Decl(), k.Name(), property)
}

func (r *reader) assignsIn(k codex.ClassLike, object, property string) bool {
	path := k.File().Path()
	if r.framework(path) || r.code.codebase.Builtin(k.File()) {
		return false
	}
	src, err := r.code.read(path)
	if err != nil {
		return true
	}
	found := false
	uses := r.code.inspected(src, object)
	ast.Walk(src.Tree.Program(), func(n ast.Node) bool {
		found = found || slices.ContainsFunc(uses.Uses(n.ID()), func(u analyzer.Use) bool {
			return (u.Kind == analyzer.UseWrite || u.Kind == analyzer.UseUnset) && (u.Name == property || !u.Known())
		})
		return !found
	})
	return found
}

// result gives what a method returns that only assigns variables before it does.
func (r *reader) result(k codex.Class, look codex.Lookup, args arguments) (consteval.Value, bool) {
	src, err := r.code.read(look.Member().File().Path())
	if err != nil {
		return consteval.Value{}, false
	}
	n, ok := src.declared(look.Member().NameSpan().Start)
	params, body := signature(n)
	if !ok || body.IsNil() {
		return consteval.Value{}, false
	}
	f := r.enter(src, r.selfOf(k, look.Declaring()), k.Name(), false)
	args.bind(f, params)
	for _, s := range body.Stmts().All() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return f.eval(ret.Value()), !ret.Value().IsNil()
		}
		if s.Kind() != ast.KindExprStmt {
			return consteval.Value{}, false
		}
		f.in.Exec(s)
	}
	return consteval.Value{}, false
}
