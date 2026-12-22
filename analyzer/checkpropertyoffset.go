package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/types"
)

type offsetWriteBack struct {
	depth          int
	leaf           ast.ArrayDimFetch
	value, checked types.Type
}

type offsetWritten struct {
	at                    ast.ArrayDimFetch
	container, key, value types.Type
}

type writtenProperty struct {
	fetch    ast.Expr
	class    codex.Class
	receiver types.Type
	name     string
}

func (a *Analyzer) writeBackOffset(w offsetWritten, held types.Type, s *scope) {
	outer := a.writing
	stored := a.stored(w.at, held, w.key, w.value)
	if a.quiet == 0 {
		a.writing = offsetWriteBack{leaf: w.at, value: w.value, checked: w.value}
	}
	if a.quiet == a.writing.depth {
		switch {
		case a.writeFails(w):
			a.writing.checked = a.arena.Mixed(types.MixedAny)
		case types.Equal(a.writing.checked, w.value):
			a.writing.checked = stored
		default:
			a.writing.checked = a.stored(w.at, held, w.key, a.writing.checked)
		}
		a.writing.depth++
	}
	a.quiet++
	a.assign(w.at.Array(), stored, s)
	a.quiet--
	a.writing = outer
}

func (a *Analyzer) writeFails(w offsetWritten) bool {
	return a.anyOf(w.container, func(atom types.Type) bool {
		if isString(atom) {
			return w.at.Dim().IsNil() || !isUnknown(w.key) && !a.allOf(w.key, isInt)
		}
		return isScalar(atom)
	})
}

func (a *Analyzer) offsetWrittenProperty(p writtenProperty, w offsetWritten, s *scope) {
	if a.quiet != a.writing.depth || !a.enabled.intersects(propertyCodes) {
		return
	}
	look, ok := p.class.Property(p.name)
	if !ok {
		return
	}
	declared := a.propertyType(p.class, look, p.receiver)
	base := declared
	if declared.IsUnion() {
		base = a.filter(declared, func(atom types.Type) bool {
			return a.check.Intersect(a.arena, atom, w.container).Kind() != types.KindNever
		})
	}
	if !w.at.Dim().IsNil() && isUnknown(w.key) && a.allOf(base, isString) {
		return
	}
	leaf, value := w.at, w.value
	if a.quiet > 0 {
		leaf, value, w.value = a.writing.leaf, a.writing.value, a.writing.checked
	}
	written := a.arena.Mixed(types.MixedAny)
	nullable := a.anyOf(w.container, isNull)
	if w.container = base; !a.writeFails(w) {
		written = a.stored(w.at, base, w.key, w.value)
	}
	fit := a.accepts(declared, written)
	if fit == acceptsSome && !nullable && a.missedLiteralOffset(leaf, p.fetch, declared, value, s) {
		fit = acceptsNone
	}
	outer := a.quiet
	a.quiet = 0
	a.misassigned(p.class, declared, access{kind: propertyWrite, name: p.name, at: p.fetch.Span(), value: written}, fit)
	a.quiet = outer
}

func (a *Analyzer) missedLiteralOffset(leaf ast.ArrayDimFetch, property ast.Expr, declared, value types.Type, s *scope) bool {
	held := a.declaredAt(leaf.Expr(), property, declared, s)
	return !held.IsNil() && a.accepts(held, value) == acceptsNone
}

func (a *Analyzer) declaredAt(e, property ast.Expr, declared types.Type, s *scope) types.Type {
	if e.ID() == property.ID() {
		return declared
	}
	d, ok := ast.As[ast.ArrayDimFetch](e)
	if !ok || d.Dim().IsNil() {
		return types.Type{}
	}
	arrays := a.filter(a.declaredAt(d.Array(), property, declared, s), isArray)
	a.quiet++
	key := a.arena.CastKey(a.expr(d.Dim(), s))
	a.quiet--
	if !literalKey(key) || arrays.IsNil() || arrays.Kind() == types.KindNever {
		return types.Type{}
	}
	if arrays.Kind() == types.KindShape {
		item, _ := shapeItem(arrays, key)
		return item
	}
	_, value := a.keyValue(arrays)
	return value
}
