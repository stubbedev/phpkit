package analyzer

import (
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/packed"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	extractedKey     = "\\extract\\"
	bufferKey        = "\\ob_get_level\\"
	pathSeparator    = token.TextObjectOperator
	dimOpen          = string(rune(token.CharLeftBracket))
	appendedOffset   = dimOpen + string(rune(token.CharRightBracket))
	dimClose         = string(rune(token.CharRightBracket))
	quotes           = string(rune(token.CharSingleQuote)) + string(rune(token.CharDoubleQuote))
	relatedVariables = 32
	interpolating    = string(rune(token.CharBackslash)) + token.TextVariablePrefix
)

type binding uint8

const (
	boundByWrite binding = iota
	boundByParameter
	boundByForeach
	boundByTest
	boundByPresence
	boundByKeyTest
	boundByAbsence
)

func (b binding) tested() bool {
	return b == boundByTest || b == boundByPresence || b == boundByAbsence
}

type narrowing uint8

const (
	unnarrowed narrowing = iota
	narrowedDirectly
	narrowedByOther
)

func (n narrowing) joined(other narrowing) narrowing {
	if n == narrowedDirectly || other == narrowedDirectly {
		return unnarrowed
	}
	return max(n, other)
}

type variable struct {
	name string
	valued
	origin    ast.Expr
	since     ast.NodeID
	alias     uint32
	links     uint32
	mixed     uint32
	taken     types.ID
	partly    bool
	maybe     bool
	path      bool
	excluded  bool
	untracked bool
	bound     binding
	by        narrowing
}

type fact struct {
	subject   string
	variable  string
	typ       types.Type
	guard     types.Type
	overflows overflow
	truthy    bool
	narrows   bool
	path      bool
}

type guard struct {
	subject    string
	typ        types.Type
	tellsPaths bool
}

type teller struct {
	subject string
	truthy  bool
	scalar  bool
}

type scope struct {
	vars       variables
	facts      []fact
	setters    []setterPath
	effects    []evaluation
	references []slotReference
	links      *linkTable
	aliases    *aliasStacks
	arena      *types.Arena
	linked     bool
	exited     bool
	exclusion
}

func (s *scope) find(name string) int { return s.vars.find(name) }

func (s *scope) findLabelled(label, path string) int {
	return s.vars.find(packed.Text(s.vars.names.labelledKey(label, path)))
}

func labelled(name, label string) (path string, ok bool) {
	path, ok = strings.CutPrefix(name, label)
	if !ok {
		return token.TextNone, false
	}
	return strings.CutPrefix(path, token.TextVariablePrefix)
}

func (s *scope) holdsPath(key []byte) bool {
	i := s.findKey(key)
	return i >= 0 && s.vars.at(i).path
}

func (s *scope) has(key []byte) bool { return s.findKey(key) >= 0 }

func (s *scope) findKey(key []byte) int { return s.vars.find(packed.Text(key)) }

func (s *scope) surelyHolds(name string) bool {
	held, ok := s.get(name)
	return ok && !held.maybe
}

func (s *scope) get(name string) (variable, bool) {
	i := s.find(name)
	if i < 0 {
		return variable{}, false
	}
	return *s.vars.at(i), true
}

func (s *scope) set(name string, t valued) {
	s.doubtItems(name)
	s.replacing(name, func() { s.setVariable(name, t) })
}

func (s *scope) extend(name string, t valued) {
	items := s.itemStates(name)
	s.replacing(name, func() { s.setVariable(name, t) })
	s.vars.putAll(items)
}

func (s *scope) setVariable(name string, t valued) {
	s.forgetReading(name)
	s.unlink(name)
	i := s.find(name)
	if i < 0 {
		s.vars.put(variable{name: name, valued: t})
		return
	}
	since, alias := s.vars.at(i).since, s.vars.at(i).alias
	s.vars.put(variable{name: name, valued: t, since: since, alias: alias})
	if alias == 0 {
		return
	}
	var nameBuf [aliasBuffer]string
	aliases := nameBuf[:0]
	for j, v := range s.vars.all() {
		if j != i && v.alias == alias {
			s.vars.relink(j, noLinks)
			v = s.vars.edit(j)
			v.valued, v.maybe, v.bound = t, false, boundByWrite
			aliases = append(aliases, v.name)
		}
	}
	for _, name := range aliases {
		s.forgetReading(name)
		s.unlinkSource(name)
	}
}

