package analyzer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	extractedKey   = "\\extract\\"
	bufferKey      = "\\ob_get_level\\"
	pathSeparator  = token.TextObjectOperator
	dimOpen        = string(rune(token.CharLeftBracket))
	appendedOffset = dimOpen + string(rune(token.CharRightBracket))
	dimClose       = string(rune(token.CharRightBracket))
	quotes         = string(rune(token.CharSingleQuote)) + string(rune(token.CharDoubleQuote))
	interpolating  = string(rune(token.CharBackslash)) + token.TextVariablePrefix
)

type variable struct {
	name   string
	typ    types.Type
	native types.Type
	origin ast.Expr
	alias  uint32
	maybe  bool
	path   bool
}

type fact struct {
	subject  string
	variable string
	typ      types.Type
	guard    types.Type
	truthy   bool
	narrows  bool
	path     bool
}

type guard struct {
	subject string
	typ     types.Type
}

type scope struct {
	vars    []variable
	facts   []fact
	setters []setterPath
	exited  bool
}

func (s *scope) find(name string) int {
	for i := range s.vars {
		if s.vars[i].name == name {
			return i
		}
	}
	return -1
}

func (s *scope) has(key []byte) bool {
	for i := range s.vars {
		if s.vars[i].name == string(key) {
			return true
		}
	}
	return false
}

func (s *scope) get(name string) (variable, bool) {
	i := s.find(name)
	if i < 0 {
		return variable{}, false
	}
	return s.vars[i], true
}

func (s *scope) set(name string, t types.Type) {
	edges := s.objectAliases()
	s.setVariable(name, t)
	s.reconnectReplaced(edges, name)
}

func (s *scope) setVariable(name string, t types.Type) {
	s.forget(name)
	s.forgetIndexed(name)
	s.unlink(name)
	i := s.find(name)
	if i < 0 {
		s.vars = append(s.vars, variable{name: name, typ: t})
		return
	}
	alias := s.vars[i].alias
	s.vars[i] = variable{name: name, typ: t, alias: alias}
	if alias == 0 {
		return
	}
	for j := range s.vars {
		if j != i && s.vars[j].alias == alias {
			s.vars[j].typ, s.vars[j].native, s.vars[j].maybe = t, types.Type{}, false
			s.forgetIndexed(s.vars[j].name)
		}
	}
}

func (s *scope) names() []string {
	names := make([]string, 0, len(s.vars))
	for _, v := range s.vars {
		if !v.path && v.name != token.TextThis {
			names = append(names, v.name)
		}
	}
	return names
}

func (s *scope) possibly(name string) { s.vars[s.find(name)].maybe = true }

func (s *scope) declareNative(name string, native types.Type) { s.vars[s.find(name)].native = native }

func (s *scope) dropNative(name string) {
	if i := s.find(name); i >= 0 {
		s.vars[i].native = types.Type{}
	}
}

func (s *scope) hold(name string, origin ast.Expr) {
	if i := s.find(name); i >= 0 {
		s.vars[i].origin = origin
	}
}

func (s *scope) forgetIndexed(name string) {
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool { return v.path && indexedBy(v.name, name) })
	s.forgetSetters(func(key string) bool { return indexedBy(key, name) })
	if len(s.facts) > 0 {
		s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.path && indexedBy(f.variable, name) })
	}
}

func indexedBy(key, name string) bool {
	return indexedWhere(key, name, func(rest string) bool { return rest == token.TextNone || !lexer.IsLabelChar(rest[0]) })
}

func indexedWhere(key, name string, matches func(rest string) bool) bool {
	for rest := key; ; {
		_, after, found := strings.Cut(rest, token.TextVariablePrefix)
		if !found {
			return false
		}
		if operand, ok := strings.CutPrefix(after, name); ok && matches(operand) {
			return true
		}
		rest = after
	}
}

func (s *scope) setPath(key string, t types.Type) {
	s.writeObjectPath(key, t, s.replacePath)
}

