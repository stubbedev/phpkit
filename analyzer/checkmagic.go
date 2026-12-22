package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

type magicScope struct {
	class, trait, function bool
}

func (a *Analyzer) magicScope() magicScope {
	return magicScope{
		class:    a.fn.inClass,
		trait:    a.traitScope(),
		function: a.fn.subject.name != token.TextNone || a.fn.closure || a.fn.lambda,
	}
}

func (a *Analyzer) magicContext(c ast.MagicConst, in magicScope) {
	set := true
	switch c.Token() {
	case token.ClassConst:
		set = in.class
	case token.TraitConst:
		set = in.trait
	case token.FunctionConst, token.MethodConst:
		set = in.function
	case token.NamespaceConst:
		set = a.src.Names.Namespace(c.Span().Start) != token.TextNone
	}
	if !set {
		a.report(named(EmptyMagicConstant, c.Span(), c.Span().Text(a.src.Text)))
	}
}
