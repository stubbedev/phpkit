package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgUnusedOwnParameter     = "%s never uses its parameter $%s"
	msgUnusedOwnParameterFlow = "parameter $%s of %s only flows into values that are never used"
)

var unusedParameterCodes = codes(UnusedLocalParameter, UnusedLocalParameterFlow, UnusedConstructorParameter, UnusedConstructorParameterFlow)

type parameterCodes struct{ unused, flow Code }

var (
	localParameterCodes       = parameterCodes{UnusedLocalParameter, UnusedLocalParameterFlow}
	constructorParameterCodes = parameterCodes{UnusedConstructorParameter, UnusedConstructorParameterFlow}
)

func (a *Analyzer) ownParameterCodes(body ast.Block) (codes parameterCodes, checked bool) {
	m := a.fn.member
	if a.fn.closure || m == (codex.Member{}) || a.fn.head.params.Len() == 0 {
		return parameterCodes{}, false
	}
	switch {
	case a.fn.inClass && constructor(m):
		return constructorParameterCodes, !a.dictatedConstructor(a.fn.class)
	case a.fn.inClass && (m.Visibility() != symbols.Private || strings.HasPrefix(m.Name(), token.TextMagicPrefix)):
		return parameterCodes{}, false
	}
	return localParameterCodes, body.Stmts().Len() > 0
}

func (a *Analyzer) dictatedConstructor(k codex.Class) bool {
	if _, attribute := a.attributeFlags(k); attribute {
		return true
	}
	for ancestor := range k.Ancestors() {
		if ancestor.Kind() != symbols.Interface {
			continue
		}
		if _, declared := ancestor.DeclaredMethod(token.TextConstructor); declared {
			return true
		}
	}
	return false
}

func (a *Analyzer) unusedParameters(body ast.Block, w *writeFlow) {
	if !a.reports(unusedParameterCodes) {
		return
	}
	reported, checked := a.ownParameterCodes(body)
	if !checked {
		return
	}
	for _, p := range a.fn.head.params.All() {
		name := ast.VariableName(a.src.Text, p.Var())
		if p.Modifiers().Len() > 0 || strings.HasPrefix(name, ignoredPrefix) || namedInContract(a.fn.member, name) {
			continue
		}
		at := memberHead(a.fn.member)
		if a.features&FeatureReportUnusedParameters != 0 {
			at = p.Var().Span()
		}
		switch w.valueUse(name, p.Var().ID()) {
		case valueUnused:
			a.breach(reported.unused, at, msgUnusedOwnParameter, a.fn.subject, name)
		case valueFeedsUnused:
			a.breach(reported.flow, at, msgUnusedOwnParameterFlow, name, a.fn.subject)
		}
	}
}

func namedInContract(m codex.Member, parameter string) bool {
	for assertion := range m.Assertions() {
		if assertion.Target() == parameter {
			return true
		}
	}
	if switchesOn(m.Type(), parameter) {
		return true
	}
	for p := range m.Params() {
		if switchesOn(p.Type(), parameter) {
			return true
		}
	}
	return false
}

func switchesOn(t types.Type, parameter string) bool {
	found := false
	t.Walk(func(atom types.Type) bool {
		found = found || isConditional(atom) && atom.Subject().Kind() == types.KindParamRef && atom.Subject().Name() == parameter
		return !found
	})
	return found
}
