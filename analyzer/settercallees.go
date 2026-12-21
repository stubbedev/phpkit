package analyzer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
)

const setterCalleesUnresolved = codex.CallsNamedClass

type setterCalleeKey struct {
	class  string
	member codex.Member
}

type setterCallees struct {
	lent    []string
	unknown bool
}

func (c setterCallees) writes(property string) bool {
	return c.unknown || slices.Contains(c.lent, property)
}

func (a *Analyzer) setterCalleesOf(k codex.Class, look codex.Lookup) setterCallees {
	m := look.Member()
	if m.Body()&setterCalleesUnresolved == 0 {
		return setterCallees{}
	}
	key := setterCalleeKey{class: k.Name(), member: m}
	if c, ok := a.setterCallees[key]; ok {
		return c
	}
	c := a.walkSetterCallees(k, look)
	a.setterCallees[key] = c
	return c
}

func (a *Analyzer) walkSetterCallees(k codex.Class, look codex.Lookup) setterCallees {
	m := look.Member()
	declaring, ok := a.cb.Class(look.Declaring().Name())
	if !ok || !a.readable(m.File()) {
		return setterCallees{unknown: true}
	}
	in := a.fileInput(m.File())
	src := codex.Source{Text: in.Src, Names: in.Names, In: enclosing(declaring)}
	var c setterCallees
	codex.WalkOwnCode(methodAt(in.Tree, m.Span()).Body().Node(), func(n ast.Node) bool {
		if call, ok := ast.As[ast.StaticCall](n); ok && a.callsAncestorMethod(k, declaring, call, src) {
			c.unknown = true
		}
		return !c.unknown
	})
	return c
}

func (a *Analyzer) callsAncestorMethod(k, declaring codex.Class, call ast.StaticCall, src codex.Source) bool {
	ref, ok := codex.ClassOf(call.Class(), src)
	if !ok || strings.EqualFold(ref.Name, declaring.Name()) || !k.Extends(ref.Name) {
		return false
	}
	name, named := ast.As[ast.IdentifierExpr](call.Name())
	ancestor, found := a.cb.Class(ref.Name)
	if !named || !found {
		return true
	}
	called, ok := ancestor.Method(name.Span().Text(src.Text))
	return !ok || called.Member().Flags()&symbols.Static == 0
}

func methodAt(tree *ast.File, at ast.Span) ast.Method {
	var found ast.Method
	ast.Walk(tree.Program(), func(n ast.Node) bool {
		if m, ok := ast.As[ast.Method](n); ok && m.Span() == at {
			found = m
		}
		span := n.Span()
		return found.IsNil() && span.Start <= at.Start && at.End <= span.End
	})
	return found
}
