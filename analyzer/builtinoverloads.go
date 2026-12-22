package analyzer

import (
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	extremeValues = 0

	localeNames     = 1
	localeFallbacks = 2
)

var overloadedParameters = map[string]func(c Call, param int) (types.Type, bool){
	functionMin:       extremesParameter,
	functionMax:       extremesParameter,
	functionSetlocale: localeParameter,
	functionArrayMap:  mapperParameter,
}

type overloading struct{}

func (overloading) Callees() []Callee { return calleesOf(overloadedParameters) }

func (overloading) ParameterType(c Call, param int) (types.Type, bool) {
	return overloadedParameters[c.Callee.Name](c, param)
}

func extremesParameter(c Call, param int) (types.Type, bool) {
	if param != extremeValues || len(c.args) != 1 {
		return types.Type{}, false
	}
	if only := c.args[extremeValues]; only.unpack || only.name != token.TextNone {
		return types.Type{}, false
	}
	return c.Arena.MixedArray(types.NonEmptySize), true
}

func mapperParameter(c Call, param int) (types.Type, bool) {
	if param != mapperArg || len(c.args) <= mappedArgs+1 {
		return types.Type{}, false
	}
	passed, ok := mappedParams(c)
	if !ok {
		return types.Type{}, false
	}
	for i, t := range passed {
		passed[i] = c.Arena.Param(types.ParamSpec{Type: t})
	}
	return c.Arena.Map(c.param, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindCallable || !atom.HasSignature() {
			return types.Type{}, false
		}
		return c.Arena.Callable(types.CallableSpec{Form: atom.Form(), Signature: true, Params: passed, Return: atom.Return()}), true
	}), true
}

func localeParameter(c Call, param int) (types.Type, bool) {
	name := c.Arena.String(0)
	switch {
	case param == localeFallbacks:
		return name, true
	case param != localeNames:
		return types.Type{}, false
	case len(c.args) > localeFallbacks:
		return c.Arena.Union(name, c.Arena.Null()), true
	}
	names := c.Arena.MixedArray(types.MaybeEmpty)
	return c.Arena.Union(names, name, c.Arena.Null()), true
}
