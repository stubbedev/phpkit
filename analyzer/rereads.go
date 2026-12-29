package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

const (
	exactRereads  = 128
	fewestRereads = 8
	exactDepth    = 5

	exactQuietReads   = 1 << 13
	exactQuietRereads = 64

	outermost = rereadAt(-1)
)

type rereadAt int

type reread struct {
	reads    int
	exact    int
	head     *scope
	entry    *scope
	least    bool
	back     []jumped
	from     *scope
	captures []valued
	closures []closureSite
	lambda   types.Type
	run      uint32
}

type statementRun struct {
	id    uint32
	quiet int
}

type rereadExpr struct {
	run   uint32
	reads int
	evaluation
}

type rereads struct {
	depth int
	at    map[ast.NodeID]rereadAt
	nodes []reread
	run   statementRun
	runs  uint32
	exprs map[ast.NodeID]rereadExpr
}

func (a *Analyzer) enterRereads(n ast.NodeID) rereadAt {
	r := &a.rereads
	r.depth++
	if r.depth == 1 {
		return outermost
	}
	at, ok := r.at[n]
	if !ok {
		if r.at == nil {
			r.at = map[ast.NodeID]rereadAt{}
		}
		at = rereadAt(len(r.nodes))
		r.at[n] = at
		r.nodes = append(r.nodes, reread{exact: max(exactRereads>>max(r.depth-exactDepth, 0), fewestRereads)})
	}
	return at
}

func (a *Analyzer) leaveRereads() {
	r := &a.rereads
	r.depth--
	if r.depth > 0 || len(r.nodes) == 0 {
		return
	}
	for i := range r.nodes {
		a.releaseHead(&r.nodes[i])
		a.releaseKeptJumps(&r.nodes[i])
	}
	clear(r.at)
	clear(r.nodes)
	r.nodes = r.nodes[:0]
}

func (r *rereads) exact(at rereadAt) bool {
	return at == outermost || r.nodes[at].reads < r.nodes[at].exact
}

func (r *rereads) exactAt(n ast.NodeID) bool {
	at, ok := r.at[n]
	return !ok || r.exact(at)
}

func (r *rereads) again(at rereadAt) bool {
	if at == outermost {
		return true
	}
	r.nodes[at].reads++
	return r.nodes[at].reads <= 2*r.nodes[at].exact
}

func (r *rereads) add(at rereadAt, reads int) {
	if at != outermost {
		r.nodes[at].reads += reads
	}
}

func (r *rereads) readInRun(at rereadAt) bool {
	if at == outermost {
		return false
	}
	read := r.nodes[at].run == r.run.id
	r.nodes[at].run = r.run.id
	return read
}

func (r *rereads) keepLambda(at rereadAt, held types.Type) {
	if at != outermost {
		r.nodes[at].lambda = held
	}
}

func (r *rereads) enterRun() (outer statementRun) {
	outer = r.run
	r.runs++
	r.run = statementRun{id: r.runs}
	return outer
}

func (r *rereads) spentExpr(e ast.Expr) (evaluation, bool) {
	r.run.quiet++
	if r.run.quiet < exactQuietReads || writes(e) {
		return evaluation{}, false
	}
	kept, ok := r.exprs[e.ID()]
	return kept.evaluation, ok && kept.run == r.run.id && kept.reads >= exactQuietRereads
}

func (r *rereads) keepExpr(held evaluation) {
	if r.run.quiet < exactQuietReads {
		return
	}
	if r.exprs == nil {
		r.exprs = map[ast.NodeID]rereadExpr{}
	}
	reads := 1
	if kept := r.exprs[held.id]; kept.run == r.run.id {
		reads += kept.reads
	}
	r.exprs[held.id] = rereadExpr{run: r.run.id, reads: reads, evaluation: held}
}

func writes(e ast.Expr) bool {
	_, _, steps := stepped(e)
	return steps || e.Kind() == ast.KindAssign
}

func (r *rereads) resumeCaptures(at rereadAt, refs []written, either func(x, y types.Type) types.Type) bool {
	if r.exact(at) || r.nodes[at].captures == nil {
		return false
	}
	for i, kept := range r.nodes[at].captures {
		refs[i].valued = refs[i].with(kept, either)
	}
	return true
}

func (r *rereads) keepCaptures(at rereadAt, refs []written) {
	if r.exact(at) {
		return
	}
	kept := r.nodes[at].captures[:0]
	for _, ref := range refs {
		kept = append(kept, ref.valued)
	}
	r.nodes[at].captures = kept
}