func (s *scope) replacePath(key string, t types.Type) {
	s.forget(key)
	s.forgetIndexed(key)
	s.unlink(key)
	s.put(variable{name: key, typ: t, path: true})
}

func (s *scope) narrowPath(key string, t types.Type) { s.put(variable{name: key, typ: t, path: true}) }

func (s *scope) rewritePath(key string, t types.Type) {
	s.forget(key)
	s.narrowPath(key, t)
}

func (s *scope) dropPath(key string) {
	edges := s.objectAliases()
	s.forgetPath(key)
	s.reconnectReplaced(edges, key)
}

func (s *scope) forgetPath(key string) {
	s.forget(key)
	s.forgetIndexed(key)
	s.unlink(key)
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool { return v.path && v.name == key })
	s.forgetSetters(func(known string) bool { return known == key })
}

func (s *scope) put(v variable) {
	s.forgetSetters(func(key string) bool { return key == v.name })
	if i := s.find(v.name); i >= 0 {
		s.vars[i] = v
		return
	}
	s.vars = append(s.vars, v)
}

func (s *scope) forget(name string) {
	s.forgetPaths(name, everyPath)
}

func everyPath(string) bool { return true }

func (s *scope) forgetPaths(key string, forgotten func(rest string) bool) {
	reaches := func(rest string) bool { return within(rest) && forgotten(rest) }
	under := func(name string) bool {
		return pathUnder(name, key) && forgotten(name[len(key):]) || indexedWhere(name, key, reaches)
	}
	s.vars = slices.DeleteFunc(s.vars, func(v variable) bool { return v.path && under(v.name) })
	s.forgetSetters(under)
	if len(s.facts) > 0 {
		s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.path && under(f.variable) || under(f.subject) })
	}
}

func pathUnder(name, key string) bool { return strings.HasPrefix(name, key) && within(name[len(key):]) }

func within(rest string) bool {
	return strings.HasPrefix(rest, pathSeparator) || strings.HasPrefix(rest, dimOpen)
}

func (s *scope) extracted() bool { return s.find(extractedKey) >= 0 }

func (s *scope) extract() { s.put(variable{name: extractedKey, path: true}) }

func (s *scope) buffering() (types.Type, bool) {
	v, ok := s.get(bufferKey)
	return v.typ, ok
}

func (s *scope) buffer(level types.Type) { s.put(variable{name: bufferKey, typ: level, path: true}) }

func (s *scope) unlink(name string) {
	if len(s.facts) == 0 {
		return
	}
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.subject == name || f.variable == name })
}

func learn(facts []fact, subject string, truthy bool, then, otherwise *scope) []fact {
	if then.exited || otherwise.exited {
		return facts
	}
	for _, v := range then.vars {
		if v.path || v.maybe {
			continue
		}
		if other, ok := otherwise.get(v.name); !ok || other.maybe {
			facts = append(facts, fact{subject: subject, variable: v.name, typ: v.typ, truthy: truthy})
		}
	}
	return facts
}

func (a *Analyzer) correlate(facts []fact, own, other *scope) []fact {
	mark := len(a.guards)
	defer func() { a.guards = a.guards[:mark] }()
	for _, subject := range own.vars {
		if subject.maybe || subject.typ.IsNil() {
			continue
		}
		theirs, ok := other.get(subject.name)
		if !ok || theirs.maybe || isUnknown(theirs.typ) && theirs.typ.Subtracted().IsNil() || types.Equal(subject.typ, theirs.typ) {
			continue
		}
		only := a.check.Subtract(a.arena, subject.typ, theirs.typ, &a.cases)
		if only.Kind() != types.KindNever && a.check.Intersect(a.arena, only, theirs.typ).Kind() == types.KindNever {
			a.guards = append(a.guards, guard{subject.name, only})
		}
	}
	guards := a.guards[mark:]
	for _, v := range own.vars {
		if v.path || v.maybe {
			continue
		}
		o, ok := other.get(v.name)
		defined := ok && !o.maybe
		if defined && types.Equal(o.typ, v.typ) {
			continue
		}
		for _, g := range guards {
			if f := (fact{subject: g.subject, variable: v.name, typ: v.typ, guard: g.typ, narrows: defined}); g.subject != v.name && !slices.Contains(facts, f) {
				facts = append(facts, f)
			}
		}
		if defined {
			continue
		}
		for _, subject := range own.vars {
			if subject.maybe || subject.name == v.name {
				continue
			}
			o, ok := other.get(subject.name)
			if !ok || o.maybe {
				continue
			}
			mine, theirs := types.Truthiness(subject.typ), types.Truthiness(o.typ)
			if mine != types.MaybeTruthy && theirs != types.MaybeTruthy && mine != theirs {
				facts = append(facts, fact{subject: subject.name, variable: v.name, typ: v.typ, truthy: mine == types.AlwaysTruthy})
			}
		}
	}
	return facts
}

