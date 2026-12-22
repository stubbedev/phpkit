package analyzer

import (
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const slotDepthLimit = 3

type slot struct {
	variable string
	property ast.Expr
	keys     []types.Type
}

type slotReference struct {
	name string
	slot
	root    string
	path    string
	beyond  []types.Type
	written valued
	stored  valued
	maybe   bool
}

func (x slot) equal(y slot) bool {
	return x.variable == y.variable && x.property == y.property && slices.EqualFunc(x.keys, y.keys, types.Equal)
}

func (r slotReference) refersAs(o slotReference) bool {
	return r.name == o.name && r.equal(o.slot)
}

func (x slot) within(key types.Type) slot {
	x.keys = append(slices.Clip(x.keys), key)
	return x
}

func (a *Analyzer) referencedSlots(target string, source ast.Expr, s *scope) []slotReference {
	switch source.Kind() {
	case ast.KindVariable:
		name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](source))
		if name != target {
			return []slotReference{{name: target, variable: name}}
		}
		return s.slotsOf(target)
	case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
		if path, ok := a.pathOf(source); ok {
			return []slotReference{{name: target, root: path, property: source}}
		}
	case ast.KindArrayDimFetch:
		d := ast.Narrow[ast.ArrayDimFetch](source)
		var key types.Type
		if !d.Dim().IsNil() {
			key = a.arena.CastKey(a.quietly(d.Dim(), s).typ)
		}
		path, pathed := a.pathOf(source)
		slots := a.referencedSlots(target, d.Array(), s)
		for i := range slots {
			slots[i].slot = slots[i].within(key)
			if pathed {
				slots[i].path, slots[i].beyond = path, nil
			} else {
				slots[i].beyond = append(slices.Clip(slots[i].beyond), key)
			}
		}
		return slots
	}
	return nil
}

func (s *scope) slotsOf(name string) []slotReference {
	var slots []slotReference
	for _, r := range s.references {
		if r.name == name {
			slots = append(slots, r)
		}
	}
	i := s.find(name)
	if i < 0 || s.vars[i].alias == 0 {
		return slots
	}
	for _, v := range s.vars {
		if v.name != name && v.alias == s.vars[i].alias {
			slots = append(slots, slotReference{name: name, variable: v.name})
		}
	}
	return slots
}

func (s *scope) detach(name string) {
	var moved []slotReference
	for _, r := range s.references {
		if r.name == name || r.variable != name {
			continue
		}
		for _, through := range s.slotsOf(name) {
			if through.variable != r.name {
				through.name, through.maybe = r.name, through.maybe || r.maybe
				through.keys = append(slices.Clip(through.keys), r.keys...)
				through.written, through.stored = r.written, r.stored
				moved = append(moved, through)
			}
		}
	}
	s.references = slices.DeleteFunc(s.references, func(r slotReference) bool { return r.name == name || r.variable == name })
	s.references = append(s.references, moved...)
	if i := s.find(name); i >= 0 {
		s.vars[i].alias = 0
	}
}

func (s *scope) replaceSlots(variable string) {
	s.references = slices.DeleteFunc(s.references, func(r slotReference) bool {
		return r.variable == variable && len(r.keys) > 0 || !r.property.IsNil() && isFetchedFrom(r.root, variable)
	})
}

func isFetchedFrom(key, object string) bool {
	_, ok := fetchedFrom(key, object)
	return ok
}

func (a *Analyzer) refer(slots []slotReference, s *scope) {
	for _, r := range slots {
		if len(r.keys) == 0 && r.property.IsNil() && !r.maybe {
			continue
		}
		held, ok := s.get(r.name)
		if !ok {
			return
		}
		if len(r.keys) > slotDepthLimit {
			r.keys = r.keys[:1]
			a.fill(r, documented(a.arena.Mixed(types.MixedAny)), s)
			continue
		}
		if a.opens(r.slot, s) {
			s.set(r.name, certain(a.arena.Null()))
			held, _ = s.get(r.name)
		}
		r.written = held.valued
		a.fill(r, r.written, s)
		if r.path != token.TextNone && len(r.beyond) == 0 && !r.maybe {
			s.narrowPath(r.path, r.written)
		}
		for i, key := range r.keys {
			if key.IsNil() {
				r.keys[i] = a.arena.Int()
			}
		}
		r.stored = a.slotValue(r.slot, s)
		if !slices.ContainsFunc(s.references, r.refersAs) {
			s.references = append(s.references, r)
		}
	}
}

func (a *Analyzer) opens(at slot, s *scope) bool {
	container, _ := a.slotContainer(at, s)
	t := container.typ
	for _, key := range at.keys {
		switch {
		case t.IsNil():
			return false
		case key.IsNil(), a.allOf(t, vivifies):
			return true
		case !a.allOf(t, isArray):
			return false
		case a.offsetPresence(t, key) == absent:
			return true
		}
		t = a.keptAt(t, key)
	}
	return false
}

func (a *Analyzer) slotContainer(at slot, s *scope) (valued, bool) {
	if at.property.IsNil() {
		held, ok := s.get(at.variable)
		return held.valued, ok
	}
	return a.quietly(at.property, s), true
}

func (a *Analyzer) slotValue(at slot, s *scope) valued {
	container, _ := a.slotContainer(at, s)
	return container.each(func(t types.Type) types.Type {
		for _, key := range at.keys {
			t = a.keptAt(t, key)
		}
		return t
	})
}

