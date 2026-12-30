package fixes

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/stub"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleImplement = "Implement %s"
	inClass        = "<?php class A {%s}"
	opens          = "{"
	verb           = "%s"
)

// marked gives the attributes of a member that can override one.
func (f *fixer) marked() (attrs ast.Nodes[ast.AttributeGroup], start uint32, ok bool) {
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethod:
			attrs = ast.Narrow[ast.Method](n).Attrs()
		case ast.KindProperty:
			attrs = ast.Narrow[ast.Property](n).Attrs()
		case ast.KindClassConst:
			attrs = ast.Narrow[ast.ClassConst](n).Attrs()
		case ast.KindEnumCase:
			attrs = ast.Narrow[ast.EnumCase](n).Attrs()
		case ast.KindPropertyHook:
			attrs = ast.Narrow[ast.PropertyHook](n).Attrs()
		case ast.KindParam:
			attrs = ast.Narrow[ast.Param](n).Attrs()
		default:
			return true
		}
		start, ok = n.Span().Start, true
		return true
	})
	return attrs, start, ok
}

func (f *fixer) markOverride() {
	_, at, ok := f.marked()
	if !ok {
		return
	}
	line := f.seen.Src[:at]
	line = line[strings.LastIndex(line, token.TextNewline)+1:]
	after := token.TextNewline + line
	if strings.TrimLeft(line, phpedit.Blanks) != token.TextNone {
		after = phpedit.Space
	}
	f.offer(fmt.Sprintf(titleWrite, overrideMark), ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: overrideMark + after})
}

func (f *fixer) unmarkOverride() {
	groups, _, _ := f.marked()
	for _, group := range groups.All() {
		attrs := group.Attrs()
		for i, attr := range attrs.All() {
			if r, ok := f.seen.Names.Lookup(attr.Name().ID()); !ok || !strings.EqualFold(r.Name, token.TextOverride) {
				continue
			}
			at := attr.Span()
			switch {
			case attrs.Len() == 1:
				at = phpedit.After(f.seen.Src, group.Span(), phpedit.Spaces)
			case i+1 < attrs.Len():
				at.End = attrs.At(i + 1).Span().Start
			default:
				at.Start = attrs.At(i - 1).Span().End
			}
			f.offer(fmt.Sprintf(titleRemove, overrideMark), phpedit.Removal(at))
		}
	}
}

// missing gives the methods that a class has to implement, and none if it declares an abstract
// one itself, as which of the two is wrong is not known then, or is an enum that an interface
// wants magic methods of, as DateTimeInterface does.
func missing(k codex.Class) (methods []codex.Lookup) {
	for look := range k.Members() {
		m, by := look.Member(), look.Declaring().Name()
		if m.Kind() != symbols.Method || m.Origin() != codex.Declared || !look.Abstract() || by == token.TextUnitEnum || by == token.TextBackedEnum {
			continue
		}
		if by == k.Name() || k.Decl().Kind() == symbols.Enum && strings.HasPrefix(m.Name(), token.TextMagicPrefix) {
			return nil
		}
		methods = append(methods, look)
	}
	return methods
}

func (f *fixer) missingMethods() {
	class, _ := f.seen.Scan.Around(f.issue.Span.Start)
	k, ok := f.in.Class(class.Name())
	if !ok {
		return
	}
	body, ok := f.bodyEnd()
	if !ok {
		return
	}
	outer := phpedit.Indentation(f.seen.Src, f.issue.Span.Start)
	var text strings.Builder
	var called []string
	for _, look := range missing(k) {
		method, ok := shortened(f.in, f.seen, stub.Implementation(look.Member(), phpedit.NotDone), f.issue.Span.Start)
		if !ok {
			return
		}
		if len(called) > 0 || !strings.HasSuffix(strings.TrimRight(f.seen.Src[:body], phpedit.Spaces), opens) {
			text.WriteString(token.TextNewline)
		}
		for part := range strings.SplitSeq(method, token.TextNewline) {
			text.WriteString(outer + phpedit.Step + part + token.TextNewline)
		}
		called = append(called, look.Name())
	}
	if len(called) == 0 {
		return
	}
	at := ast.Span{Start: uint32(len(strings.TrimRight(f.seen.Src[:body], phpedit.Spaces))), End: body}
	f.offer(fmt.Sprintf(titleImplement, strings.Join(called, phpedit.And)), ast.TextEdit{Span: at, Text: token.TextNewline + text.String() + outer})
}

