package session

import (
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const renderingGrain = 16

// renders knows which files render the templates of the project, and what they pass to them.
type renders struct {
	names *frameworkNames
	// functions are those that render a template, and adding the methods that pass it more
	// variables, in lower case.
	functions, adding map[string]struct{}

	mu sync.Mutex
	// named are the names that a file may render, by what is written in it.
	named map[string][]string
	// by are the files that may render a name, once somebody asked since the last change.
	by map[string][]string
	// passed is what a file passes, until that may be something else.
	passed map[passingOf]*passing
}

// passingOf is the code of a file, read with what is passed to it or without.
type passingOf struct {
	file string
	bare bool
}

// passing is what the code of a file passes to templates, read for who asks first.
type passing struct {
	once  sync.Once
	calls []renderingCall
}

type renderingCall struct {
	template string
	// scoped tells that what is set where the call is, is passed too.
	scoped bool
	passed []analyzer.Variable
}

func newRenders(names *frameworkNames) *renders {
	r := &renders{names: names, functions: map[string]struct{}{}, adding: map[string]struct{}{}, named: map[string][]string{}, passed: map[passingOf]*passing{}}
	for of, takers := range names.takers {
		if slices.ContainsFunc(takers, func(t taker) bool { return t.rendering.Renders }) {
			r.functions[of.Name] = struct{}{}
		}
	}
	for _, name := range names.Adding {
		r.adding[token.ToLowerASCII(name)] = struct{}{}
	}
	return r
}

// drop forgets what a file renders.
func (r *renders) drop(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.named, hostfs.Key(path))
	r.forget(path)
	r.by = nil
}

// renew has the code of a file read again for what it passes.
func (r *renders) renew(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forget(path)
}

func (r *renders) forget(path string) {
	key := hostfs.Key(path)
	delete(r.passed, passingOf{file: key})
	delete(r.passed, passingOf{file: key, bare: true})
}

func (r *renders) of(key passingOf) *passing {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.passed[key]
	if !ok {
		p = &passing{}
		r.passed[key] = p
	}
	return p
}

// written gives the names that a file may render, sorted.
func (r *renders) written(in analyzer.Input) []string {
	var found []string
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		if !r.mayRender(n, in.Src) {
			return true
		}
		for _, arg := range ast.ArgsOf(n).Args().All() {
			if text, ok := ast.StringValue(arg.Value(), in.Src); ok {
				found = append(found, text)
			}
		}
		return true
	})
	slices.Sort(found)
	return slices.Compact(found)
}

// mayRender tells whether a call is of something named as what renders a template. Of which
// class it is, only the types tell.
func (r *renders) mayRender(n ast.Node, src string) bool {
	if n.Kind() == ast.KindNew {
		_, constructed := r.functions[token.TextConstructor]
		return constructed
	}
	name, ok := calledName(n, src)
	if !ok {
		return false
	}
	_, renders := r.functions[name]
	return renders
}

// calledName gives the name that a call writes, without its namespace and in lower case.
func calledName(n ast.Node, src string) (string, bool) {
	var name ast.Expr
	switch n.Kind() {
	case ast.KindCall:
		name = ast.Narrow[ast.Call](n).Callee()
	case ast.KindMethodCall:
		name = ast.Narrow[ast.MethodCall](n).Name()
	case ast.KindStaticCall:
		name = ast.Narrow[ast.StaticCall](n).Name()
	default:
		return token.TextNone, false
	}
	return token.ToLowerASCII(lexer.LastSegment(name.Span().Text(src))), true
}

// renderers gives the files that may render a template of a name, sorted. The session is locked
// for reading.
func (s *Session) renderers(name string) []string {
	r := s.renders
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.by == nil {
		s.readRendered()
		r.by = map[string][]string{}
		for _, path := range s.sorted() {
			for _, name := range r.named[hostfs.Key(path)] {
				r.by[name] = append(r.by[name], path)
			}
		}
	}
	return r.by[name]
}

