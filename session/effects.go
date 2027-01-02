package session

import (
	"context"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type EffectKind uint8

const (
	// EffectRead is of a property, whose value may change between two calls.
	EffectRead EffectKind = iota
	EffectWrite
	// EffectPrint is of echo, print and text outside PHP.
	EffectPrint
	// EffectShare is of a global or static variable.
	EffectShare
	EffectExit
	// EffectBuiltin is of a function or method of PHP that is not builtins.Effectless.
	EffectBuiltin
	// EffectInclude is of a file, which declares what is in it. The effects of its code follow.
	EffectInclude
	// EffectUnknown is of code that is not known, which may do anything.
	EffectUnknown
	effectKinds
)

const (
	textEffectRead    = "reads"
	textEffectWrite   = "writes"
	textEffectPrint   = "prints"
	textEffectShare   = "shares a variable"
	textEffectExit    = "exits"
	textEffectBuiltin = "runs"
	textEffectInclude = "includes"
	textEffectUnknown = "runs unknown code"
)

var effectKindTexts = [effectKinds]string{
	EffectRead: textEffectRead, EffectWrite: textEffectWrite, EffectPrint: textEffectPrint, EffectShare: textEffectShare,
	EffectExit: textEffectExit, EffectBuiltin: textEffectBuiltin, EffectInclude: textEffectInclude, EffectUnknown: textEffectUnknown,
}

func (k EffectKind) String() string { return effectKindTexts[k] }

// Effect is one thing that running a function may do besides giving its result. Use names
// the property, the builtin or the file, where there is one. Path and Node tell where it was seen
// first, which may be in a function that is called.
type Effect struct {
	Kind EffectKind
	Use  analyzer.Use
	Path string
	Node ast.NodeID
}

// Effects gives what running a function or method of the project may do, by itself and by
// all it calls: one Effect for each property, builtin and file, and one of each other kind. A
// method runs what the classes of the project override. None means that only its result
// tells that it ran, and what it throws, which analyzer.Result.Throws gives. What a
// constructor does to its new object is no effect of new. A parameter that is taken by
// reference is written, which its symbols.ByRef flag tells. The error is that of ctx, which ends the search.
func (s *Session) Effects(ctx context.Context, m codex.Member) ([]Effect, error) {
	w := effectWalk{codeInspection: newCodeInspection(s), known: map[effectKey]bool{}, queued: map[ranCode]bool{}}
	w.run(codeOf(m, false))
	if err := w.finish(ctx); err != nil {
		return nil, err
	}
	return w.effects, nil
}

// finish goes through the code that is queued, and through what that runs.
func (w *effectWalk) finish(ctx context.Context) error {
	for len(w.queue) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w.whether && (!w.judged.Nothing() || slices.ContainsFunc(w.effects, func(e Effect) bool { return changes(e.Kind) })) {
			return nil
		}
		next := w.queue[0]
		w.queue = w.queue[1:]
		w.follow(next)
	}
	return nil
}

type effectKey struct {
	kind        EffectKind
	class, name string
}

// ranCode is a function, a closure or a hook that runs, or the code of a whole file. Fresh
// tells that its $this is new.
type ranCode struct {
	path  string
	at    ast.Span
	hook  string
	fresh bool
	whole bool
}

func codeOf(m codex.Member, fresh bool) ranCode {
	return ranCode{path: m.File().Path(), at: m.Span(), fresh: fresh}
}

// codeInspection keeps the inspections of the files whose code a walk goes through.
type codeInspection struct {
	s    *Session
	seen map[string]Inspection
}

func newCodeInspection(s *Session) codeInspection {
	return codeInspection{s: s, seen: map[string]Inspection{}}
}

func (c codeInspection) inspected(path string) (Inspection, bool) {
	if seen, ok := c.seen[path]; ok {
		return seen, true
	}
	seen, err := c.s.InspectUses(path)
	if err != nil {
		return Inspection{}, false
	}
	c.seen[path] = seen
	return seen, true
}

type effectWalk struct {
	codeInspection
	known   map[effectKey]bool
	queued  map[ranCode]bool
	queue   []ranCode
	effects []Effect
	// judged is told of what else the code does, for Doings, and members are the declarations
	// of the code that runs, for what PHP holds its result against.
	judged  *Doing
	members map[ranCode]codex.Member
	// whether tells that the walk is over once the code does something.
	whether bool
}