// Overriding writes the method that a class would declare around a place in its body to override
// one that it inherits, without indentation. An abstract one is left to be written, and any other
// is called with what it is given. It is false when the class cannot override such a method, or
// declares it itself.
func Overriding(s *session.Session, seen session.Inspection, at uint32, name string) (text string, ok bool) {
	s.Read(func(in session.Declarations) { text, ok = overriding(in, seen, at, name) })
	return text, ok
}

func overriding(in session.Declarations, seen session.Inspection, at uint32, name string) (string, bool) {
	class, _ := seen.Scan.Around(at)
	if class == (codex.ClassLike{}) {
		return token.TextNone, false
	}
	k, ok := in.Class(class.Name())
	if !ok {
		return token.TextNone, false
	}
	look, ok := inherited(in, seen, k, at, name)
	if !ok || look.Declaring() == k.Decl() || look.Final() || look.Member().Origin() != codex.Declared || look.Visibility() == symbols.Private {
		return token.TextNone, false
	}
	body := phpedit.NotDone
	if !look.Abstract() {
		parent, extends := in.Class(k.Decl().Parent())
		if !extends {
			return token.TextNone, false
		}
		if above, has := parent.Method(name); !has || above.Declaring() != look.Declaring() {
			return token.TextNone, false
		}
		body = parentCall(look.Member())
	}
	return shortened(in, seen, stub.Implementation(look.Member(), body), at)
}

// inherited gives the method that a class has of a name, without the one that is being written at a
// place, which the parser already takes for one of the class.
func inherited(in session.Declarations, seen session.Inspection, k codex.Class, at uint32, name string) (codex.Lookup, bool) {
	look, ok := k.Method(name)
	if !ok || look.Declaring() != k.Decl() || seen.Tree.Clean() {
		return look, ok
	}
	if written := look.Member().Span(); at < written.Start || written.End < at {
		return look, ok
	}
	for owner := range k.DeclaredAbove(name) {
		if above, ok := in.Class(owner.Name()); ok {
			return above.Method(name)
		}
	}
	return codex.Lookup{}, false
}

// parentCall is the statement that does what the overridden method does.
func parentCall(m codex.Member) string {
	args := make([]string, 0, m.NumParams())
	for p := range m.Params() {
		arg := token.TextVariablePrefix + p.Name()
		if p.Flags()&symbols.Variadic != 0 {
			arg = token.TextEllipsis + arg
		}
		args = append(args, arg)
	}
	call := token.TextParent + token.TextDoubleColon + m.Name() + token.TextLeftParen + strings.Join(args, phpedit.And) + token.TextRightParen + importEnds
	if givesNothing(m) {
		return call
	}
	return token.TextReturn + phpedit.Space + call
}

func givesNothing(m codex.Member) bool {
	if name := m.Name(); strings.EqualFold(name, token.TextConstructor) || strings.EqualFold(name, token.TextDestructor) || strings.EqualFold(name, token.TextCloneMethod) {
		return true
	}
	native := m.Native()
	return !native.IsNil() && (native.Kind() == types.KindVoid || native.Kind() == types.KindNever)
}

// bodyEnd gives where the closing brace is of the class that has the issue.
func (f *fixer) bodyEnd() (at uint32, ok bool) {
	ast.Covering(f.seen.Tree, f.issue.Span, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClassDecl, ast.KindEnumDecl:
			end := n.Span().End - 1
			at, ok = end, f.seen.Src[end] == token.CharRightBrace
		}
		return true
	})
	return at, ok
}

// shortened writes the names of classes in a method as the file has them at an offset.
func shortened(in session.Declarations, seen session.Inspection, method string, at uint32) (string, bool) {
	src := fmt.Sprintf(inClass, method)
	var edits ast.TextEdits
	err := parser.Inspect(src, seen.Tree.Version, func(tree *ast.File) {
		table := names.Resolve(tree, src)
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			r, ok := table.Lookup(n.ID())
			if !ok {
				return true
			}
			short := r.Global()
			if r.Symbol == names.Class && strings.EqualFold(seen.Names.Class(short, at), r.Name) || r.Symbol == names.Constant && !Declared(in, names.Constant, r.Name) {
				edits = append(edits, ast.TextEdit{Span: n.Span(), Text: short})
			}
			return true
		})
	})
	if err != nil {
		return token.TextNone, false
	}
	out, err := edits.Apply(src)
	if err != nil {
		return token.TextNone, false
	}
	head, tail, _ := strings.Cut(inClass, verb)
	return out[len(head) : len(out)-len(tail)], true
}