// readRendered reads the files of which it is not known what they may render.
func (s *Session) readRendered() {
	var unread []*file
	for key, id := range s.at {
		if _, known := s.renders.named[key]; !known {
			unread = append(unread, &s.files[id])
		}
	}
	found := make([][]string, len(unread))
	parallel.For(len(unread), renderingGrain, func(int) func(int) {
		return func(i int) { found[i] = s.renders.written(unread[i].input) }
	})
	for i, f := range unread {
		s.renders.named[hostfs.Key(f.path)] = found[i]
	}
}

// renderedBy gives the templates that a file may render, if anybody asked for what is passed to
// them. The session is locked for writing.
func (s *Session) renderedBy(path string) (templates []string) {
	id, held := s.at[hostfs.Key(path)]
	if !held || len(s.renders.named) == 0 {
		return nil
	}
	names := s.renders.written(s.files[id].input)
	if len(names) == 0 {
		return nil
	}
	for _, id := range s.at {
		f := &s.files[id]
		if f.input.Tree.Template != nil && slices.ContainsFunc(s.names.ofTemplate(f.path), func(name string) bool { return slices.Contains(names, name) }) {
			templates = append(templates, f.path)
		}
	}
	return templates
}

// ofTemplate gives the names that a template is rendered by.
func (n *frameworkNames) ofTemplate(path string) (names []string) {
	for _, source := range n.Files {
		if source.Kind != naming.View {
			continue
		}
		// A view has the name of its path, so nothing is read that could fail.
		_ = source.Read(path, nil, func(name string, _ ast.Span) { names = append(names, name) })
	}
	return names
}

// withPassed adds to a template the variables that all who render it pass. Those it rests on.
func (s *Session) withPassed(in analyzer.Input) analyzer.Input {
	if in.Tree.Template == nil || len(s.renders.functions) == 0 {
		return in
	}
	path := in.Scan.Path()
	arena := types.NewArena()
	var passed []analyzer.Variable
	var again [][]analyzer.Variable
	calls := 0
	for _, name := range s.names.ofTemplate(path) {
		for _, by := range s.renderers(name) {
			for _, call := range s.passedBy(by, s.renderedFrom(path, by)) {
				switch {
				case call.template != name:
				case call.scoped && by == path:
					again = append(again, call.passed)
				case calls == 0:
					passed, calls = slices.Clone(call.passed), 1
				default:
					passed = slices.DeleteFunc(passed, func(v analyzer.Variable) bool { return !passes(call.passed, v.Name) })
					joinPassed(arena, passed, call.passed)
				}
			}
			s.asks(path, by, analyzer.AskBodies)
		}
	}
	// A template that renders itself passes on what it does not set.
	for _, own := range again {
		joinPassed(arena, passed, own)
	}
	arena.Freeze()
	in.Passed = passed
	return in
}

func passes(all []analyzer.Variable, name string) bool {
	return slices.ContainsFunc(all, func(v analyzer.Variable) bool { return v.Name == name })
}

// joinPassed adds to the types of variables those that others of the same name have.
func joinPassed(arena *types.Arena, to, others []analyzer.Variable) {
	for i := range to {
		for _, other := range others {
			if other.Name == to[i].Name {
				to[i].Type = arena.Union(arena.Import(to[i].Type), arena.Import(other.Type))
			}
		}
	}
}

// renderedFrom tells whether a template renders a file, itself or by another one. What is passed
// to that file rests on the template, which cannot rest on it in turn.
func (s *Session) renderedFrom(template, file string) bool {
	seen := map[string]struct{}{}
	for next := []string{file}; len(next) > 0; {
		at := next[len(next)-1]
		next = next[:len(next)-1]
		if at == template {
			return true
		}
		if _, ok := seen[at]; ok {
			continue
		}
		seen[at] = struct{}{}
		if f, err := s.file(at); err != nil || f.input.Tree.Template == nil {
			continue
		}
		for _, name := range s.names.ofTemplate(at) {
			next = append(next, s.renderers(name)...)
		}
	}
	return false
}

