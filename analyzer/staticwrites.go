package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// staticWrite is a static property that code writes, of the class that declares it.
type staticWrite struct {
	declaring codex.Class
	property  string
}

// spread is a part of a list that many share.
type spread struct{ from, to int32 }

func (r spread) empty() bool { return r.from == r.to }

// staticBody is what a body does to static properties, itself and by what it calls. It is read
// once it is asked for.
type staticBody struct {
	class          codex.Class
	member         codex.Member
	look           codex.Lookup
	kind           CallKind
	writes, calls  spread
	reached        spread
	seen           int32
	read, followed bool
}

// staticUses are the bodies that have been asked for the static properties they write, with
// what they write and call in lists that all of them share.
type staticUses struct {
	places  map[calleeKey]int32
	bodies  []staticBody
	writes  []staticWrite
	calls   []int32
	pending []int32
	round   int32
}

func (u *staticUses) reset() {
	clear(u.places)
	clear(u.bodies)
	clear(u.writes)
	u.bodies, u.writes, u.calls, u.round = u.bodies[:0], u.writes[:0], u.calls[:0], 0
}

// staticPlace gives the place of a body, and none for one that is known to write nothing.
func (a *Analyzer) staticPlace(d declared) (int32, bool) {
	if a.cb.Builtin(d.member.File()) || d.member.Body(a).OnlyReadsAlone() {
		return 0, false
	}
	a.readsTwin(d.member.File())
	u := &a.staticUses
	key := calleeKey{class: className(d.class), member: d.member}
	at, known := u.places[key]
	if !known {
		at = int32(len(u.bodies))
		u.places[key] = at
		u.bodies = append(u.bodies, staticBody{class: d.class, member: d.member, look: d.look, kind: d.kind})
	}
	return at, true
}

// staticBodyRead reads what a body writes and calls.
func (a *Analyzer) staticBodyRead(at int32) {
	u := &a.staticUses
	if u.bodies[at].read {
		return
	}
	writes, calls := int32(len(u.writes)), int32(len(u.calls))
	b := u.bodies[at]
	if site, ok := a.siteOf(declared{class: b.class, member: b.member, look: b.look, kind: b.kind}); ok {
		write := func(target ast.Expr) { a.staticTarget(site, target) }
		codex.WalkOwnCode(site.body, func(n ast.Node) bool {
			codex.WriteTargets(n, write)
			var few [fewTargets]declared
			if targets, resolved := a.siteTargets(site, n, few[:0]); resolved {
				for _, target := range targets {
					a.staticCallee(target)
				}
			}
			if made, ok := ast.As[ast.New](n); ok {
				if k, known := a.siteCreated(site, made); known {
					if look, ok := k.Method(token.TextDestructor); ok {
						a.staticCallee(declaredOf(k, look))
					}
				}
			}
			return true
		})
	}
	b.read, b.writes, b.calls = true, spread{writes, int32(len(u.writes))}, spread{calls, int32(len(u.calls))}
	u.bodies[at] = b
}

func (a *Analyzer) staticCallee(d declared) {
	if at, writes := a.staticPlace(d); writes {
		a.staticUses.calls = append(a.staticUses.calls, at)
	}
}

func (a *Analyzer) staticTarget(site bodySite, target ast.Expr) {
	p, ok := ast.As[ast.StaticPropertyFetch](offsetBase(target))
	if !ok {
		return
	}
	name, named := ast.As[ast.Variable](p.Name())
	k, known := a.siteClass(site, p.Class())
	if !named || !known {
		return
	}
	property := ast.VariableName(site.src.Text, name)
	if declaring, ok := a.staticDeclaring(k, property); ok {
		a.staticUses.writes = append(a.staticUses.writes, staticWrite{declaring: declaring, property: property})
	}
}

// staticDeclaring gives the class that has the static property which a class names.
func (a *Analyzer) staticDeclaring(k codex.Class, property string) (codex.Class, bool) {
	look, ok := k.Property(property)
	if !ok || look.Member().Flags()&symbols.Static == 0 {
		return codex.Class{}, false
	}
	if declaring, ok := a.cb.Class(look.Declaring().Name()); ok {
		return declaring, true
	}
	return k, true
}

