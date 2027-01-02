package analyzer

import (
	"cmp"
	"math/bits"
	"slices"
	"strings"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Result is what the analysis of a file found. What it lends is valid until the analyzer reads
// the next file.
type Result struct {
	issues     []Issue
	inspection *inspection
}

// Issues gives what is wrong in the file, without what comments suppress.
func (r Result) Issues() []Issue { return r.issues }

// Variable is a variable in scope at a place. Possibly tells that it may not be set.
type Variable struct {
	Name     string
	Type     types.Type
	Possibly bool
}

type statementScope struct {
	stmt        ast.NodeID
	vars, paths entryRange
}

type entryRange struct{ first, last uint32 }

type inspection struct {
	tree    *ast.File
	src     string
	namesAt *names.Table
	arena   *types.Arena
	types   nodeTypes
	natives []nativeType
	facts   []factedNode
	scopes  []statementScope
	names   []types.TextRef
	vars    []scopeEntry
	paths   []scopeEntry
	calls   []callRange
	callees []calleeRef
	ruled   []ruledStatement
	answers []askedNode
	// later traces what the code uses, where that was not recorded, and outdated tells that
	// it cannot be any more.
	later    *tracing
	outdated bool
	// proves tells that the Config had every Strictness.
	proves bool
}

// calleeRef is what a node uses. Direct tells that the node calls it, as Callees gives it.
type calleeRef struct {
	// class and name are places in the names of the inspection.
	class, name uint32
	// from is the expression whose value is called, where that is a closure or not known.
	from   ast.NodeID
	kind   UseKind
	direct bool
	// why is of a use that is not known, whose class and name are those of its doubt.
	why     Unknown
	leading uint8
}

const nodesPerWord = 32

type typedNodes struct{ typed, before uint32 }

type nodeTypes struct {
	words []typedNodes
	ids   []types.ID
}

func (t *nodeTypes) add(n ast.NodeID, typ types.ID) {
	if n%nodesPerWord == 0 {
		t.words = append(t.words, typedNodes{before: uint32(len(t.ids))})
	}
	if typ != 0 {
		t.words[n/nodesPerWord].typed |= 1 << (n % nodesPerWord)
		t.ids = append(t.ids, typ)
	}
}

func (t *nodeTypes) at(n ast.NodeID) types.ID {
	if int(n/nodesPerWord) >= len(t.words) {
		return 0
	}
	w, bit := t.words[n/nodesPerWord], uint32(1)<<(n%nodesPerWord)
	if w.typed&bit == 0 {
		return 0
	}
	return t.ids[w.before+uint32(bits.OnesCount32(w.typed&(bit-1)))]
}

type nativeType struct {
	node ast.NodeID
	typ  types.ID
}

type factedNode struct {
	node ast.NodeID
	fact nodeFact
}

const (
	possiblyBit    = 1
	entryNameShift = 1
)

type scopeEntry struct {
	named uint32
	typ   types.ID
}

func entryOf(name uint32, typ types.ID, possibly bool) scopeEntry {
	e := scopeEntry{named: name << entryNameShift, typ: typ}
	if possibly {
		e.named |= possiblyBit
	}
	return e
}

func (e scopeEntry) name() uint32 { return e.named >> entryNameShift }

func (e scopeEntry) possibly() bool { return e.named&possiblyBit != 0 }

type recordedNode struct {
	typ, native types.ID
	fact        nodeFact
}

type recorder struct {
	inspection
	// traced tells that it records what Uses needs.
	traced  bool
	nodes   []recordedNode
	imports types.Importer
	nameIDs map[string]uint32
	sites   []resolution
	told    noteNames
	places  []int32
	passes  uint32
	user    uint32
	use     traitUse
	staged  *types.Arena
	texts   []issueTexts
	held    []variable
	leaving []types.Type
	// unstated is the code of the project that runs without telling what it throws.
	unstated   []resolution
	destructed destructedClasses
	walk       heldClasses
	released   []types.ID
	bodies     []scopeRange
	reach      Reach
}

type issueTexts struct{ name, class, subject types.TextRef }

func (in *recorder) begin(of Input, from, dst *types.Arena, traced bool) {
	in.traced = traced
	to := dst
	if dst.Empty() {
		to = in.staged
	}
	in.tree, in.src, in.namesAt, in.arena = of.Tree, of.Src, of.Names, to
	in.nodes = slices.Grow(in.nodes[:0], of.Tree.NumNodes())[:of.Tree.NumNodes()]
	clear(in.nodes)
	in.reach = Reached
	in.imports.Reset(from, to)
}

func (in *recorder) finish(issues []Issue, dst *types.Arena) Result {
	in.finishRuled()
	in.finishAnswers()
	in.finishScopes()
	in.finishCalls()
	in.finishNodes()
	issues = slices.Clone(issues)
	for i := range issues {
		in.keepIssue(&issues[i])
	}
	if in.arena != dst {
		dst.Adopt(in.arena)
		in.arena = dst
	}
	for i := range issues {
		in.bindIssue(&issues[i], in.texts[i])
	}
	return Result{issues: issues, inspection: in.packed()}
}

func (in *inspection) packed() *inspection {
	kept := &inspection{tree: in.tree, src: in.src, namesAt: in.namesAt, arena: in.arena, proves: in.proves}
	rest := packed.Block(in.size())
	rest = packed.Move(&kept.types.words, rest, in.types.words)
	rest = packed.Move(&kept.types.ids, rest, in.types.ids)
	rest = packed.Move(&kept.natives, rest, in.natives)
	rest = packed.Move(&kept.facts, rest, in.facts)
	rest = packed.Move(&kept.scopes, rest, in.scopes)
	rest = packed.Move(&kept.names, rest, in.names)
	rest = packed.Move(&kept.vars, rest, in.vars)
	rest = packed.Move(&kept.paths, rest, in.paths)
	rest = packed.Move(&kept.calls, rest, in.calls)
	rest = packed.Move(&kept.callees, rest, in.callees)
	rest = packed.Move(&kept.ruled, rest, in.ruled)
	packed.Move(&kept.answers, rest, in.answers)
	return kept
}

func (in *inspection) size() int {
	return len(memory.BorrowBytes(in.types.words)) + len(memory.BorrowBytes(in.types.ids)) + len(memory.BorrowBytes(in.natives)) + len(memory.BorrowBytes(in.facts)) +
		len(memory.BorrowBytes(in.scopes)) + len(memory.BorrowBytes(in.names)) + len(memory.BorrowBytes(in.vars)) + len(memory.BorrowBytes(in.paths)) +
		len(memory.BorrowBytes(in.calls)) + len(memory.BorrowBytes(in.callees)) + len(memory.BorrowBytes(in.ruled)) + len(memory.BorrowBytes(in.answers))
}

func (in *recorder) finishNodes() {
	for i, n := range in.nodes {
		in.types.add(ast.NodeID(i), n.typ)
		if n.native != n.typ {
			in.natives = append(in.natives, nativeType{node: ast.NodeID(i), typ: n.native})
		}
		if fact := n.fact &^ passingFacts; fact != 0 {
			in.facts = append(in.facts, factedNode{node: ast.NodeID(i), fact: fact})
		}
	}
}

func (in *recorder) release() {
	in.told.reset()
	clear(in.nameIDs)
	in.imports.Reset(nil, nil)
	in.staged.Reset()
	in.nodes, in.texts = packed.Emptied(in.nodes), in.texts[:0]
	in.inspection = inspection{types: nodeTypes{words: in.types.words[:0], ids: in.types.ids[:0]}, natives: in.natives[:0], facts: in.facts[:0], scopes: in.scopes[:0], names: in.names[:0], vars: in.vars[:0], paths: in.paths[:0], calls: in.calls[:0], callees: in.callees[:0], ruled: in.ruled[:0], answers: in.answers[:0]}
	in.sites, in.passes, in.leaving, in.unstated, in.destructed, in.bodies = packed.Emptied(in.sites), 0, in.leaving[:0], packed.Emptied(in.unstated), destructedClasses{}, in.bodies[:0]
}

func (in *recorder) keepIssue(i *Issue) {
	in.texts = append(in.texts, issueTexts{name: in.arena.Intern(i.name), class: in.arena.Intern(i.subject.class), subject: in.arena.Intern(i.subject.name)})
	i.subject.value = in.imports.Import(i.subject.value)
	for t := range i.types {
		i.types[t] = in.imports.Import(i.types[t])
	}
}

func (in *recorder) bindIssue(i *Issue, texts issueTexts) {
	i.name = in.arena.TextAt(texts.name)
	i.subject = subject{class: in.arena.TextAt(texts.class), name: in.arena.TextAt(texts.subject), value: in.typ(i.subject.value.ID())}
	for t := range i.types {
		i.types[t] = in.typ(i.types[t].ID())
	}
}

// calleeSite is one evaluation of a node. Direct tells it apart as the resolving of the
// call that the node writes, which has a site also where nothing is found.
type calleeSite struct {
	node   ast.NodeID
	pass   uint32
	user   uint32
	direct bool
	// leading counts what is given before the arguments that are written.
	leading uint8
}

type calleeFrame struct {
	site    calleeSite
	sources nativeSources
}

// resolution is what one evaluation of a node uses. Class and name are places among the noted names, of the doubt where
// why says that it is not known.
type resolution struct {
	site        calleeSite
	class, name uint32
	from        ast.NodeID
	kind        UseKind
	why         Unknown
}

func (r resolution) unnamed() bool { return r.why != 0 || r.class == noName && r.name == noName }

// noteNames numbers the names that resolutions have. The first is that of nothing.
type noteNames struct {
	all []string
	at  map[string]uint32
}

const noName = 0

func (n *noteNames) number(name string) uint32 {
	if name == token.TextNone {
		return noName
	}
	id, known := n.at[name]
	if !known {
		if n.at == nil {
			n.at, n.all = map[string]uint32{}, append(n.all, token.TextNone)
		}
		id = uint32(len(n.all))
		n.at[name], n.all = id, append(n.all, name)
	}
	return id
}

func (n *noteNames) text(id uint32) string {
	if id == noName {
		return token.TextNone
	}
	return n.all[id]
}

func (n *noteNames) reset() {
	if len(n.all) == 0 {
		return
	}
	clear(n.at)
	clear(n.all)
	n.all = n.all[:1]
}

func (in *recorder) resolved(site calleeSite, kind UseKind, callee Callee) resolution {
	return resolution{site: site, kind: kind, class: in.told.number(callee.Class), name: in.told.number(callee.Name)}
}

func (in *recorder) doubted(site calleeSite, kind UseKind, by doubt) resolution {
	return resolution{site: site, kind: kind, why: by.why, class: in.told.number(by.class), name: in.told.number(by.method)}
}

// calleeOf gives what a resolution names, which is nothing where it is not known.
func (in *recorder) calleeOf(r resolution) Callee {
	if r.unnamed() {
		return Callee{}
	}
	return Callee{Class: in.told.text(r.class), Name: in.told.text(r.name)}
}

type callRange struct {
	node        ast.NodeID
	first, last uint32
}

func (a *Analyzer) enterCallee(n ast.NodeID) calleeFrame { return a.enterCalleeAfter(n, 0) }

// enterCalleeAfter is enterCallee for a call that is given some arguments before those it writes.
func (a *Analyzer) enterCalleeAfter(n ast.NodeID, leading int) calleeFrame {
	outer := calleeFrame{site: a.calleeSite, sources: a.enterSources()}
	if a.rec != nil {
		a.rec.passes++
		a.calleeSite = calleeSite{node: n, pass: a.rec.passes, user: a.rec.user, direct: true, leading: uint8(leading)}
		if a.rec.traced {
			a.rec.sites = append(a.rec.sites, resolution{site: a.calleeSite})
		}
	}
	return outer
}

func (a *Analyzer) leaveCallee(outer calleeFrame) {
	a.calleeSite = outer.site
	a.leaveSources(outer.sources)
}

func (a *Analyzer) noteCallee(c Callee) {
	a.sources.resolved++
	if a.traces() {
		a.rec.sites = append(a.rec.sites, a.rec.resolved(a.calleeSite, 0, c))
	}
}

func (in *recorder) finishCalls() {
	slices.SortStableFunc(in.sites, func(x, y resolution) int {
		return cmp.Or(cmp.Compare(x.site.node, y.site.node), compareBool(x.site.direct, y.site.direct), cmp.Compare(x.site.pass, y.site.pass))
	})
	for end := len(in.sites); end > 0; {
		node := in.sites[end-1].site.node
		first, unresolved := uint32(len(in.callees)), false
		for end > 0 && in.sites[end-1].site.node == node {
			latest := in.sites[end-1].site
			start := end - 1
			for start > 0 && in.sites[start-1].site == latest {
				start--
			}
			unresolved = in.addCallees(start, end, first) || unresolved
			for end = start; latest.direct && end > 0 && in.sites[end-1].site.node == node && in.sites[end-1].site.direct && in.sites[end-1].site.user == latest.user; end-- {
			}
		}
		if unresolved && !slices.ContainsFunc(in.callees[first:], func(c calleeRef) bool { return c.kind == UseCall && c.why != 0 }) {
			in.addCallee(resolution{kind: UseCall, why: UnknownValue}, first)
		}
		if last := uint32(len(in.callees)); last > first {
			in.calls = append(in.calls, callRange{node: node, first: first, last: last})
		}
	}
	slices.Reverse(in.calls)
}

// addCallees adds what one pass noted of a node, and tells whether that is a call of which it
// found nothing.
func (in *recorder) addCallees(start, end int, first uint32) (unresolved bool) {
	sites := in.sites[start:end]
	unresolved = sites[0].site.direct && in.writesCall(sites[0].site.node) && !in.callsValue(start)
	for _, r := range sites {
		if r.site.direct {
			if r.unnamed() {
				continue
			}
			r.kind, unresolved = in.directUse(r.site.node), false
		}
		in.addCallee(r, first)
	}
	if node := sites[0].site.node; in.nodes[node].fact&factModified != 0 {
		in.addModified(first)
	}
	return unresolved
}

// callsValue tells whether the node of a site calls a value that is noted by itself.
func (in *recorder) callsValue(at int) bool {
	node := in.sites[at].site.node
	for _, r := range slices.Backward(in.sites[:at]) {
		if r.site.node != node {
			return false
		}
		if r.from != 0 && r.kind == UseCall {
			return true
		}
	}
	return false
}

func (in *recorder) addCallee(r resolution, first uint32) {
	in.addRef(calleeRef{class: in.name(in.told.text(r.class)), name: in.name(in.told.text(r.name)), from: r.from, kind: r.kind, direct: r.site.direct, why: r.why, leading: r.site.leading}, first)
}

// addRef adds what a node uses to those from the first on, once.
func (in *recorder) addRef(added calleeRef, first uint32) {
	for i, c := range in.callees[first:] {
		if c.kind == added.kind && c.from == added.from && c.class == added.class && c.name == added.name && c.why == added.why {
			in.callees[int(first)+i].direct = c.direct || added.direct
			return
		}
	}
	in.callees = append(in.callees, added)
}

type nodeFact uint16

const (
	factOffsetExists nodeFact = 1 << iota
	factOffsetMissable
	factEnforced
	factDocumented
	factEvaluated
	factModified
	// factReferred is of an argument that the callee takes by reference.
	factReferred
	// factReferenceKept is of one whose reference may outlive the call.
	factReferenceKept
	// factBeside is of a value that may be what its native type does not say.
	factBeside
	factSet
	// factOverflown is of a value beside its native type that is a number only.
	factOverflown
	// factOtherwise is of one that may be anything.
	factOtherwise
	// factMaybeUnset is of a variable that is read where it may not have a value yet.
	factMaybeUnset
	passingFacts = factEvaluated | factModified
)

func (in *recorder) entered(n ast.NodeID) {
	if fact := &in.nodes[n].fact; *fact&factEvaluated == 0 {
		*fact = factEvaluated
	}
}

func (in *recorder) evaluated(e ast.Expr, t valued) {
	in.entered(e.ID())
	in.expr(e, t)
}

// defined notes what a variable holds where it is given a value.
func (a *Analyzer) defined(v ast.Variable, value valued) {
	if a.rec != nil {
		a.rec.evaluated(v.Expr(), value)
	}
}

func (in *recorder) reevaluated(e ast.Expr, t valued) {
	if in.nodes[e.ID()].fact&factEvaluated == 0 {
		in.expr(e, t)
	}
}

func (in *recorder) expr(e ast.Expr, t valued) {
	n := &in.nodes[e.ID()]
	n.typ = in.imports.Import(t.typ).ID()
	if t.overflows&besideNative != 0 {
		n.fact |= factBeside | factOverflown
	}
	if t.doubted || t.missable {
		n.fact |= factBeside | factOtherwise
	}
	switch {
	case t.certain():
		n.native = n.typ
	case t.native.IsNil():
		n.native = in.arena.Mixed(types.MixedAny).ID()
	default:
		n.native = in.imports.Import(t.native).ID()
	}
}

// definedIn is defined with what the scope holds of the variable.
func (a *Analyzer) definedIn(v ast.Variable, s *scope) {
	if a.rec == nil {
		return
	}
	if i := s.find(ast.VariableName(a.src.Text, v)); i >= 0 {
		held := s.vars.at(i).valued
		held.typ = a.orMixed(held.typ)
		a.rec.evaluated(v.Expr(), held)
	}
}

func (a *Analyzer) noteFact(e ast.Expr, yes, no nodeFact, holds bool) {
	if a.quiet == 0 {
		a.rec.entered(e.ID())
	} else if a.rec.nodes[e.ID()].fact&factEvaluated != 0 {
		return
	}
	a.rec.note(e.ID(), yes, no, holds)
}

func (in *recorder) note(n ast.NodeID, yes, no nodeFact, holds bool) {
	if holds {
		in.nodes[n].fact |= yes
		return
	}
	in.nodes[n].fact |= no
}

func (r Result) holds(n ast.NodeID, yes, no nodeFact) bool {
	if r.inspection == nil {
		return false
	}
	facts := r.inspection.facts
	i, ok := slices.BinarySearchFunc(facts, n, func(f factedNode, id ast.NodeID) int { return cmp.Compare(f.node, id) })
	if !ok {
		return false
	}
	f := facts[i].fact
	return f&yes != 0 && f&no == 0
}

// OffsetExists tells of an array access whether its key is known to be there.
func (r Result) OffsetExists(n ast.NodeID) bool {
	return r.holds(n, factOffsetExists, factOffsetMissable)
}

// Enforced tells whether PHP itself makes sure of the type of an expression, so that no
// docblock can be wrong about it.
func (r Result) Enforced(n ast.NodeID) bool { return r.holds(n, factEnforced, factDocumented) }

// Beside tells whether the value of an expression may be what NativeTypeOf does not say: a float
// where an integer left its range, an integer where such a string was a key, null for an item that
// is not there, or what a callee that is not known has put in its place.
func (r Result) Beside(n ast.NodeID) bool { return r.holds(n, factBeside, 0) }

// Overflows tells whether Beside is only for numbers: a float where an integer left its range or
// an integer where such a string was a key.
func (r Result) Overflows(n ast.NodeID) bool { return r.holds(n, factOverflown, factOtherwise) }

// Set tells of a variable that is read whether it always has a value there, so that PHP does not warn.
func (r Result) Set(variable ast.NodeID) bool { return r.holds(variable, factSet, factMaybeUnset) }

func (in *recorder) stmt(st ast.Stmt, s *scope) {
	var vars, paths entryRange
	if n := len(in.scopes); n > 0 {
		vars, paths = in.scopes[n-1].vars, in.scopes[n-1].paths
	}
	locals, held := extending(in.vars, vars), extending(in.paths, paths)
	for _, v := range s.vars.all() {
		switch {
		case !v.path:
			locals.add(in.entry(v))
		case len(s.setters) == 0 && inspectedPath(v):
			held.add(in.entry(v))
		}
	}
	if len(s.setters) > 0 {
		in.held = s.appendHeldPaths(in.held[:0])
		for i := range in.held {
			if v := &in.held[i]; inspectedPath(v) {
				held.add(in.entry(v))
			}
		}
	}
	in.vars, vars = locals.finished()
	in.paths, paths = held.finished()
	in.scopes = append(in.scopes, statementScope{stmt: st.ID(), vars: vars, paths: paths})
}

func inspectedPath(v *variable) bool {
	return v.path && v.name != bufferKey && !strings.HasPrefix(v.name, referenceWrittenKey) && !survivesJoin(v.name) && !isConstantKey(v.name) && !isExclusionKey(v.name) && !isMarginKey(v.name) && !strings.HasSuffix(v.name, readSuffix)
}

func (in *recorder) entry(v *variable) scopeEntry {
	return entryOf(in.name(v.name), in.imports.Import(v.typ).ID(), v.maybe)
}

// entryExtension appends what a scope holds to the entries, unless those of the
// scope before start with the same.
type entryExtension struct {
	entries            []scopeEntry
	first, shared, end uint32
}

func extending(entries []scopeEntry, previous entryRange) entryExtension {
	end := uint32(len(entries))
	if previous.last == end {
		return entryExtension{entries: entries, first: previous.first, end: end}
	}
	return entryExtension{entries: entries, first: end, end: end}
}

func (e *entryExtension) add(item scopeEntry) {
	if e.first+e.shared < e.end {
		if e.entries[e.first+e.shared] == item {
			e.shared++
			return
		}
		e.entries = append(e.entries, e.entries[e.first:e.first+e.shared]...)
		e.first, e.end = e.end, e.end+e.shared
	}
	e.entries = append(e.entries, item)
}

func (e *entryExtension) finished() ([]scopeEntry, entryRange) {
	last := uint32(len(e.entries))
	if e.first+e.shared < e.end {
		last = e.first + e.shared
	}
	return e.entries, entryRange{first: e.first, last: last}
}

func (in *recorder) name(name string) uint32 {
	if id, ok := in.nameIDs[name]; ok {
		return id
	}
	if in.nameIDs == nil {
		in.nameIDs = map[string]uint32{}
	}
	id := uint32(len(in.names))
	in.names, in.nameIDs[name] = append(in.names, in.arena.Intern(name)), id
	return id
}

func (in *inspection) nameAt(id uint32) string { return in.arena.TextAt(in.names[id]) }

func (in *recorder) finishScopes() {
	in.scopes = latestScopes(in.scopes)
	in.vars = in.reachable(in.vars, func(s *statementScope) *entryRange { return &s.vars })
	in.paths = in.reachable(in.paths, func(s *statementScope) *entryRange { return &s.paths })
}

func (in *recorder) reachable(entries []scopeEntry, span func(*statementScope) *entryRange) []scopeEntry {
	in.places = slices.Grow(in.places[:0], len(entries)+1)[:len(entries)+1]
	clear(in.places)
	for i := range in.scopes {
		r := span(&in.scopes[i])
		in.places[r.first]++
		in.places[r.last]--
	}
	kept, covering := entries[:0], int32(0)
	for at, e := range entries {
		covering += in.places[at]
		in.places[at] = int32(len(kept))
		if covering > 0 {
			kept = append(kept, e)
		}
	}
	in.places[len(entries)] = int32(len(kept))
	for i := range in.scopes {
		r := span(&in.scopes[i])
		r.first, r.last = uint32(in.places[r.first]), uint32(in.places[r.last])
	}
	return kept
}

// Callees gives the functions and methods that a call names, one for each class its object may
// have. Uses also gives those that PHP calls by itself.
func (r Result) Callees(n ast.NodeID) []Callee {
	if r = r.traced(); r.inspection == nil {
		return nil
	}
	found, _ := r.inspection.called(n)
	var callees []Callee
	for _, c := range r.inspection.callees[found.first:found.last] {
		if c.direct {
			callees = append(callees, r.inspection.callee(c))
		}
	}
	return callees
}

func (in *inspection) callee(c calleeRef) Callee {
	if c.why != 0 {
		return Callee{}
	}
	return Callee{Class: in.nameAt(c.class), Name: in.nameAt(c.name)}
}

// TypeOf gives the type of an expression, from docblocks and native types, and a nil Type
// where the code never runs.
func (r Result) TypeOf(n ast.NodeID) types.Type {
	if r.inspection == nil {
		return types.Type{}
	}
	return r.inspection.typeOf(n)
}

// NativeTypeOf gives the type of an expression by what PHP enforces, without docblocks.
func (r Result) NativeTypeOf(n ast.NodeID) types.Type {
	if r.inspection == nil {
		return types.Type{}
	}
	natives := r.inspection.natives
	i, ok := slices.BinarySearchFunc(natives, n, func(t nativeType, id ast.NodeID) int { return cmp.Compare(t.node, id) })
	if !ok {
		return r.inspection.typeOf(n)
	}
	return r.inspection.typ(natives[i].typ)
}

func (in *inspection) typeOf(n ast.NodeID) types.Type {
	return in.typ(in.types.at(n))
}

func (in *inspection) typ(id types.ID) types.Type {
	if id == 0 {
		return types.Type{}
	}
	return in.arena.Type(id)
}

// TypeAt gives the innermost expression at an offset that has a type.
func (r Result) TypeAt(offset uint32) (ast.Node, types.Type) {
	var found ast.Node
	var t types.Type
	r.innermost(offset, func(n ast.Node) {
		if typ := r.TypeOf(n.ID()); !typ.IsNil() {
			found, t = n, typ
		}
	})
	return found, t
}

// Variables gives the variables as a statement starts, and false for one that never runs.
func (r Result) Variables(stmt ast.NodeID) ([]Variable, bool) {
	s, ok := r.scope(stmt)
	if !ok {
		return nil, false
	}
	return r.inspection.variables(r.inspection.vars, s.vars), true
}

// Paths gives the properties and array items with a known type of their own as a statement
// starts, such as $this->name after a check.
func (r Result) Paths(stmt ast.NodeID) ([]Variable, bool) {
	s, ok := r.scope(stmt)
	if !ok {
		return nil, false
	}
	return r.inspection.variables(r.inspection.paths, s.paths), true
}

func (r Result) scope(stmt ast.NodeID) (statementScope, bool) {
	if r.inspection == nil {
		return statementScope{}, false
	}
	scopes := r.inspection.scopes
	i, ok := slices.BinarySearchFunc(scopes, stmt, func(s statementScope, id ast.NodeID) int { return cmp.Compare(s.stmt, id) })
	if !ok {
		return statementScope{}, false
	}
	return scopes[i], true
}

func (in *inspection) variables(entries []scopeEntry, span entryRange) []Variable {
	vars := make([]Variable, 0, span.last-span.first)
	for _, e := range entries[span.first:span.last] {
		vars = append(vars, Variable{Name: in.nameAt(e.name()), Type: in.typ(e.typ), Possibly: e.possibly()})
	}
	return vars
}

// VariablesAt gives the variables as the innermost statement at an offset starts.
func (r Result) VariablesAt(offset uint32) []Variable {
	var at statementScope
	r.innermost(offset, func(n ast.Node) {
		if s, ok := r.scope(n.ID()); ok {
			at = s
		}
	})
	if r.inspection == nil {
		return nil
	}
	return r.inspection.variables(r.inspection.vars, at.vars)
}

func (r Result) innermost(offset uint32, visit func(ast.Node)) {
	if r.inspection == nil {
		return
	}
	ast.Walk(r.inspection.tree.Program(), func(n ast.Node) bool {
		span := n.Span()
		if offset < span.Start || offset >= span.End {
			return false
		}
		visit(n)
		return true
	})
}