func (s *scope) names() []string {
	names := make([]string, 0, s.vars.count(anyVariable))
	for _, v := range s.vars.all() {
		if !v.path && v.name != token.TextThis {
			names = append(names, v.name)
		}
	}
	return names
}

func (s *scope) bind(name string, by binding) {
	if i := s.find(name); i >= 0 {
		s.vars.edit(i).bound = by
	}
}

func (s *scope) holdsBinding(name string, by binding) bool {
	v, ok := s.get(name)
	return ok && v.bound == by
}

func (s *scope) possibly(name string) { s.vars.edit(s.find(name)).maybe = true }

func (s *scope) dropNative(name string) {
	if i := s.find(name); i >= 0 {
		s.vars.edit(i).native = types.Type{}
	}
}

func (s *scope) assigned(name string, at ast.NodeID) {
	if i := s.find(name); i >= 0 {
		s.vars.edit(i).since = at
	}
}

func (s *scope) hold(name string, origin ast.Expr) {
	if i := s.find(name); i >= 0 {
		s.vars.edit(i).origin = origin
	}
}

// forgetReading forgets every path that reads a name.
func (s *scope) forgetReading(name string) {
	s.forgetReached(name, func(key string) bool { return pathUnder(key, name) || indexedBy(key, name) })
}

func indexedBy(key, name string) bool {
	return indexedWhere(key, name, func(rest string) bool { return rest == token.TextNone || !lexer.IsLabelChar(rest[0]) })
}

func indexedWhere(key, name string, matches func(rest string) bool) bool {
	if strings.Contains(name, token.TextDoubleColon) {
		return indexedByStatic(key, name, matches)
	}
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

func indexedByStatic(key, property string, matches func(rest string) bool) bool {
	for rest := key; ; {
		before, after, found := strings.Cut(rest, property)
		if !found {
			return false
		}
		if before != token.TextNone && !inClassName(before[len(before)-1]) && matches(after) {
			return true
		}
		rest = after
	}
}

func inClassName(c byte) bool {
	return lexer.IsLabelChar(c) || c == token.CharBackslash || c == token.CharDollar
}

func (s *scope) setPath(key string, t valued) {
	s.writeObjectPath(key, t, s.replacePath)
}

func (s *scope) replacePath(key string, t valued) {
	s.forgetReading(key)
	s.unlink(key)
	s.put(variable{name: key, valued: t, path: true})
}

func (s *scope) narrowPath(key string, t valued) int {
	return s.put(variable{name: key, valued: t, path: true})
}

func (s *scope) narrowTested(key string, t valued) int {
	by := boundByTest
	if held, ok := s.get(key); ok && held.bound != boundByAbsence {
		by = held.bound
	}
	i := s.narrowPath(key, t)
	if by.tested() {
		s.vars.edit(i).bound = by
	}
	return i
}

func (s *scope) narrowPresent(key string, t valued) int {
	i := s.narrowTested(key, t)
	if s.vars.at(i).bound == boundByTest {
		s.vars.edit(i).bound = boundByPresence
	}
	return i
}

func (s *scope) tracks(path string) bool {
	held, ok := s.get(path)
	return ok && !held.untracked
}

func (s *scope) untrack(path string) {
	if i := s.find(path); i >= 0 {
		s.vars.edit(i).untracked = true
	}
}

func (s *scope) track(path string) {
	if i := s.find(path); i >= 0 {
		s.vars.edit(i).untracked = false
	}
}

func (s *scope) presentPath(path string) {
	if i := s.find(path); i >= 0 && s.vars.at(i).bound == boundByTest {
		s.vars.edit(i).bound = boundByPresence
	}
}

func (s *scope) indexes(path string) bool {
	return s.vars.any(pathVariable, func(v *variable) bool {
		return v.bound == boundByPresence && !v.untracked && literalItemOf(path, v.name)
	})
}

func (s *scope) rewritePath(key string, t valued) {
	s.forget(key)
	s.narrowPath(key, t)
}

func (s *scope) dropPath(key string) {
	s.replacing(key, func() { s.forgetPath(key) })
}

func (s *scope) forgetPath(key string) {
	s.forgetReading(key)
	s.unlink(key)
	if i := s.find(key); i >= 0 && s.vars.at(i).path {
		s.vars.remove(i)
	}
	s.forgetSetters(func(known string) bool { return known == key })
}

func (s *scope) put(v variable) int {
	s.forgetSetters(func(key string) bool { return key == v.name })
	return s.vars.put(v)
}

func (s *scope) forget(name string) {
	s.forgetPaths(name, everyPath)
}

func (s *scope) copyFacts(from *scope) {
	for _, f := range from.facts {
		if !f.path && s.find(f.subject) >= 0 && s.find(f.variable) >= 0 {
			s.facts = append(s.facts, f)
		}
	}
}

func everyPath(string) bool { return true }

func (s *scope) forgetPaths(key string, forgotten func(rest string) bool) {
	reaches := func(rest string) bool { return within(rest) && forgotten(rest) }
	under := func(name string) bool {
		return pathUnder(name, key) && forgotten(name[len(key):]) || indexedWhere(name, key, reaches)
	}
	s.forgetReached(key, under)
}

func (s *scope) forgetWhere(forgotten func(key string) bool) {
	s.vars.drop(pathVariable, func(v *variable) bool { return forgotten(v.name) })
	s.dropLinks(forgotten)
	s.forgetRelated(forgotten)
}

// forgetReached forgets the paths a key reaches of which forgotten tells so.
func (s *scope) forgetReached(key string, forgotten func(key string) bool) {
	s.vars.dropPaths(key, forgotten)
	s.dropLinksReading(key, forgotten)
	s.forgetRelated(forgotten)
}

func (s *scope) forgetRelated(forgotten func(key string) bool) {
	s.forgetSetters(forgotten)
	if len(s.facts) > 0 {
		s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.path && forgotten(f.variable) || forgotten(f.subject) })
	}
}

