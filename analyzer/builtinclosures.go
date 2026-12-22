package analyzer

import "github.com/stubbedev/phpkit/types"

const (
	functionArrayFilter = "array_filter"
	functionArrayAny    = "array_any"
	functionArrayAll    = "array_all"
	functionArrayWalk   = "array_walk"
)

const (
	arrayFilterUseBoth = 1
	arrayFilterUseKey  = 2
)

const (
	iteratedArg      = 0
	iterationCallArg = 1
	filterModeArg    = 2
	walkExtraArg     = 2
)

type closureParams func(c Call) ([]types.Type, bool)

var builtinClosureParams = map[string]closureParams{
	functionArrayFilter:  filteredParams,
	functionArrayFind:    valueKeyParams,
	functionArrayFindKey: valueKeyParams,
	functionArrayAny:     valueKeyParams,
	functionArrayAll:     valueKeyParams,
	functionArrayWalk:    walkedParams,
}

func passesItems(function string) bool {
	_, ok := builtinClosureParams[function]
	return ok || function == functionArrayMap
}

type builtinClosureTyping struct{}

func (builtinClosureTyping) Callees() []Callee { return calleesOf(builtinClosureParams) }

func (builtinClosureTyping) ClosureParams(c Call, arg int) ([]types.Type, bool) {
	if arg != iterationCallArg {
		return nil, false
	}
	return builtinClosureParams[c.Callee.Name](c)
}

func (c Call) iterated() (key, value types.Type, ok bool) {
	if len(c.Args) <= iteratedArg {
		return types.Type{}, types.Type{}, false
	}
	t := c.Args[iteratedArg]
	if isUnknown(t) {
		held := c.from.orMixed(t)
		return held, held, true
	}
	key, value = c.from.keyValue(t)
	return key, value, true
}

func filteredParams(c Call) ([]types.Type, bool) {
	key, value, ok := c.iterated()
	if !ok {
		return nil, false
	}
	if mode, ok := c.intArg(filterModeArg); ok {
		switch mode {
		case arrayFilterUseKey:
			return []types.Type{key}, true
		case arrayFilterUseBoth:
			return []types.Type{value, key}, true
		}
	}
	return []types.Type{value}, true
}

func valueKeyParams(c Call) ([]types.Type, bool) {
	key, value, ok := c.iterated()
	if !ok {
		return nil, false
	}
	return []types.Type{value, key}, true
}

func walkedParams(c Call) ([]types.Type, bool) {
	key, value, ok := c.iterated()
	if !ok {
		return nil, false
	}
	params := []types.Type{value, key}
	if extra, ok := c.arg(walkExtraArg); ok {
		params = append(params, extra)
	}
	return params, true
}
