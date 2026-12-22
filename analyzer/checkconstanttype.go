package analyzer

import (
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/types"
)

const (
	msgConstantType    = "constant %s::%s has the type %s, which %s of the overridden constant of %s does not cover"
	msgConstantNative  = "constant %s::%s is documented as %s, which its type %s does not allow"
	msgConstantDocType = "constant %s::%s has the value %s, which its documented type %s does not cover"
)

func unresolvedKeys(t types.Type) bool {
	return t.Kind() == types.KindArray || t.Kind() == types.KindList
}

func (a *Analyzer) constantDocType(in codex.Class, m codex.Member) {
	doc := a.expand(a.arena.Import(m.DocType()))
	if doc.IsNil() || !a.checkable(doc) {
		return
	}
	a.overriddenDocType(in, m, doc)
	if !a.enabled.has(MismatchingDocblockConstantType) {
		return
	}
	value, native := a.expand(a.arena.Import(m.Value())), a.expand(a.arena.Import(m.Native()))
	switch {
	case value.IsNil() || !a.checkable(value) || unresolved(value) || a.anyOf(value, unresolvedKeys):
	case !native.IsNil():
		if a.mismatched(native, doc) {
			a.breach(MismatchingDocblockConstantType, memberHead(m), msgConstantNative, in.Name(), m.Name(), doc.Describe(), native.Describe())
		}
	case !a.check.Contains(doc, value):
		a.breach(MismatchingDocblockConstantType, memberHead(m), msgConstantDocType, in.Name(), m.Name(), value.Describe(), doc.Describe())
	}
}

func (a *Analyzer) overriddenDocType(in codex.Class, m codex.Member, doc types.Type) {
	if !a.enabled.has(IncompatibleConstantType) {
		return
	}
	for parent := range a.prototypes(in, m) {
		if inherited := a.expand(a.arena.Import(parent.Member().DocType())); a.checkable(inherited) && !a.check.Contains(inherited, doc) {
			a.breach(IncompatibleConstantType, memberHead(m), msgConstantType, in.Name(), m.Name(), doc.Describe(), inherited.Describe(), parent.Declaring().Name())
		}
	}
}