func (a *Analyzer) keptAt(container, key types.Type) types.Type {
	if container.IsNil() || !a.allOf(container, isArray) {
		return types.Type{}
	}
	if literalKey(key) && a.allOf(container, isShape) {
		if a.offsetPresence(container, key) != present {
			return types.Type{}
		}
		return a.shapeValues(container, key)
	}
	_, value := a.keyValue(container)
	return value
}

func (a *Analyzer) fill(r slotReference, value valued, s *scope) {
	container, ok := a.slotContainer(r.slot, s)
	if !ok {
		return
	}
	exact, kept := s.get(r.path)
	kept = kept && r.path != token.TextNone && !exact.maybe
	defer func() {
		if kept && !r.maybe {
			s.narrowPath(r.path, exact.with(value, func(held, value types.Type) types.Type { return a.filled(held, r.beyond, value) }))
		}
	}()
	filled := container.with(value, func(held, value types.Type) types.Type { return a.filled(held, r.keys, value) })
	if r.maybe {
		filled = container.with(filled, a.either)
	}
	if r.property.IsNil() {
		s.set(r.variable, filled)
		return
	}
	if isUnknown(filled.typ) {
		s.forgetPath(r.root)
		return
	}
	a.quiet++
	a.overwrite(r.property, filled, s)
	a.quiet--
}

func (a *Analyzer) filled(container types.Type, keys []types.Type, value types.Type) types.Type {
	if len(keys) == 0 {
		return value
	}
	if !container.IsNil() && !a.allOf(container, func(atom types.Type) bool { return isArray(atom) || vivifies(atom) }) {
		return container
	}
	if value.IsNil() {
		value = a.arena.Mixed(types.MixedAny)
	}
	if keys[0].IsNil() {
		return a.appended(container, a.filled(types.Type{}, keys[1:], value))
	}
	return a.withElement(container, keys[0], a.filled(a.keptAt(container, keys[0]), keys[1:], value))
}

func (a *Analyzer) followReferences(s *scope) {
	if len(s.references) == 0 || a.peeking() {
		return
	}
	for i := 0; i < len(s.references); i++ {
		r := s.references[i]
		held, ok := s.get(r.name)
		_, contained := a.slotContainer(r.slot, s)
		if !ok || !contained {
			s.references = slices.Delete(s.references, i, i+1)
			i--
			continue
		}
		stored := a.slotValue(r.slot, s)
		switch {
		case held.valued != r.written:
			a.fill(r, held.valued, s)
			stored = a.slotValue(r.slot, s)
		case stored.typ.IsNil():
			s.references = slices.Delete(s.references, i, i+1)
			i--
			continue
		case stored != r.stored:
			if r.maybe || !a.fixedSlot(r.slot) {
				stored = stored.with(held.valued, a.either)
			}
			s.set(r.name, stored)
		}
		held, _ = s.get(r.name)
		s.references[i].written, s.references[i].stored = held.valued, a.slotValue(r.slot, s)
	}
}

func (a *Analyzer) fixedSlot(at slot) bool {
	return !slices.ContainsFunc(at.keys, func(key types.Type) bool { return !literalKey(key) })
}

func (a *Analyzer) joinReferences(dst, src *scope) {
	joinInto := func(into, from *scope) {
		for _, v := range from.vars {
			if v.alias == 0 || v.path {
				continue
			}
			i := into.find(v.name)
			if i < 0 || into.vars[i].alias == v.alias {
				continue
			}
			for _, r := range from.slotsOf(v.name) {
				if len(r.keys) == 0 && r.property.IsNil() {
					r.maybe, r.written = true, v.valued
					r.stored = a.slotValue(r.slot, from)
					from.references = append(from.references, r)
				}
			}
		}
	}
	joinInto(dst, src)
	joinInto(src, dst)
	for i, r := range dst.references {
		at := slices.IndexFunc(src.references, r.refersAs)
		dst.references[i].maybe = r.maybe || at < 0 || src.references[at].maybe
	}
	for _, r := range src.references {
		if !slices.ContainsFunc(dst.references, r.refersAs) {
			r.maybe = true
			dst.references = append(dst.references, r)
		}
	}
}

func (a *Analyzer) settleReferences(s *scope) {
	for i, r := range s.references {
		held, _ := s.get(r.name)
		s.references[i].written, s.references[i].stored = held.valued, a.slotValue(r.slot, s)
	}
}

func sameReferences(x, y []slotReference) bool {
	return len(x) == len(y) && !slices.ContainsFunc(x, func(r slotReference) bool {
		return !slices.ContainsFunc(y, func(o slotReference) bool { return r.refersAs(o) && r.maybe == o.maybe })
	})
}

func changesPlaces(k ast.Kind) bool {
	switch k {
	case ast.KindAssign, ast.KindPostfix, ast.KindUnary, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew:
		return true
	}
	return false
}

func (a *Analyzer) referenceTarget(as ast.Assign) (string, bool) {
	if !as.ByRef() {
		return token.TextNone, false
	}
	v, ok := ast.As[ast.Variable](as.Target())
	if !ok {
		return token.TextNone, false
	}
	return ast.VariableName(a.src.Text, v), true
}
