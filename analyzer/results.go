package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/codex"
)

// resultID numbers what the analyzers of a codebase found for all of them, from one.
type resultID uint32

// result is what each of these has: the file whose code is read first for it, and the others that were read for it, sorted.
type result struct {
	id   resultID
	on   []resultID
	from *codex.File
}

// resting collects the results that are read for one that is being made.
type resting struct{ on []resultID }

func (r *resting) add(id resultID) {
	if n := len(r.on); n == 0 || r.on[n-1] != id {
		r.on = append(r.on, id)
	}
}

// settled gives each of them once, in the least room.
func (r *resting) settled() []resultID {
	slices.Sort(r.on)
	return slices.Clone(slices.Compact(r.on))
}

// restsOn notes that what is being made for others rests on a result.
func (a *Analyzer) restsOn(id resultID) {
	if a.asks.resting != nil {
		a.asks.resting.add(id)
	}
}

// resultIDs gives numbers, those first that nothing has or rests on any more.
type resultIDs struct {
	last resultID
	free []resultID
}

func (r *resultIDs) next() resultID {
	if n := len(r.free); n > 0 {
		id := r.free[n-1]
		r.free = r.free[:n-1]
		return id
	}
	r.last++
	return r.last
}
