package analyzer

import (
	"math"
	"slices"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// returnsFilled tells whether a call gives an array that has items, though its declaration only
// says that it is an array: the body that surely runs returns no other.
func (a *Analyzer) returnsFilled(d declared) bool {
	if a.features&FeatureFollowFilled == 0 {
		return false
	}
	native := d.member.Native()
	if native.Kind() != types.KindArray || native.NonEmpty() || !a.runsReadably(d) {
		return false
	}
	found := a.inferenceOf(d)
	return found != nil && found.filled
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

// fillsFrom tells whether a builtin surely gives an array with items by what it is passed.
func (a *Analyzer) fillsFrom(c callee, args []argument) bool {
	if a.features&FeatureFollowFilled == 0 || c.class != (codex.Class{}) || !a.builtin(c) {
		return false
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
