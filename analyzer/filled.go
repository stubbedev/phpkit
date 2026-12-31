package analyzer

import (
	"math"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// returnsFilled tells whether a call gives an array that has items, though its declaration only
// says that it is an array: no body that it may run returns another.
func (a *Analyzer) returnsFilled(d declared) bool {
	if a.features&FeatureFollowFilled == 0 {
		return false
	}
	native := d.member.Native()
	if native.Kind() != types.KindArray || native.NonEmpty() {
		return false
	}
	if d.kind == FunctionCall || d.exact {
		return a.fillsItself(d)
	}
	return a.fillsBelow(d)
}

func (a *Analyzer) fillsItself(d declared) bool {
	if !a.runsReadably(d) {
		return false
	}
	found := a.inferenceOf(d)
	return found != nil && found.filled
}

// fillsBelow is fillsItself of a method that a subtype may replace. The same method is read again
// for a class that has it from a trait, where self is another.
func (a *Analyzer) fillsBelow(d declared) bool {
	subtypes, all := a.cb.Subtypes(d.class.Name())
	if !all {
		return false
	}
	runs := false
	for _, k := range append([]codex.Class{d.class}, subtypes...) {
		look, ok := k.Method(d.member.Name())
		if !ok {
			return false
		}
		if look.Member().Flags()&symbols.Abstract != 0 || look.Declaring().Kind() == symbols.Interface {
			continue
		}
		body := methodCalled(d.kind, k, look, d.receiver, d.at)
		body.exact = true
		if !a.fillsItself(body) {
			return false
		}
		runs = true
	}
	return runs
}

func (a *Analyzer) filledArray(t types.Type) types.Truth {
	return ordered(a.allOf(t, nonEmptyArray), false)
}

// filledArrays makes the arrays of a type ones that have items.
func (a *Analyzer) filledArrays(t types.Type) types.Type {
	filled := a.arena.MixedArray(types.NonEmptySize)
	return a.arena.Map(t, func(atom types.Type) (types.Type, bool) {
		if !isArray(atom) || atom.NonEmpty() {
			return atom, true
		}
		if with := a.check.Intersect(a.arena, atom, filled); with.Kind() != types.KindNever {
			return with, true
		}
		return atom, true
	})
}

// filledFrom are the builtins that give an array with items where one of the arguments between two
// places is one. With more arguments than the most they may leave items out.
var filledFrom = map[string]struct{ from, to, most int }{
	functionArrayMap:    {secondArg, math.MaxInt, math.MaxInt},
	functionArrayKeys:   {firstArg, 1, 1},
	functionArrayValues: {firstArg, 1, 1},
	functionArrayChunk:  {firstArg, 1, math.MaxInt},
}

// fillsFrom tells whether a builtin surely gives an array with items by what it is passed. What
// range() cannot fill it throws for, since PHP 8.
func (a *Analyzer) fillsFrom(c callee, args []argument) bool {
	if a.features&FeatureFollowFilled == 0 || c.class != (codex.Class{}) || !a.builtin(c) {
		return false
	}
	if c.subject.name == functionRange {
		return a.cb.Version() >= token.PHP80
	}
	kept, known := filledFrom[c.subject.name]
	if !known || len(args) <= kept.from || len(args) > kept.most {
		return false
	}
	if slices.ContainsFunc(args, func(g argument) bool { return g.unpack || g.name != token.TextNone }) {
		return false
	}
	return slices.ContainsFunc(args[kept.from:min(kept.to, len(args))], func(g argument) bool {
		return a.valueDecision(g.valued, a.filledArray).natively == types.AlwaysTruthy
	})
}
