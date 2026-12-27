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
		if head := r.nodes[i].head; head != nil {
			a.release(head)
		}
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

func (a *Analyzer) keepHead(at rereadAt, head *scope) {
	if a.rereads.exact(at) {
		a.release(head)
		return
	}
	a.rereads.nodes[at].head = head
}

func (a *Analyzer) keptHead(at rereadAt, start *scope) (*scope, bool) {
	if a.rereads.exact(at) || a.rereads.nodes[at].head == nil {
		return nil, false
	}
	head, kept := a.clone(start), a.rereads.nodes[at].head
	a.rereads.nodes[at].head = nil
	a.absorb(head, kept)
	head.keepFacts(kept)
	a.release(kept)
	return head, true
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