// staticsWritten gives the static properties that a method or a function is found to write,
// itself or by what it calls.
func (a *Analyzer) staticsWritten(d declared) spread {
	root, writes := a.staticPlace(d)
	if !writes {
		return spread{}
	}
	u := &a.staticUses
	if u.bodies[root].followed && !a.twin.analysed() {
		return u.bodies[root].reached
	}
	u.round++
	u.bodies[root].seen = u.round
	u.pending = append(u.pending[:0], root)
	for at := 0; at < len(u.pending); at++ {
		a.staticBodyRead(u.pending[at])
		calls := u.bodies[u.pending[at]].calls
		for _, called := range u.calls[calls.from:calls.to] {
			a.readsTwin(u.bodies[called].member.File())
			if u.bodies[called].seen != u.round {
				u.bodies[called].seen = u.round
				u.pending = append(u.pending, called)
			}
		}
	}
	from := int32(len(u.writes))
	for _, at := range u.pending {
		own := u.bodies[at].writes
		for i := own.from; i < own.to; i++ {
			if w := u.writes[i]; !slices.Contains(u.writes[from:], w) {
				u.writes = append(u.writes, w)
			}
		}
	}
	b := &u.bodies[root]
	b.followed, b.reached = true, spread{from, int32(len(u.writes))}
	return b.reached
}

// holdsStatics tells whether anything is known of a static property, or follows from what
// else is known.
func (s *scope) holdsStatics() bool {
	if slices.ContainsFunc(s.facts, func(f fact) bool { return f.path && readsStatic(f.variable) }) {
		return true
	}
	if s.vars.count(pathVariable) == 0 {
		return false
	}
	holds := false
	s.vars.ofClasses(func(_ int, v *variable) { holds = holds || !v.doubted && readsStatic(v.name) })
	return holds
}

// staticsForgotten forgets what is known of the static properties that other code wrote. What a
// method gave that is named like one is only doubted: most that write what they give fill it in
// once.
func (a *Analyzer) staticsForgotten(writes spread, s *scope) {
	if writes.empty() {
		return
	}
	written := func(owner, member string) bool {
		for _, w := range a.staticUses.writes[writes.from:writes.to] {
			if memberName(member) == w.property && a.mayNameStatic(owner, w) {
				return true
			}
		}
		return false
	}
	s.vars.ofClasses(func(at int, v *variable) {
		if !v.doubted && readsStaticWhere(v.name, func(owner, member string) bool { return !namesProperty(member) && written(owner, member) }) {
			s.vars.doubt(at)
			a.flow.doubts = true
		}
	})
	s.forgetStaticPaths(func(owner, member string) bool { return namesProperty(member) && written(owner, member) })
}

// namesProperty tells whether what follows the class in a static access is a property.
func namesProperty(member string) bool { return strings.HasPrefix(member, token.TextVariablePrefix) }

func memberName(member string) string {
	return strings.TrimPrefix(propertyLabel(member), token.TextVariablePrefix)
}

// mayNameStatic tells whether a class, as it is written here, has the property that is written.
func (a *Analyzer) mayNameStatic(owner string, w staticWrite) bool {
	k, known := a.classNamedHere(owner)
	if !known {
		return true
	}
	declaring, ok := a.staticDeclaring(k, w.property)
	return ok && strings.EqualFold(declaring.Name(), w.declaring.Name())
}

// sameStatic tells whether a member that is read from one class, as it is written here, is a
// static property that another class has too.
func (a *Analyzer) sameStatic(owner, member string, k codex.Class) bool {
	property := memberName(member)
	declaring, ok := a.staticDeclaring(k, property)
	return ok && a.mayNameStatic(owner, staticWrite{declaring: declaring, property: property})
}

// classNamedHere gives the class that a name stands for where the file writes it, unless it stands
// for more than one.
func (a *Analyzer) classNamedHere(name string) (codex.Class, bool) {
	switch {
	case strings.EqualFold(name, token.TextSelf), strings.EqualFold(name, token.TextStatic):
		return a.classNamed(a.src.In.Self)
	case strings.EqualFold(name, token.TextParent):
		return a.classNamed(a.src.In.Parent)
	}
	stands, known := a.classesWritten[name]
	if !known {
		for id, resolved := range a.src.Names.All() {
			if resolved.Symbol != names.Class || strings.EqualFold(resolved.Name, stands) || a.tree.Node(id).Span().Text(a.src.Text) != name {
				continue
			}
			if stands != token.TextNone {
				stands = token.TextNone
				break
			}
			stands = resolved.Name
		}
		a.classesWritten[name] = stands
	}
	if stands == token.TextNone {
		return codex.Class{}, false
	}
	return a.classNamed(stands)
}
