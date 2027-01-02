package session

import (
	"context"
	"fmt"
	"maps"
	"runtime"
	"runtime/debug"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
)

// CodebaseOf gives the codebase that the analyzers of the session ask.
func CodebaseOf(s *Session) *codex.Codebase { return s.codebase }

// AsksLookedAt is how many asks it takes to tell what the first of a chain of files
// reaches, each of which asked for what is inferred from the one before it.
func AsksLookedAt(files int) (reached, looked int) {
	var a askedFor
	a.reset()
	for by := 1; by < files; by++ {
		a.by[analyzer.Inference][analyzer.AskInferred].add(ask{of: uint32(by - 1), by: uint32(by)})
	}
	first := newRenewal()
	first.changes(0)
	asks := func(uint32, analyzer.Asker) *codex.Asks { return codex.NewAsks() }
	a.inferOnAll(first, asks)
	first.gives = first.inferred
	a.analyseOn(first, asks, nil)
	return len(first.inferred.files), a.by[analyzer.Inference][analyzer.AskInferred].looked
}

// Asked is a store of asks.
type Asked struct{ asked }

func NewAsked() *Asked {
	a := &Asked{}
	a.reset()
	return a
}

func (a *Asked) Add(of, by uint32) { a.add(ask{of: of, by: by}) }

func (a *Asked) Forget(files map[uint32]struct{}) { a.forget(files) }

// By gives the files whose asks of a file count, sorted.
func (a *Asked) By(of uint32) []uint32 { return slices.Sorted(a.ring(of)) }

// Len is how many asks count, and Held how many entries hold them.
func (a *Asked) Len() (n int) {
	for range a.all() {
		n++
	}
	return n
}

func (a *Asked) Held() int { return len(a.before) }

// ParsedForRenderers tells how many files are parsed for the first who asks which files render a template, and how many
// names they render.
func ParsedForRenderers(s *Session) (parsed, rendered int) {
	s.gate.read()
	defer s.gate.leave()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	runtime.GC()
	s.renderers(templateName{})
	for _, id := range s.at {
		if s.files[id].body.tree.Value() != nil {
			parsed++
		}
	}
	return parsed, len(s.renders.by)
}

// Waits tells whether an update waits for those that read.
func (s *Session) Waits() bool {
	s.gate.mu.Lock()
	defer s.gate.mu.Unlock()
	return s.gate.waiting > 0
}

const (
	graphEdgeText   = "%v %v %v %d %v %v %v %v %v"
	graphFanText    = "%v all=%t"
	graphNamesText  = "%v names %v at %v"
	graphMemberText = "{%v %v %v}"
	graphRestText   = "%v"
)

// GraphText gives all that a graph knows, one thing a line, sorted.
func GraphText(ctx context.Context, g *Graph) ([]string, error) {
	if _, err := g.Dependents(ctx, func(Code) bool { return false }); err != nil {
		return nil, err
	}
	var lines []string
	add := func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }
	fanText := func(of *fan) string {
		if of == nil {
			return token.TextNone
		}
		members := make([]string, len(of.members))
		for i, m := range of.members {
			members[i] = fmt.Sprintf(graphMemberText, g.codes.at(m.code), m.kind, m.certainty)
		}
		slices.Sort(members)
		return fmt.Sprintf(graphFanText, members, of.all)
	}
	for id, e := range g.edges.all() {
		use := g.inward(id)
		line := func(to Code) {
			add(graphEdgeText, use.from, to, fanText(use.fan), use.node, use.open, use.at, use.certainty, use.by, [...]any{use.kind, use.on})
		}
		if !use.several {
			line(use.to)
			continue
		}
		for to := range g.codesOf(e) {
			line(g.codes.at(to))
		}
	}
	for _, texts := range g.fileUses.texts {
		for _, use := range texts {
			add(graphNamesText, use.from, use.to, use.at)
		}
	}
	for _, one := range g.registered {
		r := *one
		leads := r.Leads
		r.Leads = nil
		add(graphRestText, r)
		if leads != nil {
			add(graphRestText, *leads)
		}
	}
	for path, own := range g.own {
		for i := range own {
			add(graphRestText, inward{path: path, graphEdge: g.unpack(own[i])})
		}
	}
	add(graphRestText, g.missing)
	add(graphRestText, g.acting)
	add(graphRestText, slices.Sorted(maps.Keys(g.others)))
	slices.Sort(lines)
	return lines, nil
}

// EdgeRange are edges by their numbers.
type EdgeRange struct{ First, End uint32 }

// Edges is an edgeList of which each edge tells by what it is from which one it was when it was added.
type Edges struct {
	l     edgeList
	added uint32
}

func (e *Edges) Add(count int) {
	for range count {
		e.l.add(packedEdge{from: e.added})
		e.added++
	}
}

func (e *Edges) Len() uint32 { return uint32(e.l.count) }

// Arrange leaves the edges of some ranges, one after the other, and tells which numbers they have then.
func (e *Edges) Arrange(ranges []EdgeRange) (arranged []EdgeRange) {
	a := newArranging(&e.l)
	for _, r := range ranges {
		now := a.take(edgeRange{first: edgeID(r.First), end: edgeID(r.End)})
		arranged = append(arranged, EdgeRange{uint32(now.first), uint32(now.end)})
	}
	e.l = a.done()
	return arranged
}

// Kept gives what each edge is from, as it is found by its number and as all are.
func (e *Edges) Kept() (byNumber, all []uint32) {
	for id := range e.l.count {
		byNumber = append(byNumber, e.l.at(id).from)
	}
	for id, one := range e.l.all() {
		if int(id) == len(all) {
			all = append(all, one.from)
		}
	}
	return byNumber, all
}

// Inferences are what the analyzers of the session share.
func (s *Session) Inferences() *analyzer.Inferences { return s.config.Inferences }
