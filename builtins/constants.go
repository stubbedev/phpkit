package builtins

import (
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
)

type cachedConstants struct {
	once   sync.Once
	values map[string]consteval.Value
}

var constants [token.Latest + 1]cachedConstants

func Constant(v token.Version, name string) (consteval.Value, bool) {
	c := &constants[v]
	c.once.Do(func() {
		Inspect(v, func(tree *ast.File, src string, resolved *names.Table) {
			c.values = constantValues(tree, src, resolved)
		})
	})
	value, ok := c.values[name]
	return value, ok
}

func constantValues(tree *ast.File, src string, resolved *names.Table) map[string]consteval.Value {
	in := consteval.New(src, resolved, consteval.Options{File: consteval.UnknownValue()})
	values := map[string]consteval.Value{}
	for s := range tree.Program().TopLevel() {
		decl, ok := ast.As[ast.Const](s)
		if !ok {
			continue
		}
		for _, item := range decl.Items().All() {
			value := in.Eval(item.Value())
			if !value.Known() {
				continue
			}
			name := item.Name().Span().Text(src)
			if ns := resolved.Namespace(item.Span().Start); ns != token.TextNone {
				name = ns + token.TextNamespaceSeparator + name
			}
			values[name] = value
		}
	}
	return values
}
