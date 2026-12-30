// Package ruledout tells which outcomes of the branches of a file cannot come about, by what the
// analyzer knows of the types there: an if whose condition always holds, a ?? on what is never
// null, a match whose arms take every value, a loop over an array that is never empty. A coverage
// tool leaves these out of what a test has to reach.
//
// An outcome that is not listed is not known to be possible.
package ruledout

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/branches"
	"github.com/stubbedev/phpkit/types"
)

// Reason is what rules an outcome out.
type Reason uint8

const (
	// Unreached is of code that control never gets to.
	Unreached Reason = iota
	AlwaysTruthy
	AlwaysFalsy
	NeverNull
	AlwaysNull
	// Matched is when the arms or the cases take every value of the subject.
	Matched
	// NeverMatched is of an arm or a case that takes none of the values that are left for it.
	NeverMatched
	// Iterable is when a foreach is always given an array.
	Iterable
	NeverEmpty
	AlwaysEmpty
	// NeverRepeated is of a loop whose body always leaves it, or that has one item at most.
	NeverRepeated
	numReasons
)

const (
	nameUnreached     = "Unreached"
	nameAlwaysTruthy  = "AlwaysTruthy"
	nameAlwaysFalsy   = "AlwaysFalsy"
	nameNeverNull     = "NeverNull"
	nameAlwaysNull    = "AlwaysNull"
	nameMatched       = "Matched"
	nameNeverMatched  = "NeverMatched"
	nameIterable      = "Iterable"
	nameNeverEmpty    = "NeverEmpty"
	nameAlwaysEmpty   = "AlwaysEmpty"
	nameNeverRepeated = "NeverRepeated"
)

var reasonNames = [numReasons]string{
	Unreached: nameUnreached, AlwaysTruthy: nameAlwaysTruthy, AlwaysFalsy: nameAlwaysFalsy, NeverNull: nameNeverNull, AlwaysNull: nameAlwaysNull,
	Matched: nameMatched, NeverMatched: nameNeverMatched, Iterable: nameIterable, NeverEmpty: nameNeverEmpty, AlwaysEmpty: nameAlwaysEmpty, NeverRepeated: nameNeverRepeated,
}

func (r Reason) String() string { return reasonNames[r] }

// Grounds is how sure it is that an outcome cannot come about.
type Grounds uint8

const (
	// Assumed is when a docblock says so, or the analysis was not strict enough to prove it.
	Assumed Grounds = iota
	// Proven is when PHP itself makes sure of it.
	Proven
	numGrounds
)

const (
	nameAssumed = "Assumed"
	nameProven  = "Proven"
)

var groundsNames = [numGrounds]string{Assumed: nameAssumed, Proven: nameProven}

func (g Grounds) String() string { return groundsNames[g] }

// Outcome is an outcome that cannot come about.
type Outcome struct {
	// Outcome is its place in Outcomes of the table.
	Outcome uint32
	// By is what decides it, of which analyzer.Result.TypeOf gives the type: the condition, the
	// left side, the object or the subject. For code that is not reached it is the statement.
	By      ast.NodeID
	Reason  Reason
	Grounds Grounds
}

// Find lists the outcomes that cannot come about, in the order of the table. Proven are only those
// of a Result that Proves, as one of a Config with EnableProofRules does.
func Find(found branches.Table, tree *ast.File, result analyzer.Result) []Outcome {
	f := finder{table: found, tree: tree, result: result}
	for i := range found.Branches {
		f.branch(i)
	}
	return f.ruled
}

// ruling is what an answer tells of a branch.
type ruling struct {
	reason Reason
	out    []branches.OutcomeKind
}

// asking is a question and what each answer to it rules out.
type asking struct {
	question analyzer.Question
	yes, no  ruling
}

func condition(whenTrue, whenFalse branches.OutcomeKind) asking {
	return asking{question: analyzer.AskHolds, yes: ruling{AlwaysTruthy, []branches.OutcomeKind{whenFalse}}, no: ruling{AlwaysFalsy, []branches.OutcomeKind{whenTrue}}}
}

func presence(whenSet, whenNull branches.OutcomeKind) asking {
	return asking{question: analyzer.AskSet, yes: ruling{NeverNull, []branches.OutcomeKind{whenNull}}, no: ruling{AlwaysNull, []branches.OutcomeKind{whenSet}}}
}