func (a *Analyzer) sharedFacts(own, other []fact) []fact {
	shared := own[:0]
	for _, f := range own {
		i := slices.IndexFunc(other, func(o fact) bool { return f.matches(o) })
		if i < 0 {
			continue
		}
		if other[i].typ != f.typ {
			f.typ = a.arena.WithoutPrefix(f.typ)
		}
		shared = append(shared, f)
	}
	return shared
}

func (f fact) matches(o fact) bool {
	return f == o || f.subject == o.subject && f.variable == o.variable && f.truthy == o.truthy && f.narrows == o.narrows && f.path == o.path &&
		types.Equal(f.typ, o.typ) && types.Equal(f.guard, o.guard)
}

func (s *scope) when(subject string, truthy bool) {
	for _, f := range s.facts {
		if f.subject != subject || !f.guard.IsNil() || f.truthy != truthy {
			continue
		}
		if i := s.find(f.variable); i >= 0 && (s.vars[i].maybe || f.narrows) {
			s.vars[i].typ, s.vars[i].maybe = f.typ, false
		}
	}
}

func (a *Analyzer) guarded(s *scope, subject string, t types.Type) {
	for _, f := range s.facts {
		if f.subject != subject || f.guard.IsNil() || !a.check.Contains(f.guard, t) {
			continue
		}
		i := s.find(f.variable)
		switch {
		case i < 0 && f.path:
			s.narrowPath(f.variable, f.typ)
		case i < 0:
		case s.vars[i].maybe:
			s.vars[i].typ, s.vars[i].maybe = f.typ, false
		case f.narrows && !s.vars[i].typ.IsNil():
			s.vars[i].typ = a.check.Intersect(a.arena, s.vars[i].typ, f.typ)
		}
	}
}

func (s *scope) unset(name string) {
	edges := s.objectAliases()
	s.forgetVariable(name)
	s.reconnectReplaced(edges, name)
}

func (s *scope) forgetVariable(name string) {
	s.forget(name)
	s.forgetIndexed(name)
	s.unlink(name)
	if i := s.find(name); i >= 0 {
		s.vars = slices.Delete(s.vars, i, i+1)
	}
}

func (a *Analyzer) fresh() *scope {
	n := len(a.spare)
	if n == 0 {
		return &scope{}
	}
	s := a.spare[n-1]
	a.spare = a.spare[:n-1]
	s.vars, s.facts, s.setters, s.exited = s.vars[:0], s.facts[:0], s.setters[:0], false
	return s
}

func (a *Analyzer) clone(s *scope) *scope {
	c := a.fresh()
	c.vars, c.facts, c.setters, c.exited = append(c.vars, s.vars...), append(c.facts, s.facts...), append(c.setters, s.setters...), s.exited
	return c
}

func (a *Analyzer) release(s *scope) { a.spare = append(a.spare, s) }

func (a *Analyzer) replace(s, with *scope) {
	s.vars, with.vars = with.vars, s.vars
	s.facts, with.facts = with.facts, s.facts
	s.setters, with.setters = with.setters, s.setters
	s.exited = with.exited
	a.release(with)
}

