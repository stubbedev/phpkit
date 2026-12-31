package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const errCallsOf = "finding what %s has a framework run: %w"

// Cause tells how code comes to use something.
type Cause uint8

const (
	// Written is of what the code says.
	Written Cause = iota
	// Implied is of what PHP does without the code writing it, as calling __toString().
	Implied
	// Framework is of what a framework does, as a plugin tells.
	Framework
	causes
)

const (
	textWritten   = "written"
	textImplied   = "implied"
	textFramework = "framework"
)

var causeTexts = [causes]string{Written: textWritten, Implied: textImplied, Framework: textFramework}

func (c Cause) String() string { return causeTexts[c] }

func causeOf(kind analyzer.UseKind) Cause {
	if written(kind) != kind {
		return Implied
	}
	return Written
}

// framework is what a Graph knows of what frameworks run.
type framework struct {
	// told is what each file that was read tells. The rest is that of all files, once all are read.
	told map[string]toldFile
	// registered are the calls that wait for a trigger.
	registered []*registeredCall
	joined     bool
	// acting are the files that do more than declare and return something.
	acting []string
	// missing are the calls of what the project does not have.
	missing []Call
	// others are the files that are no PHP.
	others map[string]struct{}

	templates map[templateName][]string
}

type registeredCall struct {
	calling.Call
	path string
	to   Code
}

// asking is a trigger with the code that it is in.
type asking struct {
	of Symbol
	calling.Trigger
}

// frameworkFile is what a file tells of a framework.
type frameworkFile struct {
	registered []registeredCall
	asked      []asking
	acts       bool
	missing    []Call
}

// toldFile is a frameworkFile as the graph keeps it.
type toldFile struct {
	registered []registeredCall
	asked      []packedAsking
	acts       bool
	missing    []Call
}

// packedAsking is an asking that numbers its code and its subject.
type packedAsking struct {
	of, on    uint32
	at        ast.Span
	kind      calling.Kind
	certainty Certainty
}

// piece is the code of a function, a member or a class at its place.
type piece struct {
	of Symbol
	ast.Span
}

// codeAt gives the code that a place is in.
func (f *fileEdges) codeAt(at ast.Span) Symbol {
	for _, p := range slices.Backward(f.pieces) {
		if p.Start <= at.Start && at.Start < p.End {
			return p.of
		}
	}
	return Symbol{}
}

// frameworkOf reads what the plugins tell of a file, and adds what runs where it is written.
func (g *Graph) frameworkOf(f *fileEdges) (found frameworkFile) {
	s := g.s
	in := calling.Reading{
		File:   phpfile.New(f.seen.Scan.Path(), f.seen.Src, f.seen.Tree, f.seen.Names),
		Result: f.seen.Result, Scan: f.seen.Scan, Declared: f.in,
	}
	f.pairs(in)
	f.lacking(in)
	found.asked, found.acts = f.renders(g), s.templates.Of(f.path) == nil && acts(f.seen.Tree.Program())
	if s.calls.IsEmpty() {
		return found
	}
	read := f.take(s.calls, s.calls.Read(in))
	read.asked, read.acts = append(read.asked, found.asked...), found.acts
	return read
}

// take adds what runs where it is written, and gives the rest.
func (f *fileEdges) take(rules *calling.Reader, read calling.Found) (found frameworkFile) {
	for _, gap := range read.Gaps {
		f.gap(gap)
	}
	for _, t := range read.Triggers {
		found.asked = append(found.asked, asking{f.codeAt(t.At), t})
	}
	f.calls(rules, read.Calls, &found)
	return found
}

// gap opens a place that has a framework run something that is not known. Where the project does not
// have the class that it is of, there is nothing to run.
func (f *fileEdges) gap(gap calling.Gap) {
	if gap.Class != token.TextNone {
		if _, ok := f.in.Class(gap.Class); !ok {
			return
		}
	}
	of := f.codeAt(gap.At)
	f.found.add(of, graphEdge{at: gap.At, by: Framework, kind: gap.Kind, open: analyzer.Use{Kind: analyzer.UseCallable, Why: gap.Why, Class: gap.Class}})
}