var (
	asksIf           = condition(branches.IfTrue, branches.IfFalse)
	asksShortTernary = condition(branches.TernaryValue, branches.TernaryFallback)
	asksAnd          = condition(branches.Evaluate, branches.ShortCircuit)
	asksOr           = condition(branches.ShortCircuit, branches.Evaluate)
	asksCoalesce     = presence(branches.CoalesceValue, branches.CoalesceFallback)
	asksIsset        = presence(branches.Evaluate, branches.ShortCircuit)
	asksNullsafe     = presence(branches.NullsafeValue, branches.NullsafeNull)
	asksLoop         = asking{
		question: analyzer.AskHolds,
		yes:      ruling{AlwaysTruthy, []branches.OutcomeKind{branches.LoopExit, branches.LoopZero}},
		no:       ruling{AlwaysFalsy, []branches.OutcomeKind{branches.LoopBack, branches.LoopAgain}},
	}
	asksFirst    = asking{question: analyzer.AskEntered, yes: ruling{AlwaysTruthy, []branches.OutcomeKind{branches.LoopZero}}}
	asksIterable = asking{question: analyzer.AskIterable, yes: ruling{Iterable, []branches.OutcomeKind{branches.LoopSkip}}}
	asksItems    = asking{
		question: analyzer.AskEntered,
		yes:      ruling{NeverEmpty, []branches.OutcomeKind{branches.LoopZero}},
		no:       ruling{AlwaysEmpty, []branches.OutcomeKind{branches.LoopBack, branches.LoopAgain}},
	}
	asksAgain       = asking{question: analyzer.AskRepeated, no: ruling{NeverRepeated, []branches.OutcomeKind{branches.LoopAgain}}}
	asksMatch       = asking{question: analyzer.AskMatched, yes: ruling{Matched, []branches.OutcomeKind{branches.MatchNoArm}}}
	asksSwitch      = asking{question: analyzer.AskMatched, yes: ruling{Matched, []branches.OutcomeKind{branches.SwitchDefault}}}
	asksDefaultCase = asking{question: analyzer.AskTaken, no: ruling{Matched, []branches.OutcomeKind{branches.SwitchDefault}}}
)

type finder struct {
	table  branches.Table
	tree   *ast.File
	result analyzer.Result
	ruled  []Outcome
	// first is the place in Outcomes of those of the branch at hand, and from that in ruled.
	first, from int
	of          []branches.Outcome
}

func (f *finder) branch(at int) {
	f.first, _ = f.table.Range(at)
	f.of, f.from = f.table.Of(at), len(f.ruled)
	b := f.table.Branches[at]
	if by, reach := f.reach(b); reach != analyzer.Reached {
		for i := range f.of {
			f.rule(i, Outcome{By: by, Reason: Unreached, Grounds: f.grounds(reach == analyzer.Unreached)})
		}
		return
	}
	n := f.tree.Node(b.Node)
	switch b.Kind {
	case branches.KindIf:
		f.ask(asksIf, ast.Narrow[ast.If](n).Cond().ID())
	case branches.KindElseIf:
		f.ask(asksIf, ast.Narrow[ast.ElseIf](n).Cond().ID())
	case branches.KindTernary:
		f.ask(asksIf, ast.Narrow[ast.Ternary](n).Cond().ID())
	case branches.KindShortTernary:
		f.ask(asksShortTernary, ast.Narrow[ast.Ternary](n).Cond().ID())
	case branches.KindAnd, branches.KindLogicalAnd:
		f.ask(asksAnd, ast.Narrow[ast.Binary](n).Left().ID())
	case branches.KindOr, branches.KindLogicalOr:
		f.ask(asksOr, ast.Narrow[ast.Binary](n).Left().ID())
	case branches.KindCoalesce:
		f.ask(asksCoalesce, ast.Narrow[ast.Binary](n).Left().ID())
	case branches.KindCoalesceAssign:
		f.ask(asksCoalesce, ast.Narrow[ast.Assign](n).Target().ID())
	case branches.KindIsset:
		f.ask(asksIsset, n.ID())
	case branches.KindNullsafeProperty:
		f.ask(asksNullsafe, ast.Narrow[ast.PropertyFetch](n).Object().ID())
	case branches.KindNullsafeMethodCall:
		f.ask(asksNullsafe, ast.Narrow[ast.MethodCall](n).Object().ID())
	case branches.KindForeach:
		subject := ast.Narrow[ast.Foreach](n).Subject().ID()
		f.askOf(asksIterable, n.ID(), subject)
		f.askOf(asksItems, n.ID(), subject)
		f.ask(asksAgain, n.ID())
	case branches.KindFor:
		if conditions := ast.Narrow[ast.For](n).Cond(); conditions.Len() > 0 {
			f.tested(n.ID(), conditions.At(conditions.Len()-1).ID())
			return
		}
		f.exclude(asksLoop.yes, n.ID(), true)
		f.ask(asksAgain, n.ID())
	case branches.KindWhile:
		f.tested(n.ID(), ast.Narrow[ast.While](n).Cond().ID())
	case branches.KindDoWhile:
		f.tested(n.ID(), ast.Narrow[ast.DoWhile](n).Cond().ID())
	case branches.KindMatch:
		m := ast.Narrow[ast.Match](n)
		f.askOf(asksMatch, n.ID(), m.Subject().ID())
		for i, arm := range m.Arms().All() {
			f.arm(i, m.Subject().ID(), f.result.Answer(analyzer.AskTaken, arm.ID()))
		}
	case branches.KindSwitch:
		f.cases(at, ast.Narrow[ast.Switch](n))
	case branches.KindCatch, branches.KindFinally:
	}
}

