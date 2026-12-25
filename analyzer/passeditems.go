package analyzer

import (
	"math"
	"slices"

	"github.com/stubbedev/phpkit/ast"
)

type argumentRun struct{ first, end int }

var (
	itemsPassedOn = map[string]argumentRun{
		functionArrayReverse:      {end: 1},
		functionArrayValues:       {end: 1},
		functionArraySlice:        {end: 1},
		functionArrayFilter:       {end: 1},
		functionArrayUnique:       {end: 1},
		functionArrayPad:          {end: 1},
		functionArrayDiffKey:      {end: 1},
		functionArrayIntersectKey: {end: 1},
		functionArrayCombine:      {first: 1, end: 2},
		functionArrayMerge:        {end: math.MaxInt},
		functionArrayReplace:      {end: math.MaxInt},
	}
	itemRepeated = map[string]int{
		functionArrayFill:     2,
		functionArrayFillKeys: 1,
		functionArrayPad:      2,
	}
	itemTakenOut = map[string]bool{
		functionArrayPop:   true,
		functionArrayShift: true,
		functionReset:      true,
		functionEnd:        true,
		functionCurrent:    true,
	}
)

func (a *Analyzer) appendPassedOn(keys []string, call ast.Call, depth int, s *scope) []string {
	name, args, ok := a.calledFunction(call.Expr())
	if !ok {
		return keys
	}
	if depth > 0 {
		run := itemsPassedOn[name]
		for i := run.first; i < min(run.end, args.Args().Len()); i++ {
			keys = a.appendHolders(keys, args.Args().At(i).Value(), depth, s)
		}
		if at, repeated := itemRepeated[name]; repeated && at < args.Args().Len() {
			item := args.Args().At(at).Value()
			keys = a.appendHolders(keys, item, a.depthOf(item, depth-1, s), s)
		}
		return keys
	}
	if itemTakenOut[name] && args.Args().Len() > 0 && args.Args().At(0).Value().Span() == a.taken.from {
		return append(keys, a.taken.holders...)
	}
	return keys
}

type takenItem struct {
	from    ast.Span
	holders []string
}

func (a *Analyzer) itemTakenFrom(array argument, s *scope) {
	a.taken.from, a.taken.holders = array.span, a.taken.holders[:0]
	of, ok := a.valueHolder(array.value)
	if !ok {
		return
	}
	var buf [aliasBuffer]string
	item := itemsAt(of, 1)
	for _, key := range s.appendSharing(buf[:0], item) {
		if !mayHoldOne(key, item) {
			a.taken.holders = append(a.taken.holders, key)
		}
	}
}

func (a *Analyzer) repeatsValue(value ast.Expr) bool {
	name, _, ok := a.calledFunction(value)
	_, repeated := itemRepeated[name]
	return ok && repeated
}

func (a *Analyzer) itemsMoved(d declared, args []argument, s *scope) {
	if d.kind != FunctionCall || !d.ok || len(args) == 0 {
		return
	}
	if itemTakenOut[d.member.Name()] {
		a.itemTakenFrom(args[0], s)
	}
	if d.member.Name() != functionArrayPush {
		return
	}
	to, ok := a.valueHolder(args[0].value)
	if !ok {
		return
	}
	for _, arg := range args[1:] {
		if !arg.unpack && a.anyOf(arg.typ, a.followedValue) {
			_, depth := a.handleable(arg.typ)
			a.valueKept(itemsAt(to, 1), arg.value, depth, s)
		}
	}
}

func (a *Analyzer) loopLeft(s *scope) {
	if !a.followsValues() || a.inLoop() {
		return
	}
	for _, v := range slices.Clone(s.vars) {
		if state, key, ok := valueState(v.name); ok {
			if every := s.throughout(key, everyItem, func(item string) bool { return item == someItem }); every != key {
				s.enterState(state.key, every)
			}
		}
	}
}
