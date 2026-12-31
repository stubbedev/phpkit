package session

import (
	"context"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Throws gives the classes of what may leave a function or method of the project, as
// analyzer.Result.Throws does, and goes into the code of the project that it runs and that
// does not say what it throws, into every override of a method. Of code that runs itself again
// it is not known, so what runs it is open. The error is that of ctx, which ends the search.
func (s *Session) Throws(ctx context.Context, m codex.Member) (classes []string, extent analyzer.ThrowsExtent, err error) {
	w := throwWalk{codeInspection: newCodeInspection(s), done: ctx.Err, known: map[ranCode]leaves{}}
	left := w.leaving(codeOf(m, false))
	if err := ctx.Err(); err != nil {
		return nil, analyzer.ThrowsOpen, err
	}
	return left.classes, left.extent, nil
}

// leaves is what may leave a body.
type leaves struct {
	classes []string
	extent  analyzer.ThrowsExtent
}

func (l *leaves) add(class string) {
	if !slices.Contains(l.classes, class) {
		l.classes = append(l.classes, class)
	}
}

// throwWalk knows a body as open until it is through with it. It goes no further once done
// gives an error.
type throwWalk struct {
	codeInspection
	done  func() error
	known map[ranCode]leaves
}

func (w *throwWalk) leaving(code ranCode) leaves {
	if known, ok := w.known[code]; ok {
		return known
	}
	w.known[code] = leaves{}
	if w.done() != nil {
		return leaves{}
	}
	seen, ok := w.inspected(code.path)
	if !ok {
		return leaves{}
	}
	body := bodyOf(codeAt(seen, code))
	if body.IsNil() {
		return leaves{}
	}
	classes, extent, unstated := seen.ThrowsBesides(body.ID())
	left := leaves{classes: classes, extent: extent}
	for _, ran := range unstated {
		w.adds(&left, thrownWithin{path: code.path, seen: seen, body: body, node: seen.Tree.Node(ran.Node)}, ran.Use)
	}
	w.known[code] = left
	return left
}

// thrownWithin is a node of a body that code throws at.
type thrownWithin struct {
	path       string
	seen       Inspection
	body, node ast.Node
}

func (w *throwWalk) adds(left *leaves, at thrownWithin, use analyzer.Use) {
	caught := at.caught()
	var runs runCode
	w.s.Read(func(in Declarations) { runs = codeRunBy(use, at, in) })
	thrown := leaves{classes: runs.throws, extent: analyzer.ThrowsAll}
	if runs.open {
		thrown.extent = analyzer.ThrowsOpen
	}
	for _, code := range runs.code {
		by := w.leaving(code)
		thrown.classes, thrown.extent = append(thrown.classes, by.classes...), min(thrown.extent, by.extent)
	}
	w.s.Read(func(in Declarations) {
		catches := func(class string) bool {
			return slices.ContainsFunc(caught, func(by string) bool { return by == class || in.Extends(class, by) })
		}
		if catches(token.TextThrowable) {
			return
		}
		left.extent = min(left.extent, thrown.extent)
		for _, class := range thrown.classes {
			if !catches(class) {
				left.add(class)
			}
		}
	})
}

// runCode is the code that a use may run, and what the tags of overrides say. Open tells that
// it may be other code too.
type runCode struct {
	code   []ranCode
	throws []string
	open   bool
}

func codeRunBy(use analyzer.Use, at thrownWithin, in Declarations) (runs runCode) {
	if use.Closure != 0 {
		return runCode{code: []ranCode{{path: at.path, at: at.seen.Tree.Node(use.Closure).Span()}}}
	}
	of, ok := use.Declared(in)
	if !ok {
		return runCode{open: true}
	}
	if accessor, ok := use.Hook(); ok {
		return hooksRunBy(use.Class, of.Member, accessor, in)
	}
	bodiless := of.Class != (codex.ClassLike{}) && (of.Member.Flags()&symbols.Abstract != 0 || of.Class.Kind() == symbols.Interface)
	if !bodiless {
		runs.code = append(runs.code, codeOf(of.Member, false))
	}
	if use.Class == token.TextNone || runsNamed(at.node, at.seen.Src) {
		return runs
	}
	overrides, all := in.Overrides(use.Class, symbols.Method, use.Name)
	runs.open = !all || bodiless && len(overrides) == 0
	for _, look := range overrides {
		if m := look.Member(); m.Flags()&symbols.Abstract == 0 {
			runs.override(m)
		}
	}
	return runs
}

var hooksDeclared = map[string]codex.StatedFlags{token.TextHookGet: codex.GetHook, token.TextHookSet: codex.SetHook}

// hooksRunBy gives a hook of a property, and those that subclasses give it.
func hooksRunBy(class string, property codex.Member, accessor string, in Declarations) (runs runCode) {
	add := func(p codex.Member) {
		code := codeOf(p, false)
		code.hook = accessor
		if p.Stated()&hooksDeclared[accessor] != 0 && !slices.Contains(runs.code, code) {
			runs.code = append(runs.code, code)
		}
	}
	add(property)
	subtypes, all := in.Subtypes(class)
	for _, sub := range subtypes {
		if look, ok := sub.Property(property.Name()); ok {
			add(look.Member())
		}
	}
	runs.open = !all
	return runs
}

func (r *runCode) override(m codex.Member) {
	tagged := false
	for t := range m.Throws() {
		tagged = true
		for atom := range t.Atoms() {
			switch atom.Kind() {
			case types.KindVoid, types.KindNever:
			case types.KindNamed:
				r.throws = append(r.throws, atom.Class())
			default:
				r.open = true
			}
		}
	}
	if !tagged {
		r.code = append(r.code, codeOf(m, false))
	}
}

// caught gives the classes that the code around a node catches.
func (t thrownWithin) caught() (classes []string) {
	at := t.node.Span()
	ast.Walk(t.body, func(n ast.Node) bool {
		if span := n.Span(); at.Start < span.Start || at.End > span.End {
			return false
		}
		if try, ok := ast.As[ast.Try](n); ok && t.within(try.Body().Node()) {
			for _, c := range try.Catches().All() {
				for _, name := range c.Types().All() {
					if r, ok := t.seen.Names.Lookup(name.ID()); ok {
						classes = append(classes, r.Name)
					}
				}
			}
		}
		return n.ID() != t.node.ID()
	})
	return classes
}

func (t thrownWithin) within(n ast.Node) bool {
	return n.Span().Start <= t.node.Span().Start && t.node.Span().End <= n.Span().End
}

// bodyOf gives what analyzer.Result.Throws knows a function, method, closure or hook by.
func bodyOf(code ast.Node) ast.Node {
	if code.IsNil() {
		return code
	}
	switch code.Kind() {
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](code).Body().Node()
	case ast.KindMethod:
		return ast.Narrow[ast.Method](code).Body().Node()
	case ast.KindPropertyHook:
		return ast.Narrow[ast.PropertyHook](code).Body()
	case ast.KindClosure:
		return ast.Narrow[ast.Closure](code).Body().Node()
	case ast.KindArrowFunction:
		return ast.Narrow[ast.ArrowFunction](code).Body().Node()
	}
	return ast.Node{}
}
