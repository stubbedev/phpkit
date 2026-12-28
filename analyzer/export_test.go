package analyzer

import (
	"iter"
	"math"
	"slices"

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

func (a *Analyzer) AnalyseEachTwin() { a.leastTwins = math.MaxInt }

func (a *Analyzer) TypesMade() int { return a.arena.Len() }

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
	ChunksCopied     = "chunks"
	Evaluations      = "evaluations"
	CopiesPassed     = "copies"
	TypesJoined      = "joined"
	MembersChecked   = "checked"
	BodiesSearched   = "searched"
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

// Work counts what a fresh analyzer looks at to analyse a file.
func (a *Analyzer) Work(in Input) map[string]int {
	classes := &comparingHierarchy{Hierarchy: a.cb}
	a.check = types.NewChecker(classes)
	a.arena.Reset()
	a.arena.NormalizeAgainst(classes)
	related, passed, joined := a.arena.PairsRelated(), a.arena.PartsPassed(), a.arena.TypesJoined()
	a.run(in)
	defer a.leaveFile()
	work := map[string]int{VariablesVisited: a.chunks.visited, MethodsWalked: len(a.methodUses.found), DeclaredNames: a.declaredNames.sought, ReferencesSeen: a.references.visited, ClassesCompared: classes.compared, TypesStored: a.arena.Size(), PairsRelated: a.check.PairsRelated() + a.arena.PairsRelated() - related, PartsPassed: a.arena.PartsPassed() - passed, FactsHandled: a.factsWeighed + a.listed.pairs.linked + a.cascade.subjects.linked, ChunksCopied: a.chunks.copied, Evaluations: a.flow.sought, CopiesPassed: a.writeFlow.passed, TypesJoined: a.arena.TypesJoined() - joined, MembersChecked: a.membersChecked(), BodiesSearched: a.bodiesSearched}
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

// Unsettled tells how often a loop was not settled by the last of its rounds.
func Unsettled(a *Analyzer) int { return a.unsettled }
