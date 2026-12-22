package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	objectAliasPrefix     = "\\alias\\"
	objectAliasSeparator  = string(rune(token.CharBackslash))
	objectAliasClassLimit = 256
)

type objectAlias struct {
	side    string
	other   string
	certain bool
}

type aliasedObject struct {
	key     string
	certain bool
}

func objectAliasKey(x, y string) string {
	if x > y {
		x, y = y, x
	}
	return objectAliasPrefix + token.TextVariablePrefix + x + objectAliasSeparator + token.TextVariablePrefix + y
}

func isObjectAliasKey(name string) bool { return strings.HasPrefix(name, objectAliasPrefix) }

func (e objectAlias) across(side string) (string, bool) {
	switch side {
	case e.side:
		return e.other, true
	case e.other:
		return e.side, true
	}
	return token.TextNone, false
}

func (s *scope) objectAliases() []objectAlias {
	var edges []objectAlias
	for _, v := range s.vars {
		rest, ok := strings.CutPrefix(v.name, objectAliasPrefix)
		if !ok {
			continue
		}
		x, y, _ := strings.Cut(rest, objectAliasSeparator)
		edges = append(edges, objectAlias{
			side:    strings.TrimPrefix(x, token.TextVariablePrefix),
			other:   strings.TrimPrefix(y, token.TextVariablePrefix),
			certain: !v.maybe,
		})
	}
	return edges
}

func (s *scope) linkObjects(x, y string, certain bool) {
	if x != y {
		s.put(variable{name: objectAliasKey(x, y), path: true, maybe: !certain})
	}
}

func splitPropertyPath(key string) (string, string, bool) {
	i := strings.LastIndex(key, pathSeparator)
	if i <= 0 {
		return token.TextNone, token.TextNone, false
	}
	name := key[i+len(pathSeparator):]
	if name == token.TextNone {
		return token.TextNone, token.TextNone, false
	}
	for j := range len(name) {
		if !lexer.IsLabelChar(name[j]) {
			return token.TextNone, token.TextNone, false
		}
	}
	return key[:i], name, true
}

func fetchedFrom(key, object string) (string, bool) {
	if key == object {
		return token.TextNone, true
	}
	for prefix := key; ; {
		outer, _, ok := splitPropertyPath(prefix)
		if !ok {
			return token.TextNone, false
		}
		if outer == object {
			return key[len(object):], true
		}
		prefix = outer
	}
}

func aliasClass(key string, edges []objectAlias) []aliasedObject {
	class := []aliasedObject{{key: key, certain: true}}
	for i := 0; i < len(class); i++ {
		member := class[i]
		for prefix := member.key; ; {
			names := member.key[len(prefix):]
			for _, e := range edges {
				other, ok := e.across(prefix)
				if !ok {
					continue
				}
				aliased := other + names
				if slices.ContainsFunc(class, func(c aliasedObject) bool { return c.key == aliased }) {
					continue
				}
				if len(class) >= objectAliasClassLimit {
					return class[1:]
				}
				class = append(class, aliasedObject{key: aliased, certain: member.certain && e.certain})
			}
			outer, _, ok := splitPropertyPath(prefix)
			if !ok {
				break
			}
			prefix = outer
		}
	}
	return class[1:]
}

func heldObjects(key string, edges []objectAlias) []string {
	visited := []string{key}
	targets := []string{}
	for queue := []string{key}; len(queue) > 0; queue = queue[1:] {
		members := []string{queue[0]}
		for _, m := range aliasClass(queue[0], edges) {
			members = append(members, m.key)
			if !slices.Contains(visited, m.key) {
				visited = append(visited, m.key)
				targets = append(targets, m.key)
			}
		}
		for _, e := range edges {
			for _, pair := range [...][2]string{{e.side, e.other}, {e.other, e.side}} {
				side, other := pair[0], pair[1]
				if slices.Contains(visited, other) || !slices.ContainsFunc(members, func(m string) bool { return heldIn(side, m) }) {
					continue
				}
				visited = append(visited, other)
				targets = append(targets, other)
				queue = append(queue, other)
			}
		}
	}
	return targets
}

func heldIn(key, object string) bool {
	names, ok := fetchedFrom(key, object)
	return ok && names != token.TextNone
}

func (s *scope) reconnectObjects(edges []objectAlias, changed func(side string) bool) {
	type group struct {
		side      string
		survivors []aliasedObject
	}
	var groups []group
	in := scopeCursor{scope: s}
	for _, e := range edges {
		if in.find(objectAliasKey(e.side, e.other)) >= 0 {
			continue
		}
		side, survivor := e.side, e.other
		switch sideChanged, otherChanged := changed(side), changed(survivor); {
		case sideChanged == otherChanged:
			continue
		case otherChanged:
			side, survivor = survivor, side
		}
		i := slices.IndexFunc(groups, func(g group) bool { return g.side == side })
		if i < 0 {
			i = len(groups)
			groups = append(groups, group{side: side})
		}
		groups[i].survivors = append(groups[i].survivors, aliasedObject{key: survivor, certain: e.certain})
	}
	for _, g := range groups {
		class := aliasClass(g.side, edges)
		r := slices.IndexFunc(class, func(m aliasedObject) bool { return !changed(m.key) })
		if r < 0 {
			continue
		}
		representative := class[r]
		for _, survivor := range g.survivors {
			s.linkObjects(survivor.key, representative.key, survivor.certain && representative.certain)
		}
	}
}

