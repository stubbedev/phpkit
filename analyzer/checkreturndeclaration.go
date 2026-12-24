package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const msgInvalidReturnDeclaration = "%s declares the return type %s but returns %s"

func (a *Analyzer) returnsUndeclared(value ast.Expr, t types.Type) {
	if a.quiet > 0 || !a.enabled.has(InvalidReturnDeclaration) || !a.flow.undeclared.IsNil() || !a.declaresReturn() || !a.statedElsewhere(value) {
		return
	}
	declared := a.declaredReturn()
	if strings.EqualFold(a.fn.member.Name(), token.TextToString) {
		declared = a.arena.String(0)
	}
	if !boundLater(declared) && a.accepts(declared, t) != acceptsAll && !a.returnsAsBuiltin() {
		a.flow.undeclared = t
	}
}

func (a *Analyzer) misreturnsLater(t types.Type) {
	declared := a.declaredReturn()
	if a.quiet > 0 || !a.enabled.has(InvalidReturnDeclaration) || !a.flow.undeclared.IsNil() || !a.declaresReturn() || !boundLater(declared) ||
		a.fn.returns.Kind() == types.KindConditional || declared.Kind() == types.KindShape || a.keepsStatic(declared, t) || a.absentOfUnbound(declared, t) {
		return
	}
	a.flow.undeclared = t
}

func (a *Analyzer) keepsStatic(declared, t types.Type) bool {
	if declared.Kind() != types.KindNamed || t.Kind() != types.KindNamed || declared.Late() == types.Exact || t.Late() == types.Exact {
		return false
	}
	wanted, held := slices.Collect(declared.Elems()), slices.Collect(t.Elems())
	if len(wanted) != len(held) {
		return false
	}
	for i, want := range wanted {
		got := held[i]
		if a.accepts(want, got) != acceptsAll || a.cb.Variance(declared.Class(), i) == types.Invariant && !types.Equal(want, got) && !a.anyOf(want, func(atom types.Type) bool { return isUnknown(atom) || isArrayKey(atom) }) {
			return false
		}
	}
	return true
}

func (a *Analyzer) absentOfUnbound(declared, t types.Type) bool {
	return a.anyOf(declared, func(atom types.Type) bool { return isTemplate(atom) && isUnknown(atom.Bound()) }) && a.accepts(declared, a.without(t, types.KindNull)) == acceptsAll
}

func (a *Analyzer) togetherDeclared(returned []types.Type) bool {
	declared := a.declaredReturn()
	if !boundLater(declared) {
		return false
	}
	joined := a.arena.Union(returned...)
	return mentionsAtom(joined, refinesTemplate) || a.keepsStatic(declared, joined) || a.accepts(declared, joined) == acceptsAll
}

func refinesTemplate(atom types.Type) bool {
	return atom.Narrowed() || atom.Kind() == types.KindIntersection && types.HasTemplate(atom)
}

func (a *Analyzer) returnsAsBuiltin() bool {
	if a.fn.class == (codex.Class{}) || !a.fn.member.DocType().IsNil() {
		return false
	}
	for ancestor := range a.fn.class.Ancestors() {
		if _, ok := ancestor.DeclaredMethod(a.fn.member.Name()); ok && a.cb.Builtin(ancestor.File()) {
			return true
		}
	}
	return false
}

func (a *Analyzer) returnsConverted(value ast.Expr, t types.Type) {
	if a.quiet > 0 || !a.enabled.has(ImplicitStringCast) || a.strictTypes || !a.declaresReturn() || !a.anyOf(a.declaredReturn(), isPlainString) {
		return
	}
	if object, ok := a.convertedObject(a.declaredReturn(), t); ok && a.accepts(a.declaredReturn(), a.filter(t, isPresent)) == acceptsAll && a.statedElsewhere(value) {
		a.flow.converted = object
	}
}

func (a *Analyzer) declaresReturn() bool {
	if a.fn.member == (codex.Member{}) || a.fn.returns.IsNil() || a.generator() || !a.checksReturns() {
		return false
	}
	kind := a.declaredReturn().Kind()
	return kind != types.KindVoid && kind != types.KindNever && kind != types.KindMixed
}

