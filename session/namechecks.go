package session

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// knownNames are the names of a kind that there are, and those that there may be.
type knownNames struct {
	texts map[string]struct{}
	open  []naming.Pattern
}

func (k knownNames) has(name string) bool {
	_, ok := k.texts[name]
	return ok
}

func (k knownNames) mayHave(name string) bool {
	return k.has(name) || slices.ContainsFunc(k.open, func(p naming.Pattern) bool { return p.Has(name) })
}

// knownOf reads the names of a kind. The session is locked.
func (s *Session) knownOf(kind naming.Kind, packaged bool) (knownNames, error) {
	all, err := s.gathered(kind, packaged)
	if err != nil {
		return knownNames{}, err
	}
	known := knownNames{texts: map[string]struct{}{}}
	for _, of := range all {
		for _, name := range all.named(of) {
			known.texts[name.Text] = struct{}{}
		}
		if len(of.extent.Open) == 0 {
			continue
		}
		for _, prefix := range all.prefixes(of.path) {
			for _, open := range of.extent.Open {
				known.open = append(known.open, naming.Pattern{Begins: prefix + open.Begins, Ends: open.Ends})
			}
		}
	}
	return known, nil
}

// lacks tells that nothing gives a name that a file takes. What cannot be read may give any.
func (s *Session) lacks(check *naming.Check, name, by string) bool {
	n := s.names
	n.mu.Lock()
	defer n.mu.Unlock()
	key := hostfs.Key(by)
	n.noteChecked(key, checkedName{check.Kind, name})
	known, read := n.known[check.Kind]
	if !read {
		var err error
		if known, err = s.knownOf(check.Kind, false); err != nil {
			return false
		}
		n.known[check.Kind] = known
	}
	if known.mayHave(name) {
		return false
	}
	// A file that is not of the session may have changed, and packages were not asked yet.
	known, err := s.knownOf(check.Kind, true)
	if err != nil {
		return false
	}
	n.known[check.Kind] = known
	return !known.mayHave(name) && (check.Sayable == nil || check.Sayable(name, func(other string) bool {
		n.noteChecked(key, checkedName{check.Kind, other})
		return known.has(other)
	}))
}

// checkedName is a name of a kind of which a file rests on whether something gives it.
type checkedName struct {
	kind naming.Kind
	text string
}

func (n *frameworkNames) noteChecked(key string, name checkedName) {
	of := n.checked[key]
	if of == nil {
		of = map[checkedName]struct{}{}
		n.checked[key] = of
	}
	if _, known := of[name]; !known {
		name.text = strings.Clone(name.text)
		of[name] = struct{}{}
	}
}

// nameCheck reports what a parameter takes and nothing gives.
type nameCheck struct {
	s     *Session
	in    *codex.Codebase
	check *naming.Check
	taker naming.Taker
}

func (k nameCheck) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: k.taker.Class, Name: k.taker.Function}}
}

// names gives the names of the kind that an argument has, if all that it may be is known.
func (k nameCheck) names(arg types.Type, use func(name string)) {
	switch arg.Kind() {
	case types.KindShape:
		if k.taker.Spread != naming.SpreadNone {
			for item := range arg.Elems() {
				k.names(item.Value(), use)
			}
		}
	default:
		if text, ok := textHeld(k.in, arg); ok {
			for _, part := range k.taker.Named(text) {
				if part.Kind == k.check.Kind {
					use(part.Above + part.At.Text(text))
				}
			}
		}
	}
}

func (k nameCheck) guard(name string) analyzer.Guard {
	return analyzer.Guard{Topic: k.check.Kind.String(), Subject: name}
}

func (k nameCheck) isClass(name string) bool {
	if !k.check.Classes {
		return false
	}
	_, is := k.in.Class(name)
	return is
}

func (k nameCheck) CheckCall(c analyzer.Call) {
	for i, arg := range c.Args {
		if !k.taker.Takes(i) || c.Names[i] != token.TextNone || k.check.Optional != nil && k.check.Optional(c, i) {
			continue
		}
		k.names(arg, func(name string) {
			if !c.Guarded(k.guard(name)) && !k.isClass(name) && k.s.lacks(k.check, name, c.File().Scan.Path()) && (!k.check.Nullable || !beforeCoalesce(c)) {
				c.Report(k.check.Code, i, name)
			}
		})
	}
}

