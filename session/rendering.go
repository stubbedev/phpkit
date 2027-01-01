package session

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unique"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	// computedMark stands for what is not known of a name. No file has it in its own.
	computedMark = "\x00"
)

// renders knows which files render the templates of the project, and what they pass to them.
type renders struct {
	names *frameworkNames
	// functions are those that render a template, with the kinds of its name, and adding the methods
	// that pass it more variables, in lower case.
	functions map[string][]naming.Kind
	adding    map[string]struct{}

	mu sync.Mutex
	// named are the names that a file may render, by what is written in it. Files that render nothing are not there.
	named map[string][]templateName
	// by are the files that render a name, once somebody asked, and computed the names among these that code computes.
	by       map[templateName][]string
	computed map[templateName]naming.Pattern
	// passed is what a file passes, until that may be something else.
	passed map[passingOf]*passing
}

// templateName is that of a view, or of the component that a template is. One that code computes has its computedMark
// between how it begins and ends.
type templateName struct {
	kind naming.Kind
	text string
}

func (n templateName) compare(other templateName) int {
	return cmp.Or(cmp.Compare(n.kind, other.kind), cmp.Compare(n.text, other.text))
}

func (n templateName) isComputed() bool { return strings.Contains(n.text, computedMark) }

// pattern gives what a name that code computes may be.
func (n templateName) pattern() (names naming.Pattern, computed bool) {
	begins, ends, computed := strings.Cut(n.text, computedMark)
	return naming.Pattern{Begins: begins, Ends: ends}, computed
}

// mayBe tells whether what is written as the name of a template may be that of one.
func (n templateName) mayBe(name templateName) bool {
	if n == name {
		return true
	}
	names, computed := n.pattern()
	return computed && n.kind == name.kind && names.Has(name.text)
}

// textOfName gives the text of a templateName as far as the code tells it. One that begins with something else may be of any
// template, which tells nothing.
func textOfName(x ast.Expr, src string) (string, bool) {
	name := writtenIn(x, src)
	if !name.Computed {
		return name.Begins, true
	}
	return name.Begins + computedMark + name.Ends, name.Begins != token.TextNone
}

func writtenIn(x ast.Expr, src string) naming.Written {
	if text, ok := ast.StringValue(x, src); ok {
		return naming.Whole(text)
	}
	if b, ok := ast.As[ast.Binary](x); ok && b.Op() == token.Dot {
		return writtenIn(b.Left(), src).Then(writtenIn(b.Right(), src))
	}
	s, ok := ast.As[ast.InterpolatedString](x)
	if !ok {
		return naming.Written{Computed: true}
	}
	name := naming.Whole(token.TextNone)
	for _, part := range s.Parts().All() {
		next := naming.Written{Computed: true}
		if part.Kind() != ast.KindStringPart {
			next = writtenIn(part, src)
		} else if text, ok := consteval.StringPartText(part, src); ok {
			next = naming.Whole(text)
		}
		name = name.Then(next)
	}
	return name
}

// passingOf is the code of a file, read with what is passed to it or without.
type passingOf struct {
	file string
	bare bool
}

func passingsOf(path string) [2]passingOf {
	key := hostfs.Key(path)
	return [...]passingOf{{file: key}, {file: key, bare: true}}
}

// passing is what the code of a file passes to templates, read for who asks first.
type passing struct {
	once sync.Once
	// read tells that it is known.
	read  atomic.Bool
	calls []renderingCall
	// defaults are what the variables of a template hold where nothing is passed.
	defaults []analyzer.Variable
	// set are the variables that a template sets itself, whatever is passed.
	set []string
	// required are the variables that a template names as what it takes, with no default.
	required []string
}

type renderingCall struct {
	template templateName
	// scoped tells that what is set where the call is, is passed too.
	scoped bool
	passed []analyzer.Variable
	// open tells that more may be passed than is known.
	open bool
}