func (a *Analyzer) statedElsewhere(value ast.Expr) bool {
	switch value.Kind() {
	case ast.KindMethodCall:
		return a.statedElsewhere(ast.Narrow[ast.MethodCall](value).Object())
	case ast.KindPropertyFetch:
		return !a.flow.storesMixed
	case ast.KindStaticCall, ast.KindStaticPropertyFetch, ast.KindClassConstFetch, ast.KindConstFetch, ast.KindLiteral,
		ast.KindArrayDimFetch, ast.KindInclude, ast.KindUnary, ast.KindThrow, ast.KindCast:
		return true
	case ast.KindArray:
		return !a.anyOf(a.declaredReturn(), isCallable)
	case ast.KindNew:
		r, named := codex.ClassOf(ast.Narrow[ast.New](value).Class(), a.src)
		k, ok := a.classNamed(r.Name)
		return !named || ok && k.Decl().NumTemplates() == 0
	case ast.KindVariable:
		return a.assignedInOrder(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](value)))
	case ast.KindTernary:
		choice := ast.Narrow[ast.Ternary](value)
		return a.statedElsewhere(choice.Else()) && (choice.Then().IsNil() || a.statedElsewhere(choice.Then()))
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](value)
		return b.Op() == token.Dot || (b.Op() == token.Coalesce || arithmeticOperators[b.Op()]) && a.statedElsewhere(b.Left()) && a.statedElsewhere(b.Right())
	case ast.KindCall:
		fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](value).Callee())
		if !ok {
			return false
		}
		fn, _, found := a.function(fetch.Name())
		return found && a.cb.Builtin(fn.File())
	case ast.KindAssign:
		assign := ast.Narrow[ast.Assign](value)
		return a.statedElsewhere(assign.Target()) && a.statedElsewhere(assign.Value())
	case ast.KindMatch:
		for _, arm := range ast.Narrow[ast.Match](value).Arms().All() {
			if !a.statedElsewhere(arm.Body()) {
				return false
			}
		}
		return true
	}
	return false
}

func (a *Analyzer) assignedInOrder(name string) bool {
	count, repeated := 0, false
	var find func(within bool) func(ast.Node) bool
	find = func(within bool) func(ast.Node) bool {
		return func(n ast.Node) bool {
			switch n.Kind() {
			case ast.KindFor, ast.KindForeach, ast.KindWhile, ast.KindDoWhile, ast.KindTry:
				if !within {
					ast.Walk(n, find(true))
					return false
				}
			case ast.KindStatic:
				for _, v := range ast.Narrow[ast.Static](n).Vars().All() {
					if ast.VariableName(a.src.Text, v.Var()) == name {
						count, repeated = count+1, true
					}
				}
			case ast.KindAssign:
				if v, ok := ast.As[ast.Variable](ast.Narrow[ast.Assign](n).Target()); ok && ast.VariableName(a.src.Text, v) == name {
					count++
					repeated = repeated || within
				}
			}
			return true
		}
	}
	ast.Walk(a.declarationOf(a.fn.member), find(false))
	return count <= 1 || !repeated
}

func (a *Analyzer) returnDeclaration(returned []types.Type) {
	if !a.flow.converted.IsNil() {
		a.breach(ImplicitStringCast, a.returnDeclarationSpan(a.fn.member), msgImplicitStringCast, a.flow.converted)
	}
	if a.declaresCoerced(returned) {
		a.breach(MixedReturnCoercion, a.returnDeclarationSpan(a.fn.member), msgMixedReturnCoercion, a.declaredSubject(), a.arena.Union(returned...), a.declaredReturn())
		return
	}
	if a.flow.undeclared.IsNil() || slices.ContainsFunc(returned, mayBeMixed) || a.togetherDeclared(returned) {
		return
	}
	a.breach(InvalidReturnDeclaration, a.returnDeclarationSpan(a.fn.member), msgInvalidReturnDeclaration, a.declaredSubject(), a.declaredReturn(), a.arena.Union(returned...))
}

func boundLater(t types.Type) bool { return types.HasTemplate(t) || mentionsStatic(t) }

func mayBeMixed(t types.Type) bool { return mentionsAtom(t, isUnknown) }

func (a *Analyzer) returnDeclarationSpan(m codex.Member) ast.Span {
	n := a.declarationOf(m)
	if doc := docOf(n); !m.DocType().IsNil() && doc != (ast.Span{}) {
		a.doc.Parse(a.src.Text, doc)
		if t, ok := codex.BestTag(&a.doc, phpdoc.TagReturn, a.src.Text, codex.AnyName); ok {
			return t.Span
		}
	}
	if returns := declaredReturn(n); !returns.IsNil() {
		return returns.Span()
	}
	return memberHead(m)
}

func docOf(n ast.Node) ast.Span {
	switch n.Kind() {
	case ast.KindMethod:
		return ast.Narrow[ast.Method](n).Doc()
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](n).Doc()
	}
	return ast.Span{}
}

func (a *Analyzer) declaredSubject() subject {
	if a.fn.trait == (codex.Class{}) {
		return a.fn.subject
	}
	return subject{class: a.fn.trait.Name(), name: a.fn.subject.name}
}
