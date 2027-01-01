// Package hierarchy goes through a project one step at a time: from a class to those directly above
// and below it, and from a function to what calls it and what it calls. session.Graph walks all the
// way instead, and takes in what may run without being named.
package hierarchy

import (
	"context"
	"iter"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

// Above gives the class that one extends, the interfaces it implements and the traits it uses,
// as its declaration names them.
func Above(in session.Declarations, class string) []session.Symbol {
	k, ok := in.Class(class)
	if !ok {
		return nil
	}
	var above []session.Symbol
	for name := range named(k.Decl()) {
		if up, known := in.Class(name); known {
			name = up.Name()
		}
		above = append(above, session.Symbol{Kind: session.SymbolClass, Name: name})
	}
	return above
}

func named(k codex.ClassLike) iter.Seq[string] {
	return func(yield func(string) bool) {
		if parent := k.Parent(); parent != token.TextNone && !yield(parent) {
			return
		}
		for name := range k.Interfaces() {
			if !yield(name) {
				return
			}
		}
		for name := range k.Traits() {
			if !yield(name) {
				return
			}
		}
	}
}

// Under gives the classes that name one as theirs in Above.
func Under(in session.Declarations, class string) (under []session.Symbol) {
	k, ok := in.Class(class)
	if !ok {
		return nil
	}
	all, _ := in.Below(class)
	for _, below := range all {
		for name := range named(below) {
			if up, known := in.Class(name); known && up.Name() == k.Name() {
				under = append(under, session.Symbol{Kind: session.SymbolClass, Name: below.Name()})
				break
			}
		}
	}
	return under
}

// Calls are those between two functions or methods. Of is the other one, or without a name the code
// of the file Path outside of any. At are the places in Path that name what is called.
type Calls struct {
	Of   session.Symbol
	Path string
	At   []ast.Span
}

// Callers gives the calls of a function or method, by the code that they are in and in the order of
// References, which looks where Search tells. A static call that runs the method of another class, as parent::run() does, is none.
func Callers(ctx context.Context, s *session.Session, in session.Search, of session.Symbol) (calls []Calls, err error) {
	err = session.InspectReferences(ctx, s, in, []session.Symbol{of}, func(path string, seen session.Inspection, found []session.Reference) []Calls {
		return callsIn(path, seen, found, of.Class)
	}, func(_ string, here []Calls) { calls = append(calls, here...) })
	if err != nil {
		return nil, err
	}
	return calls, nil
}

// callsIn gives those among the references in a file that call the function or the method of a class.
func callsIn(path string, seen session.Inspection, found []session.Reference, class string) (calls []Calls) {
	by := map[session.Symbol]int{}
	for _, r := range found {
		if r.Kind == session.ReferenceDeclares || r.Kind == session.ReferenceMayName || runsAnother(seen, r.Node, class) {
			continue
		}
		caller, _ := session.SymbolAround(seen.Scan, r.Span.Start)
		i, known := by[caller]
		if !known {
			i, by[caller] = len(calls), len(calls)
			calls = append(calls, Calls{Of: caller, Path: path})
		}
		calls[i].At = append(calls[i].At, r.Span)
	}
	return calls
}

// runsAnother tells of a static call that runs the method of another class than the one that is
// asked about. One of static:: may run any below.
func runsAnother(seen session.Inspection, call ast.NodeID, class string) bool {
	if call == 0 {
		return false
	}
	c, ok := ast.As[ast.StaticCall](seen.Tree.Node(call))
	if !ok || token.EqualFoldASCII(c.Class().Span().Text(seen.Src), token.TextStatic) {
		return false
	}
	uses := seen.Uses(call)
	return len(uses) > 0 && !slices.ContainsFunc(uses, func(u analyzer.Use) bool {
		return !u.Known() || token.EqualFoldASCII(u.Class, class)
	})
}

// Called gives the calls that a function or method makes, by what they run and in the order of the
// code. What PHP calls by itself, as a destructor, is among them at the code that makes it do so.
func Called(s *session.Session, of session.Symbol) ([]Calls, error) {
	whole, ok := s.Whole(of)
	if !ok {
		return nil, nil
	}
	seen, err := s.InspectUses(whole.Path)
	if err != nil {
		return nil, err
	}
	var calls []Calls
	by := map[session.Symbol]int{}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if n.Span().End <= whole.Span.Start || n.Span().Start >= whole.Span.End {
			return false
		}
		if !whole.Span.Covers(n.Span()) {
			return true
		}
		for _, use := range seen.Uses(n.ID()) {
			if use.Kind != analyzer.UseCall && use.Kind != analyzer.UseImplicitCall || !use.Known() || use.Name == token.TextNone {
				continue
			}
			to := session.SymbolCalled(analyzer.Callee{Class: use.Class, Name: use.Name})
			i, known := by[to]
			if !known {
				i, by[to] = len(calls), len(calls)
				calls = append(calls, Calls{Of: to, Path: whole.Path})
			}
			calls[i].At = append(calls[i].At, nameIn(n))
		}
		return true
	})
	return calls, nil
}

// nameIn gives the part of a call that names what is called.
func nameIn(n ast.Node) ast.Span {
	switch n.Kind() {
	case ast.KindCall:
		return ast.Narrow[ast.Call](n).Callee().Span()
	case ast.KindNew:
		if class := ast.Narrow[ast.New](n).Class(); !class.IsNil() {
			return class.Span()
		}
	case ast.KindMethodCall, ast.KindStaticCall:
		if _, name, _ := ast.MemberAccess(n); !name.IsNil() {
			return name.Span()
		}
	}
	return n.Span()
}