// passedBy reads the code of a file for what it passes to templates, bare without what is passed
// to that.
func (s *Session) passedBy(path string, bare bool) []renderingCall {
	p := s.renders.of(passingOf{file: hostfs.Key(path), bare: bare})
	p.once.Do(func() {
		f, err := s.file(path)
		if err != nil {
			return
		}
		in := f.input
		if !bare {
			in = s.withPassed(in)
		}
		seen := s.inspected(in, (*analyzer.Analyzer).InspectUses)
		reader := passingReader{names: s.names, adding: s.renders.adding, seen: seen, in: s.codebase, arena: types.NewArena(), added: map[ast.NodeID][]ast.MethodCall{}}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			reader.call(n)
			return true
		})
		reader.arena.Freeze()
		p.calls = reader.calls
	})
	return p.calls
}

type passingReader struct {
	names  *frameworkNames
	adding map[string]struct{}
	seen   Inspection
	in     Declarations
	arena  *types.Arena
	// added are the calls on what another gives that pass more variables, the last one first.
	added map[ast.NodeID][]ast.MethodCall
	// statement is the last one that began.
	statement ast.NodeID
	calls     []renderingCall
}

func (r *passingReader) call(n ast.Node) {
	if _, ok := ast.As[ast.Stmt](n); ok {
		r.statement = n.ID()
	}
	if m, ok := ast.As[ast.MethodCall](n); ok {
		added := r.added[n.ID()]
		if name, _ := calledName(n, r.seen.Src); r.adds(name) {
			added = append(slices.Clip(added), m)
		}
		if len(added) > 0 {
			r.added[m.Object().ID()] = added
		}
	}
	args := ast.ArgsOf(n).Args()
	for i, arg := range args.All() {
		name, ok := ast.StringValue(arg.Value(), r.seen.Src)
		if !ok {
			continue
		}
		t, by, ok := r.names.taking(r.seen, r.in, n, i)
		if !ok || !t.rendering.Renders {
			continue
		}
		call := renderingCall{template: name, scoped: t.rendering.Scope != naming.ScopeNone}
		r.addScope(&call, t.rendering.Scope)
		if at := t.rendering.Variables; at > 0 {
			for j := range args.All() {
				if parameterOf(by, r.seen.Src, args, j) == at {
					r.addItems(&call, r.seen.TypeOf(args.At(j).Value().ID()))
				}
			}
		}
		for _, more := range slices.Backward(r.added[n.ID()]) {
			r.addMore(&call, more)
		}
		r.calls = append(r.calls, call)
	}
}

// addScope adds the variables that are set where a call is, or at the end of the file.
func (r *passingReader) addScope(to *renderingCall, scope naming.Scope) {
	at := r.statement
	switch scope {
	case naming.ScopeNone:
		return
	case naming.ScopeOfEnd:
		for st := range r.seen.Tree.Program().TopLevel() {
			at = st.ID()
		}
	}
	held, _ := r.seen.Variables(at)
	for _, v := range held {
		if !slices.Contains(r.names.Shared, v.Name) {
			r.add(to, v.Name, v.Type)
		}
	}
}

func (r *passingReader) adds(method string) bool {
	_, ok := r.adding[method]
	return ok
}

// addMore adds what a method is given: a name and a value, or an array.
func (r *passingReader) addMore(to *renderingCall, by ast.MethodCall) {
	args := by.Args().Args()
	if args.Len() == 0 {
		return
	}
	first := r.seen.TypeOf(args.At(0).Value().ID())
	if name, ok := first.StringValue(); ok && args.Len() > 1 {
		r.add(to, name, r.seen.TypeOf(args.At(1).Value().ID()))
		return
	}
	r.addItems(to, first)
}

// addItems adds the items of an array that has them by known names.
func (r *passingReader) addItems(to *renderingCall, array types.Type) {
	if array.Kind() != types.KindShape {
		return
	}
	for item := range array.Elems() {
		if name, ok := item.Key().StringValue(); ok && !item.Optional() {
			r.add(to, name, item.Value())
		}
	}
}

func (r *passingReader) add(to *renderingCall, name string, value types.Type) {
	if value.IsNil() {
		value = r.arena.Mixed(types.MixedAny)
	}
	passed := analyzer.Variable{Name: name, Type: r.arena.GeneralizeTemplateArgument(r.arena.Import(value))}
	if at := slices.IndexFunc(to.passed, func(v analyzer.Variable) bool { return v.Name == name }); at >= 0 {
		to.passed[at] = passed
		return
	}
	to.passed = append(to.passed, passed)
}