func newRenders(names *frameworkNames) *renders {
	r := &renders{names: names, functions: map[string][]naming.Kind{}, adding: map[string]struct{}{}, named: map[string][]templateName{}, passed: map[passingOf]*passing{}}
	for of, takers := range names.takers {
		for _, t := range takers {
			if name := lexer.LastSegment(of.Name); t.Rendering.Renders && !slices.Contains(r.functions[name], t.Kind) {
				r.functions[name] = append(r.functions[name], t.Kind)
			}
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
	key := hostfs.Key(path)
	if r.by != nil {
		for _, name := range r.named[key] {
			r.by[name] = slices.DeleteFunc(slices.Clone(r.by[name]), func(by string) bool { return hostfs.Same(by, path) })
			if len(r.by[name]) == 0 {
				delete(r.by, name)
				delete(r.computed, name)
			}
		}
	}
	delete(r.named, key)
	r.forget(path)
}

// find has the index know which files may render a name.
func (r *renders) find(name templateName, paths []string) {
	r.by[name] = paths
	if names, computed := name.pattern(); computed {
		r.computed[name] = names
	}
}

func (r *renders) forget(path string) {
	for _, of := range passingsOf(path) {
		delete(r.passed, of)
	}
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

// reader gives what reads the names that a file may render while its tree is at hand, or none in a project that renders nothing.
func (r *renders) reader() func(analyzer.Input) []templateName {
	if len(r.functions)+len(r.names.tags) == 0 && !slices.ContainsFunc(r.names.Owners, func(o naming.Owner) bool { return o.Views != nil }) {
		return nil
	}
	return r.written
}

// written gives the names that a file may render, sorted, with texts that do not hold on to that of the file.
func (r *renders) written(in analyzer.Input) []templateName {
	var found []templateName
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		kinds := r.mayRender(n, in.Src)
		if len(kinds) == 0 {
			return true
		}
		for _, arg := range argsOf(n).All() {
			if text, ok := textOfName(arg.Value(), in.Src); ok {
				for _, kind := range kinds {
					found = append(found, templateName{kind, text})
				}
			}
		}
		return true
	})
	for tag := range r.names.tagsOf(in.Tree, in.Src) {
		found = append(found, templateName{naming.Component, componentOf(tag, in.Src)})
	}
	for _, owner := range r.names.Owners {
		if owner.Views == nil || in.Scan == nil {
			continue
		}
		for class := range in.Scan.Classes() {
			for _, view := range owner.Views(class.Name()) {
				found = append(found, templateName{naming.View, view})
			}
		}
	}
	slices.SortFunc(found, templateName.compare)
	found = slices.Clip(slices.Compact(found))
	for i := range found {
		found[i].text = unique.Make(found[i].text).Value()
	}
	return found
}

// mayRender gives the kinds of the names that a call takes if it is of something named as what
// renders a template. Of which class it is, only the types tell.
func (r *renders) mayRender(n ast.Node, src string) []naming.Kind {
	if n.Kind() == ast.KindNew || n.Kind() == ast.KindAttribute {
		return r.functions[token.TextConstructor]
	}
	name, _ := calledName(n, src)
	return r.functions[name]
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
	case ast.KindTemplateUse:
		name = ast.Narrow[ast.TemplateUse](n).Name()
	default:
		return token.TextNone, false
	}
	return token.ToLowerASCII(lexer.LastSegment(name.Span().Text(src))), true
}

// renderers gives the files that may render a template of a name, sorted. The session is locked
// for reading.
func (s *Session) renderers(name templateName) []string {
	r := s.renders
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.by == nil {
		r.by, r.computed = map[templateName][]string{}, map[templateName]naming.Pattern{}
		for _, path := range s.sorted() {
			for _, name := range r.named[hostfs.Key(path)] {
				r.find(name, append(r.by[name], path))
			}
		}
	}
	by := r.by[name]
	for computed, names := range r.computed {
		if computed.kind == name.kind && names.Has(name.text) {
			for _, path := range r.by[computed] {
				by = appendSorted(by, path)
			}
		}
	}
	return by
}

// appendSorted gives sorted paths with one more, and leaves those that it is given as they are.
func appendSorted(paths []string, path string) []string {
	at, has := slices.BinarySearch(paths, path)
	if has {
		return paths
	}
	return slices.Insert(slices.Clip(paths), at, path)
}

// writtenBy gives the names that a file may render.
func (s *Session) writtenBy(path string) []templateName {
	s.renders.mu.Lock()
	defer s.renders.mu.Unlock()
	return s.renders.named[hostfs.Key(path)]
}

// has takes what an analysed file may render, which was written in it.
func (r *renders) has(path string, rendered []templateName) {
	if len(rendered) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.named[hostfs.Key(path)] = rendered
	if r.by != nil {
		for _, name := range rendered {
			r.find(name, appendSorted(r.by[name], path))
		}
	}
}

