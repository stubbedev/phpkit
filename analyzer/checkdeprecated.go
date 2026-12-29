package analyzer

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	syntaxBacktick        = "the backtick operator"
	syntaxFinallyReturn   = "returning from a finally block"
	paramCaseInsensitive  = "case_insensitive"
	defineCaseInsensitive = 2
	placeReturn           = "the return value"
	writtenBraces         = "${} in a string"
	writtenSemicolon      = "a semicolon after a case"
	writtenDynamic        = "creating the dynamic property %s::$%s"
	msgDefinedMember      = "define() cannot make %s, a constant of a class"
)

func (a *Analyzer) signatureDeclared(params ast.Nodes[ast.Param], returns ast.Type) {
	a.resolvable(returns, placeReturn)
	if params.Len() == 0 {
		return
	}
	a.implicitlyNullableParams(params)
	a.requiredAfterOptional(params)
	a.paramNames(params)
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

// deprecates reports whether the code runs as a version of PHP that deprecates something since one.
func (a *Analyzer) deprecates(since token.Version) bool {
	return a.cb.Version() >= since && !a.elsewhere.only
}

// deprecatedForm reports a way to write code that PHP deprecated since a version.
func (a *Analyzer) deprecatedForm(at ast.Span, written string, since token.Version) {
	if a.deprecates(since) {
		a.report(named(DeprecatedUsage, at, written))
	}
}

func (a *Analyzer) endedBySemicolon(c ast.Case) {
	head := c.Span().Start + uint32(len(token.TextDefault))
	if !c.Cond().IsNil() {
		head = c.Cond().OuterSpan().End
	}
	if rest := strings.TrimLeft(a.src.Text[head:], token.TextSpaces); rest != token.TextNone && rest[0] == token.CharSemicolon {
		a.deprecatedForm(c.Span(), writtenSemicolon, token.PHP85)
	}
}

// createsProperty is for a write to a property that no class declares. A readonly class and those of
// PHP that are final throw at it instead. The $this of a closure may be bound to an object of another
// class.
func (a *Analyzer) createsProperty(k codex.Class, x access) {
	flags, kind := k.Decl().Flags(), k.Decl().Kind()
	if flags&symbols.Readonly != 0 || flags&symbols.Final != 0 && a.cb.Builtin(k.Decl().File()) || kind == symbols.Interface || kind == symbols.Trait {
		return
	}
	if (a.fn.closure || a.fn.lambda != noLambda) && codex.IsThis(x.object, a.src.Text) {
		return
	}
	if !a.silent.has(NonExistentProperty) && !a.holdsUndeclared(k) && !a.inheritsUnknown(k) {
		a.deprecatedForm(x.at, fmt.Sprintf(writtenDynamic, k.Name(), x.name), token.PHP82)
	}
}

func (a *Analyzer) finallyReturns(t ast.Try) {
	if a.cb.Version() < token.PHP86 {
		return
	}
	returnsIn(t.Finally(), func(r ast.Return) { a.deprecatedSyntax(r.Span(), syntaxFinallyReturn, token.PHP86) })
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
		}
		return !nestsBody(n)
	})
}

func nestsBody(n ast.Node) bool {
	if n.Kind() == ast.KindFunctionDecl || n.Kind() == ast.KindClosure {
		return true
	}
	_, class := symbols.ClassDeclOf(n)
	return class
}

func (a *Analyzer) finalPrivate(k codex.Class, m codex.Member) {
	if a.cb.Version() >= token.PHP80 && m.Flags()&symbols.Final != 0 && m.Visibility() == symbols.Private && !strings.EqualFold(m.Name(), token.TextConstructor) {
		a.report(member(FinalPrivateMethod, memberHead(m), k.Name(), m.Name()))
	}
}

type defineChecking struct{}

func (defineChecking) Callees() []Callee { return []Callee{{Name: token.TextDefine}} }

func (defineChecking) CheckCall(c Call) {
	if c.from.cb.Version() >= token.PHP80 && len(c.Args) > defineCaseInsensitive {
		c.Report(IgnoredArgument, defineCaseInsensitive, token.TextDefine, paramCaseInsensitive)
	}
	if c, ok := c.inParameterOrder(); ok && len(c.args) > 0 && !c.args[firstArg].unpack {
		c.from.definedName(c.args[firstArg])
	}
}

func (a *Analyzer) definedName(given argument) {
	name, ok := given.typ.StringValue()
	switch {
	case !ok:
	case strings.Contains(name, token.TextDoubleColon):
		a.breach(InvalidConstantName, given.span, msgDefinedMember, name)
	case a.runsStraight(given.span) && (a.permanentConstant(name) || a.cb.Version() >= token.PHP80 && token.IsSpecialConstant(name)):
		a.breach(DuplicateDeclaration, given.span, msgBuiltinConstant, name)
	}
}
