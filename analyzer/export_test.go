package analyzer

import (
	"iter"
	"math"
	"reflect"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

func (a *Analyzer) FactsCarried(in Input) int {
	a.arena.Reset()
	a.run(in)
	defer a.leaveFile()
	facts, links := 0, 0
	for _, s := range a.spare {
		facts = max(facts, cap(s.facts))
	}
	for _, c := range a.chunks.spare {
		for _, v := range c.vars {
			links = max(links, a.links.length(v.links))
		}
	}
	return facts + links
}

func (t *linkTable) length(id uint32) int {
	n := 0
	for ; id != noLinks; id = t.at(id).next {
		n++
	}
	return n
}

const (
	viewField = "by"
	itemsOf   = "[]"
	pathDot   = "."
)

// HeldForOthers gives the fields in which the analyzers that inferred for this one still have a
// class or a member by its view of the codebase, once they begin a file for another one.
func (a *Analyzer) HeldForOthers(in Input) []string {
	var held []string
	for _, spare := range a.inferences().spare {
		spare.consult(a.cb.View(nil))
		spare.begin(in)
		views := viewsHeld{of: reflect.ValueOf(spare.cb).Pointer(), seen: map[uintptr]bool{}, found: &held}
		views.in(reflect.ValueOf(spare).Elem(), token.TextNone)
	}
	slices.Sort(held)
	return slices.Compact(held)
}

type viewsHeld struct {
	of    uintptr
	seen  map[uintptr]bool
	found *[]string
}

func (h viewsHeld) in(v reflect.Value, at string) {
	switch v.Type() {
	case reflect.TypeFor[codex.Class](), reflect.TypeFor[codex.Lookup]():
		if by := v.FieldByName(viewField).Pointer(); by != 0 && by != h.of {
			*h.found = append(*h.found, at)
		}
		return
	case reflect.TypeFor[codex.Codebase](), reflect.TypeFor[types.Arena](), reflect.TypeFor[types.Checker](), reflect.TypeFor[Inferences]():
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			h.in(v.Elem(), at)
		}
	case reflect.Pointer:
		if !v.IsNil() && !h.seen[v.Pointer()] {
			h.seen[v.Pointer()] = true
			h.in(v.Elem(), at)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			h.in(v.Field(i), at+pathDot+v.Type().Field(i).Name)
		}
	case reflect.Slice, reflect.Array:
		if !isPlainKind(v.Type().Elem()) {
			for i := range v.Len() {
				h.in(v.Index(i), at+itemsOf)
			}
		}
	case reflect.Map:
		for entry := v.MapRange(); entry.Next(); {
			h.in(entry.Key(), at+itemsOf)
			h.in(entry.Value(), at+itemsOf)
		}
	}
}

func isPlainKind(t reflect.Type) bool {
	return t.Kind() <= reflect.Complex128 || t.Kind() == reflect.String
}

func (a *Analyzer) AnalyseEachTwin() { a.leastTwins = math.MaxInt }

func (a *Analyzer) TypesMade() int { return a.arena.Len() }

// PatternsHeld counts the patterns that are parsed already.
func (a *Analyzer) PatternsHeld() int { return len(a.patterns) }

func CompareVersions(x, y string) int { return compareVersions(x, y) }

const pooled = 64

// ChunksLost tells how many of the chunks an analyzer is given it does not get
// back from the scopes of a file.
func (a *Analyzer) ChunksLost(in Input) int {
	return lost(a, in, &a.chunks.spare, func() *variableChunk { return &variableChunk{} })
}

// ReferencesLost is ChunksLost for the tables of references.
func (a *Analyzer) ReferencesLost(in Input) int {
	return lost(a, in, &a.references.spare, func() *referenceTable { return &referenceTable{pool: &a.references} })
}

func lost[T comparable](a *Analyzer, in Input, pool *[]T, fresh func() T) int {
	var given [pooled]T
	for i := range given {
		given[i] = fresh()
	}
	*pool = append(*pool, given[:]...)
	a.File(in)
	missed := 0
	for _, g := range given {
		if !slices.Contains(*pool, g) {
			missed++
		}
	}
	return missed
}

const (
	VariablesVisited = "variables"
	MethodsWalked    = "methods"
	ScopeNames       = "names"
	DeclaredNames    = "declared"
	MemberNames      = "members"
	ReferencesSeen   = "references"
	ClassesCompared  = "classes"
	TypesStored      = "types"
	PairsRelated     = "pairs"
	PartsPassed      = "parts"
	SlotsVisited     = "slots"
	BodiesRead       = "bodies"
	BytesRead        = "bytes"
	FactsHandled     = "facts"
	FactsPassed      = "passed"
	ChunksCopied     = "chunks"
	Evaluations      = "evaluations"
	CopiesPassed     = "copies"
	TypesJoined      = "joined"
	MembersChecked   = "checked"
	CodeSearched     = "searched"
	MixedHeld        = "held"
	HooksSought      = "hooks"
	KeyBytes         = "keys"
	ReturnsFollowed  = "returns"
	NamesInherited   = "inherited"
	SiblingsRead     = "siblings"
	BodiesMet        = "met"
)

