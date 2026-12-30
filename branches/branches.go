// Package branches finds where the code of a file takes one way or another: every condition,
// operator, loop, match, switch, catch and finally, what each may come to, and the unit of code
// that it is in. It reads the tree alone and gives flat tables. What the types of a project rule
// out of this is for the analyzer to say.
package branches

import (
	"iter"
	"sort"

	"github.com/stubbedev/phpkit/ast"
)

// Kind is what decides where the code goes on.
type Kind uint8

const (
	KindIf Kind = iota
	KindElseIf
	KindTernary
	KindShortTernary
	KindCoalesce
	KindCoalesceAssign
	KindNullsafeProperty
	KindNullsafeMethodCall
	KindAnd
	KindOr
	KindLogicalAnd
	KindLogicalOr
	// KindIsset is between two of the variables of an isset, which PHP asks for one after another.
	KindIsset
	KindForeach
	KindFor
	KindWhile
	KindDoWhile
	KindMatch
	KindSwitch
	KindCatch
	KindFinally
	numKinds
)

const (
	nameIf                 = "If"
	nameElseIf             = "ElseIf"
	nameTernary            = "Ternary"
	nameShortTernary       = "ShortTernary"
	nameCoalesce           = "Coalesce"
	nameCoalesceAssign     = "CoalesceAssign"
	nameNullsafeProperty   = "NullsafeProperty"
	nameNullsafeMethodCall = "NullsafeMethodCall"
	nameAnd                = "And"
	nameOr                 = "Or"
	nameLogicalAnd         = "LogicalAnd"
	nameLogicalOr          = "LogicalOr"
	nameIsset              = "Isset"
	nameForeach            = "Foreach"
	nameFor                = "For"
	nameWhile              = "While"
	nameDoWhile            = "DoWhile"
	nameMatch              = "Match"
	nameSwitch             = "Switch"
	nameCatch              = "Catch"
	nameFinally            = "Finally"
)

var kindNames = [numKinds]string{
	KindIf: nameIf, KindElseIf: nameElseIf, KindTernary: nameTernary, KindShortTernary: nameShortTernary, KindCoalesce: nameCoalesce,
	KindCoalesceAssign: nameCoalesceAssign, KindNullsafeProperty: nameNullsafeProperty, KindNullsafeMethodCall: nameNullsafeMethodCall,
	KindAnd: nameAnd, KindOr: nameOr, KindLogicalAnd: nameLogicalAnd, KindLogicalOr: nameLogicalOr, KindIsset: nameIsset,
	KindForeach: nameForeach, KindFor: nameFor, KindWhile: nameWhile, KindDoWhile: nameDoWhile, KindMatch: nameMatch, KindSwitch: nameSwitch,
	KindCatch: nameCatch, KindFinally: nameFinally,
}

func (k Kind) String() string { return kindNames[k] }

// Loops tells whether it runs code again and again.
func (k Kind) Loops() bool { return k >= KindForeach && k <= KindDoWhile }

// OutcomeKind is one of the ways in which the code goes on.
type OutcomeKind uint8

const (
	IfTrue OutcomeKind = iota
	IfFalse
	// ShortCircuit is when the left operand decides, and Evaluate when the right one runs.
	ShortCircuit
	Evaluate
	CoalesceValue
	CoalesceFallback
	TernaryValue
	TernaryFallback
	NullsafeNull
	NullsafeValue
	// MatchArm is one for each arm, that of `default` too.
	MatchArm
	// MatchNoArm throws an UnhandledMatchError.
	MatchNoArm
	// SwitchCase is one for each body. Cases without statements have that of the next one.
	SwitchCase
	SwitchDefault
	// LoopEnter is when a foreach has something that it can go through, also an empty array.
	LoopEnter
	// LoopSkip is when a foreach is given an empty iterator, or what it cannot go through.
	LoopSkip
	// LoopBack is when the test of a loop lets the body run.
	LoopBack
	// LoopExit is when the test of a loop ends it.
	LoopExit
	// LoopZero is when a loop is over without its body having run.
	LoopZero
	// LoopAgain is when the body of a loop runs twice or more.
	LoopAgain
	Catch
	// Finally is when the block runs as its try is done or left by a jump.
	Finally
	// FinallyException is when the block runs with an exception on its way through.
	FinallyException
	numOutcomeKinds
)

const (
	nameIfTrue           = "IfTrue"
	nameIfFalse          = "IfFalse"
	nameShortCircuit     = "ShortCircuit"
	nameEvaluate         = "Evaluate"
	nameCoalesceValue    = "CoalesceValue"
	nameCoalesceFallback = "CoalesceFallback"
	nameTernaryValue     = "TernaryValue"
	nameTernaryFallback  = "TernaryFallback"
	nameNullsafeNull     = "NullsafeNull"
	nameNullsafeValue    = "NullsafeValue"
	nameMatchArm         = "MatchArm"
	nameMatchNoArm       = "MatchNoArm"
	nameSwitchCase       = "SwitchCase"
	nameSwitchDefault    = "SwitchDefault"
	nameLoopEnter        = "LoopEnter"
	nameLoopSkip         = "LoopSkip"
	nameLoopBack         = "LoopBack"
	nameLoopExit         = "LoopExit"
	nameLoopZero         = "LoopZero"
	nameLoopAgain        = "LoopAgain"
	nameFinallyException = "FinallyException"
)

