package compiled

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/branches"
)

// Seen is an outcome as an extension has it, which knows instructions and their lines, not code.
type Seen struct {
	// At is the place of the instruction that decides in those of its unit.
	At   uint32
	Line uint32
	// Kind is what the outcome looks like. A loop that cannot run twice looks like an if, and a
	// switch (true) may look like a match.
	Kind branches.OutcomeKind
	// Arm is that of a MatchArm or a SwitchCase.
	Arm uint32
}

// Locate leads the outcomes that an extension lists for one unit back to those of the table, and
// appends a place in the Outcomes of the table for each, or None where the code does not tell which
// it is. It takes all that the extension knows of the unit, whether it happened or not, since
// instructions of one kind on a line are told apart by their order.
func (c Code) Locate(dst []uint32, found branches.Table, unit uint32, seen []Seen) []uint32 {
	var sites, ways []uint32
	for _, s := range seen {
		sites, ways = sites[:0], ways[:0]
		for _, other := range seen {
			if other.Line == s.Line && other.besides(s) {
				sites = append(sites, other.At)
			}
		}
		slices.Sort(sites)
		sites = slices.Compact(sites)
		at, _ := slices.BinarySearchFunc(c.Jumps, Jump{Unit: unit, Line: s.Line}, inOrder)
		for ; at < len(c.Jumps) && c.Jumps[at].Unit == unit && c.Jumps[at].Line == s.Line; at++ {
			if way := c.shows(c.Jumps[at], found, s); way != None {
				ways = append(ways, way)
			}
		}
		way := None
		if len(ways) == len(sites) {
			way = ways[slices.Index(sites, s.At)]
		} else if ways = slices.Compact(ways); len(ways) == 1 {
			way = ways[0]
		}
		if way == None {
			way = c.chosen(found, unit, seen, s)
		}
		dst = append(dst, way)
	}
	return dst
}

// chosen gives the outcome of the match or switch on the line of one that was seen, if it is the only
// one there and all of its outcomes were seen, on that line or after it. PHP then knew constants by
// which it does not evaluate conditions on their own lines.
func (c Code) chosen(found branches.Table, unit uint32, seen []Seen, s Seen) uint32 {
	kind, chooses := choosing(s.Kind)
	if !chooses {
		return None
	}
	branch, others := None, false
	note := func(in, line, other uint32) {
		if in == unit && line == s.Line && found.Branches[other].Kind == kind {
			others = others || branch != None && branch != other
			branch = other
		}
	}
	for _, one := range c.choices {
		note(one.unit, one.line, one.branch)
	}
	if branch == None {
		return None
	}
	for _, j := range c.Jumps {
		note(j.Unit, j.Line, j.Branch)
	}
	if others {
		return None
	}
	way := None
	from, to := found.Range(int(branch))
	for i := from; i < to; i++ {
		if s.is(found.Outcomes[i]) {
			way = uint32(i)
		}
		if !slices.ContainsFunc(seen, func(other Seen) bool { return other.Line >= s.Line && other.is(found.Outcomes[i]) }) {
			return None
		}
	}
	return way
}

// choosing gives the kind of branch that has an outcome, if that is one that chooses.
func choosing(outcome branches.OutcomeKind) (kind branches.Kind, chooses bool) {
	switch outcome {
	case branches.MatchArm, branches.MatchNoArm:
		return branches.KindMatch, true
	case branches.SwitchCase, branches.SwitchDefault:
		return branches.KindSwitch, true
	}
	return kind, false
}

func inOrder(x, y Jump) int {
	return cmp.Or(cmp.Compare(x.Unit, y.Unit), cmp.Compare(x.Line, y.Line))
}

// besides tells whether two outcomes may be of one kind of instruction, which then are counted
// together.
func (s Seen) besides(other Seen) bool {
	return testOf(s.Kind) == testOf(other.Kind) && s.arm() == other.arm()
}

// arm gives what tells the outcomes of one instruction apart.
func (s Seen) arm() uint32 {
	if s.Kind == branches.MatchArm || s.Kind == branches.SwitchCase {
		return s.Arm
	}
	return 0
}

func (s Seen) is(o branches.Outcome) bool {
	return s.besides(Seen{Kind: o.Kind, Arm: o.Arm}) && s.Kind == o.Kind
}

// testOf gives one kind for the two outcomes of a test.
func testOf(kind branches.OutcomeKind) branches.OutcomeKind {
	switch kind {
	case branches.IfFalse:
		return branches.IfTrue
	case branches.Evaluate:
		return branches.ShortCircuit
	case branches.CoalesceFallback:
		return branches.CoalesceValue
	case branches.TernaryFallback:
		return branches.TernaryValue
	case branches.NullsafeValue:
		return branches.NullsafeNull
	case branches.LoopSkip:
		return branches.LoopEnter
	case branches.LoopExit:
		return branches.LoopBack
	}
	return kind
}

// shows gives the outcome of the branch of a jump that looks like the one which was seen.
func (c Code) shows(j Jump, found branches.Table, s Seen) uint32 {
	switch j.Kind {
	case JumpTable:
		from, to := found.Range(int(j.Branch))
		for i := from; i < to; i++ {
			if s.is(found.Outcomes[i]) {
				return uint32(i)
			}
		}
		return None
	case JumpTest:
		switch s.Kind {
		case branches.IfTrue:
			return j.Outcomes[OnTrue]
		case branches.IfFalse:
			return j.Outcomes[OnFalse]
		}
	}
	for _, o := range j.Outcomes {
		switch {
		case o == None:
		case s.is(found.Outcomes[o]) && !isLoop(found.Outcomes[o].Kind, j.Kind), s.Kind == branches.MatchArm && s.Arm == body(found, o) && c.identical(j):
			return o
		}
	}
	return None
}

// isLoop tells of the test of a loop that never runs again, which does not look like one.
func isLoop(kind branches.OutcomeKind, jump JumpKind) bool {
	return jump == JumpTest && testOf(kind) == branches.LoopBack
}

// identical tells whether a jump is of a switch that tests its cases by themselves.
func (c Code) identical(j Jump) bool {
	if j.Kind != JumpDefault {
		return j.Kind == JumpTest
	}
	return slices.ContainsFunc(c.Jumps, func(other Jump) bool { return other.Branch == j.Branch && other.Kind == JumpTest })
}

// body counts the bodies of a switch before that of one of its outcomes, in the order of the
// source and with that of the default among them. It is None for what is of no switch.
func body(found branches.Table, outcome uint32) uint32 {
	of := found.Outcomes[outcome]
	if of.Kind != branches.SwitchCase && of.Kind != branches.SwitchDefault {
		return None
	}
	from, to := found.Range(int(of.Branch))
	cases, last := found.Outcomes[from:to], found.Outcomes[to-1]
	written := last.Kind == branches.SwitchDefault && last.Span != found.Branches[of.Branch].Span
	if of.Kind == branches.SwitchDefault && !written {
		return uint32(len(cases) - 1)
	}
	before := uint32(0)
	shared := false
	for _, o := range cases {
		if o.Kind == branches.SwitchCase {
			if o.Span.End < of.Span.End {
				before++
			}
			shared = shared || o.Span.End == last.Span.End
		}
	}
	if written && !shared && last.Span.End < of.Span.End {
		before++
	}
	return before
}
