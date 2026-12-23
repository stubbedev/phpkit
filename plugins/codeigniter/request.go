package codeigniter

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	getGetMethod     = "getGet"
	getPostMethod    = "getPost"
	getCookieMethod  = "getCookie"
	getPostGetMethod = "getPostGet"
	getGetPostMethod = "getGetPost"
	getServerMethod  = "getServer"
	serverTime       = "REQUEST_TIME"
	serverTimeFloat  = "REQUEST_TIME_FLOAT"
	serverArgv       = "argv"
	serverArgc       = "argc"
	indexArg         = 0
	filterArg        = 1
	paramIndex       = "index"
	paramFilter      = "filter"
)

func requestReturns() []extension.Return {
	return []extension.Return{
		{On: extension.Callees(classIncomingRequest, getGetMethod, getPostMethod, getCookieMethod, getPostGetMethod, getGetPostMethod), Of: input},
		{On: extension.Callees(classRequest, getServerMethod), Of: server},
	}
}

// serverItems are the entries that are no plain text: filter_var() makes text of
// the numbers.
var serverItems = map[string]func(a *types.Arena) types.Type{
	serverTime:      numericText,
	serverTimeFloat: numericText,
	serverArgc:      numericText,
	serverArgv:      func(a *types.Arena) types.Type { return a.List(a.String(0), types.MaybeEmpty) },
}

func numericText(a *types.Arena) types.Type { return a.String(types.Numeric) }

func filtered(c analyzer.Call) bool {
	filter := extension.ArgNamed(c, filterArg, paramFilter)
	return !filter.IsNil() && filter.Kind() != types.KindNull
}

func whole(index types.Type) bool {
	return index.IsNil() || index.Kind() == types.KindNull
}

func keyed(a *types.Arena) types.Type {
	return a.Array(a.String(0), a.Mixed(types.MixedAny), types.MaybeEmpty)
}

func input(c analyzer.Call) (types.Type, bool) {
	a := c.Arena
	index := extension.ArgNamed(c, indexArg, paramIndex)
	switch {
	case filtered(c):
		return types.Type{}, false
	case whole(index):
		return keyed(a), true
	}
	switch index.Kind() {
	case types.KindArray, types.KindList, types.KindShape:
		return keyed(a), true
	case types.KindString, types.KindStringLit:
		return a.Union(a.MixedArray(types.MaybeEmpty), a.String(0), a.Null()), true
	}
	return types.Type{}, false
}

func server(c analyzer.Call) (types.Type, bool) {
	a := c.Arena
	index := extension.ArgNamed(c, indexArg, paramIndex)
	switch {
	case filtered(c):
		return types.Type{}, false
	case whole(index):
		return keyed(a), true
	}
	if index.Kind() != types.KindStringLit {
		return types.Type{}, false
	}
	if of, ok := serverItems[index.Literal()]; ok {
		return a.Union(of(a), a.Null()), true
	}
	return a.Union(a.String(0), a.Null()), true
}