// comparingHierarchy counts how often the checker asks whether a class extends
// another, or which ones it extends.
type comparingHierarchy struct {
	types.Hierarchy
	compared int
}

func (h *comparingHierarchy) Extends(class, ancestor string) bool {
	h.compared++
	return h.Hierarchy.Extends(class, ancestor)
}

func (h *comparingHierarchy) Ancestors(class string) iter.Seq[string] {
	h.compared++
	return h.Hierarchy.Ancestors(class)
}

// ObjectsFollowed counts the objects of which the names are looked for to write what they
// hold or to mark what they are in a file.
func (a *Analyzer) ObjectsFollowed(in Input) int {
	before := a.aliases.followed
	a.File(in)
	return a.aliases.followed - before
}

// Work counts what a fresh analyzer looks at to analyse a file.
func (a *Analyzer) Work(in Input) map[string]int {
	classes := &comparingHierarchy{Hierarchy: a.cb}
	a.check = types.NewChecker(classes)
	a.arena.Reset()
	a.arena.NormalizeAgainst(classes)
	related, passed, joined := a.arena.PairsRelated(), a.arena.PartsPassed(), a.arena.TypesJoined()
	a.run(in)
	defer a.leaveFile()
	work := map[string]int{VariablesVisited: a.chunks.visited, MethodsWalked: len(a.methodUses.found), DeclaredNames: a.declaredNames.sought, ReferencesSeen: a.references.visited, ClassesCompared: classes.compared, TypesStored: a.arena.Size(), PairsRelated: a.check.PairsRelated() + a.arena.PairsRelated() - related, PartsPassed: a.arena.PartsPassed() - passed, FactsHandled: a.factsWeighed + a.listed.pairs.linked + a.cascade.subjects.linked, FactsPassed: a.chunks.passedFacts, ChunksCopied: a.chunks.copied, Evaluations: a.flow.sought, CopiesPassed: a.writeFlow.passed, TypesJoined: a.arena.TypesJoined() - joined, MembersChecked: a.membersChecked(), CodeSearched: a.codeSearched, MixedHeld: a.flow.mixed.added, HooksSought: a.hooksSought, KeyBytes: a.keyed, ReturnsFollowed: a.returnsFollowed, NamesInherited: a.namesInherited, SiblingsRead: a.siblingsRead, BodiesMet: a.staticUses.met}
	if a.infersUndeclared() {
		inferred := a.inferences()
		work[SlotsVisited], work[BodiesRead], work[BytesRead] = int(inferred.visited.Load()), int(inferred.bodies.Load()), int(inferred.bytes.Load())
	}
	for _, t := range a.spareNames {
		work[ScopeNames] += t.sought + t.places.sought
	}
	for i := range a.spareUses {
		work[MemberNames] += a.spareUses[i].names.sought
	}
	return work
}

// membersChecked counts the members that the checks of all kinds go through in the classes of
// the file.
func (a *Analyzer) membersChecked() int {
	checked := 0
	for c := range a.file.Classes() {
		for of := range inheritances {
			for range a.unchecked(a.cb.Declared(c), of) {
				checked++
			}
		}
	}
	return checked
}

// WorkWideningDeep counts the pairs of types and the levels that a fresh analyzer
// looks at to widen an array of so many levels by another.
func (a *Analyzer) WorkWideningDeep(levels int) (pairs, looked int) {
	ar := a.arena
	before, after := ar.Shape(types.ShapeSpec{}), ar.Null()
	for range levels {
		before, after = ar.List(before, types.MaybeEmpty), ar.List(after, types.NonEmptySize)
	}
	a.widened(before, ar.Widen(before, after))
	return ar.PairsRelated(), a.arrayLevels
}

// DepthBehind tells how deep an array of so many levels is found to be in a file, where
// so many other types were made before it.
func (a *Analyzer) DepthBehind(in Input, others, levels int) int {
	a.File(in)
	for i := range others {
		a.arena.List(a.arena.IntLit(int64(i)), types.MaybeEmpty)
	}
	t := a.arena.Null()
	for range levels {
		t = a.arena.List(t, types.MaybeEmpty)
	}
	return a.arrayDepth(t)
}

// Searches counts the code that is searched to analyse a file after those that were before it.
func (a *Analyzer) Searches(in Input) int {
	before := a.codeSearched
	a.File(in)
	return a.codeSearched - before
}