// acts tells whether a file does something as it is loaded, other than to declare or return something.
func acts(program ast.Program) (does bool) {
	ast.Walk(program, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindProgram, ast.KindNamespace, ast.KindDeclare, ast.KindBlock, ast.KindIf, ast.KindElseIf:
			return !does
		case ast.KindExprStmt, ast.KindEcho, ast.KindWhile, ast.KindDoWhile, ast.KindFor, ast.KindForeach, ast.KindSwitch, ast.KindTry, ast.KindUnset:
			does = true
		}
		return false
	})
	return does
}

// pairs leads from each array that can be a callable, as [Post::class, 'show'], to the method, as
// it may be called wherever the array gets.
func (f *fileEdges) pairs(in calling.Reading) {
	for _, pair := range f.arrays {
		of := f.codeAt(pair.Span())
		for _, h := range in.Handlers(pair.Expr()) {
			if h.Form != calling.IsMethod {
				continue
			}
			for _, to := range targets(f.in, h.Target, Code{}) {
				known := func(e packedEdge) bool {
					return pair.Span().Start <= e.at.Start && e.at.End <= pair.Span().End && f.leadsTo(&e, to)
				}
				if to.Symbol.Kind != SymbolClass && !slices.ContainsFunc(f.found.from(of).edges, known) {
					f.found.add(of, graphEdge{to: to, node: pair.ID(), at: pair.Span(), certainty: Possible})
				}
			}
		}
	}
}

// lacking leads from each call of a method that the class of the object does not have to those below
// it that do, as the object may be of one of these. Code in a closure may run on an object of any class.
func (f *fileEdges) lacking(in calling.Reading) {
	var closures []ast.Span
	binds := strings.Contains(f.seen.Src, bindsClosures)
	ast.Walk(f.seen.Tree.Program(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction:
			closures = append(closures, n.Span())
		case ast.KindPropertyFetch:
			if bound(n, closures) {
				f.boundProperty(ast.Narrow[ast.PropertyFetch](n), binds)
			}
		}
		if _, ok := in.Written(n); !ok {
			return true
		}
		c, ok := in.Call(n)
		if !ok || c.Name == token.TextNone {
			return true
		}
		within := bound(n, closures)
		if binds && within && isRelative(n, f.seen.Src) {
			f.runsAny(n, c, f.having(c.Name), ByName)
		}
		if runsNamed(n, f.seen.Src) {
			return true
		}
		for _, class := range in.Lacking(c) {
			overrides := f.fan(fanKey{class: class, kind: symbols.Method, name: c.Name})
			if len(overrides.members) == 0 && within {
				f.runsAny(n, c, f.having(c.Name), ByName)
				continue
			}
			f.runsAny(n, c, overrides, Possible)
		}
		return true
	})
}

// runsAny leads from a call to some methods.
func (f *fileEdges) runsAny(n ast.Node, c calling.Called, methods *fan, certainty Certainty) {
	if len(methods.members) > 0 {
		of := f.codeAt(c.At)
		f.found.add(of, graphEdge{fan: methods, node: n.ID(), at: c.At, certainty: certainty})
	}
}

func (f *fileEdges) having(method string) *fan {
	return f.fan(fanKey{name: method, kind: symbols.Method})
}

// boundProperty opens a property of $this in a closure that the class around it lacks, or that may be of
// another class as the file binds closures.
func (f *fileEdges) boundProperty(fetch ast.PropertyFetch, binds bool) {
	name, ok := codex.PropertyName(fetch, f.seen.Src)
	if !ok || !codex.IsThis(fetch.Object(), f.seen.Src) {
		return
	}
	of := f.codeAt(fetch.Span())
	if !binds {
		k, ok := f.in.Class(of.Class)
		if !ok {
			return
		}
		if _, has := k.Property(name); has {
			return
		}
	}
	f.found.add(of, graphEdge{node: fetch.ID(), at: fetch.Name().Span(), open: analyzer.Use{Kind: analyzer.UseRead, Why: analyzer.UnknownValue, Method: name}})
}

// bindsClosures is in the name of each call that gives a closure another object: bind() and bindTo().
const bindsClosures = "bind"

// isRelative tells whether a call is on self, static or parent.
func isRelative(n ast.Node, src string) bool {
	call, ok := ast.As[ast.StaticCall](n)
	return ok && token.IsClassFetchWord(call.Class().Span().Text(src))
}

