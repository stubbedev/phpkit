package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var usageCodes = codes(DeprecatedUsage, InternalUsage)

type usage struct {
	doc   codex.DocFlags
	owner string
	what  subject
}

func (a *Analyzer) used(u usage, at ast.Span) {
	if u.doc&(codex.Deprecated|codex.Internal) == 0 || !a.reports(usageCodes) {
		return
	}
	if u.doc&codex.Deprecated != 0 {
		a.report(named(DeprecatedUsage, at, u.what.String()))
	}
	if u.doc&codex.Internal != 0 && !strings.EqualFold(rootNamespace(u.owner), rootNamespace(a.scopeName())) {
		a.report(named(InternalUsage, at, u.what.String()))
	}
}

func (a *Analyzer) scopeName() string {
	if a.src.In.Self != token.TextNone {
		return a.src.In.Self
	}
	return a.fn.subject.name
}

func rootNamespace(name string) string {
	root, _, nested := strings.Cut(lexer.TrimLeadingSeparator(name), token.TextNamespaceSeparator)
	if !nested {
		return token.TextNone
	}
	return root
}

func (a *Analyzer) memberUsed(k codex.Class, look codex.Lookup, at ast.Span) {
	a.used(usage{doc: look.Member().Doc(), owner: look.Declaring().Name(), what: subject{class: k.Name(), name: look.Name()}}, at)
}

func (a *Analyzer) impure(callee codex.Member, at ast.Span) {
	if !a.fn.pure || callee.Doc()&codex.Pure != 0 || !a.enabled.has(ImpureFunctionCall) {
		return
	}
	if returns := callee.Type(); returns.IsNil() || returns.Kind() != types.KindVoid {
		return
	}
	a.report(named(ImpureFunctionCall, at, a.fn.subject.String()))
}

func (a *Analyzer) unusedResult(e ast.Expr, d declared) {
	m := d.member
	if e.ID() != a.flow.statement || m.Doc()&codex.Pure == 0 || m.Doc()&codex.Impure != 0 || m.NumAssertions() > 0 ||
		!a.enabled.has(UnusedPureResult) || !sideEffectFree(argumentsOf(e)) {
		return
	}
	if returns := m.Type(); returns.Kind() == types.KindNever || returns.Kind() == types.KindVoid {
		return
	}
	a.report(named(UnusedPureResult, e.Span(), d.name))
}

func argumentsOf(e ast.Expr) ast.Node {
	switch e.Kind() {
	case ast.KindCall:
		return ast.Narrow[ast.Call](e).Args().Node()
	case ast.KindMethodCall:
		return ast.Narrow[ast.MethodCall](e).Args().Node()
	case ast.KindStaticCall:
		return ast.Narrow[ast.StaticCall](e).Args().Node()
	}
	return e.Node()
}

func sideEffectFree(n ast.Node) bool {
	free := true
	ast.Walk(n, func(c ast.Node) bool {
		switch c.Kind() {
		case ast.KindAssign, ast.KindPostfix, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew,
			ast.KindInclude, ast.KindEval, ast.KindExit, ast.KindThrow, ast.KindYield, ast.KindYieldFrom, ast.KindClosure, ast.KindArrowFunction:
			free = false
		case ast.KindUnary:
			if op := ast.Narrow[ast.Unary](c).Op(); op == token.Increment || op == token.Decrement {
				free = false
			}
		}
		return free
	})
	return free
}