func (r *rereads) keptClosures(at rereadAt) []closureSite {
	if r.exact(at) {
		return nil
	}
	return r.nodes[at].closures
}

func (r *rereads) keepClosures(at rereadAt, sites []closureSite) {
	if at != outermost {
		r.nodes[at].closures = sites
	}
}

// keepHead keeps what a loop within another settled on, what it was entered with, and whether
// that is the least it holds from there, which nothing was widened for.
func (a *Analyzer) keepHead(at rereadAt, entry, head *scope, least bool) {
	if at == outermost {
		a.release(head)
		return
	}
	kept := &a.rereads.nodes[at]
	a.releaseHead(kept)
	kept.head, kept.entry, kept.least = head, a.clone(entry), least
}

func (a *Analyzer) releaseHead(kept *reread) {
	if kept.head != nil {
		a.release(kept.head)
		a.release(kept.entry)
	}
	kept.head, kept.entry = nil, nil
}

// keptHead gives what a loop settled on when it was read before, with what it is entered with
// now. Where that is no less than it was then, the loop comes to hold no less than the least it
// held, so that it goes on from there. Else it does so only where it was read too often.
func (a *Analyzer) keptHead(at rereadAt, entry *scope) (*scope, bool) {
	if at == outermost {
		return nil, false
	}
	kept := &a.rereads.nodes[at]
	if kept.head == nil || a.rereads.exact(at) && (!kept.least || !a.holdsAll(entry, kept.entry)) {
		return nil, false
	}
	if !a.rereads.exact(at) && a.holdsAll(kept.head, entry) {
		return a.clone(kept.head), true
	}
	head := a.clone(entry)
	a.absorb(head, kept.head)
	if !a.rereads.exact(at) {
		head.keepFacts(kept.head)
		head.keepLinks(kept.head)
	}
	return head, true
}

// holdsAll tells whether a scope allows all that another one does: joined with it, it still
// knows what it knew.
func (a *Analyzer) holdsAll(s, less *scope) bool {
	joined := a.clone(s)
	defer a.release(joined)
	a.absorb(joined, less)
	return a.knowsNoMore(s, joined)
}

// knowsNoMore tells whether two scopes hold the same values, and whatever else is known in the
// first is in the second.
func (a *Analyzer) knowsNoMore(x, y *scope) bool {
	return a.alike(x, y, func(known, left uint32) bool { return x.links.within(known, left, noLinks) })
}

// keepLinks keeps only the links that the other scope knows as well.
func (s *scope) keepLinks(other *scope) {
	for i, v := range s.vars.apart(&other.vars) {
		known := uint32(noLinks)
		if held, ok := other.get(v.name); ok {
			known = held.links
		}
		s.vars.relink(i, s.links.common(v.links, known))
	}
}

// keepJumps keeps the jumps back of a body, and the scope from which it was read for
// them. They hold for what enters the body with no more than that one.
func (a *Analyzer) keepJumps(at rereadAt, from *scope) {
	if a.rereads.exact(at) {
		a.release(from)
		return
	}
	kept := &a.rereads.nodes[at]
	a.releaseKeptJumps(kept)
	kept.back, kept.from = a.copiedJumps(a.fn.back), from
}

func (a *Analyzer) keptJumps(at rereadAt) (from *scope, kept bool) {
	if a.rereads.exact(at) || a.rereads.nodes[at].from == nil {
		return nil, false
	}
	a.fn.back = a.copiedJumps(a.rereads.nodes[at].back)
	return a.rereads.nodes[at].from, true
}

func (a *Analyzer) releaseKeptJumps(kept *reread) {
	a.releaseJumps(kept.back)
	if kept.from != nil {
		a.release(kept.from)
	}
}

func (a *Analyzer) copiedJumps(jumps []jumped) []jumped {
	copied := make([]jumped, len(jumps))
	for i, j := range jumps {
		copied[i] = jumped{label: j.label, scope: a.clone(j.scope)}
	}
	return copied
}

// dropJumps gives back the scopes of the jumps of a body that nothing after
// them lands on.
func (a *Analyzer) dropJumps() {
	a.releaseJumps(a.fn.gotos)
	a.releaseJumps(a.fn.back)
	a.fn.gotos, a.fn.back = nil, nil
}

func (a *Analyzer) releaseJumps(jumps []jumped) {
	for _, j := range jumps {
		a.release(j.scope)
	}
}