// bound tells whether code is in a closure, which may be bound to an object of another class.
func bound(n ast.Node, closures []ast.Span) bool {
	at := n.Span().Start
	return slices.ContainsFunc(closures, func(c ast.Span) bool { return c.Start <= at && at < c.End })
}

func (f *fileEdges) calls(rules *calling.Reader, calls []calling.Call, found *frameworkFile) {
	path := f.path
	for _, call := range calls {
		of := f.codeAt(call.At)
		if lacks(f.in, call.Runs) {
			runs := Symbol{Kind: SymbolMethod, Class: call.Runs.Class, Name: call.Runs.Method}
			if call.Runs.Class == token.TextNone {
				runs = Symbol{Kind: SymbolFunction, Name: call.Runs.Function}
			}
			found.missing = append(found.missing, Call{Location{path, call.At}, call.Kind, call.On, Code{Symbol: runs}, call.Certainty})
			continue
		}
		if call.Leads != nil {
			found.registered = append(found.registered, registeredCall{call, path, Code{}})
			continue
		}
		for _, to := range targets(f.in, call.Runs, Code{Symbol: of, Path: path}) {
			e := graphEdge{to: to, at: call.At, certainty: call.Certainty, by: Framework, kind: call.Kind, on: call.On}
			if call.On != (calling.Subject{}) {
				found.registered = append(found.registered, registeredCall{call, path, to})
			}
			switch {
			case call.Runs == (calling.Target{}):
			case call.Itself && call.On == (calling.Subject{}):
				f.found.itself = append(f.found.itself, f.found.pack(e))
			case call.Itself && rules.MayTrigger(call.Kind, call.On):
				e.certainty = max(e.certainty, Possible)
				f.found.itself = append(f.found.itself, f.found.pack(e))
			case !call.Itself:
				f.prefer(of, e)
			}
		}
	}
}

// lacks tells whether the project has no such method or function, though what names it takes it to
// be there.
func lacks(in Declarations, t calling.Target) bool {
	if t.Function != token.TextNone {
		_, ok := in.Function(t.Function)
		return !ok
	}
	if t.Class == token.TextNone || t.Method == token.TextNone || t.IfAny || token.EqualFoldASCII(t.Method, token.TextConstructor) {
		return false
	}
	k, ok := in.Class(t.Class)
	if !ok {
		return true
	}
	for _, method := range [...]string{t.Method, token.TextCall, token.TextCallStatic} {
		if _, ok := k.Method(method); ok {
			return false
		}
	}
	return true
}

// prefer adds an edge in place of those that say less of the same at that place.
func (f *fileEdges) prefer(of Symbol, e graphEdge) {
	same := func(other packedEdge) bool { return other.at == e.at && f.found.unpack(&other).to == e.to }
	list := f.found.from(of)
	if i := slices.IndexFunc(list.edges, func(other packedEdge) bool { return other.at == e.at && f.leadsTo(&other, e.to) }); i >= 0 {
		e = e.inPlaceOf(f.found.unpack(&list.edges[i]))
		list.edges = slices.DeleteFunc(list.edges, same)
	}
	list.edges = append(list.edges, f.found.pack(e))
}

// targets gives the code that a framework runs, with the class that has it. A closure is part of the
// code that it is in.
func targets(in Declarations, t calling.Target, here Code) []Code {
	switch {
	case t.Class != token.TextNone:
		k, ok := in.Class(t.Class)
		if !ok {
			return nil
		}
		class := Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()}
		if t.Property != token.TextNone {
			if look, ok := k.Property(t.Property); ok {
				return []Code{codeOfMember(look.Declaring(), look.Member()), class}
			}
		}
		if t.Method == token.TextNone {
			return []Code{class}
		}
		look, ok := k.Method(t.Method)
		if !ok {
			return []Code{class}
		}
		return []Code{codeOfMember(look.Declaring(), look.Member()), class}
	case t.Function != token.TextNone:
		if fn, ok := in.Function(t.Function); ok {
			return []Code{codeOfMember(codex.ClassLike{}, fn)}
		}
		return nil
	case t.Path != token.TextNone:
		return []Code{{Path: t.Path}}
	}
	return []Code{here}
}