// checksResource tells whether a path holds whether a resource is open, which any
// call may change by closing it.
func checksResource(key string) bool {
	called, _, call := strings.Cut(key, token.TextLeftParen)
	return call && strings.EqualFold(lexer.TrimLeadingSeparator(called), functionIsResource)
}

func (s *scope) forgetStatics() { s.forgetWhere(readsStatic) }

func (s *scope) forgetMethodResults(object string) {
	s.forgetReached(object, func(key string) bool {
		return pathUnder(key, object) && methodResult(key[len(object):]) || isExclusionKey(key) && indexedWhere(key, object, methodResult)
	})
}

func readsStatic(key string) bool {
	return readsStaticWhere(key, func(string, string) bool { return true })
}

func readsStaticWhere(key string, matches func(owner, member string) bool) bool {
	for rest := key; ; {
		before, member, found := strings.Cut(rest, token.TextDoubleColon)
		if !found {
			return false
		}
		if _, tail := splitLabel(member); strings.HasPrefix(member, token.TextVariablePrefix) || strings.HasPrefix(tail, token.TextLeftParen) {
			owner := len(before)
			for owner > 0 && inClassName(before[owner-1]) {
				owner--
			}
			if matches(before[owner:], member) {
				return true
			}
		}
		rest = member
	}
}

func pathUnder(name, key string) bool { return strings.HasPrefix(name, key) && within(name[len(key):]) }

func literalItemOf(name, key string) bool {
	return strings.HasPrefix(key, name) && strings.HasPrefix(key[len(name):], dimOpen) && len(key) > len(name)+len(dimOpen) &&
		(strings.IndexByte(quotes, key[len(name)+len(dimOpen)]) >= 0 || token.IsDigit(key[len(name)+len(dimOpen)]))
}

func within(rest string) bool {
	return strings.HasPrefix(rest, pathSeparator) || strings.HasPrefix(rest, dimOpen)
}

func (s *scope) extracted() bool { return s.find(extractedKey) >= 0 }

func (s *scope) extract() { s.put(variable{name: extractedKey, path: true}) }

func (s *scope) buffering() (types.Type, bool) {
	v, ok := s.get(bufferKey)
	return v.typ, ok
}

