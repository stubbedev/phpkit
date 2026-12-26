package analyzer

import (
	"math"
	"slices"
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

// ChunksLost tells how many chunks an analyzer does not get back from the
// scopes of a file it analyses once more.
func (a *Analyzer) ChunksLost(in Input) int {
	a.File(in)
	spare := slices.Clone(a.chunks.spare)
	a.File(in)
	for _, c := range a.chunks.spare {
		if at := slices.Index(spare, c); at != missing {
			spare = slices.Delete(spare, at, at+1)
		}
	}
	return len(spare)
}

const (
	VariablesVisited = "variables"
	MethodsWalked    = "methods"
	ScopeNames       = "names"
	DeclaredNames    = "declared"
	MemberNames      = "members"
	ReferencesSeen   = "references"
)

// Work counts what a fresh analyzer looks at to analyse a file.
func (a *Analyzer) Work(in Input) map[string]int {
	a.arena.Reset()
	a.run(in)
	defer a.leaveFile()
	work := map[string]int{VariablesVisited: a.chunks.visited, MethodsWalked: len(a.methodWriters.found), DeclaredNames: a.declaredNames.sought, ReferencesSeen: a.references.visited}
	for _, t := range a.spareNames {
		work[ScopeNames] += t.sought + t.places.sought
	}
	for i := range a.spareUses {
		work[MemberNames] += a.spareUses[i].names.sought
	}
	return work
}
