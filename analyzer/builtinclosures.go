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
	mapperArg        = 0
	mappedArgs       = 1
	walkExtraArg     = 2
)

type closureParams struct {
	arg   int
	types func(c Call) ([]types.Type, bool)
}

var builtinClosureParams = map[string]closureParams{
	functionArrayFilter:  {iterationCallArg, filteredParams},
	functionArrayFind:    {iterationCallArg, valueKeyParams},
	functionArrayFindKey: {iterationCallArg, valueKeyParams},
	functionArrayAny:     {iterationCallArg, valueKeyParams},
	functionArrayAll:     {iterationCallArg, valueKeyParams},
	functionArrayWalk:    {iterationCallArg, walkedParams},
	functionArrayMap:     {mapperArg, mappedParams},
}

func passesItems(function string) bool {
	_, ok := builtinClosureParams[function]
	return ok
}

type builtinClosureTyping struct{}

func (builtinClosureTyping) Callees() []Callee { return calleesOf(builtinClosureParams) }

func (builtinClosureTyping) ClosureParams(c Call, arg int) ([]types.Type, bool) {
	typing := builtinClosureParams[c.Callee.Name]
	if arg != typing.arg {
		return nil, false
	}
	return typing.types(c)
}

func mappedParams(c Call) ([]types.Type, bool) {
	if len(c.args) <= mappedArgs+1 || len(c.args) != len(c.Args) {
		return nil, false
	}
	params, longest, padded := make([]types.Type, 0, len(c.args)-mappedArgs), 0, true
	for i, t := range c.Args[mappedArgs:] {
		if c.args[mappedArgs+i].unpack {
			return nil, false
		}
		size, sized := c.greatestSize(t)
		longest, padded = max(longest, size), padded && sized
		params = append(params, c.itemOf(t))
	}
	for i, t := range params {
		if size, _ := c.greatestSize(c.Args[mappedArgs+i]); padded && size != longest {
			params[i] = c.Arena.Union(t, c.Arena.Null())
		}
	}
	return params, true
}

func (c Call) itemOf(t types.Type) types.Type {
	if isUnknown(t) {
		return c.from.orMixed(t)
	}
	_, value := c.from.keyValue(t)
	return value
}

func (c Call) greatestSize(t types.Type) (int, bool) {
	if t.IsNil() || !c.from.allOf(t, sealedShape) {
		return 0, false
	}
	greatest := 0
	for atom := range t.Atoms() {
		greatest = max(greatest, atom.Len())
	}
	return greatest, true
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