func (s *scope) buffer(level types.Type) {
	s.put(variable{name: bufferKey, valued: certain(level), path: true})
}

func (s *scope) unlink(name string) {
	s.unlinkSource(name)
	if len(s.facts) == 0 {
		return
	}
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.subject == name || f.variable == name })
}

func (s *scope) unlinkSource(name string) {
	if s.vars.count(linkedVariable) > 0 {
		s.dropLinksTo(s.vars.names.find(name), func(source string) bool { return source == name })
	}
}

func (s *scope) forgetFactsOn(object string) {
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool {
		rest, ok := strings.CutPrefix(f.subject, object)
		return ok && strings.HasPrefix(rest, pathSeparator)
	})
}

func learn(facts []fact, subject string, truthy bool, then, otherwise *scope) []fact {
	if then.exited || otherwise.exited {
		return facts
	}
	for _, v := range then.vars.apart(&otherwise.vars) {
		if v.path || v.maybe {
			continue
		}
		if other, ok := otherwise.get(v.name); !ok || other.maybe {
			facts = append(facts, fact{subject: subject, variable: v.name, typ: v.typ, overflows: v.overflows, truthy: truthy})
		}
	}
	return facts
}

// side is one of two joined scopes, seen from what the two do not share.
type side struct {
	own, other  *scope
	kept        []uint8
	changedOnly bool
}

func (x side) apart() iter.Seq2[int, *variable] { return x.own.vars.apart(&x.other.vars) }

func (x side) counterpart(i int) (*variable, bool) {
	if !x.other.vars.holds(i) {
		return nil, false
	}
	return x.other.vars.at(i), true
}

func (x side) keeps(i int) bool { return x.kept[i>>chunkBits]&(1<<(i&chunkMask)) != 0 }

func (x side) keep(i int) { x.kept[i>>chunkBits] |= 1 << (i & chunkMask) }

type joining struct {
	dst, src side
	narrows  bool
}

func (a *Analyzer) pairUp(dst, src *scope) joining {
	ours, theirs := len(dst.vars.chunks), len(src.vars.chunks)
	a.keptBits = append(a.keptBits[:0], make([]uint8, ours+theirs)...)
	j := joining{dst: side{own: dst, other: src, kept: a.keptBits[:ours]}, src: side{own: src, other: dst, kept: a.keptBits[ours:]}, narrows: true}
	differing := 0
	for i, v := range j.dst.apart() {
		other, ok := j.dst.counterpart(i)
		if !ok {
			j.narrows = false
			continue
		}
		if v.maybe || other.maybe {
			j.narrows = j.narrows && v.maybe
			continue
		}
		if v.valued != other.valued {
			differing++
		}
		joined := a.joinedPair(v.valued, other.valued).typ
		if types.Equal(joined, v.typ) {
			j.dst.keep(i)
		} else {
			j.narrows = false
		}
		if types.Equal(joined, other.typ) {
			j.src.keep(i)
		}
	}
	for i, v := range j.src.apart() {
		j.narrows = j.narrows && (dst.vars.holds(i) || !v.joinsAlone())
	}
	many := differing > relatedVariables
	j.dst.changedOnly, j.src.changedOnly = many, many
	return j
}

func (v *variable) passed() bool { return v.taken != 0 }

func (v *variable) holdsWrittenItems() bool {
	return v.path && v.typ.Kind() == types.KindArray && v.typ.Value().Joined() && v.native.Kind() == types.KindArray && !strings.Contains(v.name, dimOpen)
}

func (v *variable) joinsAlone() bool {
	return (!v.path || survivesJoin(v.name)) && !superglobals[v.name]
}

func (a *Analyzer) relateJoined(j joining) {
	dst := j.dst.own
	joined := len(dst.facts)
	a.swapDoubles(dst)
	facts := a.listed.over(dst.facts)
	a.correlate(facts, j.dst)
	a.correlate(facts, j.src)
	dst.facts = a.withoutLinked(dst, facts.facts, joined)
}