// runMember runs the code of a function or method.
func (w *effectWalk) runMember(m codex.Member, fresh bool) {
	code := codeOf(m, fresh)
	if w.judged != nil {
		w.members[code] = m
	}
	w.run(code)
}

func (w *effectWalk) run(code ranCode) {
	if !w.queued[code] {
		w.queued[code] = true
		w.queue = append(w.queue, code)
	}
}

func (w *effectWalk) add(e Effect) {
	key := effectKey{kind: e.Kind, class: e.Use.Class, name: e.Use.Name}
	if !w.known[key] {
		w.known[key] = true
		w.effects = append(w.effects, e)
	}
}

func (w *effectWalk) follow(code ranCode) {
	seen, ok := w.inspected(code.path)
	if !ok {
		w.add(Effect{Kind: EffectUnknown, Path: code.path})
		return
	}
	root := codeAt(seen, code)
	if root.IsNil() {
		w.add(Effect{Kind: EffectUnknown, Path: code.path})
		return
	}
	w.s.Read(func(in Declarations) { w.goThrough(root, code, seen, in, nil) })
}

// goThrough notes what some code does that runs as a part of other code, or as the whole of it. Own
// is for that which is asked about itself.
func (w *effectWalk) goThrough(root ast.Node, code ranCode, seen Inspection, in Declarations, own *ownCode) {
	var judge *judge
	if w.judged != nil {
		judge = newJudge(w.judged, in, own)
	}
	ast.WalkOwnCode(root, func(n ast.Node) bool {
		e := effectSite{effectWalk: w, code: code, seen: seen, in: in, node: n}
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl:
			if n.ID() != root.ID() || own != nil {
				if judge != nil {
					judge.node(e)
				}
				return false
			}
		case ast.KindAttributeGroup:
			return false
		}
		e.note()
		if judge != nil {
			judge.node(e)
		}
		return true
	})
	if m, ok := w.members[code]; ok && own == nil {
		judge.body(root, m, effectSite{effectWalk: w, code: code, seen: seen, in: in, node: root})
	}
}

// codeAt gives the node of the code that runs.
func codeAt(seen Inspection, code ranCode) (found ast.Node) {
	if code.whole {
		return seen.Tree.Program().Node()
	}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if span := n.Span(); span.Start > code.at.Start && code.hook == token.TextNone || span.End < code.at.Start || span.Start > code.at.End {
			return false
		}
		switch n.Kind() {
		case ast.KindFunctionDecl, ast.KindMethod, ast.KindClosure, ast.KindArrowFunction:
			if n.Span() == code.at {
				found = n
			}
		case ast.KindPropertyHook:
			hook := ast.Narrow[ast.PropertyHook](n)
			if code.hook != token.TextNone && hook.Span().Start >= code.at.Start && hook.Span().End <= code.at.End && token.EqualFoldASCII(hook.Name().Span().Text(seen.Src), code.hook) {
				found = n
			}
		}
		return found.IsNil()
	})
	return found
}

type effectSite struct {
	*effectWalk
	code ranCode
	seen Inspection
	in   Declarations
	node ast.Node
}

func (e effectSite) effect(kind EffectKind, use analyzer.Use) {
	e.add(Effect{Kind: kind, Use: use, Path: e.code.path, Node: e.node.ID()})
}

func (e effectSite) note() {
	switch e.node.Kind() {
	case ast.KindEcho, ast.KindPrint, ast.KindInlineHTML:
		e.effect(EffectPrint, analyzer.Use{})
	case ast.KindExit:
		e.effect(EffectExit, analyzer.Use{})
	case ast.KindGlobal, ast.KindStatic:
		e.effect(EffectShare, analyzer.Use{})
	case ast.KindVariable:
		if token.IsSuperglobal(ast.VariableName(e.seen.Src, ast.Narrow[ast.Variable](e.node))) {
			e.effect(EffectShare, analyzer.Use{})
		}
	case ast.KindParam:
		if p := ast.Narrow[ast.Param](e.node); p.Modifiers().Len() > 0 && !e.code.fresh {
			class, _ := e.seen.Scan.Around(p.Span().Start)
			e.effect(EffectWrite, analyzer.Use{Class: class.Name(), Name: ast.VariableName(e.seen.Src, p.Var())})
		}
	case ast.KindInterpolatedString:
		if ast.Narrow[ast.InterpolatedString](e.node).Token() == token.Backtick {
			e.effect(EffectUnknown, analyzer.Use{})
		}
	}
	for _, use := range e.seen.Uses(e.node.ID()) {
		switch use.Kind {
		case analyzer.UseRead, analyzer.UseTest:
			e.property(EffectRead, use)
		case analyzer.UseWrite, analyzer.UseUnset:
			e.property(EffectWrite, use)
		case analyzer.UseCall, analyzer.UseImplicitCall, analyzer.UseRelease:
			e.call(use)
		case analyzer.UseInclude:
			e.include(use)
		}
	}
}

