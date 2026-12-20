package analyzer

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	varianceInvariant     = "invariant"
	varianceCovariant     = "covariant"
	varianceContravariant = "contravariant"
	inParameter           = "in parameter $%s of %s"
	inReturn              = "in the return type of %s"
	inProperty            = "in property %s"
	inAncestor            = "in the ancestor type %s of %s"
)

var varianceNames = [...]string{types.Invariant: varianceInvariant, types.Covariant: varianceCovariant, types.Contravariant: varianceContravariant}

func compose(position, inner types.Variance) types.Variance {
	switch {
	case position == types.Invariant || inner == types.Invariant:
		return types.Invariant
	case position == types.Covariant:
		return inner
	case inner == types.Contravariant:
		return types.Covariant
	}
	return types.Contravariant
}

type varianceSite struct {
	class    codex.Class
	format   string
	location []any
	at       ast.Span
}

func (a *Analyzer) classVariance(k codex.Class) {
	decl := k.Decl()
	if !a.enabled.has(TemplateVarianceViolation) || !hasVariantTemplate(decl) {
		return
	}
	head := headOf(decl)
	for h := range decl.Inherits() {
		for i := range h.NumArgs() {
			a.variance(h.Arg(i), compose(types.Covariant, a.cb.Variance(h.Name(), i)), varianceSite{k, inAncestor, []any{h.Name(), k.Name()}, head})
		}
	}
	for m := range decl.Members() {
		if m.Origin() != codex.Declared || m.Visibility() == symbols.Private {
			continue
		}
		switch m.Kind() {
		case symbols.Method:
			look, ok := k.Method(m.Name())
			if !ok || look.Member().Span() != m.Span() || strings.EqualFold(m.Name(), token.TextConstructor) {
				continue
			}
			where := subject{class: k.Name(), name: m.Name()}.String()
			for i := range m.NumParams() {
				a.variance(look.ParamType(a.arena, i), types.Contravariant, varianceSite{k, inParameter, []any{m.Param(i).Name(), where}, memberHead(m)})
			}
			a.variance(look.Type(a.arena), types.Covariant, varianceSite{k, inReturn, []any{where}, memberHead(m)})
		case symbols.Property:
			position := types.Invariant
			if m.Flags()&symbols.Readonly != 0 || m.Doc()&codex.Readonly != 0 || m.SetVisibility() == symbols.Private {
				position = types.Covariant
			}
			where := subject{class: k.Name(), name: token.TextVariablePrefix + m.Name()}.String()
			a.variance(m.Type(), position, varianceSite{k, inProperty, []any{where}, memberHead(m)})
		}
	}
}

func hasVariantTemplate(decl codex.ClassLike) bool {
	for t := range decl.Templates() {
		if t.Variance() != types.Invariant {
			return true
		}
	}
	return false
}

func (a *Analyzer) variance(t types.Type, position types.Variance, site varianceSite) {
	switch t.Kind() {
	case types.KindTemplate:
		declared, ok := a.declaredVariance(site.class, t)
		if ok && declared != types.Invariant && declared != position {
			location := fmt.Sprintf(site.format, site.location...)
			a.reportFormatted(TemplateVarianceViolation, site.at, []any{t.Name(), varianceNames[declared], varianceNames[position], location})
		}
	case types.KindUnion, types.KindIntersection:
		for part := range t.Elems() {
			a.variance(part, position, site)
		}
	case types.KindArray, types.KindIterable:
		a.variance(t.Key(), position, site)
		a.variance(t.Value(), position, site)
	case types.KindList:
		a.variance(t.Value(), position, site)
	case types.KindShape:
		for item := range t.Elems() {
			a.variance(item.Value(), position, site)
		}
	case types.KindNamed:
		for i := range t.Len() {
			arg, declared := t.At(i), a.cb.Variance(t.Class(), i)
			if projected, inner, ok := arg.Projection(); ok {
				arg, declared = inner, projected
			}
			a.variance(arg, compose(position, declared), site)
		}
	case types.KindCallable:
		for p := range t.Elems() {
			a.variance(p.ParamType(), compose(position, types.Contravariant), site)
		}
		a.variance(t.Return(), position, site)
	case types.KindConditional:
		a.variance(t.Then(), position, site)
		a.variance(t.Else(), position, site)
	}
}

func (a *Analyzer) declaredVariance(k codex.Class, t types.Type) (types.Variance, bool) {
	if !strings.EqualFold(t.Owner(), k.Name()) {
		return types.Invariant, false
	}
	for tpl := range k.Decl().Templates() {
		if tpl.Name() == t.Name() {
			return tpl.Variance(), true
		}
	}
	return types.Invariant, false
}