func (a *Analyzer) correlate(facts *factList, x side) {
	if facts.full() {
		return
	}
	mark := len(a.guards)
	defer func() { a.guards = a.guards[:mark] }()
	a.tellers = a.tellers[:0]
	for i, subject := range x.apart() {
		theirs, ok := x.counterpart(i)
		if !ok || subject.maybe || theirs.maybe {
			continue
		}
		if mine, other := types.Truthiness(subject.typ), types.Truthiness(theirs.typ); mine != types.MaybeTruthy && other != types.MaybeTruthy && mine != other {
			a.tellers = append(a.tellers, teller{subject: subject.name, truthy: mine == types.AlwaysTruthy, scalar: fixedScalar(subject.typ)})
		}
		if subject.typ.IsNil() || isUnknown(theirs.typ) && theirs.typ.Subtracted().IsNil() || types.Equal(subject.typ, theirs.typ) {
			continue
		}
		only := a.onlyIn(subject.typ, theirs.typ)
		switch {
		case only.IsNil():
			a.guardExclusion(subject.name, subject.typ, theirs.typ)
		case only.Kind() != types.KindNever:
			a.guards = append(a.guards, guard{subject.name, only, !subject.path && (fixedScalar(theirs.typ) || types.IsEmptyShape(theirs.typ))})
		}
	}
	a.guardExclusions(x.own, x.other)
	a.guardedFacts(facts, a.guards[mark:], x)
	if len(a.tellers) == 0 {
		return
	}
	for i, v := range x.apart() {
		if v.maybe || v.path && v.typ.IsNil() {
			continue
		}
		if theirs, ok := x.counterpart(i); ok && !theirs.maybe {
			continue
		}
		for _, t := range a.tellers {
			if facts.full() {
				return
			}
			if t.subject != v.name && (!v.path || t.scalar) {
				a.addFact(facts, fact{subject: t.subject, variable: v.name, typ: v.typ, overflows: v.overflows, truthy: t.truthy, path: v.path})
			}
		}
	}
}

func (a *Analyzer) guardedFacts(facts *factList, guards []guard, x side) {
	if len(guards) == 0 {
		return
	}
	for i, v := range x.apart() {
		if v.maybe || x.changedOnly && x.keeps(i) || v.path && v.typ.IsNil() {
			continue
		}
		theirs, shared := x.counterpart(i)
		if shared && (v.path || !theirs.maybe) && types.Equal(theirs.typ, v.typ) {
			continue
		}
		for _, g := range guards {
			if facts.full() {
				return
			}
			if g.subject != v.name && (!v.path || g.tellsPaths || isExclusionKey(v.name) || !shared && pathUnder(v.name, g.subject)) {
				a.addFact(facts, fact{subject: g.subject, variable: v.name, typ: v.typ, overflows: v.overflows, guard: g.typ, narrows: v.path || shared && !theirs.maybe, path: v.path})
			}
		}
	}
}

func (a *Analyzer) addFact(facts *factList, f fact) {
	oldest, held := 0, 0
	for i := facts.after(f, noFact); i != noFact; i = facts.after(f, i) {
		known := &facts.facts[i]
		if held++; held == 1 {
			oldest = i
		}
		switch {
		case !types.Equal(known.typ, f.typ):
			continue
		case f.guard.IsNil(), a.check.Contains(known.guard, f.guard):
			known.overflows |= f.overflows
			return
		case a.check.Contains(f.guard, known.guard):
			known.guard, known.overflows = f.guard, known.overflows|f.overflows
			return
		}
	}
	if held >= factsPerPairLimit {
		facts.remove(oldest)
	}
	if facts.full() {
		return
	}
	facts.append(f)
}

func (a *Analyzer) addFacts(s *scope, learned []fact) {
	if len(learned) == 0 {
		return
	}
	facts := a.listed.over(s.facts)
	for _, f := range learned {
		a.addFact(facts, f)
	}
	s.facts = facts.facts
}

