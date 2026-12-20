package symbols

import (
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/token"
)

const existenceBuffer = 32

var existenceChecks = map[string]names.Symbol{
	token.TextDefined: names.Constant, token.TextFunctionExists: names.Function, token.TextClassExists: names.Class,
	token.TextInterfaceExists: names.Class, token.TextTraitExists: names.Class, token.TextEnumExists: names.Class,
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