// registers takes what a file tells of a framework.
func (g *Graph) registers(path string, found frameworkFile) {
	if !found.tells() {
		return
	}
	told := toldFile{registered: slices.Clone(found.registered), acts: found.acts, missing: found.missing}
	if len(found.asked) > 0 {
		told.asked = make([]packedAsking, len(found.asked))
	}
	for i, a := range found.asked {
		told.asked[i] = packedAsking{of: g.codes.number(Code{Symbol: a.of, Path: path}), on: g.subjects.number(a.On), at: a.At, kind: a.Kind, certainty: a.Certainty}
	}
	g.told[path] = told
}

func (f *frameworkFile) tells() bool {
	return f.acts || len(f.registered)+len(f.asked)+len(f.missing) > 0
}

// rendersNamed tells whether the file names a template to render.
func (f *toldFile) rendersNamed() bool {
	return slices.ContainsFunc(f.asked, func(a packedAsking) bool { return a.kind == calling.Template })
}

// gather brings together what the files tell.
func (g *Graph) gather(paths []string) {
	g.registered, g.missing, g.acting = nil, nil, nil
	for _, path := range paths {
		told, ok := g.told[path]
		if !ok {
			continue
		}
		for i := range told.registered {
			g.registered = append(g.registered, &told.registered[i])
		}
		g.missing = append(g.missing, told.missing...)
		if told.acts {
			g.acting = append(g.acting, path)
		}
	}
}

// answer finds what the triggers in some steps run. That may be registered anywhere, so the first
// such step has the whole project read.
func (g *Graph) answer(ctx context.Context, steps []Step) error {
	asks := func(step Step) bool {
		of, known := g.codes.find(step.Code)
		return known && slices.ContainsFunc(g.told[step.Path].asked, func(a packedAsking) bool { return a.of == of })
	}
	if g.joined || !slices.ContainsFunc(steps, asks) {
		return nil
	}
	return g.ReadAll(ctx)
}

// join leads each trigger to what is registered for it.
func (g *Graph) join() {
	if g.joined {
		return
	}
	g.joined = true
	j := joining{codes: &g.codes, answers: map[calling.Trigger]*fan{}}
	for _, r := range g.registered {
		j.byKind[r.Kind] = append(j.byKind[r.Kind], r)
	}
	g.s.Read(func(in Declarations) {
		j.below = func(class, of string) bool {
			k, ok := in.Class(class)
			return token.EqualFoldASCII(class, of) || ok && k.Extends(of)
		}
		found := newFoundEdges()
		for _, path := range slices.Sorted(maps.Keys(g.told)) {
			for _, a := range g.told[path].asked {
				on := g.subjects.all[a.on]
				if answers := j.answersOf(calling.Trigger{Kind: a.kind, On: on, Certainty: a.certainty}); len(answers.members) > 0 {
					found.add(g.codes.at(a.of).Symbol, graphEdge{fan: answers, at: a.at, by: Framework, on: on})
				}
			}
			g.take(path, found)
			found.reset()
		}
	})
}

// joining finds what triggers run, each kind and subject once.
type joining struct {
	codes   *codeTable
	byKind  [calling.NumKinds][]*registeredCall
	below   func(class, of string) bool
	answers map[calling.Trigger]*fan
}

func (j *joining) answersOf(t calling.Trigger) *fan {
	t.At = ast.Span{}
	found, known := j.answers[t]
	if known {
		return found
	}
	// What leads back to itself has no more answers than it had.
	found = &fan{all: true}
	j.answers[t] = found
	at := map[uint32]int{}
	add := func(a member) {
		if i, twice := at[a.code]; twice {
			found.members[i].certainty = min(found.members[i].certainty, a.certainty)
			return
		}
		at[a.code] = len(found.members)
		found.members = append(found.members, a)
	}
	for _, r := range j.byKind[t.Kind] {
		match, ok := r.On.MatchedBy(t.On, j.below)
		if !ok {
			continue
		}
		certainty := max(match, r.Certainty, t.Certainty)
		if r.Leads == nil {
			add(member{code: j.codes.number(r.to), kind: r.Kind, certainty: certainty})
			continue
		}
		for _, further := range j.answersOf(*r.Leads).members {
			further.certainty = max(further.certainty, certainty)
			add(further)
		}
	}
	return found
}