func (a *Analyzer) joinFacts(own, other *scope) []fact {
	facts, held := own.facts, len(own.facts)
	next, ours := 0, a.listed.over(facts)
	for _, f := range other.facts {
		if i := ours.matching(f, next); i != noFact {
			next = i + 1
		} else if a.outlivesJoin(f, other, own) {
			facts = append(facts, f)
		}
	}
	joined := facts[:0]
	next, theirs := 0, a.listed.over(other.facts)
	for _, f := range facts[:held] {
		i := theirs.matching(f, next)
		if i != noFact {
			next = i + 1
		}
		switch {
		case i == noFact && !a.outlivesJoin(f, own, other):
			continue
		case i != noFact && other.facts[i].typ != f.typ:
			f.typ = a.arena.WithoutPrefix(f.typ)
		}
		if i != noFact {
			f.overflows |= other.facts[i].overflows
		}
		joined = append(joined, f)
	}
	if held == len(facts) {
		return joined
	}
	all := a.listed.over(joined)
	for _, f := range facts[held:] {
		a.addFact(all, f)
	}
	return all.facts
}

func (a *Analyzer) outlivesJoin(f fact, held, other *scope) bool {
	if isExclusionKey(f.subject) && a.onlyExcluded(other, f.subject, f.guard) {
		return true
	}
	if a.givenBy(f, other) {
		return !a.givenBy(f, held)
	}
	subject, ok := other.get(f.subject)
	return ok && !subject.maybe && !subject.typ.IsNil() && (a.rulesOut(subject.typ, f) || a.ruledOut(other, f.subject, f.guard))
}

func (a *Analyzer) givenBy(f fact, s *scope) bool {
	held, ok := s.get(f.variable)
	if !ok || held.maybe || held.typ.IsNil() || f.typ.IsNil() {
		return false
	}
	return types.Equal(held.typ, f.typ) || a.check.Contains(f.typ, held.typ) && types.Equal(a.arena.Union(f.typ, held.typ), f.typ)
}

func (a *Analyzer) rulesOut(held types.Type, f fact) bool {
	if f.guard.IsNil() {
		return types.Truthiness(held) == ordered(!f.truthy, f.truthy)
	}
	return a.check.Disjoint(held, f.guard)
}

func (f fact) matches(o fact) bool {
	return f == o || f.about(o) && types.Equal(f.typ, o.typ) && types.Equal(f.guard, o.guard)
}

func (f fact) about(o fact) bool {
	return f.truthy == o.truthy && f.narrows == o.narrows && f.path == o.path && f.subject == o.subject && f.variable == o.variable && f.guard.IsNil() == o.guard.IsNil()
}

func (a *Analyzer) when(s *scope, subject string, truthy bool) {
	a.enforceAbout(s, subject, func(f *fact) bool { return f.guard.IsNil() && f.truthy == truthy })
}

func (a *Analyzer) guarded(s *scope, at int, t types.Type) {
	if s.linked {
		a.followLinks(s, at)
		return
	}
	a.enforceAbout(s, s.vars.at(at).name, func(f *fact) bool { return !f.guard.IsNil() && a.check.Contains(f.guard, t) })
}

func (a *Analyzer) enforce(s *scope, i int, f fact) {
	switch {
	case i < 0 && f.path:
		s.narrowPath(f.variable, documented(f.typ).overflowing(f.overflows))
	case i < 0:
	case s.vars.at(i).maybe:
		a.learnedFrom(s, i, s.vars.at(i).learned(f.typ).overflowing(f.overflows))
	case f.narrows && !s.vars.at(i).typ.IsNil():
		a.learnedFrom(s, i, a.intersected(s.vars.at(i).valued, documented(f.typ).overflowing(f.overflows)))
	}
}

func (s *scope) unset(name string) {
	s.replacing(name, func() {
		s.replaceSlots(name)
		s.letGo(name)
		s.forgetVariable(name)
	})
}

func (s *scope) forgetVariable(name string) {
	s.forgetReading(name)
	s.unlink(name)
	if i := s.find(name); i >= 0 {
		s.vars.remove(i)
	}
}

// enter gives the scope a body starts with, whose names are numbered apart from
// those of the body around it, until leaveBody.
func (a *Analyzer) enterBody() *scope {
	a.outerNames = append(a.outerNames, a.names)
	if n := len(a.spareNames); n > 0 {
		a.names, a.spareNames = a.spareNames[n-1], a.spareNames[:n-1]
	} else {
		a.names = newNameTable()
	}
	return a.fresh()
}

