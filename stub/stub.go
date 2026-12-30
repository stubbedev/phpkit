// Package stub writes what a codex.File tells of one declaration as PHP. An editor shows it for
// what PHP itself declares, which has no file.
package stub

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	maybe           = "?"
	opensBlock      = "{\n"
	closesBlock     = "\n}"
	indentation     = "    "
	between         = " "
	listed          = ", "
	ends            = ";"
	assigned        = " = "
	typed           = ": "
	quote           = "'"
	emptyBody       = " {}"
	emptyArray      = "[]"
	noArray         = "array{}"
	unknownValue    = token.TextNamespaceSeparator + builtins.UnknownDefault
	docOpens        = "/**\n"
	docLine         = " * "
	docCloses       = " */\n"
	ofBound         = " of "
	superBound      = " super "
	member          = "->"
	negated         = "!"
	equality        = "="
	setOnly         = "(set)"
	opensBody       = "\n{\n"
	closesBody      = "}\n"
	byReference     = "&"
	opensArguments  = "<"
	closesArguments = ">"
)

// Text is a declaration as the source of a file, with the places of its names.
type Text struct {
	Src string
	// Name is where the class, function or constant has its name, without a $.
	Name    ast.Span
	members map[memberKey]ast.Span
}

type memberKey struct {
	kind symbols.MemberKind
	name string
}

func keyOf(kind symbols.MemberKind, name string) memberKey {
	if kind == symbols.Method {
		name = token.ToLowerASCII(name)
	}
	return memberKey{kind, name}
}

// Member gives where a member of the class has its name, without a $.
func (t Text) Member(kind symbols.MemberKind, name string) (ast.Span, bool) {
	at, ok := t.members[keyOf(kind, name)]
	return at, ok
}

// Class writes a class, interface, trait or enum with its members.
func Class(c codex.ClassLike) Text {
	w := begin(c.Name())
	w.classDoc(c)
	w.flags(c.Flags())
	w.add(c.Kind().String(), between)
	w.name(c.Name())
	if backing := c.Backing(); !backing.IsNil() {
		w.add(typed)
		w.typ(backing)
	}
	if parent := c.Parent(); parent != token.TextNone {
		w.add(between, token.TextExtends, between, token.TextNamespaceSeparator, parent)
	}
	above := token.TextImplements
	if c.Kind() == symbols.Interface {
		above = token.TextExtends
	}
	for i, name := range numbered(c.Interfaces()) {
		if i == 0 {
			w.add(between, above, between)
		} else {
			w.add(listed)
		}
		w.add(token.TextNamespaceSeparator, name)
	}
	w.add(opensBody)
	w.indent = indentation
	first := true
	for m := range c.Members(codex.Unnoted{}) {
		if m.Origin() != codex.Declared {
			continue
		}
		if !first {
			w.add(token.TextNewline)
		}
		first = false
		w.member(c, m)
	}
	w.add(closesBody)
	return w.done()
}

// Implementation writes the method that a class declares to implement an abstract one, without
// indentation and with a statement as its body.
func Implementation(m codex.Member, body string) string {
	w := &writer{}
	w.add(m.Visibility().String(), between)
	w.flags(m.Flags() & symbols.Static)
	w.signature(m)
	w.add(token.TextNewline, opensBlock, indentation, body, closesBlock)
	return string(w.src)
}

// Function writes a function.
func Function(fn codex.Member) Text {
	w := begin(fn.Name())
	w.memberDoc(fn)
	w.text.Name = w.signature(fn)
	w.add(emptyBody, token.TextNewline)
	return w.done()
}

// Constant writes a constant.
func Constant(c codex.Constant) Text {
	w := begin(c.Name())
	d := w.doc()
	d.tags(c.Doc())
	d.typed(phpdoc.TagVar, c.DocType(), token.TextNone)
	d.close()
	if _, keyword := token.Keyword(c.Name()); keyword {
		w.add(token.TextDefine, token.TextLeftParen, quote)
		w.name(c.Name())
		w.add(quote, listed)
		w.literal(c.Value())
		w.add(token.TextRightParen)
	} else {
		w.add(token.TextConst, between)
		w.name(c.Name())
		w.value(c.Value())
	}
	w.add(ends, token.TextNewline)
	return w.done()
}

func numbered[T any](all iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for one := range all {
			if !yield(i, one) {
				return
			}
			i++
		}
	}
}

type writer struct {
	src    []byte
	indent string
	text   Text
}

func begin(name string) *writer {
	w := &writer{text: Text{members: map[memberKey]ast.Span{}}}
	w.add(token.TextOpenTag, token.TextNewline, token.TextNewline)
	if namespace := strings.TrimSuffix(strings.TrimSuffix(name, lexer.LastSegment(name)), token.TextNamespaceSeparator); namespace != token.TextNone {
		w.add(token.TextNamespace, between, namespace, ends, token.TextNewline, token.TextNewline)
	}
	return w
}

func (w *writer) done() Text {
	w.text.Src = string(w.src)
	return w.text
}

func (w *writer) add(parts ...string) {
	for _, part := range parts {
		w.src = append(w.src, part...)
	}
}

func (w *writer) typ(t types.Type) { w.src = t.AppendSource(w.src) }

// returnsNothing tells of the methods that PHP does not let declare a return type.
func returnsNothing(m codex.Member) bool {
	return m.Kind() == symbols.Method && (token.EqualFoldASCII(m.Name(), token.TextConstructor) || token.EqualFoldASCII(m.Name(), token.TextDestructor))
}

