package session

import (
	"context"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Doing is what running a piece of code may do, and what it goes by. That the code comes to an
// end is taken for granted.
type Doing struct {
	// Effects are as Session.Effects gives them.
	Effects []Effect
	// Reads and Writes are the variables of the code around it, without the $.
	Reads, Writes []string
	// Throws are the classes of what throw statements throw in it, also where it catches them.
	Throws []string
	// Raises tells that PHP itself may warn, which an error handler gets to see, or throw an
	// Error, or that what is thrown is not known. A handler is taken to change nothing that the
	// code goes by.
	Raises bool
	// Leaves tells that the code may go on elsewhere than behind it, as with return, that it
	// yields, or that it declares something.
	Leaves bool
	// pinned tells of code that yields or declares something, which has to stay where it is.
	pinned bool
	// unnamed tells of variables that are read or written without their name.
	unnamed bool
	// refers are those of the variables that other names may be bound to.
	refers []string
}

// Nothing tells whether the code can be left out where nobody takes its result.
func (d Doing) Nothing() bool { return len(d.Writes) == 0 && !d.stops() && !d.does(changes) }

// Swaps tells whether the code can change places with the next, which runs right after it. Where it
// may not get to its end, what the next goes by counts as known only because it did.
func (d Doing) Swaps(next Doing) bool {
	if d.pinned || next.pinned || next.stops() && !d.Nothing() || d.stops() && (!next.Nothing() || d.guards(next)) {
		return false
	}
	return !d.disturbs(next) && !next.disturbs(d)
}

// guards tells whether the code and the next go by the same thing.
func (d Doing) guards(next Doing) bool {
	return slices.ContainsFunc(d.Reads, func(name string) bool { return slices.Contains(next.Reads, name) }) ||
		slices.ContainsFunc(d.Effects, func(mine Effect) bool {
			return slices.ContainsFunc(next.Effects, func(e Effect) bool { return e.Kind == EffectRead && e.Use.Name == mine.Use.Name })
		})
}

// stops tells whether what follows may not run.
func (d Doing) stops() bool {
	return d.Raises || d.Leaves || len(d.Throws) > 0 || d.does(func(k EffectKind) bool { return k == EffectExit || k == EffectUnknown })
}

func (d Doing) does(is func(EffectKind) bool) bool {
	return slices.ContainsFunc(d.Effects, func(e Effect) bool { return is(e.Kind) })
}

func changes(k EffectKind) bool { return k != EffectRead }

// anywhere tells of the effects that may be on anything which is not a variable of the code.
func anywhere(k EffectKind) bool {
	return k == EffectBuiltin || k == EffectInclude || k == EffectUnknown
}

func onShared(k EffectKind) bool { return k == EffectShare || k == EffectWrite || anywhere(k) }

// disturbs tells whether the code may change what the other goes by, or what the other changes.
func (d Doing) disturbs(other Doing) bool {
	if d.unnamed && len(other.Reads)+len(other.Writes) > 0 || other.unnamed && len(d.Writes) > 0 {
		return true
	}
	for _, name := range d.Writes {
		if slices.Contains(other.Writes, name) || slices.Contains(other.Reads, name) {
			return true
		}
	}
	if len(d.refers) > 0 && (other.does(onShared) || d.writesReferred() && (len(other.refers) > 0 || len(other.Effects) > 0)) {
		return true
	}
	return slices.ContainsFunc(d.Effects, func(mine Effect) bool {
		return slices.ContainsFunc(other.Effects, func(theirs Effect) bool { return mine.meets(theirs) })
	})
}

func (d Doing) writesReferred() bool {
	return slices.ContainsFunc(d.refers, func(name string) bool { return slices.Contains(d.Writes, name) })
}

// meets tells whether the order of two effects matters.
func (e Effect) meets(other Effect) bool {
	switch {
	case anywhere(e.Kind) || anywhere(other.Kind):
		return true
	case e.Kind == EffectWrite:
		return (other.Kind == EffectRead || other.Kind == EffectWrite) && other.Use.Name == e.Use.Name
	case e.Kind == EffectRead:
		return other.Kind == EffectWrite && other.Use.Name == e.Use.Name
	}
	return e.Kind == other.Kind
}

// Doings answers what code of one file may do. It keeps what it had to look at in other files for
// the next question, and is not for use by several goroutines at once.
type Doings struct {
	codeInspection
	path string
	seen Inspection
}

// Doings asks about the code of a file as the session found it with Inspect or InspectUses. It is
// good until the session is updated.
func (s *Session) Doings(path string, seen Inspection) *Doings {
	d := &Doings{codeInspection: newCodeInspection(s), path: path, seen: seen}
	d.codeInspection.seen[path] = seen
	return d
}

// Of gives what running some expressions or statements may do that stand in one function or in the
// file itself. They and all that they call are gone through, also by what PHP does without a call
// being written: it warns, throws an Error, and loads the files of classes. The error is that of
// ctx, which ends the search.
func (d *Doings) Of(ctx context.Context, code ...ast.Node) (Doing, error) {
	return d.ask(ctx, false, code)
}

// Nothing tells whether that does nothing, as Doing.Nothing does, without looking further than to
// the first thing that it does.
func (d *Doings) Nothing(ctx context.Context, code ...ast.Node) (bool, error) {
	does, err := d.ask(ctx, true, code)
	return err == nil && does.Nothing(), err
}

func (d *Doings) ask(ctx context.Context, whether bool, code []ast.Node) (Doing, error) {
	does := &Doing{}
	w := effectWalk{codeInspection: d.codeInspection, known: map[effectKey]bool{}, queued: map[ranCode]bool{}, judged: does, members: map[ranCode]codex.Member{}, whether: whether}
	d.s.Read(func(in Declarations) {
		for _, n := range code {
			own := &ownCode{root: runsIn(d.seen.Tree, n)}
			own.note(n, d.seen.Src)
			does.Leaves, does.pinned = does.Leaves || own.leaves, does.pinned || own.pinned
			w.goThrough(n, ranCode{path: d.path, at: own.root.Span()}, d.seen, in, own)
		}
	})
	if err := w.finish(ctx); err != nil {
		return Doing{}, err
	}
	does.Effects = w.effects
	return *does, nil
}

// runsIn gives the function, closure or hook whose variables a node has, or the program.
func runsIn(tree *ast.File, n ast.Node) ast.Node {
	in := tree.Program().Node()
	ast.Covering(tree, n.Span(), func(around ast.Node) bool {
		if around.ID() == n.ID() {
			return false
		}
		switch around.Kind() {
		case ast.KindFunctionDecl, ast.KindMethod, ast.KindClosure, ast.KindPropertyHook:
			in = around
		}
		return true
	})
	return in
}

// ownCode is the code that is asked about itself, whose variables are those of what is around it.
type ownCode struct {
	root           ast.Node
	leaves, pinned bool
	// shared are the variables of the root that may be bound to others, and items tells that an
	// array may hold a reference.
	shared map[string]bool
	items  bool
}

func (o *ownCode) note(code ast.Node, src string) {
	o.shared = map[string]bool{}
	share := func(e ast.Expr) {
		for e.Kind() == ast.KindArrayDimFetch {
			e, o.items = ast.Narrow[ast.ArrayDimFetch](e).Array(), true
		}
		if v, ok := ast.As[ast.Variable](e); ok {
			o.shared[ast.VariableName(src, v)] = true
		}
	}
	ast.Walk(o.root, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindParam:
			if p := ast.Narrow[ast.Param](n); p.ByRef() {
				share(p.Var().Expr())
			}
		case ast.KindClosureUse:
			if use := ast.Narrow[ast.ClosureUse](n); use.ByRef() {
				share(use.Var().Expr())
			}
		case ast.KindAssign:
			if as := ast.Narrow[ast.Assign](n); as.ByRef() {
				share(as.Target())
				share(as.Value())
			}
		case ast.KindArrayItem:
			if item := ast.Narrow[ast.ArrayItem](n); item.ByRef() {
				o.items = true
				share(item.Value())
			}
		case ast.KindForeach:
			if loop := ast.Narrow[ast.Foreach](n); loop.ByRef() {
				o.items = true
				share(loop.Value())
				share(loop.Subject())
			}
		case ast.KindStaticVar:
			share(ast.Narrow[ast.StaticVar](n).Var().Expr())
		case ast.KindGlobal:
			for _, v := range ast.Narrow[ast.Global](n).Vars().All() {
				share(v)
			}
		}
		return true
	})
	o.follow(code, 0)
}

