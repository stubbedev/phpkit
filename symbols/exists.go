package symbols

import (
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	functionFunctionExists  = "function_exists"
	functionClassExists     = "class_exists"
	functionInterfaceExists = "interface_exists"
	functionTraitExists     = "trait_exists"
	functionEnumExists      = "enum_exists"
	existenceBuffer         = 32
)

var existenceChecks = map[string]names.Symbol{
	token.TextDefined: names.Constant, functionFunctionExists: names.Function, functionClassExists: names.Class,
	functionInterfaceExists: names.Class, functionTraitExists: names.Class, functionEnumExists: names.Class,
}

func ExistenceCheck(function string) (names.Symbol, bool) {
	function = lexer.TrimLeadingSeparator(function)
	if len(function) > existenceBuffer {
		return 0, false
	}
	var buf [existenceBuffer]byte
	sym, ok := existenceChecks[string(token.AppendLowerASCII(buf[:0], function))]
	return sym, ok
}
