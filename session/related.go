package session

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// overriding are the rules about a member that does not go with the one it overrides.
var overriding = [...]analyzer.Code{
	analyzer.ImpureOverride, analyzer.IncompatibleConstantOverride, analyzer.IncompatibleConstantType,
	analyzer.IncompatibleOverride, analyzer.IncompatibleParameterType, analyzer.IncompatiblePropertyOverride,
	analyzer.IncompatiblePropertyType, analyzer.IncompatibleReturnType, analyzer.LessVisibleOverride,
	analyzer.MissingOverrideAttribute, analyzer.OverrideFinalMethod,
}

// Related gives where that is declared which an issue of a file is about, as Inspect or
// InspectUses found it there: what the code uses at its place and its message names, down to
// the parameter that an argument is for, and the member that one overrides. What PHP itself
// declares is left out.
func (s *Session) Related(path string, seen Inspection, issue analyzer.Issue) (found []Location) {
	r := relating{path: path, seen: seen, issue: issue, message: issue.Message()}
	s.Read(func(in Declarations) {
		r.in = in
		if slices.Contains(overriding[:], issue.Code) {
			r.overridden()
			return
		}
		ast.Covering(seen.Tree, issue.Span, func(n ast.Node) bool {
			r.used(n)
			return true
		})
		ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
			at := n.Span()
			if issue.Span.Covers(at) {
				r.used(n)
			}
			return at.Start < issue.Span.End && issue.Span.Start < at.End
		})
	})
	return r.found
}

type relating struct {
	path    string
	seen    Inspection
	issue   analyzer.Issue
	message string
	in      Declarations
	found   []Location
}

func (r *relating) add(at Location) {
	if !at.Builtin() && !slices.Contains(r.found, at) && (at.Path != r.path || !at.Span.Covers(r.issue.Focus())) {
		r.found = append(r.found, at)
	}
}

// names tells whether the message has a name that is not a part of a longer one.
func (r *relating) names(name string) bool {
	partOf := func(c byte) bool { return lexer.IsLabelChar(c) || c == token.CharBackslash }
	for from := 0; ; {
		at := strings.Index(r.message[from:], name)
		if at < 0 {
			return false
		}
		at += from
		end := at + len(name)
		if (at == 0 || !partOf(r.message[at-1])) && (end == len(r.message) || !partOf(r.message[end])) {
			return true
		}
		from = end
	}
}

func (r *relating) used(n ast.Node) {
	if of, ok := r.seen.Names.Lookup(n.ID()); ok && of.Symbol == names.Class {
		if name := resolvedName(of, r.in); r.names(name) {
			if at, ok := declaredIn(Symbol{Kind: SymbolClass, Name: name}, r.in); ok {
				r.add(at)
			}
		}
	}
	for _, use := range r.seen.Uses(n.ID()) {
		of, ok := declared(use, r.in)
		if !ok {
			continue
		}
		name := of.Member.Name()
		if of.Member.Kind() == symbols.Property && r.names(token.TextVariablePrefix+name) && (r.names(use.Class) || r.names(of.Class.Name())) {
			r.add(memberAt(of.Member))
			continue
		}
		if use.Class != token.TextNone {
			inherited := of.Class.Name() + token.TextDoubleColon + name
			if name = use.Class + token.TextDoubleColon + name; !r.names(name) {
				name = inherited
			}
		}
		if r.names(name) {
			r.add(r.parameter(of.Member))
		}
	}
}

// parameter gives the place of the one that the message names, or else of the function.
func (r *relating) parameter(m codex.Member) Location {
	for p := range m.Params() {
		if r.names(token.TextVariablePrefix + p.Name()) {
			return Location{Path: m.File().Path(), Span: p.Span()}
		}
	}
	return memberAt(m)
}

func (r *relating) overridden() {
	class, m := r.seen.Scan.Around(r.issue.Focus().Start)
	if class == (codex.ClassLike{}) || m == (codex.Member{}) {
		return
	}
	k, ok := r.in.Class(class.Name())
	if !ok {
		return
	}
	for above := range k.Ancestors() {
		for of := range above.Members(codex.Unnoted{}) {
			same := of.Name() == m.Name() || of.Kind() == symbols.Method && strings.EqualFold(of.Name(), m.Name())
			if of.Kind() == m.Kind() && same && of.Visibility() != symbols.Private {
				r.add(memberAt(of))
				return
			}
		}
	}
}