// follow finds what leads out of the code, which breaks are in a loop of its own and which not.
func (o *ownCode) follow(n ast.Node, loops int) {
	switch n.Kind() {
	case ast.KindClosure, ast.KindArrowFunction:
		return
	case ast.KindWhile, ast.KindDoWhile, ast.KindFor, ast.KindForeach, ast.KindSwitch:
		loops++
	case ast.KindBreak, ast.KindContinue:
		levels := ast.Narrow[ast.Break](n).Levels
		if n.Kind() == ast.KindContinue {
			levels = ast.Narrow[ast.Continue](n).Levels
		}
		o.leaves = o.leaves || loops == 0 || !levels().IsNil()
	case ast.KindReturn, ast.KindGoto:
		o.leaves = true
	case ast.KindLabel, ast.KindYield, ast.KindYieldFrom, ast.KindDeclare, ast.KindHaltCompiler, ast.KindNamespace, ast.KindUse, ast.KindConst,
		ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl:
		o.leaves, o.pinned = true, true
	}
	ast.Children(n, func(c ast.Node) { o.follow(c, loops) })
}

// access is how code gets to a variable, a property or an item.
type access uint8

const (
	accessRead access = iota
	// accessTest is by isset(), empty() and ??, which do not mind if it is not there.
	accessTest
	accessWrite
	// accessItem is of an array, an item of which is written.
	accessItem
	// accessUpdate is by an operator such as += and ++.
	accessUpdate
)

