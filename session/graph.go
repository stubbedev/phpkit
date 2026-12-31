package session

import (
	"context"
	"maps"
	"slices"
	"sync"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Code is what a Graph goes through: a function, a method, a class with the values of its
// properties and constants, a property with its hooks, a constant, or, without a Symbol, what a
// file runs outside of these. Path is the file that declares it.
type Code struct {
	Symbol Symbol
	Path   string
}

// CodeAt gives the code that an offset of a file is in: the innermost function or member, or else
// the class, the constant or the file.
func CodeAt(f *codex.File, offset uint32) Code {
	code := Code{Path: f.Path()}
	class, m := f.Around(offset)
	switch {
	case m != (codex.Member{}):
		code.Symbol = SymbolOf(class, m)
	case class != (codex.ClassLike{}):
		code.Symbol = Symbol{Kind: SymbolClass, Name: class.Name()}
	default:
		for c := range f.Constants() {
			if at := c.Span(); at.Start <= offset && offset < at.End {
				code.Symbol = Symbol{Kind: SymbolConstant, Name: c.Name()}
			}
		}
	}
	return code
}

// Graph tells what code of the project may run and need, by what analyzer.Result.Uses gives.
// It reads a file once that is reached and serves one goroutine. It tells of the project as it
// is meanwhile: give it each change of the session, or make another.
type Graph struct {
	s     *Session
	below map[string]map[Symbol]bool
	graphEdges
	framework
	// into are the edges of all files the other way around, once somebody asked for that.
	into  *inwardEdges
	spare sync.Pool
	views sync.Pool
	known fans
	// asked are the fans that each file asked for, also those without members.
	asked    map[string][]fanKey
	fileUses *fileUses
	// texts are what the strings of each file name, once somebody asked for that.
	texts map[string][]inward
	// read is the first edge that no file has by itself: what triggers lead to, and what files
	// that are no PHP say.
	read edgeID
	// updated tells that the edges may be in another order than the files.
	updated bool
}

func (s *Session) Graph() *Graph {
	g := &Graph{s: s, files: map[string][]edgeRange{}, own: map[string][]packedEdge{}, spare: sync.Pool{New: func() any { return newFoundEdges() }}, below: map[string]map[Symbol]bool{}, told: map[string]frameworkFile{}, others: map[string]struct{}{}, texts: map[string][]inward{}, asked: map[string][]fanKey{}}
	g.known.codes = &g.codes
	return g
}

// Step is code that was reached, By another step from its Node. An entry has itself as By.
type Step struct {
	Code
	By   int
	Node ast.NodeID
}

// OpenEnd is where a step uses something that is not known, or may use more than is known:
// Use.Why tells the reason, and Use.Class which class is not declared or may be extended.
type OpenEnd struct {
	By   int
	Node ast.NodeID
	Use  analyzer.Use
}

// Walk is what is reached from some entries: the Steps from the nearest on, and where the
// answer is Open, as code that is not known may run any.
type Walk struct {
	Steps []Step
	Open  []OpenEnd
	at    map[Code]int
	g     *Graph
}

// Reached gives the step that reaches code.
func (w Walk) Reached(c Code) (step int, ok bool) {
	step, ok = w.at[c]
	return step, ok
}

// MayReach gives the first open end that may lead to code: one that is after its name, computes a
// name of its class or of any, or runs what is not known. Code that is neither Reached nor may be is dead, unless
// something outside of the project names it.
func (w Walk) MayReach(c Code) (end int, ok bool) {
	end = slices.IndexFunc(w.Open, func(o OpenEnd) bool { return mayLeadTo(o.Use, c.Symbol) && w.g.mayHold(o.Use, c.Symbol) })
	return end, end >= 0
}

// mayHold tells whether an object of the class that a computed name is of, or of one that extends
// it, may have a member.
func (g *Graph) mayHold(use analyzer.Use, of Symbol) bool {
	if use.Why != analyzer.UnknownName || use.Class == token.TextNone {
		return true
	}
	members, read := g.below[use.Class]
	if !read {
		g.s.Read(func(in Declarations) { members = membersBelow(in, use.Class) })
		g.below[use.Class] = members
	}
	return members == nil || members[of]
}

// membersBelow gives the members of a class and of all that extend it, or none where the class is
// not known.
func membersBelow(in Declarations, class string) map[Symbol]bool {
	k, ok := in.Class(class)
	if !ok {
		return nil
	}
	members := map[Symbol]bool{}
	heirs, _ := in.Subtypes(class)
	for _, k := range append([]codex.Class{k}, heirs...) {
		for look := range k.Members() {
			members[SymbolOf(look.Declaring(), look.Member())] = true
		}
	}
	return members
}

func mayLeadTo(use analyzer.Use, of Symbol) bool {
	kind := of.Kind
	switch kind {
	case SymbolFunction:
		kind = SymbolMethod
	case SymbolConstant:
		kind = SymbolClassConstant
	}
	fits := mayUse[kind][written(use.Kind)]
	switch use.Why {
	case analyzer.UnknownCode, analyzer.UnknownFile, analyzer.UnknownChange:
		return true
	case analyzer.UnknownCallable:
		return fits
	case analyzer.UnknownValue, analyzer.UnknownHeld:
		return fits && use.Method != token.TextNone && mayName(use, of)
	case analyzer.UnknownName:
		makes := use.Method == token.TextConstructor && (kind == SymbolClass && of.Name != token.TextNone || of.sameName(token.TextDestructor))
		return makes || fits && (use.Method == token.TextNone || mayName(use, of))
	}
	return false
}

// olderMethods are those that PHP calls of a class that lacks the other one.
var olderMethods = map[string]string{token.TextSerializeMethod: token.TextSleep, token.TextUnserializeMethod: token.TextWakeup}

// mayName tells whether a use that names a method may be of a member.
func mayName(use analyzer.Use, of Symbol) bool {
	if of.sameName(use.Method) {
		return true
	}
	older, ok := olderMethods[use.Method]
	return ok && use.Kind == analyzer.UseImplicitCall && of.sameName(older)
}

// written gives the kind of use by which code does what PHP does by itself in others.
func written(kind analyzer.UseKind) analyzer.UseKind {
	if kind == analyzer.UseImplicitCall || kind == analyzer.UseRelease {
		return analyzer.UseCall
	}
	return kind
}

// Way gives the steps that lead to one, from an entry on: a shortest way there is.
func (w Walk) Way(step int) (way []int) {
	for {
		way = append(way, step)
		if w.Steps[step].By == step {
			slices.Reverse(way)
			return way
		}
		step = w.Steps[step].By
	}
}

// From walks from entries. A call of a method leads to all that override it too, a member to its
// class, a class to what it extends, implements and uses, and each of them to the code of its
// file, which runs as the file is loaded. A method of an object of which nothing tells the
// class leads to all of that name, and a value that is let go to all destructors. The project
// is taken as installed: an object is of a class that it declares, and a call on one of another
// class is Open. The error is that of ctx, which ends the walk; the graph can be asked again.
func (g *Graph) From(ctx context.Context, entries ...Code) (Walk, error) {
	w := Walk{at: map[Code]int{}, g: g}
	fanned := map[*fan]struct{}{}
	for _, e := range entries {
		w.reach(e, len(w.Steps), 0)
	}
	for from := 0; from < len(w.Steps); {
		level := len(w.Steps)
		if err := g.readSteps(ctx, w.Steps[from:level]); err != nil {
			return Walk{}, err
		}
		if err := g.answer(ctx, w.Steps[from:level]); err != nil {
			return Walk{}, err
		}
		for ; from < level; from++ {
			step := w.Steps[from]
			for id := range g.from(step.Code) {
				e := g.edge(id)
				switch _, done := fanned[e.fan]; {
				case e.isOpen():
					w.Open = append(w.Open, OpenEnd{By: from, Node: e.node, Use: e.open})
				case e.fan == nil:
					w.reach(e.to, from, e.node)
				case !done:
					fanned[e.fan] = struct{}{}
					for _, to := range e.fan.members {
						w.reach(g.codes.at(to.code), from, e.node)
					}
				}
			}
			if step.Symbol.Class != token.TextNone {
				w.reach(Code{Symbol: Symbol{Kind: SymbolClass, Name: step.Symbol.Class}, Path: step.Path}, from, 0)
			}
			if step.Path != builtins.Path {
				w.reach(Code{Path: step.Path}, from, 0)
			}
		}
	}
	return w, nil
}

func (w *Walk) reach(c Code, by int, node ast.NodeID) {
	if _, known := w.at[c]; !known {
		w.at[c] = len(w.Steps)
		w.Steps = append(w.Steps, Step{Code: c, By: by, Node: node})
	}
}

// In gives all code that a file declares, the code of the file first.
func (g *Graph) In(path string) (code []Code) {
	g.s.Read(func(in Declarations) {
		var file *codex.File
		for f := range in.Files() {
			if f.Path() == path {
				file = f
			}
		}
		code = codeIn(path, file)
	})
	return code
}

// codeIn gives the code of a file, whose declarations are nil where it has none.
func codeIn(path string, f *codex.File) []Code {
	code := []Code{{Path: path}}
	if f == nil {
		return code
	}
	for class := range f.Classes() {
		code = append(code, Code{Path: path, Symbol: Symbol{Kind: SymbolClass, Name: class.Name()}})
		for m := range class.Members(codex.Unnoted{}) {
			if m.Origin() == codex.Declared {
				code = append(code, Code{Path: path, Symbol: SymbolOf(class, m)})
			}
		}
	}
	for fn := range f.Functions() {
		code = append(code, Code{Path: path, Symbol: SymbolOf(codex.ClassLike{}, fn)})
	}
	for constant := range f.Constants() {
		code = append(code, Code{Path: path, Symbol: Symbol{Kind: SymbolConstant, Name: constant.Name()}})
	}
	return code
}

// readSteps takes in the files of steps that are new.
func (g *Graph) readSteps(ctx context.Context, steps []Step) error {
	var paths []string
	asked := map[string]struct{}{}
	for _, step := range steps {
		if _, twice := asked[step.Path]; !twice && step.Path != builtins.Path {
			asked[step.Path] = struct{}{}
			paths = append(paths, step.Path)
		}
	}
	return g.readFiles(ctx, paths)
}

func (g *Graph) readFiles(ctx context.Context, paths []string) error {
	paths = slices.DeleteFunc(paths, func(path string) bool {
		_, known := g.files[path]
		return known
	})
	g.nameTemplates()
	parallel.Ordered(len(paths), func(i int) read {
		if ctx.Err() != nil {
			return read{}
		}
		seen, err := g.s.InspectUses(paths[i])
		if err != nil {
			return read{}
		}
		edges := fileEdges{fans: &g.known, declared: g.s.codebase, path: paths[i], seen: seen, found: g.spare.Get().(*foundEdges)}
		var framework frameworkFile
		g.reading(paths[i], func(in *codex.Codebase) {
			edges.in = in
			edges.find()
			framework = g.frameworkOf(&edges)
		})
		return read{edges.found, framework}
	}, func(i int, found read) {
		if ctx.Err() == nil {
			g.hold(paths[i], found.edges)
			g.registers(paths[i], found.frameworkFile)
		}
	})
	return ctx.Err()
}

// reading lends the declarations of the project to who reads a file, and notes that the file rests on
// what is asked of them, next to what its analysis asked.
func (g *Graph) reading(path string, use func(in *codex.Codebase)) {
	g.s.Read(func(Declarations) {
		f, err := g.s.file(path)
		if err != nil {
			use(g.s.codebase)
			return
		}
		view, held := g.views.Get().(*codex.Codebase)
		if !held {
			view = g.s.codebase.View(nil)
		}
		view.Keep(f.input.Asks)
		use(view)
		view.Keep(nil)
		g.views.Put(view)
	})
}

// Update takes in a change of the session, of which it gave the Change. Only the files that this
// names are read again.
func (g *Graph) Update(c Change) {
	if g.into != nil {
		g.cut(g.read)
	}
	for path := range g.others {
		g.forget(path)
	}
	clear(g.others)
	for _, path := range c.Files {
		g.forget(path)
	}
	if named := g.s.templatesNamed(); g.templates != nil && !maps.EqualFunc(named, g.templates, slices.Equal[[]string]) {
		for path := range g.told {
			if told := g.told[path]; told.rendersNamed() {
				g.forget(path)
			}
		}
		clear(g.texts)
		g.templates = named
	}
	var others map[fanKey]struct{}
	g.s.Read(func(in Declarations) { others = g.known.renew(in) })
	for path, asked := range g.asked {
		if slices.ContainsFunc(asked, func(key fanKey) bool { _, other := others[key]; return other }) {
			g.forget(path)
		}
	}
	files := g.s.Files()
	for path := range g.files {
		if _, there := slices.BinarySearch(files, path); !there {
			g.forget(path)
		}
	}
	clear(g.below)
	g.into, g.fileUses, g.joined, g.updated = nil, nil, false, true
}

func (g *Graph) forget(path string) {
	delete(g.files, path)
	delete(g.told, path)
	delete(g.own, path)
	delete(g.texts, path)
	delete(g.asked, path)
}

// hold takes the edges of a file, of which there are none where it could not be read.
func (g *Graph) hold(path string, found *foundEdges) {
	if found == nil {
		g.files[path] = nil
		return
	}
	g.take(path, found)
	if len(found.asked) > 0 {
		g.asked[path] = slices.AppendSeq(make([]fanKey, 0, len(found.asked)), maps.Keys(found.asked))
	}
	found.reset()
	g.spare.Put(found)
}

// read is what the graph takes from a file.
type read struct {
	edges *foundEdges
	frameworkFile
}

// fileEdges collects what each piece of code of a file leads to.
type fileEdges struct {
	fans *fans
	path string
	seen Inspection
	// in notes what is asked of it, and declared does not.
	in, declared *codex.Codebase
	around       []codeAround
	pieces       []piece
	// arrays are those of two items, which can be callables.
	arrays []ast.Array
	using  []analyzer.Use
	found  *foundEdges
}

type codeAround struct {
	of  Symbol
	end uint32
}

func (f *fileEdges) find() {
	declared := map[uint32]Symbol{}
	for class := range f.seen.Scan.Classes() {
		for m := range class.Members(codex.Unnoted{}) {
			if m.Origin() == codex.Declared && (m.Kind() == symbols.Method || m.Kind() == symbols.Property) {
				declared[m.NameSpan().Start] = SymbolOf(class, m)
			}
		}
	}
	for fn := range f.seen.Scan.Functions() {
		declared[fn.NameSpan().Start] = SymbolOf(codex.ClassLike{}, fn)
	}
	f.around = []codeAround{{end: uint32(len(f.seen.Src))}}
	ast.Walk(f.seen.Tree.Program(), func(n ast.Node) bool {
		f.enter(n, declared)
		f.node(n)
		return true
	})
}

func (f *fileEdges) enter(n ast.Node, declared map[uint32]Symbol) {
	span := n.Span()
	for len(f.around) > 1 && span.Start >= f.around[len(f.around)-1].end {
		f.around = f.around[:len(f.around)-1]
	}
	var of Symbol
	switch n.Kind() {
	case ast.KindFunctionDecl:
		of = declared[ast.Narrow[ast.FunctionDecl](n).Name().Span().Start]
	case ast.KindMethod:
		of = declared[ast.Narrow[ast.Method](n).Name().Span().Start]
	case ast.KindPropertyHook:
		if _, m := f.seen.Scan.Around(span.Start); m != (codex.Member{}) {
			of = declared[m.NameSpan().Start]
		}
	default:
		if _, class := symbols.ClassDeclOf(n); !class {
			return
		}
		k, _ := f.seen.Scan.Around(span.Start)
		of = Symbol{Kind: SymbolClass, Name: k.Name()}
		if n.Kind() == ast.KindClassDecl && ast.Narrow[ast.ClassDecl](n).Name().IsNil() {
			f.add(Code{Symbol: of, Path: f.seen.Scan.Path()}, n)
		}
	}
	if of != (Symbol{}) {
		f.around = append(f.around, codeAround{of: of, end: span.End})
		f.pieces = append(f.pieces, piece{of: of, Span: span})
	}
}

func (f *fileEdges) edge(e graphEdge) {
	f.found.add(f.around[len(f.around)-1].of, e)
}

func (f *fileEdges) add(to Code, at ast.Node) { f.may(to, at, Certain, Written) }

func (f *fileEdges) may(to Code, at ast.Node, certainty Certainty, by Cause) {
	f.edge(graphEdge{to: to, node: at.ID(), at: usedAt(at, f.seen.Src), certainty: certainty, by: by})
}

func (f *fileEdges) mayAny(of *fan, at ast.Node, certainty Certainty, by Cause) {
	if len(of.members) > 0 {
		f.edge(graphEdge{fan: of, node: at.ID(), at: usedAt(at, f.seen.Src), certainty: certainty, by: by})
	}
}

func (f *fileEdges) opens(use analyzer.Use, at ast.Node) {
	f.edge(graphEdge{node: at.ID(), at: usedAt(at, f.seen.Src), open: use})
}

// usedAt gives where a node names what it uses, or else where it is.
func usedAt(n ast.Node, src string) ast.Span {
	if at, written := writtenName(n, src); written != token.TextNone {
		return at
	}
	return n.Span()
}

func (f *fileEdges) class(name string, at ast.Node) {
	if k, ok := f.in.Class(name); ok {
		f.add(Code{Symbol: Symbol{Kind: SymbolClass, Name: k.Name()}, Path: k.Decl().File().Path()}, at)
	}
}

func (f *fileEdges) node(n ast.Node) {
	if array, ok := ast.As[ast.Array](n); ok && array.Items().Len() == codex.CallablePairItems {
		f.arrays = append(f.arrays, array)
	}
	if r, ok := f.seen.Names.Lookup(n.ID()); ok && r.Role != names.Declaration {
		switch r.Symbol {
		case names.Class:
			f.class(r.Name, n)
		case names.Constant:
			if c, ok := f.in.Constant(resolvedName(r, f.in)); ok {
				f.add(Code{Symbol: Symbol{Kind: SymbolConstant, Name: c.Name()}, Path: c.File().Path()}, n)
			}
		}
	}
	f.using = f.seen.AppendUses(f.using[:0], n.ID())
	for _, use := range f.using {
		f.uses(use, n)
	}
}

func (f *fileEdges) uses(use analyzer.Use, at ast.Node) {
	switch {
	case !use.Known():
		f.unknown(use, at)
		return
	case use.Closure != 0:
		return
	case use.Kind == analyzer.UseInclude:
		f.add(Code{Path: use.Name}, at)
		return
	}
	of, ok := use.Declared(f.in)
	if !ok {
		f.opens(use, at)
		return
	}
	by := causeOf(use.Kind)
	f.may(codeOfMember(of.Class, of.Member), at, Certain, by)
	if use.Class == token.TextNone {
		return
	}
	f.class(use.Class, at)
	f.class(of.Class.Name(), at)
	if runsNamed(at, f.seen.Src) {
		return
	}
	overrides := f.fan(fanKey{class: use.Class, kind: of.Member.Kind(), name: of.Member.Name()})
	certainty := Possible
	if len(overrides.members) == 1 && (of.Member.Flags()&symbols.Abstract != 0 || of.Class.Kind() == symbols.Interface) {
		certainty = Certain
	}
	f.mayAny(overrides, at, certainty, by)
	if !overrides.all {
		use.Why = analyzer.UnknownSubclass
		f.opens(use, at)
	}
}

// unknown leads to every method of the project that a use may run when only the object is not
// known. By a method that closures have the object may be one from anywhere.
func (f *fileEdges) unknown(use analyzer.Use, at ast.Node) {
	named := &fan{}
	if mayUse[SymbolMethod][written(use.Kind)] && use.Method != token.TextNone && (use.Why == analyzer.UnknownValue || use.Why == analyzer.UnknownHeld) {
		named = f.fan(fanKey{name: use.Method, kind: symbols.Method, called: use.Kind == analyzer.UseCall})
	}
	all := named.all
	if closure, ok := f.in.Class(token.TextClosure); ok {
		_, runs := closure.Method(use.Method)
		all = all && !runs
	}
	if !all {
		f.opens(use, at)
	}
	f.mayAny(named, at, ByName, causeOf(use.Kind))
}

func (f *fileEdges) leadsTo(e *packedEdge, to Code) bool {
	switch e.end {
	case endCode:
		return f.found.codes.all[e.to] == to
	case endFan:
		return f.found.fans.all[e.to].has(f.fans.codes.number(to))
	}
	return false
}

// fan gives what is noted to have been asked for by its key, as what it is made of is much.
func (f *fileEdges) fan(key fanKey) *fan {
	if f.found.asked == nil {
		f.found.asked = map[fanKey]struct{}{}
	}
	f.found.asked[key] = struct{}{}
	return f.fans.of(key, f.declared)
}

func codeOfMember(class codex.ClassLike, m codex.Member) Code {
	return Code{Symbol: SymbolOf(class, m), Path: m.File().Path()}
}