func (e effectSite) include(use analyzer.Use) {
	if !use.Known() {
		e.effect(EffectUnknown, analyzer.Use{})
		return
	}
	e.effect(EffectInclude, analyzer.Use{Kind: use.Kind, Name: use.Name})
	e.run(ranCode{path: use.Name, whole: true})
}

func (e effectSite) property(kind EffectKind, use analyzer.Use) {
	if !use.Known() {
		e.effect(EffectUnknown, analyzer.Use{})
		return
	}
	if p, ok := ast.As[ast.PropertyFetch](e.node); ok && e.code.fresh && codex.IsThis(p.Object(), e.seen.Src) {
		return
	}
	e.effect(kind, analyzer.Use{Class: use.Class, Name: use.Name})
}

func (e effectSite) call(use analyzer.Use) {
	if use.Closure != 0 {
		e.run(ranCode{path: e.code.path, at: e.seen.Tree.Node(use.Closure).Span()})
		return
	}
	of, ok := use.Declared(e.in)
	switch {
	case !ok:
		e.effect(EffectUnknown, analyzer.Use{})
	case of.Member.File().Path() == builtins.Path:
		if !e.effectless(use, of) {
			e.effect(EffectBuiltin, analyzer.Use{Class: use.Class, Name: use.Name})
		}
	case use.Class == token.TextNone:
		e.runMember(of.Member, false)
	default:
		e.method(use, of)
	}
}

// effectless tells whether a builtin does nothing but give its result: also the
// constructor of an exception, which only fills its new object.
func (e effectSite) effectless(use analyzer.Use, of analyzer.Declared) bool {
	if use.Class == token.TextNone {
		return builtins.Effectless(use.Name)
	}
	return of.Member.Name() == token.TextConstructor && e.in.Extends(use.Class, token.TextThrowable)
}

func (e effectSite) method(use analyzer.Use, of analyzer.Declared) {
	if hook, ok := use.Hook(); ok {
		code := codeOf(of.Member, false)
		code.hook = hook
		e.run(code)
		return
	}
	bodiless := of.Member.Flags()&symbols.Abstract != 0 || of.Class.Kind() == symbols.Interface
	if !bodiless {
		e.runMember(of.Member, e.node.Kind() == ast.KindNew && of.Member.Name() == token.TextConstructor)
	}
	if runsNamed(e.node, e.seen.Src) {
		return
	}
	overrides, all := e.in.Overrides(use.Class, symbols.Method, use.Name)
	for _, look := range overrides {
		if m := look.Member(); m.Flags()&symbols.Abstract == 0 {
			e.runMember(m, false)
		}
	}
	if !all || bodiless && len(overrides) == 0 {
		e.effect(EffectUnknown, analyzer.Use{})
	}
}

// runsNamed tells whether a node uses a member of the very class it names, not of a
// subclass.
func runsNamed(node ast.Node, src string) bool {
	var class ast.Expr
	switch node.Kind() {
	case ast.KindNew:
		class = ast.Narrow[ast.New](node).Class()
		if class.IsNil() {
			return true
		}
	case ast.KindStaticCall:
		class = ast.Narrow[ast.StaticCall](node).Class()
	case ast.KindStaticPropertyFetch:
		class = ast.Narrow[ast.StaticPropertyFetch](node).Class()
	case ast.KindClassConstFetch:
		class = ast.Narrow[ast.ClassConstFetch](node).Class()
	default:
		return false
	}
	return class.Kind() == ast.KindConstFetch && !token.EqualFoldASCII(class.Span().Text(src), token.TextStatic)
}