// orNull gives the type that a union has besides null, if that is one.
func orNull(t types.Type) (one types.Type, ok bool) {
	count, null := 0, false
	for part := range t.Atoms() {
		count++
		if part.Kind() == types.KindNull {
			null = true
		} else {
			one = part
		}
	}
	return one, null && count == 2 && one.Kind() != types.KindIntersection
}

// native writes a type as a declaration has it, which does not tell what an array holds.
func (w *writer) native(t types.Type) {
	switch t.Kind() {
	case types.KindArray:
		w.add(token.TextArray)
	case types.KindUnion:
		if one, nullable := orNull(t); nullable {
			w.add(maybe)
			w.native(one)
			return
		}
		for i, part := range numbered(t.Atoms()) {
			if i > 0 {
				w.add(phpdoc.TextUnion)
			}
			w.native(part)
		}
	default:
		w.typ(t)
	}
}

func (w *writer) named(name string) ast.Span {
	start := uint32(len(w.src))
	w.add(name)
	return ast.Span{Start: start, End: uint32(len(w.src))}
}

func (w *writer) name(full string) { w.text.Name = w.named(lexer.LastSegment(full)) }

var declarationFlags = [...]struct {
	flag symbols.Flags
	word string
}{
	{symbols.Abstract, token.TextAbstract}, {symbols.Final, token.TextFinal}, {symbols.Static, token.TextStatic}, {symbols.Readonly, token.TextReadonly},
}

func (w *writer) flags(f symbols.Flags) {
	for _, known := range declarationFlags {
		if f&known.flag != 0 {
			w.add(known.word, between)
		}
	}
}

// value writes what something is, which is not known of each constant and parameter of PHP.
func (w *writer) value(t types.Type) {
	w.add(assigned)
	w.literal(t)
}

func (w *writer) literal(t types.Type) {
	switch t.Kind() {
	case types.KindNull, types.KindTrue, types.KindFalse, types.KindIntLit, types.KindFloatLit, types.KindStringLit, types.KindEnumCase, types.KindClassConst:
		w.typ(t)
	default:
		if t.String() == noArray {
			w.add(emptyArray)
			return
		}
		w.add(unknownValue)
	}
}

func (w *writer) member(c codex.ClassLike, m codex.Member) {
	key := keyOf(m.Kind(), m.Name())
	w.memberDoc(m)
	w.add(w.indent)
	switch m.Kind() {
	case symbols.Case:
		w.add(token.TextCase, between)
		w.text.members[key] = w.named(m.Name())
		if !c.Backing().IsNil() {
			w.value(m.Value())
		}
		w.add(ends, token.TextNewline)
		return
	case symbols.Method:
		flags := m.Flags()
		if c.Kind() == symbols.Interface {
			flags &^= symbols.Abstract
		}
		w.flags(flags &^ symbols.Static)
		w.add(m.Visibility().String(), between)
		w.flags(flags & symbols.Static)
		w.text.members[key] = w.signature(m)
		if c.Kind() == symbols.Interface || flags&symbols.Abstract != 0 {
			w.add(ends, token.TextNewline)
		} else {
			w.add(emptyBody, token.TextNewline)
		}
		return
	}
	w.flags(m.Flags() & symbols.Final)
	w.add(m.Visibility().String(), between)
	if m.Kind() == symbols.Property && m.Flags()&symbols.ExplicitSet != 0 {
		w.add(m.SetVisibility().String(), setOnly, between)
	}
	w.flags(m.Flags() & (symbols.Static | symbols.Readonly))
	if m.Kind() == symbols.Constant {
		w.add(token.TextConst, between)
	}
	if native := m.Native(); !native.IsNil() {
		w.native(native)
		w.add(between)
	}
	if m.Kind() == symbols.Property {
		w.add(token.TextVariablePrefix)
	}
	w.text.members[key] = w.named(m.Name())
	if m.Kind() == symbols.Constant || !m.Value().IsNil() {
		w.value(m.Value())
	}
	w.add(ends, token.TextNewline)
}

func (w *writer) signature(fn codex.Member) (name ast.Span) {
	w.add(token.TextFunction, between)
	if fn.Flags()&symbols.ByRef != 0 {
		w.add(byReference)
	}
	name = w.named(lexer.LastSegment(fn.Name()))
	w.params(fn, codex.Param.Native)
	if native := fn.Native(); !native.IsNil() && !returnsNothing(fn) {
		w.add(typed)
		w.native(native)
	}
	return name
}

// params writes the parameters with those of their types that of gives.
func (w *writer) params(fn codex.Member, of func(codex.Param) types.Type) {
	w.add(token.TextLeftParen)
	for i, p := range numbered(fn.Params()) {
		if i > 0 {
			w.add(listed)
		}
		w.param(p, of(p))
	}
	w.add(token.TextRightParen)
}

func (w *writer) param(p codex.Param, t types.Type) {
	if !t.IsNil() {
		w.native(t)
		w.add(between)
	}
	if p.Flags()&symbols.ByRef != 0 {
		w.add(byReference)
	}
	if p.Flags()&symbols.Variadic != 0 {
		w.add(token.TextEllipsis)
	}
	w.add(token.TextVariablePrefix, p.Name())
	if p.Flags()&symbols.Optional != 0 && p.Flags()&symbols.Variadic == 0 {
		w.value(p.Default())
	}
}