// Call is what a framework runs, by the code or the file that says so.
type Call struct {
	Location
	Kind      calling.Kind
	On        calling.Subject
	Runs      Code
	Certainty Certainty
}

// Calls gives all that frameworks run in the project, sorted by place: the routes with their
// actions, the commands, the listeners. What Runs has no Path where the project has no such code, as
// where a route names a method that is gone.
func (g *Graph) Calls(ctx context.Context) ([]Call, error) {
	if err := g.ReadAll(ctx); err != nil {
		return nil, err
	}
	calls := slices.Clone(g.missing)
	add := func(path string, e graphEdge) {
		if e.by == Framework && !e.isOpen() && e.to.Symbol.Kind != SymbolClass {
			calls = append(calls, Call{Location{path, e.at}, e.kind, e.on, e.to, e.certainty})
		}
	}
	for _, r := range g.registered {
		if r.Leads == nil {
			calls = append(calls, Call{Location{r.path, r.At}, r.Kind, r.On, r.to, r.Certainty})
		}
	}
	for path, own := range g.own {
		for i := range own {
			add(path, g.unpack(&own[i]))
		}
	}
	for i, e := range g.edges.all() {
		if e.by == Framework && e.on == 0 && e.end == endCode {
			add(g.codes.path(e.from), g.edge(i))
		}
	}
	slices.SortFunc(calls, func(x, y Call) int {
		return cmp.Or(cmp.Compare(x.Path, y.Path), cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(x.Kind, y.Kind), compareCode(x.Runs, y.Runs), cmp.Compare(x.On.String(), y.On.String()),
			cmp.Compare(x.Span.End, y.Span.End), cmp.Compare(x.Certainty, y.Certainty), cmp.Compare(x.On.Class, y.On.Class), cmp.Compare(x.On.Like, y.On.Like))
	})
	return slices.Compact(calls), nil
}

// Configured gives what frameworks run by a file that is no PHP, as services in YAML, with the text
// that it has or had. The path is one of the project as it is now. The answer is false where no plugin
// reads the file.
func (s *Session) Configured(path, src string) (calls []Call, read bool, err error) {
	for _, rule := range s.calls.Files() {
		listed, err := rule.List()
		if err != nil {
			return nil, false, err
		}
		if !slices.ContainsFunc(listed, func(one string) bool { return hostfs.Same(one, path) }) {
			continue
		}
		read = true
		var found calling.Found
		if err := rule.Read(path, src, &found); err != nil {
			return nil, true, fmt.Errorf(errCallsOf, path, err)
		}
		s.Read(func(in Declarations) {
			for _, call := range found.Calls {
				for _, to := range targets(in, call.Runs, Code{Path: path}) {
					if to.Symbol.Kind != SymbolClass || to.Symbol == (Symbol{}) {
						calls = append(calls, Call{Location{path, call.At}, call.Kind, call.On, to, call.Certainty})
					}
				}
			}
		})
	}
	return calls, read, nil
}

