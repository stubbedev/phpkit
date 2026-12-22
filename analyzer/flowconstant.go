package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	constantKey     = "\\const\\"
	defineArguments = 2
)

func isConstantKey(key string) bool { return strings.HasPrefix(key, constantKey) }

func (a *Analyzer) constantDefined(name string, value types.Type, s *scope) {
	k, found := a.cb.Constant(name)
	if !found || value.IsNil() || types.Equal(a.constantType(k), value) {
		return
	}
	s.put(variable{name: constantKey + name, valued: certain(value), path: true})
	a.defines = true
}

func (a *Analyzer) defineCalled(fn codex.Member, args []argument, s *scope) {
	if len(args) < defineArguments || !strings.EqualFold(fn.Name(), token.TextDefine) {
		return
	}
	if name, ok := args[0].typ.StringValue(); ok {
		a.constantDefined(lexer.TrimLeadingSeparator(name), args[1].typ, s)
	}
}

func (a *Analyzer) heldConstant(name string, s *scope) (types.Type, bool) {
	if !a.defines {
		return types.Type{}, false
	}
	for _, v := range s.vars {
		if held, ok := strings.CutPrefix(v.name, constantKey); ok && held == name {
			return v.typ, true
		}
	}
	for _, k := range a.constants {
		if k.variable == name {
			return k.typ, true
		}
	}
	return types.Type{}, false
}

func (a *Analyzer) inheritConstants(s *scope) (outer int) {
	outer = len(a.constants)
	if !a.defines {
		return outer
	}
	for _, v := range s.vars {
		if name, ok := strings.CutPrefix(v.name, constantKey); ok {
			a.constants = append(a.constants, written{variable: name, valued: v.valued})
		}
	}
	return outer
}

func (a *Analyzer) definedConstant(e ast.Expr) bool {
	c, ok := ast.As[ast.ConstFetch](e)
	if !ok || !a.defines {
		return false
	}
	_, _, found := a.constantNamed(c.Name())
	return found
}
