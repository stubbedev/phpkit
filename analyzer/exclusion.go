package analyzer

import (
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const exclusionKey = string(rune(token.CharBackslash)) + token.TextInstanceOf + string(rune(token.CharBackslash)) + token.TextVariablePrefix

func isExclusionKey(name string) bool { return strings.HasPrefix(name, exclusionKey) }

// exclusionPath gives the path a key says a ruled out type of.
func exclusionPath(key string) string {
	path, _ := strings.CutPrefix(key, exclusionKey)
	return path[:strings.LastIndexByte(path, token.CharSpace)]
}

// exclude remembers that what a path holds is not one of the types, which its
// own type cannot say.
func (a *Analyzer) exclude(held ast.Expr, removed types.Type, s *scope) {
	if removed.IsNil() {
		return
	}
	path, ok := a.objectPath(held)
	if !ok {
		return
	}
	v, ok := s.get(path)
	if !ok || v.maybe {
		return
	}
	for t := range removed.Atoms() {
		if !a.leavesUnsaid(v.typ, t) {
			continue
		}
		if key := a.exclusionOf(path, t); !s.has(key) {
			a.guarded(s, s.narrowPath(a.arena.TextOf(key), documented(a.arena.Import(t))), t)
		}
	}
}

// excludeText remembers a text that != told a string from, which it does as
// !== does if the text is no number.
func (a *Analyzer) excludeText(held ast.Expr, unequal types.Type, s *scope) {
	if unequal.IsNil() || !textOnly(unequal) {
		return
	}
	if path, ok := a.objectPath(held); ok {
		if v, ok := s.get(path); ok && a.allOf(v.typ, isString) {
			a.exclude(held, unequal, s)
		}
	}
}

// leavesUnsaid tells whether a type may be the other one and cannot say that
// it is not.
func (a *Analyzer) leavesUnsaid(held, t types.Type) bool {
	if !excludable(t) || a.relation(held, t) != types.MaybeTruthy {
		return false
	}
	return t.Kind() == types.KindNamed || a.anyOf(held, func(atom types.Type) bool {
		return stringLike(atom) && !constantValue(atom) && a.relation(atom, t) == types.MaybeTruthy
	})
}

func excludable(t types.Type) bool {
	return t.Kind() == types.KindStringLit || t.Kind() == types.KindNamed && t.Late() == types.Exact && t.Len() == 0
}

// exclusionOf gives the key of an exclusion, which holds until the next one is
// built.
func (a *Analyzer) exclusionOf(path string, t types.Type) []byte {
	a.keyBuf = append(append(append(a.keyBuf[:0], exclusionKey...), path...), token.CharSpace)
	a.keyBuf = strconv.AppendUint(a.keyBuf, uint64(a.arena.Import(t).ID()), decimalBase)
	return a.keyBuf
}

// guardExclusion adds as a guard that a test may yet rule out the type of the
// other scope, which leaves only the own scope.
func (a *Analyzer) guardExclusion(path string, own, other types.Type) {
	if a.known(own) && a.leavesUnsaid(own, other) {
		a.guards = append(a.guards, guard{subject: a.arena.TextOf(a.exclusionOf(path, other)), typ: other})
	}
}

func (a *Analyzer) excluded(i ast.InstanceOf, s *scope) bool {
	ref, named := codex.ClassOf(i.Class(), a.src)
	path, known := a.objectPath(i.Operand())
	return named && known && ref.Late == types.Exact && a.ruledOut(s, path, a.arena.Named(ref.Name, types.Exact))
}

// excludesAll tells whether every atom of the type is one that what the path
// holds is not, by how its type relates to it or by what a test ruled out.
func (a *Analyzer) excludesAll(s *scope, object ast.Expr, held, t types.Type, relate func(held, t types.Type) types.Truth) bool {
	path, ok := a.objectPath(object)
	if !ok || !a.known(t) {
		return false
	}
	for atom := range t.Atoms() {
		if relate(held, atom) != types.AlwaysFalsy && !a.ruledOut(s, path, atom) {
			return false
		}
	}
	return true
}

// excludesText tells whether strings are compared with texts that are no
// numbers, which == finds equal only to themselves, and all of them are ruled
// out.
func (a *Analyzer) excludesText(s *scope, object ast.Expr, held, t types.Type) bool {
	return a.allOf(held, isString) && a.allOf(t, textOnly) && a.excludesAll(s, object, held, t, a.identical)
}

func textOnly(t types.Type) bool { return t.Kind() == types.KindStringLit && !numericText(t) }

// ruledOut tells whether a test has ruled out that what the path holds is one
// of the type.
func (a *Analyzer) ruledOut(s *scope, path string, t types.Type) bool {
	if t.Kind() != types.KindNamed && t.Kind() != types.KindStringLit {
		return false
	}
	for _, v := range s.vars {
		if v.path && isExclusionKey(v.name) && exclusionPath(v.name) == path && a.check.Contains(v.typ, t) {
			return true
		}
	}
	return false
}

// guardExclusions adds as guards what a test tells the two scopes apart by: a
// value of a type that only the other scope rules out, and a type ruled out in
// the own scope that the value is of in the other.
func (a *Analyzer) guardExclusions(own, other *scope) {
	for _, v := range other.vars {
		if v.path && isExclusionKey(v.name) && own.find(v.name) < 0 {
			a.guards = append(a.guards, guard{subject: exclusionPath(v.name), typ: v.typ})
		}
	}
	for _, v := range own.vars {
		if v.path && isExclusionKey(v.name) && a.relatesExcluded(other, v.name, v.typ, types.AlwaysTruthy) {
			a.guards = append(a.guards, guard{subject: v.name, typ: v.typ})
		}
	}
}

// relatesExcluded tells whether the scope says as much of a value being of the
// excluded type. No scope with the exclusion can be true of one that always is.
func (a *Analyzer) relatesExcluded(s *scope, key string, excluded types.Type, truth types.Truth) bool {
	held, ok := s.get(exclusionPath(key))
	return ok && !held.maybe && a.known(held.typ) && a.relation(held.typ, excluded) == truth
}

// shareExclusions gives each of two joined scopes what the type of a value
// rules out there and a test in the other.
func (a *Analyzer) shareExclusions(dst, src *scope) {
	a.takeExclusions(dst, src)
	a.takeExclusions(src, dst)
}

func (a *Analyzer) takeExclusions(to, from *scope) {
	for _, v := range from.vars {
		if v.path && isExclusionKey(v.name) && to.find(v.name) < 0 && a.relatesExcluded(to, v.name, v.typ, types.AlwaysFalsy) {
			to.vars = append(to.vars, v)
		}
	}
}