func replacedBy(keys []string) func(side string) bool {
	return func(side string) bool {
		return slices.ContainsFunc(keys, func(key string) bool { _, ok := fetchedFrom(side, key); return ok })
	}
}

func (s *scope) reconnectReplaced(edges []objectAlias, key string) {
	if len(edges) > 0 {
		s.reconnectObjects(edges, replacedBy([]string{key}))
	}
}

func (s *scope) writeObjectPath(key string, t valued, write func(key string, t valued)) {
	edges := s.objectAliases()
	object, name, property := splitPropertyPath(key)
	if property {
		s.forgetMethodResults(object)
	}
	if len(edges) == 0 {
		write(key, t)
		return
	}
	written := []string{key}
	if property {
		for _, alias := range aliasClass(object, edges) {
			s.forgetMethodResults(alias.key)
			aliased := alias.key + pathSeparator + name
			written = append(written, aliased)
			if held, ok := s.get(aliased); alias.certain && ok && held.path && !held.maybe {
				s.replacePath(aliased, t)
				continue
			}
			s.forgetPath(aliased)
		}
	}
	write(key, t)
	s.reconnectObjects(edges, replacedBy(written))
}

func methodResult(rest string) bool {
	_, tail, ok := splitMember(rest)
	return ok && strings.HasPrefix(tail, token.TextLeftParen)
}

func (s *scope) mutateObject(key string, forgotten func(rest string) bool) {
	edges := s.objectAliases()
	if s.holdsBinding(key, boundByForeach) {
		s.bind(key, boundByWrite)
	}
	forgotten = keepingMethodGuards(forgotten)
	s.forgetPaths(key, forgotten)
	if len(edges) == 0 {
		return
	}
	targets := heldObjects(key, edges)
	for _, target := range targets {
		s.forgetPaths(target, forgotten)
	}
	targets = append(targets, key)
	s.reconnectObjects(edges, func(side string) bool {
		return slices.ContainsFunc(targets, func(t string) bool { return heldIn(side, t) })
	})
}

func keepingMethodGuards(forgotten func(rest string) bool) func(rest string) bool {
	return func(rest string) bool { return !guardsMethodOf(rest) && forgotten(rest) }
}

func (a *Analyzer) linkObjectAlias(target, value ast.Expr, certain bool, s *scope) {
	v, ok := ast.As[ast.Variable](target)
	if !ok {
		return
	}
	name := ast.VariableName(a.src.Text, v)
	held, ok := s.get(name)
	if !ok || a.allOf(held.typ, cannotHoldObject) {
		return
	}
	a.linkAssignedObject(name, value, certain, s)
}

func (a *Analyzer) linkAssignedObject(name string, value ast.Expr, certain bool, s *scope) {
	switch value.Kind() {
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](value)
		then := t.Then()
		if then.IsNil() {
			then = t.Cond()
		}
		a.linkAssignedObject(name, then, false, s)
		a.linkAssignedObject(name, t.Else(), false, s)
		return
	case ast.KindBinary:
		if b := ast.Narrow[ast.Binary](value); b.Op() == token.Coalesce {
			a.linkAssignedObject(name, b.Left(), false, s)
			a.linkAssignedObject(name, b.Right(), false, s)
			return
		}
	}
	side, root, ok := a.objectAliasSide(value, s)
	if ok && root != name {
		s.linkObjects(name, side, certain)
	}
}

func (a *Analyzer) objectAliasSide(e ast.Expr, s *scope) (string, string, bool) {
	switch e.Kind() {
	case ast.KindVariable:
		name := ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e))
		return name, name, true
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](e)
		name, ok := codex.MemberName(p.Name(), a.src.Text)
		if !ok || p.Nullsafe() {
			break
		}
		object, root, ok := a.objectAliasSide(p.Object(), s)
		if !ok {
			break
		}
		a.quiet++
		holder := a.expr(p.Object(), s)
		a.quiet--
		if a.nativeStoredProperty(holder, name) {
			return object + pathSeparator + name, root, true
		}
	}
	return token.TextNone, token.TextNone, false
}

func (a *Analyzer) nativeStoredProperty(holder types.Type, name string) bool {
	return holder.NumAtoms() > 0 && a.allOf(holder, func(atom types.Type) bool {
		if atom.Kind() != types.KindNamed {
			return false
		}
		k, ok := a.classNamed(atom.Class())
		if !ok {
			return false
		}
		look, ok := k.Property(name)
		if !ok {
			return false
		}
		m := look.Member()
		return m.Origin() == codex.Declared && m.Body()&codex.GetHook == 0
	})
}

func cannotHoldObject(t types.Type) bool {
	switch t.Kind() {
	case types.KindNull, types.KindResource, types.KindNever, types.KindVoid, types.KindScalar, types.KindNumeric, types.KindArrayKey:
		return true
	}
	return isScalar(t) || isArray(t) || isIntersection(t) && anyPart(t, cannotHoldObject)
}