// renderedAnew gives the templates that a file may render by a name that it did not have before. All others asked for what it
// passes.
func (s *Session) renderedAnew(written, before []templateName) (templates []string) {
	names := slices.DeleteFunc(slices.Clone(written), func(name templateName) bool {
		_, had := slices.BinarySearchFunc(before, name, templateName.compare)
		return had
	})
	if len(names) == 0 {
		return nil
	}
	named, seen := s.listing().templates(), map[string]struct{}{}
	for _, name := range names {
		templates = appendNew(templates, seen, named[name])
	}
	if computed := slices.DeleteFunc(names, func(name templateName) bool { return !name.isComputed() }); len(computed) > 0 {
		for _, name := range slices.SortedFunc(maps.Keys(named), templateName.compare) {
			if slices.ContainsFunc(computed, func(written templateName) bool { return written.mayBe(name) }) {
				templates = appendNew(templates, seen, named[name])
			}
		}
	}
	return slices.DeleteFunc(templates, func(path string) bool { return !s.isTemplate(path) })
}

// isTemplate tells whether a path is that of a template which is analysed.
func (s *Session) isTemplate(path string) bool {
	f, err := s.file(path)
	return err == nil && f.body.template
}

// ofTemplates gives the templates among some files by the names that they are rendered by.
func (n *frameworkNames) ofTemplates(paths []string) map[templateName][]string {
	named := map[templateName][]string{}
	for _, path := range paths {
		for _, name := range n.ofTemplate(path) {
			named[name] = append(named[name], path)
		}
	}
	return named
}