func (a *Analyzer) absorb(dst, src *scope) {
	switch {
	case src.exited:
		return
	case dst.exited:
		dst.vars, dst.facts, dst.setters, dst.exited = append(dst.vars[:0], src.vars...), append(dst.facts[:0], src.facts...), append(dst.setters[:0], src.setters...), false
		return
	}
	dst.setters = a.joinSetters(dst, src)
	if len(dst.facts) > 0 {
		dst.facts = a.sharedFacts(dst.facts, src.facts)
	}
	dst.facts = a.correlate(a.correlate(dst.facts, dst, src), src, dst)
	kept := dst.vars[:0]
	for _, v := range dst.vars {
		other, ok := src.get(v.name)
		switch {
		case ok:
			v.typ = a.join(v.typ, other.typ)
			v.maybe = v.maybe || other.maybe
			if v.alias != other.alias {
				v.alias = 0
			}
			if v.origin != other.origin {
				v.origin = ast.Expr{}
			}
			if v.native != other.native {
				v.native = types.Type{}
			}
		case v.path && !isObjectAliasKey(v.name):
			continue
		default:
			v.maybe = true
		}
		kept = append(kept, v)
	}
	dst.vars = kept
	for _, v := range src.vars {
		if (!v.path || isObjectAliasKey(v.name)) && dst.find(v.name) < 0 {
			v.maybe = true
			dst.vars = append(dst.vars, v)
		}
	}
}

func (a *Analyzer) join(x, y types.Type) types.Type { return combine(x, y, a.arena.Widen) }

func (a *Analyzer) either(x, y types.Type) types.Type { return combine(x, y, a.arena.Union) }

func combine(x, y types.Type, union func(...types.Type) types.Type) types.Type {
	switch {
	case x == y:
		return x
	case x.IsNil() || y.IsNil():
		return types.Type{}
	}
	return union(x, y)
}

func (a *Analyzer) absorbLive(dst, src *scope) {
	exited := src.exited
	src.exited = false
	a.absorb(dst, src)
	src.exited = exited
}

type dimWrite struct {
	container string
	array     types.Type
	key       types.Type
}

func (a *Analyzer) rewriteOffset(w dimWrite, s *scope, write func()) {
	mark := len(a.siblings)
	defer func() { a.siblings = a.siblings[:mark] }()
	if !a.anyOf(w.array, isObject) && (literalKey(w.key) || a.allOf(w.array, isArray)) {
		for _, v := range s.vars {
			if v.path && w.leaves(v.name) {
				a.siblings = append(a.siblings, v)
			}
		}
	}
	write()
	for _, v := range a.siblings[mark:] {
		s.put(v)
	}
}

func (w dimWrite) leaves(path string) bool {
	rest, ok := strings.CutPrefix(path, w.container)
	if !ok {
		return false
	}
	rest, ok = strings.CutPrefix(rest, dimOpen)
	if !ok {
		return false
	}
	operand, rest, ok := strings.Cut(rest, dimClose)
	if !ok || rest != token.TextNone {
		return false
	}
	offset, ok := plainOffset(operand)
	if !ok {
		return false
	}
	switch w.key.Kind() {
	case types.KindStringLit:
		return offset != w.key.Literal()
	case types.KindIntLit:
		return offset != strconv.FormatInt(w.key.IntValue(), decimalBase)
	}
	return true
}

func plainOffset(operand string) (string, bool) {
	if n, err := strconv.ParseInt(operand, decimalBase, 64); err == nil {
		return operand, strconv.FormatInt(n, decimalBase) == operand
	}
	if len(operand) < len(quotes) || operand[0] != operand[len(operand)-1] || !strings.ContainsRune(quotes, rune(operand[0])) {
		return token.TextNone, false
	}
	text := operand[1 : len(operand)-1]
	return text, !strings.ContainsAny(text, interpolating)
}