// beforeCoalesce tells whether ?? or ?: stands behind a call.
func beforeCoalesce(c analyzer.Call) (found bool) {
	ast.Walk(c.File().Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindBinary:
			b := ast.Narrow[ast.Binary](n)
			found = found || b.Op() == token.Coalesce && b.Left().Span() == c.Span()
		case ast.KindTernary:
			t := ast.Narrow[ast.Ternary](n)
			found = found || t.Then().IsNil() && t.Cond().Span() == c.Span()
		}
		return !found
	})
	return found
}

// askedName tells what holds where a function has said that there is a name.
type askedName struct{ nameCheck }

func (k askedName) Guards(c analyzer.Call, when codex.AssertKind) (all []analyzer.Guard) {
	if when != codex.AssertsIfTrue || len(c.Args) <= k.taker.Parameter {
		return nil
	}
	k.names(c.Args[k.taker.Parameter], func(name string) { all = append(all, k.guard(name)) })
	return all
}

// checkNames gives the extensions that report the names that nothing gives.
func (s *Session) checkNames(*codex.Codebase) analyzer.Extender {
	return func(cb *codex.Codebase) (out analyzer.Extensions) {
		for i := range s.names.Checks {
			check := &s.names.Checks[i]
			for _, takers := range s.names.takers {
				for _, t := range takers {
					one := nameCheck{s, cb, check, t}
					switch {
					case !one.concerns():
					case slices.Contains(check.Asking, t.Function):
						out.Guards = append(out.Guards, askedName{one})
					case !slices.Contains(check.Allowing, t.Function):
						out.Checks = append(out.Checks, one)
					}
				}
			}
		}
		return out
	}
}

// concerns tells whether the parameter may take names of the kind that is checked.
func (k nameCheck) concerns() bool { return k.taker.Kind == k.check.Kind || k.taker.Segments != nil }

// saidBefore takes out what the files say of names that a change of others may change, any of which may declare
// something else then.
func (n *frameworkNames) saidBefore(changed map[string]struct{}, declares bool) map[string][]sourceNames {
	n.mu.Lock()
	defer n.mu.Unlock()
	said := make(map[string][]sourceNames, len(changed))
	for key := range changed {
		said[key] = n.code[key].sources
	}
	for other, of := range n.code {
		if of.restsOn(changed, declares) {
			said[other] = of.sources
		}
	}
	for other := range said {
		delete(n.code, other)
	}
	return said
}

// checkedAnew gives the files that checked names of which others are said now.
func (s *Session) checkedAnew(before map[string][]sourceNames) (paths []string) {
	n := s.names
	n.mu.Lock()
	defer n.mu.Unlock()
	if len(n.checked) == 0 {
		return nil
	}
	all, some := map[naming.Kind]struct{}{}, map[checkedName]struct{}{}
	for key, was := range before {
		var is []sourceNames
		if id, held := s.at[key]; held {
			is = n.ofCode(&s.files[id])
		}
		for of := range differing(statedIn(was), statedIn(is)) {
			if of.name == token.TextNone {
				all[of.kind] = struct{}{}
			} else {
				some[checkedName{of.kind, of.name}] = struct{}{}
			}
		}
	}
	if len(all)+len(some) == 0 {
		return nil
	}
	for path, names := range n.checked {
		for name := range names {
			if _, anew := all[name.kind]; anew || name.endsWithOne(some) {
				paths = append(paths, path)
				delete(n.checked, path)
				break
			}
		}
	}
	return paths
}

// endsWithOne tells whether the name may be one of others, which a file that includes theirs may give a prefix.
func (c checkedName) endsWithOne(of map[checkedName]struct{}) bool {
	for at := range c.text {
		if _, is := of[checkedName{c.kind, c.text[at:]}]; is {
			return true
		}
	}
	return false
}

// stated is a name of a kind, or what else a file says of one.
type stated struct {
	kind    naming.Kind
	name    string
	open    naming.Pattern
	include naming.Inclusion
}

func statedIn(sources []sourceNames) map[stated]struct{} {
	all := map[stated]struct{}{}
	for _, of := range sources {
		for _, name := range of.names {
			all[stated{kind: of.kind, name: name.Text}] = struct{}{}
		}
		for _, open := range of.extent.Open {
			all[stated{kind: of.kind, open: open}] = struct{}{}
		}
		for _, include := range of.extent.Includes {
			all[stated{kind: of.kind, include: include}] = struct{}{}
		}
	}
	return all
}

// differing gives what only one of two sets has.
func differing[K comparable](x, y map[K]struct{}) iter.Seq[K] {
	return func(yield func(K) bool) {
		for _, sets := range [...][2]map[K]struct{}{{x, y}, {y, x}} {
			for of := range sets[0] {
				if _, both := sets[1][of]; !both && !yield(of) {
					return
				}
			}
		}
	}
}
