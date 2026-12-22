package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
)

const msgNameCase = "%s is written as %s"

func miscased(declared, written string) bool {
	return declared != written && strings.EqualFold(declared, written)
}

func (a *Analyzer) classNameCase(k codex.Class, written string, at ast.Span) {
	if !miscased(k.Name(), written) {
		return
	}
	code := IncorrectClassCase
	if a.cb.Builtin(k.Decl().File()) {
		code = IncorrectNameCase
	}
	a.breach(code, at, msgNameCase, k.Name(), written)
}

func (a *Analyzer) nameCase(declared, written string, at ast.Span) {
	if miscased(declared, written) {
		a.breach(IncorrectNameCase, at, msgNameCase, declared, written)
	}
}