// ofTemplate gives the names that a template is rendered by.
func (n *frameworkNames) ofTemplate(path string) (names []templateName) {
	var kind naming.Kind
	said := naming.Said{Add: func(name string, _ ast.Span) { names = append(names, templateName{kind, name}) }}
	for i := range n.Files {
		source := &n.Files[i]
		if !source.Templates {
			continue
		}
		kind = source.Kind
		// A template has the name of its path, so nothing is read that could fail.
		_ = source.Read(path, nil, &said)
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
	var defaults []analyzer.Variable
	var set []string
	if s.names.declaresVariables(in.Src) {
		own := s.passedBy(path, true)
		defaults, set = own.defaults, own.set
	}
	var surely, perhaps []renderingCall
	var again [][]analyzer.Variable
	var some []string
	for _, name := range s.names.ofTemplate(path) {
		for _, by := range s.renderers(name) {
			for _, call := range s.passedBy(by, s.renderedFrom(path, by)).calls {
				switch {
				case !call.template.mayBe(name):
				case call.scoped && by == path:
					again = append(again, call.passed)
				case call.template.isComputed():
					perhaps = append(perhaps, call)
				default:
					surely = append(surely, call)
				}
			}
			s.keepAsk(&s.asked.passed, path, by)
		}
	}
	if len(surely) == 0 {
		surely, perhaps = perhaps, nil
	}
	for i, call := range surely {
		for _, v := range call.passed {
			some = append(some, v.Name)
		}
		given := call.held(arena, defaults)
		if i == 0 {
			passed = slices.Clone(given)
			continue
		}
		passed = slices.DeleteFunc(passed, func(v analyzer.Variable) bool { return !passes(given, v.Name) })
		joinPassed(arena, passed, given)
	}
	// What is passed by a computed name to a template that others name may be meant for another one: what it lacks tells
	// nothing, nor does what it has more. A template that renders itself passes on what it does not set.
	for _, call := range perhaps {
		joinPassed(arena, passed, call.held(arena, defaults))
	}
	for _, own := range again {
		joinPassed(arena, passed, own)
	}
	arena.Freeze()
	// Of what may be anything no more is known than of what nobody passes.
	in.Passed = slices.DeleteFunc(passed, func(v analyzer.Variable) bool {
		return v.Type.Kind() == types.KindMixed || slices.Contains(set, v.Name)
	})
	in.Unsettled = slices.DeleteFunc(some, func(name string) bool { return passes(in.Passed, name) })
	return in
}

// declaresVariables tells whether a source may call a function that says something of the variables
// of a template.
func (n *frameworkNames) declaresVariables(src string) bool {
	mentioned := func(function string) bool { return strings.Contains(src, function) }
	return slices.ContainsFunc(n.Defaults, mentioned) || slices.ContainsFunc(n.Setting, mentioned)
}

// held gives what a template with defaults holds after the call, as far as that is known.
func (c renderingCall) held(arena *types.Arena, defaults []analyzer.Variable) []analyzer.Variable {
	if c.open {
		return c.passed
	}
	return withDefaults(arena, c.passed, defaults)
}

// withDefaults gives what a template that has defaults holds after a call: the default where
// that passes nothing, or null.
func withDefaults(arena *types.Arena, passed, defaults []analyzer.Variable) []analyzer.Variable {
	if len(defaults) == 0 {
		return passed
	}
	held := slices.Clone(passed)
	for _, d := range defaults {
		at := slices.IndexFunc(held, func(v analyzer.Variable) bool { return v.Name == d.Name })
		if at < 0 {
			held = append(held, d)
			continue
		}
		held[at].Type = notNullOr(arena, held[at].Type, d.Type)
	}
	return held
}

// notNullOr gives the type of $a ?? $b.
func notNullOr(arena *types.Arena, t, otherwise types.Type) types.Type {
	var set []types.Type
	for atom := range t.Atoms() {
		if atom.Kind() != types.KindNull {
			set = append(set, arena.Import(atom))
		}
	}
	if len(set) == t.NumAtoms() {
		return t
	}
	return arena.Union(append(set, arena.Import(otherwise))...)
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
		if !s.isTemplate(at) {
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
func (s *Session) passedBy(path string, bare bool) *passing {
	p := s.renders.of(passingOf{file: hostfs.Key(path), bare: bare})
	p.once.Do(func() {
		f, err := s.file(path)
		if err != nil {
			return
		}
		in := f.input()
		if !bare {
			in = s.withPassed(in)
		}
		seen := s.pool.inspected(in, (*analyzer.Analyzer).InspectUnchecked)
		reader := passingReader{names: s.names, adding: s.renders.adding, seen: seen, in: s.codebase, arena: types.NewArena(), added: map[ast.NodeID][]ast.MethodCall{}, at: map[ast.Span]ast.NodeID{}}
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			reader.call(n)
			return true
		})
		reader.tags()
		reader.shown()
		reader.arena.Freeze()
		p.calls, p.defaults, p.set, p.required = reader.calls, reader.defaults, reader.set, reader.required
		p.read.Store(true)
	})
	return p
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
	// at are the expressions that a tag may pass, by their place.
	at       map[ast.Span]ast.NodeID
	calls    []renderingCall
	defaults []analyzer.Variable
	set      []string
	required []string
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
	args := argsOf(n)
	if e, ok := ast.As[ast.Switch](n); ok && r.seen.Tree.Template != nil {
		r.at[e.Subject().OuterSpan()] = e.Subject().ID()
	}
	if u, ok := ast.As[ast.TemplateUse](n); ok && u.Use() == token.TemplateTag {
		for _, arg := range args.All() {
			r.at[arg.Value().OuterSpan()] = arg.Value().ID()
		}
	}
	if name, ok := calledName(n, r.seen.Src); ok && args.Len() > 0 {
		of := r.seen.TypeOf(args.At(0).Value().ID())
		switch {
		case slices.Contains(r.names.Defaults, name):
			var defaults renderingCall
			r.addItems(&defaults, of)
			r.defaults = append(r.defaults, defaults.passed...)
			r.required = append(r.required, listedTexts(of)...)
		case slices.Contains(r.names.Setting, name):
			r.set = append(r.set, namedVariables(of)...)
		}
	}
	for i, arg := range args.All() {
		name, ok := textOfName(arg.Value(), r.seen.Src)
		if !ok {
			continue
		}
		t, by, ok := r.names.taking(r.seen, r.in, n, i)
		if !ok || !t.Rendering.Renders {
			continue
		}
		call := renderingCall{template: templateName{t.Kind, name}, scoped: t.Rendering.Scope != naming.ScopeNone}
		if call.scoped = call.scoped && !r.closes(t.Rendering, by); call.scoped {
			r.addScope(&call, t.Rendering.Scope)
		}
		if at := t.Rendering.Variables; at > 0 {
			for j := range args.All() {
				if by.parameter(j) == at {
					r.addItems(&call, r.seen.TypeOf(args.At(j).Value().ID()))
				}
			}
		}
		for _, more := range slices.Backward(r.added[n.ID()]) {
			r.addMore(&call, more)
		}
		r.addOwn(&call, n)
		if t.Rendering.Returned {
			r.returned(call, n)
			continue
		}
		r.calls = append(r.calls, call)
	}
}

// listedTexts gives the texts that an array has without a key.
func listedTexts(array types.Type) (texts []string) {
	if array.Kind() != types.KindShape {
		return nil
	}
	for item := range array.Elems() {
		if text, ok := item.Value().StringValue(); ok && item.Key().Kind() == types.KindIntLit {
			texts = append(texts, text)
		}
	}
	return texts
}

// returned adds a call for each return of the method that has an attribute.
func (r *passingReader) returned(call renderingCall, attribute ast.Node) {
	_, method := r.seen.Scan.Around(attribute.Span().Start)
	if method == (codex.Member{}) {
		return
	}
	ast.Walk(r.seen.Tree.Program(), func(n ast.Node) bool {
		if at := n.Span(); at.End <= method.Span().Start || at.Start >= method.Span().End {
			return false
		}
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl, ast.KindClassDecl:
			return n.Span().Start < method.Span().Start
		case ast.KindReturn:
			one := call
			one.passed = slices.Clone(call.passed)
			if value := ast.Narrow[ast.Return](n).Value(); !value.IsNil() {
				r.addItems(&one, r.seen.TypeOf(value.ID()))
			}
			r.calls = append(r.calls, one)
		}
		return true
	})
}

