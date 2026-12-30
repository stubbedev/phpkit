// Package paths tells the ways through a function, each by the outcomes of its branches one after
// another, and which of them contradict themselves: that take a variable for null and later for a
// string while nothing wrote it in between.
//
// A path begins where the function does and ends where it is left. One that code catches an
// exception on begins at the catch, or at the finally that the exception goes through, since it
// may come from anywhere in the try. A loop has a path for no run, LoopZero, for one, LoopBack and
// then LoopExit, and for more, LoopBack and then LoopAgain, after which its outcomes are left out
// until it is over. A break ends either early. The body of a loop where a path begins counts as its first run.
//
//	reader := paths.NewReader(source)
//	through, err := reader.Of(unit, nil)
//	through.All().Returned       // how many there are
//	through.Possible().Returned  // how many do not contradict themselves
//	for path := range through.Each() {
//	}
//
// The paths are counted on a graph without being listed, so that millions of them cost little.
package paths

import (
	"errors"
	"iter"
	"math/big"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/types"
)

// Source is a file and what is known of it. What a path contradicts itself by are native types
// and what PHP's own functions tell, so it is as sure as the Result, see analyzer.Result.Proves.
type Source struct {
	Tree     *ast.File
	Text     string
	Names    *names.Table
	Branches branches.Table
	Result   analyzer.Result
	Known    Declarations
}

// Declarations looks up what the project declares, as session.Declarations does.
type Declarations interface {
	types.Hierarchy
	Class(name string) (codex.Class, bool)
	Function(name string) (codex.Member, bool)
}

const (
	gotoFound   = "a goto leads through the function"
	graphTooBig = "the graph of the function is too large"
)

var (
	// ErrGoto is of a function with a goto, which may go round without a loop.
	ErrGoto = errors.New(gotoFound)
	// ErrTooLarge is of a function whose graph has more than 65536 nodes.
	ErrTooLarge = errors.New(graphTooBig)
)

// End is how a path is over.
type End uint8

const (
	// Returned is when the function returns, or runs to its end.
	Returned End = iota
	// Left is by a throw, an exit, a match without an arm or a call that never returns.
	Left
	numEnds
)

const (
	nameReturned = "Returned"
	nameLeft     = "Left"
)

var endNames = [numEnds]string{Returned: nameReturned, Left: nameLeft}

func (e End) String() string { return endNames[e] }

// Path is a way through a function.
type Path struct {
	// Outcomes are places in Outcomes of the table. They are only valid until the next path.
	Outcomes []uint32
	End      End
}

// Count is how many paths there are by their End. What throws at a call is not among them. Exact is
// false when there were too many states to follow, so that some contradictions were not looked for.
type Count struct {
	Returned, Left *big.Int
	Exact          bool
}

// Verdict is what is known of a sequence of outcomes.
type Verdict uint8

const (
	// NoPath is when the function has no such path.
	NoPath Verdict = iota
	// Contradictory is when it has, but no call can take it.
	Contradictory
	// Possible is when nothing is known against it.
	Possible
	numVerdicts
)

const (
	nameNoPath        = "NoPath"
	nameContradictory = "Contradictory"
	namePossible      = "Possible"
)

var verdictNames = [numVerdicts]string{NoPath: nameNoPath, Contradictory: nameContradictory, Possible: namePossible}

func (v Verdict) String() string { return verdictNames[v] }

// Paths are those through one unit.
type Paths struct {
	all, possible *search
}

// All counts the paths, with those that contradict themselves.
func (p *Paths) All() Count { return p.all.count() }

// Possible counts the paths that do not contradict themselves.
func (p *Paths) Possible() Count { return p.possible.count() }

// Each gives the paths that do not contradict themselves, in the order of the code.
func (p *Paths) Each() iter.Seq[Path] { return p.possible.each }

// Judge tells whether a call may take these outcomes one after another and be over then.
func (p *Paths) Judge(outcomes []uint32) Verdict {
	switch {
	case p.possible.takes(outcomes):
		return Possible
	case p.all.takes(outcomes):
		return Contradictory
	}
	return NoPath
}

// Reader gives the paths of the units of a file. It serves one goroutine, as do its Paths.
type Reader struct {
	Source
	reads map[ast.NodeID][]analyzer.VariableRead
	facts *facts
	index branches.Index
}

// NewReader reads what the units of a file have in common.
func NewReader(source Source) *Reader {
	r := &Reader{Source: source, index: branches.NewIndex(&source.Branches), reads: map[ast.NodeID][]analyzer.VariableRead{}}
	for read := range source.Result.VariableReads() {
		r.reads[read.Code] = append(r.reads[read.Code], read)
	}
	r.facts = newFacts(&r.Source)
	return r
}

// Of gives the paths through a unit, which is its place in Units of the table, but for those with
// one of the outcomes in without. These may be what the package ruledout gives, and are in rising
// order.
func (r *Reader) Of(unit uint32, without []uint32) (*Paths, error) {
	b := &builder{Reader: r, unit: unit, without: without}
	if err := b.build(); err != nil {
		return nil, err
	}
	return &Paths{all: newSearch(b.graph, nil), possible: newSearch(b.graph, newStates(r.facts, &b.variables))}, nil
}
