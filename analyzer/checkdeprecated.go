package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	syntaxBacktick        = "the backtick operator"
	syntaxFinallyReturn   = "returning from a finally block"
	returnOverwritten     = "is overwritten by the finally block"
	returnOverwriting     = "in the finally block overwrites the one before it"
	paramCaseInsensitive  = "case_insensitive"
	defineCaseInsensitive = 2
	placeReturn           = "the return value"
	undeclaredReturn      = "an undeclared type"
)

func (a *Analyzer) signatureDeclared(params ast.Nodes[ast.Param], returns ast.Type) {
	a.resolvable(returns, placeReturn)
	if params.Len() == 0 {
		return
	}
	a.implicitlyNullableParams(params)
	a.requiredAfterOptional(params)
	for _, p := range params.All() {
		a.paramAttributes(p)
		a.resolvable(p.Type(), p.Var().Span().Text(a.src.Text))
	}
}

func (a *Analyzer) lambdaDeclared(attrs ast.Nodes[ast.AttributeGroup], params ast.Nodes[ast.Param], returns ast.Type, s *scope) {
	a.attributesOn(attrs, attributePlace{target: targetFunction, name: placeFunction})
	a.signatureDeclared(params, returns)
	outer := a.fn.closure
	a.fn.closure = true
	defer func() { a.fn.closure = outer }()
	for _, p := range params.All() {
		if !p.Default().IsNil() {
			a.expr(p.Default(), s)
		}
	}
}

func (a *Analyzer) requiredAfterOptional(params ast.Nodes[ast.Param]) {
	if a.cb.Version() < token.PHP80 || !a.enabled.has(RequiredAfterOptional) {
		return
	}
	optional, since := token.TextNone, token.PHP80
	for _, p := range params.All() {
		name := ast.VariableName(a.src.Text, p.Var())
		if p.Default().IsNil() {
			if optional != token.TextNone && !p.Variadic() {
				a.reportFormatted(RequiredAfterOptional, p.Span(), []any{name, optional, since})
				since = token.PHP80
			}
			continue
		}
		if strings.EqualFold(ast.ClassName(a.src.Text, p.Default()), token.TextNull) && !p.Type().IsNil() {
			deprecated, ok := nullDefaultDeprecated(p.Type(), a.src.Text)
			if !ok || a.cb.Version() < deprecated {
				continue
			}
			since = deprecated
		}
		optional = name
	}
}

func nullDefaultDeprecated(t ast.Type, src string) (token.Version, bool) {
	switch t.Kind() {
	case ast.KindNullableType:
		return token.PHP81, true
	case ast.KindNamedType:
		return token.PHP83, nullOrMixed(t, src)
	case ast.KindUnionType:
		for _, member := range ast.Narrow[ast.UnionType](t).Types().All() {
			if member.Kind() == ast.KindNamedType && nullOrMixed(member, src) {
				return token.PHP83, true
			}
		}
	}
	return 0, false
}

func nullOrMixed(t ast.Type, src string) bool {
	name := namedTypeText(t, src)
	return strings.EqualFold(name, token.TextNull) || strings.EqualFold(name, token.TextMixed)
}

func (a *Analyzer) deprecatedSyntax(at ast.Span, syntax string, since token.Version) {
	if a.cb.Version() >= since {
		a.reportFormatted(DeprecatedSyntax, at, []any{syntax, since})
	}
}

var nonStandardCasts = [...]string{token.TextInteger, token.TextBoolean, token.TextDouble, token.TextBinary}

func (a *Analyzer) deprecatedCast(c ast.Cast) {
	if a.cb.Version() < token.PHP85 {
		return
	}
	text := ast.Span{Start: c.Span().Start, End: c.Operand().OuterSpan().Start}.Text(a.src.Text)
	word, _, _ := strings.Cut(strings.TrimPrefix(text, token.TextLeftParen), token.TextRightParen)
	word = strings.TrimSpace(word)
	for _, name := range nonStandardCasts {
		if strings.EqualFold(word, name) {
			a.deprecatedSyntax(c.Span(), token.TextLeftParen+name+token.TextRightParen, token.PHP85)
		}
	}
}

func (a *Analyzer) finallyReturns(t ast.Try, overwrites bool) {
	deprecated := a.cb.Version() >= token.PHP86
	if !deprecated && !overwrites {
		return
	}
	returnsIn(t.Finally(), func(r ast.Return) {
		a.deprecatedSyntax(r.Span(), syntaxFinallyReturn, token.PHP86)
		if overwrites {
			a.report(named(OverwrittenReturn, r.Span(), returnOverwriting))
		}
	})
}

func (a *Analyzer) overwrittenReturns(t ast.Try) bool {
	found := false
	report := func(r ast.Return) {
		found = true
		a.report(named(OverwrittenReturn, r.Span(), returnOverwritten))
	}
	returnsIn(t.Body(), report)
	for _, c := range t.Catches().All() {
		returnsIn(c.Body(), report)
	}
	return found
}

func returnsIn(block ast.Block, use func(ast.Return)) {
	if block.IsNil() {
		return
	}
	ast.Walk(block.Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindReturn:
			use(ast.Narrow[ast.Return](n))
			return false
		case ast.KindTry:
			inner := ast.Narrow[ast.Try](n)
			returnsIn(inner.Body(), use)
			for _, c := range inner.Catches().All() {
				returnsIn(c.Body(), use)
			}
			return false
		case ast.KindFunctionDecl, ast.KindClosure:
			return false
		}
		_, class := symbols.ClassDeclOf(n)
		return !class
	})
}

func (a *Analyzer) finalPrivate(k codex.Class, m codex.Member) {
	if a.cb.Version() >= token.PHP80 && m.Flags()&symbols.Final != 0 && m.Visibility() == symbols.Private && !strings.EqualFold(m.Name(), token.TextConstructor) {
		a.report(member(FinalPrivateMethod, memberHead(m), k.Name(), m.Name()))
	}
}

func (a *Analyzer) tentativeReturn(k codex.Class, look codex.Lookup, head ast.Span) {
	m := look.Member()
	if a.cb.Version() < token.PHP81 || !a.enabled.has(IncompatibleTentativeReturn) || m.Doc()&codex.ReturnTypeWillChange != 0 {
		return
	}
	for parent := range a.prototypes(k, m) {
		if parent.Member().Doc()&codex.ReturnTypeWillChange != 0 {
			if a.cb.Builtin(parent.Declaring().File()) {
				a.compatibleTentative(k, look, parent, head)
			}
			return
		}
	}
}

func (a *Analyzer) compatibleTentative(k codex.Class, look, parent codex.Lookup, head ast.Span) {
	own, tentative := look.Member().Native(), parent.Member().Native()
	if !own.IsNil() {
		given, declared := a.expand(a.arena.Import(own)), a.expand(a.arena.Import(tentative))
		if a.anyOf(given, a.unknownClass) || a.anyOf(declared, a.unknownClass) || a.check.Contains(declared, given) {
			return
		}
	}
	returned := undeclaredReturn
	if !own.IsNil() {
		returned = own.Describe()
	}
	a.reportFormatted(IncompatibleTentativeReturn, head, []any{subject{class: k.Name(), name: look.Name()}, returned, tentative})
}

type defineChecking struct{}

func (defineChecking) Callees() []Callee { return []Callee{{Name: token.TextDefine}} }

func (defineChecking) CheckCall(c Call) {
	if c.from.cb.Version() >= token.PHP80 && len(c.Args) > defineCaseInsensitive {
		c.Report(IgnoredArgument, defineCaseInsensitive, token.TextDefine, paramCaseInsensitive)
	}
}