// closes tells whether a call says that nothing of its scope is passed.
func (r *passingReader) closes(rendering naming.Rendering, by given) bool {
	for i, arg := range by.args.All() {
		if rendering.Closing != token.TextNone {
			if text, ok := r.seen.TypeOf(arg.Value().ID()).StringValue(); ok && text == rendering.Closing {
				return true
			}
		}
		if rendering.Scoping > 0 && by.parameter(i) == rendering.Scoping && r.seen.TypeOf(arg.Value().ID()).Kind() == types.KindFalse {
			return true
		}
	}
	return false
}

// addOwn adds what the object that renders passes of itself.
func (r *passingReader) addOwn(to *renderingCall, by ast.Node) {
	if len(r.names.Owners) == 0 {
		return
	}
	decl, method := r.seen.Scan.Around(by.Span().Start)
	if decl == (codex.ClassLike{}) || method == (codex.Member{}) {
		return
	}
	class, ok := r.in.Class(decl.Name())
	if !ok {
		return
	}
	for _, owner := range r.names.Owners {
		if class.Extends(owner.Class) && slices.Contains(owner.Methods, token.ToLowerASCII(method.Name())) {
			r.addMembers(to, owner, class)
		}
	}
}

func (r *passingReader) addMembers(to *renderingCall, owner naming.Owner, class codex.Class) {
	for member := range class.Members() {
		if t, ok := owner.Passes(r.arena, class, member); ok {
			r.add(to, member.Name(), t)
		}
	}
}

// shown adds the views of classes that have no method to give what is rendered.
func (r *passingReader) shown() {
	for _, owner := range r.names.Owners {
		if owner.Views == nil {
			continue
		}
		for decl := range r.seen.Scan.Classes() {
			views := owner.Views(decl.Name())
			if len(views) == 0 {
				continue
			}
			class, ok := r.in.Class(decl.Name())
			if !ok || !class.Extends(owner.Class) || slices.ContainsFunc(owner.Methods, func(method string) bool { _, has := class.Method(method); return has }) {
				continue
			}
			for _, view := range views {
				call := renderingCall{template: templateName{naming.View, view}}
				r.addMembers(&call, owner, class)
				r.calls = append(r.calls, call)
			}
		}
	}
}

// namedVariables gives the variable that a string names, or those of an array, by the keys or else
// by the values.
func namedVariables(of types.Type) (names []string) {
	if name, ok := of.StringValue(); ok {
		return []string{name}
	}
	if of.Kind() != types.KindShape {
		return nil
	}
	for item := range of.Elems() {
		if name, ok := item.Key().StringValue(); ok {
			names = append(names, name)
		} else if name, ok := item.Value().StringValue(); ok {
			names = append(names, name)
		}
	}
	return names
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

// tags adds what the markup of a template renders.
func (r *passingReader) tags() {
	for tag := range r.names.tagsOf(r.seen.Tree, r.seen.Src) {
		if slices.ContainsFunc(tag.Classes, r.declares) {
			continue
		}
		call := renderingCall{template: templateName{naming.Component, componentOf(tag, r.seen.Src)}, open: tag.Open}
		for _, v := range tag.Passed {
			if v.Type != nil {
				r.add(&call, v.Name, v.Type(r.arena))
			} else {
				r.add(&call, v.Name, r.seen.TypeOf(r.at[v.At]))
			}
		}
		for _, at := range tag.More {
			r.addItems(&call, r.seen.TypeOf(r.at[at]))
		}
		r.calls = append(r.calls, call)
	}
}

func (r *passingReader) declares(class string) bool {
	_, ok := r.in.Class(class)
	return ok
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
		to.open = true
		return
	}
	to.open = to.open || array.Unsealed()
	for item := range array.Elems() {
		to.open = to.open || item.Optional()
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
