package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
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

func (a *Analyzer) initialiserMagic(e ast.Expr, in magicScope) {
	if e.IsNil() || e.Kind() == ast.KindLiteral || !a.enabled.has(EmptyMagicConstant) {
		return
	}
	ast.Walk(e, func(n ast.Node) bool {
		if c, ok := ast.As[ast.MagicConst](n); ok {
			a.magicContext(c, in)
		}
		return true
	})
}

func (a *Analyzer) constantMagic(items ast.Nodes[ast.ConstItem], in magicScope) {
	for _, item := range items.All() {
		a.initialiserMagic(item.Value(), in)
	}
}

func (a *Analyzer) defaultMagic(params ast.Nodes[ast.Param], in magicScope) {
	for _, p := range params.All() {
		a.initialiserMagic(p.Default(), in)
	}
}

func (a *Analyzer) memberMagic(k codex.Class, members ast.Nodes[ast.Member]) {
	in := magicScope{class: true, trait: k.Decl().Kind() == symbols.Trait}
	for _, m := range members.All() {
		switch m.Kind() {
		case ast.KindClassConst:
			a.constantMagic(ast.Narrow[ast.ClassConst](m).Items(), in)
		case ast.KindEnumCase:
			a.initialiserMagic(ast.Narrow[ast.EnumCase](m).Value(), in)
		case ast.KindProperty:
			for _, item := range ast.Narrow[ast.Property](m).Items().All() {
				a.initialiserMagic(item.Default(), in)
			}
		case ast.KindMethod:
			a.defaultMagic(ast.Narrow[ast.Method](m).Params(), magicScope{class: true, trait: in.trait, function: true})
		}
	}
}
