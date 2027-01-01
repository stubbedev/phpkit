package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
)

// methodNaming is what the body of a method names, which is all that one who reads it learns of the body. Each part is for an ask
// of its own, and is found once somebody has it.
type methodNaming struct {
	// calls are those that name a class.
	calls []classCall
	// reads are the properties of its object that the body names, and unnamed tells that it computes the name of another one.
	reads   []string
	unnamed bool
	// unchained are the methods with the result of which the body does something else than to call another on it, return it or
	// drop it, and onOthers the properties that it writes on what it does not name $this.
	unchained, onOthers []string
	found               [AskResultUse - AskClassCalls + 1]bool
}

// classCall is a call that names a class, and the method if that is not computed.
type classCall struct {
	class  classMention
	method string
}

// classMention is what stands before a double colon: $this, a class or what is not known.
type classMention struct {
	name        string
	this, known bool
}

func classMentioned(e ast.Expr, src codex.Source) classMention {
	if codex.IsThis(e, src.Text) {
		return classMention{this: true}
	}
	ref, known := codex.ClassOf(e, src)
	return classMention{name: ref.Name, known: known}
}

// namedBodies holds the naming of the bodies that were read, with the texts of their files.
type namedBodies struct {
	places map[codex.Member]int
	all    []methodNaming
	calls  []classCall
	names  []string
}

func (b *namedBodies) reset() {
	clear(b.places)
	clear(b.all)
	clear(b.calls)
	clear(b.names)
	b.all, b.calls, b.names = b.all[:0], b.calls[:0], b.names[:0]
}

// namedIn gives what the body of a method of a class names by one ask, and the classes it is read with.
func (a *Analyzer) namedIn(k codex.Class, look codex.Lookup, ask Ask) (methodNaming, siteOwner, bool) {
	declaring, ok := a.cb.Class(look.Declaring().Name())
	if !ok {
		return methodNaming{}, siteOwner{}, false
	}
	site, tree, ok := a.siteIn(k, declaring, ask)
	if !ok {
		return methodNaming{}, siteOwner{}, false
	}
	b, member := &a.namedBodies, look.Member()
	at, known := b.places[member]
	if !known {
		at = len(b.all)
		b.places[member], b.all = at, append(b.all, methodNaming{})
	}
	m := &b.all[at]
	if found := &m.found[ask-AskClassCalls]; !*found {
		*found = true
		site.ofMethod(tree, member)
		b.read(m, site, ask)
	}
	return *m, site.ownedBy, true
}

func (b *namedBodies) read(m *methodNaming, site bodySite, ask Ask) {
	calls, names := len(b.calls), len(b.names)
	switch ask {
	case AskClassCalls:
		b.readCalls(site)
		m.calls = b.calls[calls:len(b.calls):len(b.calls)]
	case AskPropertyReads:
		m.unnamed = b.readProperties(site)
		m.reads = b.names[names:len(b.names):len(b.names)]
	case AskResultUse:
		b.readUnchained(site)
		unchained := len(b.names)
		m.unchained = b.names[names:unchained:unchained]
		b.readWrittenOnOthers(site)
		m.onOthers = b.names[unchained:len(b.names):len(b.names)]
	}
}

func (b *namedBodies) readCalls(site bodySite) {
	ast.WalkOwnCode(site.body, func(n ast.Node) bool {
		if call, ok := ast.As[ast.StaticCall](n); ok {
			method, _ := codex.MemberName(call.Name(), site.src.Text)
			b.calls = append(b.calls, classCall{class: classMentioned(call.Class(), site.src), method: method})
		}
		return true
	})
}

func (b *namedBodies) readProperties(site bodySite) (unnamed bool) {
	from := len(b.names)
	ast.WalkOwnCode(site.body, func(n ast.Node) bool {
		if fetch, ok := ast.As[ast.PropertyFetch](n); ok && codex.IsThis(fetch.Object(), site.src.Text) {
			name, named := codex.PropertyName(fetch, site.src.Text)
			if unnamed = unnamed || !named; named {
				b.name(from, name)
			}
		}
		return true
	})
	return unnamed
}

func (b *namedBodies) readUnchained(site bodySite) {
	from := len(b.names)
	chained := map[ast.NodeID]bool{}
	chains := func(e ast.Expr) {
		if !e.IsNil() {
			chained[e.ID()] = true
		}
	}
	called := func(call ast.Node, name ast.Expr) {
		if !chained[call.ID()] {
			b.name(from, name.Span().Text(site.src.Text))
		}
	}
	ast.Walk(site.body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindExprStmt:
			chains(ast.Narrow[ast.ExprStmt](n).Expr())
		case ast.KindReturn:
			chains(ast.Narrow[ast.Return](n).Value())
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			chains(call.Object())
			called(n, call.Name())
		case ast.KindStaticCall:
			called(n, ast.Narrow[ast.StaticCall](n).Name())
		}
		return true
	})
}

func (b *namedBodies) readWrittenOnOthers(site bodySite) {
	from := len(b.names)
	written := func(target ast.Expr) {
		fetch, ok := ast.As[ast.PropertyFetch](offsetBase(target))
		if !ok || codex.IsThis(fetch.Object(), site.src.Text) {
			return
		}
		if name, named := codex.PropertyName(fetch, site.src.Text); named {
			b.name(from, name)
		}
	}
	ast.WalkOwnCode(site.body, func(n ast.Node) bool {
		codex.WriteTargets(n, written)
		return true
	})
}

// name adds one to those since a place that do not have it.
func (b *namedBodies) name(from int, name string) {
	if !slices.Contains(b.names[from:], name) {
		b.names = append(b.names, name)
	}
}

// kept gives the names to last longer than the source that they are from.
func (m methodNaming) kept() methodNaming {
	m.calls, m.reads, m.unchained, m.onOthers = slices.Clone(m.calls), keptNames(slices.Values(m.reads)), keptNames(slices.Values(m.unchained)), keptNames(slices.Values(m.onOthers))
	for i := range m.calls {
		call := &m.calls[i]
		call.class.name, call.method = strings.Clone(call.class.name), strings.Clone(call.method)
	}
	return m
}

func (m *methodNaming) equal(other *methodNaming) bool {
	return slices.Equal(m.calls, other.calls) && m.unnamed == other.unnamed && slices.Equal(m.reads, other.reads) &&
		slices.Equal(m.unchained, other.unchained) && slices.Equal(m.onOthers, other.onOthers)
}

func (m methodNaming) chains(method string) bool {
	return !slices.ContainsFunc(m.unchained, func(name string) bool { return strings.EqualFold(name, method) })
}

// ownMention tells whether what stands before a double colon is the class that has the code, or its object.
func (o siteOwner) ownMention(m classMention) bool {
	return m.this || m.known && strings.EqualFold(m.name, o.declaring.Name())
}

func (c classCall) computed() bool { return c.method == token.TextNone }