func (a *Analyzer) leaveBody(s *scope) {
	a.release(s)
	a.names.reset()
	a.spareNames = append(a.spareNames, a.names)
	outer := len(a.outerNames) - 1
	a.names, a.outerNames = a.outerNames[outer], a.outerNames[:outer]
}

func (a *Analyzer) fresh() *scope {
	n := len(a.spare)
	if n == 0 {
		return &scope{vars: variables{names: a.names, pool: &a.chunks}, links: &a.links, aliases: &a.aliases, arena: a.arena}
	}
	s := a.spare[n-1]
	a.spare = a.spare[:n-1]
	s.vars.names = a.names
	s.facts, s.setters, s.effects = s.facts[:0], s.setters[:0], s.effects[:0]
	s.references = s.references[:0]
	s.exited, s.exclusion, s.linked = false, exclusion{}, false
	return s
}

func (a *Analyzer) clone(s *scope) *scope {
	c := a.fresh()
	c.vars.become(&s.vars)
	c.facts, c.setters = append(c.facts, s.facts...), append(c.setters, s.setters...)
	c.effects, c.references = append(c.effects, s.effects...), append(c.references, s.references...)
	c.exited, c.exclusion, c.linked = s.exited, s.exclusion, s.linked
	return c
}

func (a *Analyzer) release(s *scope) {
	s.vars.empty()
	a.spare = append(a.spare, s)
}

func (a *Analyzer) replace(s, with *scope) {
	s.vars, with.vars = with.vars, s.vars
	s.facts, with.facts = with.facts, s.facts
	s.setters, with.setters = with.setters, s.setters
	s.effects, with.effects = with.effects, s.effects
	s.references, with.references = with.references, s.references
	s.exited, s.exclusion, s.linked = with.exited, with.exclusion, with.linked
	a.release(with)
}

func (a *Analyzer) absorbWith(origin mixedOrigin, dst, src *scope) {
	outer := a.mixedOrigin
	a.mixedOrigin = origin
	a.absorb(dst, src)
	a.mixedOrigin = outer
}

func (a *Analyzer) absorb(dst, src *scope) {
	defer a.arena.Relate().Done()
	defer a.check.Relate().Done()
	for _, taken := range src.effects {
		if !slices.ContainsFunc(dst.effects, func(held evaluation) bool { return held.id == taken.id }) {
			dst.effects = append(dst.effects, taken)
		}
	}
	if src.exited {
		return
	}
	if !dst.exited {
		a.joinDocumented(dst, src)
	}
	switch {
	case !dst.exited && src.dead > dst.dead:
		dst.joinNatives(src, a.join)
		return
	case dst.exited, dst.dead > src.dead:
		if !dst.exited {
			src.joinNatives(dst, a.join)
		}
		dst.exclusion, dst.linked = src.exclusion, src.linked
		dst.vars.become(&src.vars)
		dst.facts, dst.setters, dst.exited = append(dst.facts[:0], src.facts...), append(dst.setters[:0], src.setters...), false
		dst.references = append(dst.references[:0], src.references...)
		return
	}
	dst.vars.unsettle(&src.vars)
	a.shareExclusions(dst, src)
	a.joinReferences(dst, src)
	dst.setters = a.joinSetters(dst, src)
	if a.followsValues() {
		dst.closeLinks(src)
		src.closeLinks(dst)
	}
	j := a.pairUp(dst, src)
	a.joinLinks(j)
	dst.facts = a.joinFacts(dst, src)
	if !j.narrows {
		a.relateJoined(j)
	}
	doubles := a.doubles
	for i, v := range j.dst.apart() {
		joined := *v
		other, ok := j.dst.counterpart(i)
		switch {
		case ok:
			if len(doubles) > 0 && doubles[0].at == i {
				joined.valued, doubles = doubles[0].joined, doubles[1:]
			} else {
				joined.valued = a.joinedPair(v.valued, other.valued)
			}
			a.joinHeld(&joined, v, other)
		case v.holdsWrittenItems():
			joined.typ = a.arena.Array(v.typ.Key(), v.typ.Value(), types.MaybeEmpty)
		case !v.joinsAlone():
			dst.vars.remove(i)
			continue
		default:
			joined.maybe, joined.partly = true, v.partly || isLinkKey(v.name)
		}
		if joined != *v {
			dst.vars.write(i, joined)
		}
	}
	for i, v := range j.src.apart() {
		if dst.vars.holds(i) {
			continue
		}
		joined := *v
		joined.links = noLinks
		switch {
		case v.holdsWrittenItems():
			joined.typ = a.arena.Array(v.typ.Key(), v.typ.Value(), types.MaybeEmpty)
		case v.joinsAlone():
			joined.maybe, joined.partly = true, v.partly || isLinkKey(v.name)
		default:
			continue
		}
		dst.vars.put(joined)
	}
	a.settleReferences(dst)
}