func (d *Doing) note(names *[]string, name string) {
	if !slices.Contains(*names, name) {
		*names = append(*names, name)
	}
}

func (d *Doing) variable(own *ownCode, name string, how access) {
	if name == token.TextThis || token.IsSuperglobal(name) {
		return
	}
	if how != accessWrite {
		d.note(&d.Reads, name)
	}
	if how >= accessWrite {
		d.note(&d.Writes, name)
	}
	if own.root.Kind() == ast.KindProgram || own.shared[name] || own.items && how != accessWrite {
		d.note(&d.refers, name)
	}
}

// judge looks for what PHP may do at the nodes of some code that runs beside its effects.
type judge struct {
	*Doing
	checker *types.Checker
	// own is nil for code that is called.
	own *ownCode
	how map[ast.NodeID]access
	// names are of a function or a class, and not of a constant.
	names map[ast.NodeID]bool
}

func newJudge(d *Doing, in Declarations, own *ownCode) *judge {
	return &judge{Doing: d, checker: types.NewChecker(in), own: own, how: map[ast.NodeID]access{}, names: map[ast.NodeID]bool{}}
}

// reach notes how the parts of an expression are got to that is tested or written.
func (j *judge) reach(e ast.Expr, how access) {
	for !e.IsNil() {
		j.how[e.ID()] = how
		switch e.Kind() {
		case ast.KindArrayDimFetch:
			e = ast.Narrow[ast.ArrayDimFetch](e).Array()
			if how != accessTest {
				how = accessItem
			}
		case ast.KindPropertyFetch:
			if how != accessTest {
				return
			}
			e = ast.Narrow[ast.PropertyFetch](e).Object()
		case ast.KindArray, ast.KindList:
			for _, item := range codex.Destructured(e).All() {
				if !item.IsNil() {
					j.reach(item.Value(), how)
				}
			}
			return
		default:
			return
		}
	}
}

func (j *judge) node(e effectSite) {
	n := e.node
	switch n.Kind() {
	case ast.KindVariable:
		j.reads(e, ast.Narrow[ast.Variable](n))
		return
	case ast.KindClosureUse:
		if use := ast.Narrow[ast.ClosureUse](n); use.ByRef() {
			j.how[use.Var().ID()] = accessUpdate
		}
		return
	case ast.KindThrow:
		j.throws(e, ast.Narrow[ast.Throw](n).Operand())
		return
	}
	if !j.quiet(e) {
		j.Raises = true
	}
}

func (j *judge) reads(e effectSite, v ast.Variable) {
	if j.names[v.ID()] {
		return
	}
	how := j.how[v.ID()]
	name := ast.VariableName(e.seen.Src, v)
	if j.own != nil {
		j.variable(j.own, name, how)
	}
	if (how == accessRead || how == accessUpdate) && name != token.TextThis && !e.seen.Set(v.ID()) {
		j.Raises = true
	}
}

// closure notes what making one reads: what it binds, and each variable of an arrow function.
func (j *judge) closure(e effectSite) {
	if c, ok := ast.As[ast.Closure](e.node); ok {
		for _, use := range c.Uses().All() {
			how := accessRead
			if use.ByRef() {
				how = accessUpdate
			} else if !e.seen.Set(use.Var().ID()) {
				j.Raises = true
			}
			if j.own != nil {
				j.variable(j.own, ast.VariableName(e.seen.Src, use.Var()), how)
			}
		}
		return
	}
	if j.own == nil {
		return
	}
	ast.Walk(e.node, func(n ast.Node) bool {
		if v, ok := ast.As[ast.Variable](n); ok {
			j.variable(j.own, ast.VariableName(e.seen.Src, v), accessRead)
		}
		return true
	})
}

func (j *judge) throws(e effectSite, thrown ast.Expr) {
	native := e.seen.NativeTypeOf(thrown.ID())
	if native.IsNil() || e.seen.Beside(thrown.ID()) {
		j.Raises = true
		return
	}
	for atom := range native.Atoms() {
		if class := atom.Class(); atom.Kind() == types.KindNamed && e.in.Extends(class, token.TextThrowable) {
			j.note(&j.Throws, class)
		} else {
			j.Raises = true
		}
	}
}

// body looks at what the code that is called gives, which PHP holds against its declaration.
func (j *judge) body(root ast.Node, of codex.Member, e effectSite) {
	returns := of.Native()
	body := ast.BodyOf(root)
	if returns.IsNil() || body.Kind() != ast.KindBlock || ast.HasYield(body) {
		return
	}
	switch returns.Kind() {
	case types.KindVoid, types.KindNever:
		return
	}
	stmts := ast.Narrow[ast.Block](body).Stmts()
	ends := stmts.Len() > 0 && phpedit.Ends(stmts.At(stmts.Len()-1).Node())
	for r := range ast.Returns(body) {
		ends = ends && !r.Value().IsNil() && j.accepted(e, returns, r.Value())
	}
	if !ends {
		j.Raises = true
	}
}
