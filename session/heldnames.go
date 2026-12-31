package session

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const nameJoint = "."

// heldName is a name in an argument: a part of a string, or what a constant holds.
type heldName struct {
	naming.Segment
	text string
	at   ast.Span
	// written tells that the text stands in the code as it is.
	written bool
}

func (h heldName) name() NameKey {
	return NameKey{Kind: h.Kind, Text: h.Above + h.At.Text(h.text)}
}

// span is where the name is written, or all of the constant.
func (h heldName) span() ast.Span {
	if !h.written {
		return h.at
	}
	return ast.Span{Start: h.at.Start + h.At.Start, End: h.at.Start + h.At.End}
}

// held gives the names that the calls of a file are given, of the texts that may have one.
func (n *frameworkNames) held(seen Inspection, in Declarations, may func(text string) bool) iter.Seq[heldName] {
	return func(yield func(heldName) bool) {
		goes := true
		use := func(call ast.Node, index int, x ast.Expr, listed bool) {
			text, at, ok := textOf(seen, in, x)
			if !goes || !ok || !may(text) {
				return
			}
			t, _, taken := n.taking(seen, in, call, index)
			if !taken || listed && t.Spread == naming.SpreadNone {
				return
			}
			written := at.Text(seen.Src) == text
			for _, part := range t.Named(text) {
				if goes && !yield(heldName{part, text, at, written}) {
					goes = false
				}
			}
		}
		ast.Walk(seen.Tree.Program(), func(call ast.Node) bool {
			if u, ok := ast.As[ast.TemplateUse](call); ok && u.Use() == token.TemplateFilter {
				use(call, filtered, u.Object(), false)
			}
			for i, arg := range argsOf(call).All() {
				if array, ok := ast.As[ast.Array](arg.Value()); ok {
					for _, item := range array.Items().All() {
						if !item.IsNil() {
							use(call, i, item.Value(), true)
						}
					}
				} else if !arg.Value().IsNil() {
					use(call, i, arg.Value(), false)
				}
			}
			return goes
		})
	}
}

// heldAt gives the name at an offset that is in an array of some, or that a constant holds.
func (n *frameworkNames) heldAt(seen Inspection, in Declarations, offset uint32) (NameUse, bool) {
	for held := range n.held(seen, in, func(string) bool { return true }) {
		if at := held.span(); reaches(at, offset) {
			return NameUse{NameKey: held.name(), Written: seen.Src[at.Start:offset], Span: at, Above: held.Above}, true
		}
	}
	return NameUse{}, false
}

// textOf gives the string that a literal or a constant is, and where it stands: between the quotes, or all
// of a constant. The name of a class is none.
func textOf(seen Inspection, in Declarations, x ast.Expr) (string, ast.Span, bool) {
	at := x.Span()
	if text, ok := ast.StringValue(x, seen.Src); ok {
		return text, ast.Span{Start: at.Start + 1, End: at.End - 1}, true
	}
	if !readsConstant(x, seen.Src) {
		return token.TextNone, at, false
	}
	text, ok := textHeld(in, seen.TypeOf(x.ID()))
	return text, at, ok
}

// readsConstant tells whether an expression is a constant, or the value of a case.
func readsConstant(x ast.Expr, src string) bool {
	switch x.Kind() {
	case ast.KindConstFetch:
		return true
	case ast.KindClassConstFetch:
		name := ast.Narrow[ast.ClassConstFetch](x).Name()
		return !name.IsNil() && !strings.EqualFold(name.Span().Text(src), token.TextClass)
	case ast.KindPropertyFetch:
		return readsConstant(ast.Narrow[ast.PropertyFetch](x).Object(), src)
	}
	return false
}

// textHeld gives the string of a type of only one, which the case of an enum has for its value.
func textHeld(in Declarations, t types.Type) (string, bool) {
	switch t.Kind() {
	case types.KindStringLit:
		return t.Literal(), true
	case types.KindEnumCase:
		return textOfMember(in, t.Class(), t.Name())
	}
	return token.TextNone, false
}

// textOfMember gives the string that a constant or a case of a class holds.
func textOfMember(in Declarations, class, name string) (string, bool) {
	k, ok := in.Class(class)
	if !ok {
		return token.TextNone, false
	}
	look, ok := k.Case(name)
	if !ok {
		if look, ok = k.Constant(name); !ok {
			return token.TextNone, false
		}
	}
	arena := types.NewArena()
	if held := in.Expand(arena, look.ValueType(arena)); held.Kind() == types.KindStringLit {
		return strings.Clone(held.Literal()), true
	}
	return token.TextNone, false
}

// onlyClass gives the class that self is in a file that declares no other.
func onlyClass(of *codex.File) (only string) {
	for class := range of.Classes() {
		if only != token.TextNone {
			return token.TextNone
		}
		only = class.Name()
	}
	return only
}

// writtenAs gives what a file has at least one of that uses a name: the last part of it, or a constant that
// holds that.
func (s *Session) writtenAs(of NameKey) []string {
	needles := []string{of.Text[strings.LastIndex(of.Text, nameJoint)+1:]}
	if of.Kind == naming.Component {
		return needles
	}
	holds := func(value types.Type) bool {
		text, ok := value.StringValue()
		return ok && strings.Contains(text, needles[0])
	}
	s.gate.read()
	defer s.gate.leave()
	for _, id := range s.at {
		scan := s.files[id].input.Scan
		for constant := range scan.Constants() {
			if holds(constant.Value()) {
				needles = append(needles, constant.Name())
			}
		}
		for class := range scan.Classes() {
			for member := range class.Members(codex.Unnoted{}) {
				if kind := member.Kind(); (kind == symbols.Constant || kind == symbols.Case) && holds(member.Value()) {
					needles = append(needles, member.Name())
				}
			}
		}
	}
	return needles
}

// declaring gives the file that declares a class, if it is analysed.
func (s *Session) declaring(class string) (*file, bool) {
	k, ok := s.codebase.Class(class)
	if !ok {
		return nil, false
	}
	id, held := s.at[hostfs.Key(k.Decl().File().Path())]
	if !held || s.files[id].input.Tree == nil {
		return nil, false
	}
	return &s.files[id], true
}
