package analyzer

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/types"
)

// Question is what decides where code goes on.
type Question uint8

const (
	// AskHolds is of a condition: that of an if, a ternary or a loop, and the left side of && or ||.
	AskHolds Question = iota
	// AskSet is of the left side of ?? or ??=, of the object of a ?-> and of a variable of an
	// isset: whether it is there and not null.
	AskSet
	// AskMatched is of an ast.Match or an ast.Switch: whether an arm or a case takes every value
	// that the subject may have.
	AskMatched
	// AskTaken is of an arm of a match, and of a case of a switch by its own condition: whether
	// it is ever the one that is taken. It is never answered with AlwaysTruthy.
	AskTaken
	// AskIterable is of a foreach: whether it is given what it can go through. It is only
	// answered for an array.
	AskIterable
	// AskEntered is of a loop: whether its body runs at least once.
	AskEntered
	// AskRepeated is of a loop: whether its body runs again once it ran. It is never answered
	// with AlwaysTruthy.
	AskRepeated
)

// Answer is what types tell of a question.
type Answer struct {
	// Typed is what docblocks and native types tell together, and Native what holds whatever the
	// docblocks say.
	Typed, Native types.Truth
}

// Answer tells what decides at a node, for each time that its code may run: AlwaysTruthy for yes,
// AlwaysFalsy for no, and MaybeTruthy where it is one or the other or not known. An item that may
// not be there leaves open whether a value is null.
func (r Result) Answer(q Question, n ast.NodeID) Answer {
	if r.inspection != nil {
		if i, ok := slices.BinarySearchFunc(r.inspection.answers, askedNode{node: n, question: q}, askedNode.compare); ok {
			return r.inspection.answers[i].Answer
		}
	}
	return Answer{Typed: types.MaybeTruthy, Native: types.MaybeTruthy}
}

type askedNode struct {
	node     ast.NodeID
	question Question
	Answer
}

func (n askedNode) compare(other askedNode) int {
	return cmp.Or(cmp.Compare(n.node, other.node), cmp.Compare(n.question, other.question))
}

// Proves tells whether the Config had every Strictness, as EnableProofRules sets it. Only then
// does what a Result tells of native types, and of what is not reached, hold whatever other code
// writes meanwhile.
func (r Result) Proves() bool { return r.inspection != nil && r.inspection.proves }

func (a *Analyzer) answers() bool {
	return a.rec != nil && a.quiet == 0 && !a.inTrait() && !a.otherVersion
}

func (a *Analyzer) noteAnswer(q Question, n ast.NodeID, d decision) {
	if !a.answers() {
		return
	}
	if d.natively != d.truth {
		d.natively = types.MaybeTruthy
	}
	a.rec.answers = append(a.rec.answers, askedNode{node: n, question: q, Typed: d.truth, Native: d.natively})
}

// finishAnswers keeps what is the same each time that the code was walked.
func (in *recorder) finishAnswers() {
	slices.SortFunc(in.answers, askedNode.compare)
	kept := in.answers[:0]
	for from := 0; from < len(in.answers); {
		one := in.answers[from]
		for from++; from < len(in.answers) && one.compare(in.answers[from]) == 0; from++ {
			one.Typed, one.Native = agreed(one.Typed, in.answers[from].Typed), agreed(one.Native, in.answers[from].Native)
		}
		if one.Typed != types.MaybeTruthy {
			kept = append(kept, one)
		}
	}
	in.answers = kept
}

func agreed(x, y types.Truth) types.Truth {
	if x == y {
		return x
	}
	return types.MaybeTruthy
}

func (s setness) truth() types.Truth {
	switch s {
	case alwaysSet:
		return types.AlwaysTruthy
	case neverSet:
		return types.AlwaysFalsy
	}
	return types.MaybeTruthy
}

func (a *Analyzer) answerCoalesced(left ast.Expr, v valued, held setness, s *scope) {
	if !a.answers() {
		return
	}
	d := certainly(held.truth())
	switch _, starts := a.startsInitialized(left, s); {
	case held == alwaysSet && !starts, a.onlyDocumentedSet(left, v, held, s), held == neverSet && !a.allOf(v.native, isNull):
		d.natively = types.MaybeTruthy
	}
	a.noteAnswer(AskSet, left.ID(), d)
}

func (a *Analyzer) answerIsset(v ast.Expr, found setness, s *scope) {
	if a.answers() {
		a.answerCoalesced(v, a.tested(v, s), found, s)
	}
}

// tested gives what isset reads without having it recorded as read.
func (a *Analyzer) tested(v ast.Expr, s *scope) valued {
	defer a.unrecorded()()
	return a.evaluate(v, s)
}

func (a *Analyzer) answerNullsafe(object ast.Expr) {
	if !a.answers() {
		return
	}
	if on, evaluated := a.evaluation(object, 0); evaluated {
		a.noteAnswer(AskSet, object.ID(), a.valueDecision(on.valued, func(t types.Type) types.Truth { return a.nullness(t).truth() }))
	}
}

func (a *Analyzer) answerForeach(f ast.Foreach, subject valued, held heldItems) {
	if a.answers() {
		entered := certainly(types.AlwaysTruthy)
		if held&hasItems == 0 {
			entered = a.valueDecision(subject, func(t types.Type) types.Truth {
				return ordered(a.allOf(t, nonEmptyArray), a.allOf(t, types.IsEmptyShape))
			})
		}
		a.noteAnswer(AskEntered, f.ID(), entered)
		a.noteAnswer(AskIterable, f.ID(), a.valueDecision(subject, func(t types.Type) types.Truth { return ordered(a.allOf(t, isArray), false) }))
	}
}

// valueDecision asks something of a value that null answers with no.
func (a *Analyzer) valueDecision(v valued, ask func(types.Type) types.Truth) decision {
	if v.doubted {
		return undecidable
	}
	of := func(t types.Type) types.Truth {
		if t.IsNil() {
			return types.MaybeTruthy
		}
		if truth := ask(t); truth != types.AlwaysTruthy || !v.missable {
			return truth
		}
		return types.MaybeTruthy
	}
	return decision{of(v.typ), of(v.native)}
}

// answerLoop tells of a loop what the walk over its body found. What a foreach goes over tells by
// itself whether it is entered.
func (a *Analyzer) answerLoop(st ast.Stmt, enters, repeats decision, e exit) {
	if !a.answers() {
		return
	}
	if f, iterates := ast.As[ast.Foreach](st); !iterates {
		a.noteAnswer(AskEntered, st.ID(), enters)
	} else if repeats.truth == types.MaybeTruthy && !f.ByRef() {
		repeats = decision{ordered(false, a.allOf(e.iterated, hasOneItemAtMost)), ordered(false, a.allOf(e.iteratedNatively, hasOneItemAtMost))}
	}
	a.noteAnswer(AskRepeated, st.ID(), repeats)
}
