package fixes

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/stub"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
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
		method, ok := f.shortened(stub.Implementation(look.Member(), phpedit.NotDone), f.issue.Span.Start)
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

func (f *fixer) declaresConstant(name string) bool {
	_, ok := f.in.Constant(name)
	return ok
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
func (f *fixer) shortened(method string, at uint32) (string, bool) {
	src := fmt.Sprintf(inClass, method)
	var edits ast.TextEdits
	err := parser.Inspect(src, f.seen.Tree.Version, func(tree *ast.File) {
		table := names.Resolve(tree, src)
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			r, ok := table.Lookup(n.ID())
			if !ok {
				return true
			}
			short := r.Global()
			if r.Symbol == names.Class && strings.EqualFold(f.seen.Names.Class(short, at), r.Name) || r.Symbol == names.Constant && !f.declaresConstant(r.Name) {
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