// joinHeld joins what two scopes know of a variable apart from its type.
func (a *Analyzer) joinHeld(joined, own, other *variable) {
	if a.keptApart(own, other) {
		joined.typ = a.arena.Unjoined(joined.typ)
	}
	joined.partly = own.partly || other.partly || partlyKey(own, other)
	joined.untracked = own.untracked || other.untracked
	joined.maybe, joined.by = own.maybe || other.maybe, own.by.joined(other.by)
	joined.mixed = a.flow.mixed.joined(own.mixed, other.mixed)
	if !other.passed() {
		joined.taken = 0
	}
	if own.bound != other.bound {
		joined.bound = boundByWrite
	}
	if own.alias != other.alias {
		joined.alias = 0
	}
	joined.since = max(own.since, other.since)
	if own.origin != other.origin {
		joined.origin = ast.Expr{}
	}
}

// settled tells whether joining the variable with itself changes nothing.
func (v *variable) settled() bool {
	return v.by != narrowedDirectly && (v.path || !v.maybe || v.links == noLinks)
}

func (a *Analyzer) keptApart(v, other *variable) bool {
	return a.infersFromValidParts() && !v.path && v.since == other.since && !v.typ.Joined() && !other.typ.Joined()
}

func (s *scope) joinNatives(excluded *scope, join func(x, y types.Type) types.Type) {
	if excluded.nativeDead > s.nativeDead {
		return
	}
	for i, v := range s.vars.apart(&excluded.vars) {
		if other, ok := excluded.get(v.name); ok && other.native != v.native {
			s.vars.edit(i).valued = normalized(v.typ, join(v.native, other.native)).overflowing(v.overflows | other.overflows)
		}
	}
}

func (a *Analyzer) join(x, y types.Type) types.Type {
	if t, ok := indistinct(x, y); ok {
		return t
	}
	return a.arena.Widen(x, y)
}

func (a *Analyzer) either(x, y types.Type) types.Type {
	if t, ok := indistinct(x, y); ok {
		return t
	}
	return a.arena.Union(x, y)
}

func indistinct(x, y types.Type) (types.Type, bool) {
	switch {
	case x == y:
		return x, true
	case x.IsNil() || y.IsNil():
		return types.Type{}, true
	}
	return types.Type{}, false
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
		for _, v := range s.vars.of(pathVariable) {
			if w.leaves(v.name) {
				a.siblings = append(a.siblings, *v)
			}
		}
	}
	write()
	a.restoreSiblings(s, a.siblings[mark:])
}

func (a *Analyzer) restoreSiblings(s *scope, siblings []variable) {
	s.forgetSetters(func(key string) bool {
		return slices.ContainsFunc(siblings, func(v variable) bool { return v.name == key })
	})
	s.vars.putAll(siblings)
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
	for atom := range w.key.Atoms() {
		if written, ok := literalText(atom); !ok || written == offset {
			return false
		}
	}
	return !w.key.IsNil()
}

func plainOffset(operand string) (string, bool) {
	if operand != token.TextNone && (token.IsDigit(operand[0]) || strings.IndexByte(printfSigns, operand[0]) >= 0) {
		if n, err := strconv.ParseInt(operand, decimalBase, 64); err == nil {
			return operand, strconv.FormatInt(n, decimalBase) == operand
		}
	}
	if len(operand) < len(quotes) || operand[0] != operand[len(operand)-1] || !strings.ContainsRune(quotes, rune(operand[0])) {
		return token.TextNone, false
	}
	text := operand[1 : len(operand)-1]
	return text, !strings.ContainsAny(text, interpolating)
}