var outcomeNames = [numOutcomeKinds]string{
	IfTrue: nameIfTrue, IfFalse: nameIfFalse, ShortCircuit: nameShortCircuit, Evaluate: nameEvaluate, CoalesceValue: nameCoalesceValue,
	CoalesceFallback: nameCoalesceFallback, TernaryValue: nameTernaryValue, TernaryFallback: nameTernaryFallback, NullsafeNull: nameNullsafeNull,
	NullsafeValue: nameNullsafeValue, MatchArm: nameMatchArm, MatchNoArm: nameMatchNoArm, SwitchCase: nameSwitchCase, SwitchDefault: nameSwitchDefault,
	LoopEnter: nameLoopEnter, LoopSkip: nameLoopSkip, LoopBack: nameLoopBack, LoopExit: nameLoopExit, LoopZero: nameLoopZero, LoopAgain: nameLoopAgain,
	Catch: nameCatch, Finally: nameFinally, FinallyException: nameFinallyException,
}

func (k OutcomeKind) String() string { return outcomeNames[k] }

// Numbered tells whether a branch may have several outcomes of the kind, which Outcome.Arm tells apart.
func (k OutcomeKind) Numbered() bool { return k == MatchArm || k == SwitchCase || k == Catch }

// UnitKind is what makes PHP run a piece of code.
type UnitKind uint8

const (
	// UnitFile is what a file runs outside of functions.
	UnitFile UnitKind = iota
	UnitFunction
	UnitMethod
	UnitHook
	UnitClosure
	UnitArrowFunction
)

// Unit is code that runs by a call of its own. What has no body is none.
type Unit struct {
	Span ast.Span
	// Node declares the unit, and is the ast.Program for a file.
	Node ast.NodeID
	// Class declares the class of a method or a hook, and is 0 for any other.
	Class ast.NodeID
	// Parent is the unit around it, and the unit itself for the file.
	Parent uint32
	Kind   UnitKind
}

// Branch is a place where the code goes on in one of several ways.
type Branch struct {
	Span ast.Span
	// Node is what decides: the ast.If, ast.ElseIf, ast.Binary and so on. For an isset it is the
	// variable that is asked for, after which the next one is only when it is set.
	Node ast.NodeID
	// Unit is the place in Units of the code that it is in.
	Unit     uint32
	outcomes uint32
	Kind     Kind
}

// Outcome is one of the ways in which a branch goes on.
type Outcome struct {
	// Span is that of the arm, the cases, the caught class or the finally block, and that of the
	// branch for the others.
	Span ast.Span
	// Branch is the place in Branches of what it comes from.
	Branch uint32
	// Arm counts the outcomes of a Numbered kind in the order of the source.
	Arm  uint32
	Kind OutcomeKind
}

// Table is what Find gives. Units, branches and outcomes are in the order of the source, one
// that is around another first.
type Table struct {
	Units    []Unit
	Branches []Branch
	Outcomes []Outcome
}

// Range gives the first outcome of a branch in Outcomes and the one after its last.
func (t *Table) Range(branch int) (from, to int) {
	to = len(t.Outcomes)
	if branch+1 < len(t.Branches) {
		to = int(t.Branches[branch+1].outcomes)
	}
	return int(t.Branches[branch].outcomes), to
}

// Of gives the outcomes of a branch.
func (t *Table) Of(branch int) []Outcome {
	from, to := t.Range(branch)
	return t.Outcomes[from:to]
}

// CaseAt gives the outcome of a switch that the case at an offset leads to.
func (t *Table) CaseAt(branch, offset uint32) uint32 {
	from, to := t.Range(int(branch))
	for i := from; i < to; i++ {
		if of := t.Outcomes[i]; of.Kind == SwitchCase && of.Span.Start <= offset && offset < of.Span.End {
			return uint32(i)
		}
	}
	return uint32(to - 1)
}

// UnitAt gives the innermost unit that has an offset.
func (t *Table) UnitAt(offset uint32) int {
	at := sort.Search(len(t.Units), func(i int) bool { return t.Units[i].Span.Start > offset }) - 1
	for at > 0 && offset >= t.Units[at].Span.End {
		at = int(t.Units[at].Parent)
	}
	return max(at, 0)
}

// Within gives the unit and those around it, the innermost first.
func (t *Table) Within(unit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for yield(unit) && unit > 0 {
			unit = int(t.Units[unit].Parent)
		}
	}
}