func (f *finder) tested(loop, condition ast.NodeID) {
	f.ask(asksLoop, condition)
	f.askOf(asksFirst, loop, condition)
	f.ask(asksAgain, loop)
}

// cases asks of each body of a switch the cases that lead to it.
func (f *finder) cases(at int, n ast.Switch) {
	subject, cases := n.Subject().ID(), n.Cases()
	otherwise := false
	arms := len(f.of) - 1
	taken := make([]analyzer.Answer, arms)
	for i := range taken {
		taken[i] = analyzer.Answer{Typed: types.AlwaysFalsy, Native: types.AlwaysFalsy}
	}
	for _, one := range cases.All() {
		if one.Cond().IsNil() {
			f.askOf(asksDefaultCase, one.ID(), subject)
			otherwise = true
			continue
		}
		i := int(f.table.CaseAt(uint32(at), one.Span().Start)) - f.first
		answer := f.result.Answer(analyzer.AskTaken, one.ID())
		taken[i] = analyzer.Answer{Typed: either(taken[i].Typed, answer.Typed), Native: either(taken[i].Native, answer.Native)}
	}
	for i, answer := range taken {
		f.arm(i, subject, answer)
	}
	if !otherwise {
		f.askOf(asksSwitch, n.Node().ID(), subject)
	}
}

func either(x, y types.Truth) types.Truth {
	if x == types.AlwaysFalsy {
		return y
	}
	return x
}

func (f *finder) arm(at int, subject ast.NodeID, taken analyzer.Answer) {
	if taken.Typed == types.AlwaysFalsy {
		f.rule(at, Outcome{By: subject, Reason: NeverMatched, Grounds: f.grounds(taken.Native == types.AlwaysFalsy)})
	}
}

func (f *finder) ask(q asking, node ast.NodeID) { f.askOf(q, node, node) }

func (f *finder) askOf(q asking, node, by ast.NodeID) {
	answer := f.result.Answer(q.question, node)
	switch answer.Typed {
	case types.AlwaysTruthy:
		f.exclude(q.yes, by, answer.Native == answer.Typed)
	case types.AlwaysFalsy:
		f.exclude(q.no, by, answer.Native == answer.Typed)
	case types.MaybeTruthy:
	}
}

func (f *finder) exclude(r ruling, by ast.NodeID, natively bool) {
	for i, outcome := range f.of {
		if slices.Contains(r.out, outcome.Kind) {
			f.rule(i, Outcome{By: by, Reason: r.reason, Grounds: f.grounds(natively)})
		}
	}
}

func (f *finder) grounds(natively bool) Grounds {
	if natively && f.result.Proves() {
		return Proven
	}
	return Assumed
}

// rule notes an outcome of the branch at hand once, by what is surest.
func (f *finder) rule(at int, one Outcome) {
	one.Outcome = uint32(f.first + at)
	i, known := slices.BinarySearchFunc(f.ruled[f.from:], one, func(x, y Outcome) int { return cmp.Compare(x.Outcome, y.Outcome) })
	i += f.from
	switch {
	case !known:
		f.ruled = slices.Insert(f.ruled, i, one)
	case f.ruled[i].Grounds < one.Grounds:
		f.ruled[i] = one
	}
}

// reach tells whether control gets to the statement that a branch is in. That is not
// known of a trait, which others than the analysed classes may use.
func (f *finder) reach(b branches.Branch) (ast.NodeID, analyzer.Reach) {
	if f.inTrait(int(b.Unit)) {
		return 0, analyzer.Reached
	}
	var in ast.Kind
	var statement ast.NodeID
	ast.Covering(f.tree, b.Span, func(n ast.Node) bool {
		if _, is := ast.As[ast.Stmt](n); is && holdsStatements(in) && !declares(n.Kind()) {
			statement = n.ID()
		}
		in = n.Kind()
		return n.ID() != b.Node
	})
	if statement == 0 {
		return 0, analyzer.Reached
	}
	return statement, f.result.Reach(statement)
}

func (f *finder) inTrait(unit int) bool {
	for around := range f.table.Within(unit) {
		if class := f.table.Units[around].Class; class != 0 && f.tree.Node(class).Kind() == ast.KindTraitDecl {
			return true
		}
	}
	return false
}

func holdsStatements(kind ast.Kind) bool {
	switch kind {
	case ast.KindProgram, ast.KindNamespace, ast.KindBlock, ast.KindCase:
		return true
	}
	return false
}

func declares(kind ast.Kind) bool {
	switch kind {
	case ast.KindFunctionDecl, ast.KindClassDecl, ast.KindInterfaceDecl, ast.KindTraitDecl, ast.KindEnumDecl, ast.KindNamespace:
		return true
	}
	return false
}
