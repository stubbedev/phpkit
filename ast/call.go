package ast

import (
	"strings"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

func FunctionName(src string, call Call) string {
	return ClassName(src, call.Callee())
}

func VariableName(src string, v Variable) string {
	return strings.TrimPrefix(v.Span().Text(src), token.TextVariablePrefix)
}

func ArgsOf(n Node) ArgList {
	switch n.Kind() {
	case KindCall:
		return Narrow[Call](n).Args()
	case KindMethodCall:
		return Narrow[MethodCall](n).Args()
	case KindStaticCall:
		return Narrow[StaticCall](n).Args()
	case KindNew:
		return Narrow[New](n).Args()
	}
	return ArgList{}
}

func ClassName(src string, e Expr) string {
	name, ok := As[ConstFetch](e)
	if !ok {
		return token.TextNone
	}
	return lexer.TrimLeadingSeparator(name.Name().Span().Text(src))
}

func MethodName(src string, call Expr) string {
	_, name, _ := MemberAccess(call.Node())
	if id, ok := As[IdentifierExpr](name); ok {
		return id.Span().Text(src)
	}
	return token.TextNone
}