// readOthers reads what the plugins find in files that are no PHP, and gives these.
func (g *Graph) readOthers() (paths []string, err error) {
	for _, rule := range g.s.calls.Files() {
		listed, err := rule.List()
		if err != nil {
			return nil, err
		}
		for _, path := range listed {
			src, err := hostfs.ReadString(g.s.host, path)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			var read calling.Found
			if err := rule.Read(path, src, &read); err != nil {
				return nil, fmt.Errorf(errCallsOf, path, err)
			}
			edges := fileEdges{fans: &g.known, declared: g.s.codebase, path: path, found: newFoundEdges()}
			var found frameworkFile
			g.s.Read(func(Declarations) {
				edges.in = g.s.codebase
				found = edges.take(g.s.calls, read)
			})
			g.hold(path, edges.found)
			g.registers(path, found)
			g.others[path] = struct{}{}
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// Entries gives the code that frameworks run by themselves or as something outside of the project
// asks for it, as a request does: where a walk From can begin. A file that does something and that
// nothing is seen to load is taken as a script that is run by itself.
func (g *Graph) Entries(ctx context.Context) ([]Code, error) {
	if err := g.ReadAll(ctx); err != nil {
		return nil, err
	}
	var entries []Code
	for _, path := range g.acting {
		if file := (Code{Path: path}); !g.into.used(&g.graphEdges, file) {
			entries = append(entries, file)
		}
	}
	for _, own := range g.own {
		for _, one := range own {
			entries = append(entries, g.codes.at(one.to))
		}
	}
	for i, e := range g.edges.all() {
		if e.by != Framework {
			continue
		}
		in := g.inward(i)
		_, configures := g.others[in.path]
		switch {
		case in.fan != nil:
			for _, to := range in.fan.members {
				if configures || to.kind.Outside() {
					entries = append(entries, g.codes.at(to.code))
				}
			}
		case !in.isOpen() && (configures || in.kind.Outside()):
			entries = append(entries, in.to)
		}
	}
	slices.SortFunc(entries, compareCode)
	return slices.Compact(entries), nil
}

// renders leads from what renders a template to that.
func (f *fileEdges) renders(g *Graph) (asked []asking) {
	s := g.s
	if len(s.names.takers) == 0 {
		return nil
	}
	add := func(kind naming.Kind, name string, at ast.Span) {
		of := f.codeAt(at)
		asked = append(asked, asking{of, calling.Trigger{Kind: calling.Template, On: calling.Subject{Name: name}, At: at}})
		for _, path := range g.templates[templateName{kind, name}] {
			f.found.add(of, graphEdge{to: Code{Path: path}, at: at, by: Framework, kind: calling.Template, on: calling.Subject{Name: name}})
		}
	}
	ast.Walk(f.seen.Tree.Program(), func(n ast.Node) bool {
		if len(s.renders.mayRender(n, f.seen.Src)) == 0 {
			return true
		}
		for i, arg := range argsOf(n).All() {
			if arg.Value().IsNil() {
				continue
			}
			t, _, ok := s.names.taking(f.seen, f.in, n, i)
			if !ok || !t.Rendering.Renders {
				continue
			}
			known := false
			for atom := range f.seen.TypeOf(arg.Value().ID()).Atoms() {
				if text, ok := atom.StringValue(); ok {
					known = true
					add(t.Kind, text, arg.Value().Span())
				}
			}
			if !known {
				of := f.codeAt(arg.Span())
				asked = append(asked, asking{of, calling.Trigger{Kind: calling.Template, On: calling.Subject{Open: true}, At: arg.Span()}})
				f.found.add(of, graphEdge{node: n.ID(), at: arg.Span(), by: Framework, kind: calling.Template, open: analyzer.Use{Kind: analyzer.UseInclude, Why: analyzer.UnknownFile}})
			}
		}
		return true
	})
	for tag := range s.names.tagsOf(f.seen.Tree, f.seen.Src) {
		if class := slices.IndexFunc(tag.Classes, func(name string) bool { _, ok := f.in.Class(name); return ok }); class >= 0 {
			of := f.codeAt(tag.At)
			for _, method := range append([]string{token.TextConstructor}, tag.Methods...) {
				for _, to := range targets(f.in, calling.Target{Class: tag.Classes[class], Method: method}, Code{}) {
					f.prefer(of, graphEdge{to: to, at: tag.At, by: Framework, kind: calling.Template, on: calling.Subject{Name: componentOf(tag, f.seen.Src)}})
				}
			}
			continue
		}
		name := componentOf(tag, f.seen.Src)
		add(naming.Component, name, tag.At)
		if tag.Base != token.TextNone && len(g.templates[templateName{naming.Component, name}]) == 0 {
			f.gap(calling.Gap{Kind: calling.Template, At: tag.At, Why: analyzer.UnknownName, Class: tag.Base})
		}
	}
	return asked
}

// nameTemplates finds which templates a name renders.
func (g *Graph) nameTemplates() {
	if g.templates != nil {
		return
	}
	g.templates = g.s.templatesNamed()
}

func (s *Session) templatesNamed() map[templateName][]string {
	named := map[templateName][]string{}
	for _, path := range s.Files() {
		for _, name := range s.names.ofTemplate(path) {
			named[name] = append(named[name], path)
		}
	}
	return named
}
