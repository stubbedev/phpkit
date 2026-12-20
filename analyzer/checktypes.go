package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	whereParameter      = "has parameter $"
	whereReturn         = "return type"
	whereType           = "type"
	whereMagicMethod    = "has PHPDoc tag @method for method "
	whereMagicParameter = "() parameter $"
	whereMagicReturn    = "() return type"
	whereMagicProperty  = "has PHPDoc tag @property for property $"
)

var missingTypeCodes = codes(MissingIterableValueType, MissingParameterType, MissingReturnType, MissingPropertyType, InvalidParamDefault, InvalidPropertyDefault)

type missingType struct {
	where subject
	what  string
	at    ast.Span
}

func (a *Analyzer) classMissingTypes(k codex.Class) {
	if !a.reports(missingTypeCodes) {
		return
	}
	head := headOf(k.Decl())
	class := subject{name: k.Name()}
	trait := k.Decl().Kind() == symbols.Trait
	for m := range k.Decl().Members() {
		switch {
		case m.Origin() == codex.PseudoMethod:
			for p := range m.Params() {
				a.iterableValues(p.Type(), missingType{class, whereMagicMethod + m.Name() + whereMagicParameter + p.Name(), head})
			}
			a.iterableValues(m.Type(), missingType{class, whereMagicMethod + m.Name() + whereMagicReturn, head})
		case m.Origin() != codex.Declared:
			a.iterableValues(m.Type(), missingType{class, whereMagicProperty + m.Name(), head})
		case m.Kind() == symbols.Method:
			if trait && m.Flags()&symbols.Abstract != 0 {
				continue
			}
			if look, ok := k.Method(m.Name()); ok && look.Member().Span() == m.Span() {
				a.methodMissingTypes(look, subject{class: k.Name(), name: m.Name()}, memberHead(m))
				for i := range m.NumParams() {
					a.defaults(subject{class: k.Name(), name: m.Name()}, look.ParamType(a.arena, i), m.Param(i))
				}
			}
		case m.Kind() == symbols.Property && m.Flags()&symbols.Promoted == 0:
			a.propertyDefault(k, m)
			typ := m.Type()
			if look, ok := k.Property(m.Name()); ok && look.Member().Span() == m.Span() {
				typ = look.Type(a.arena)
			}
			where := subject{class: k.Name(), name: token.TextVariablePrefix + m.Name()}
			if isImplicit(typ) {
				a.report(named(MissingPropertyType, memberHead(m), where.String()))
				continue
			}
			a.iterableValues(typ, missingType{where, whereType, memberHead(m)})
		}
	}
}

func (a *Analyzer) methodMissingTypes(look codex.Lookup, where subject, at ast.Span) {
	m := look.Member()
	for i := range m.NumParams() {
		a.parameterMissingTypes(m.Param(i), look.ParamType(a.arena, i), where, at)
	}
	a.returnMissingTypes(m.Native(), look.Type(a.arena), where, at)
}

func (a *Analyzer) functionMissingTypes(fn codex.Member) {
	if !a.reports(missingTypeCodes) {
		return
	}
	where, at := subject{name: fn.Name()}, memberHead(fn)
	for p := range fn.Params() {
		a.parameterMissingTypes(p, p.Type(), where, at)
		a.defaults(where, p.Type(), p)
	}
	a.returnMissingTypes(fn.Native(), fn.Type(), where, at)
}

func (a *Analyzer) parameterMissingTypes(p codex.Param, t types.Type, where subject, at ast.Span) {
	if p.Native().IsNil() && isImplicit(t) {
		a.report(Issue{Code: MissingParameterType, Span: at, subject: where, name: p.Name()})
		return
	}
	a.iterableValues(t, missingType{where, whereParameter + p.Name(), at})
}

func (a *Analyzer) returnMissingTypes(native, t types.Type, where subject, at ast.Span) {
	if native.IsNil() && isImplicit(t) {
		a.report(named(MissingReturnType, at, where.String()))
		return
	}
	a.iterableValues(t, missingType{where, whereReturn, at})
}

func isImplicit(t types.Type) bool {
	return t.IsNil() || t.Kind() == types.KindMixed && t.Mixed() == types.MixedAny && !t.Explicit()
}

func (a *Analyzer) iterableValues(t types.Type, m missingType) {
	if t.IsNil() || !a.enabled.has(MissingIterableValueType) {
		return
	}
	mark := len(a.typeBuf)
	defer func() { a.typeBuf = a.typeBuf[:mark] }()
	a.typeBuf = valueless(t, a.typeBuf)
	for i, it := range a.typeBuf[mark:] {
		if !seenType(a.typeBuf[mark:mark+i], it) {
			a.report(Issue{Code: MissingIterableValueType, Span: m.at, subject: m.where, name: m.what, types: [2]types.Type{it}})
		}
	}
}

func seenType(ts []types.Type, t types.Type) bool {
	for _, s := range ts {
		if s.String() == t.String() {
			return true
		}
	}
	return false
}

func valueless(t types.Type, out []types.Type) []types.Type {
	switch t.Kind() {
	case types.KindUnion:
		for atom := range t.Atoms() {
			out = valueless(atom, out)
		}
	case types.KindConditional:
		out = valueless(t.Then(), out)
		out = valueless(t.Else(), out)
	case types.KindArray, types.KindIterable:
		if isImplicit(t.Value()) {
			out = append(out, t)
		}
		if !t.NonEmpty() {
			out = valueless(t.Key(), out)
			out = valueless(t.Value(), out)
		}
	case types.KindList:
		if isImplicit(t.Value()) {
			out = append(out, t)
		}
	case types.KindShape:
		for item := range t.Elems() {
			out = valueless(item.Value(), out)
		}
	case types.KindNamed:
		if bareTraversable(t) {
			out = append(out, t)
		}
		for arg := range t.Elems() {
			out = valueless(arg, out)
		}
	case types.KindCallable:
		for p := range t.Elems() {
			out = valueless(p.ParamType(), out)
		}
		out = valueless(t.Return(), out)
	case types.KindIntersection:
		for part := range t.Elems() {
			if bareTraversable(part) {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

func bareTraversable(t types.Type) bool {
	return t.Kind() == types.KindNamed && t.Len() == 0 && strings.EqualFold(t.Class(), token.TextTraversable)
}
