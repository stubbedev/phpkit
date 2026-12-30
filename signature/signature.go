// Package signature writes what a project declares as a person reads it: in one line of PHP with
// full names and with the types of the docblocks, as an editor shows it for a name.
package signature

import (
	"iter"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	between     = " "
	listed      = ", "
	typed       = ": "
	assigned    = " = "
	byReference = "&"
)

// Kind is what a declaration is, of all that Symbol and its class tell apart.
type Kind uint8

const (
	Class Kind = iota
	Interface
	Trait
	Enum
	Function
	Constant
	Method
	Constructor
	Property
	ClassConstant
	EnumCase
	kinds
)

const (
	textConstructor   = "constructor"
	textClassConstant = "class constant"
	textEnumCase      = "enum case"
	textMethod        = "method"
	textProperty      = "property"
	textConstant      = "constant"
)

var kindTexts = [kinds]string{
	Class: token.TextClass, Interface: token.TextInterface, Trait: token.TextTrait, Enum: token.TextEnum, Function: token.TextFunction,
	Constant: textConstant, Method: textMethod, Constructor: textConstructor, Property: textProperty, ClassConstant: textClassConstant, EnumCase: textEnumCase,
}

func (k Kind) String() string { return kindTexts[k] }

var classKinds = map[symbols.ClassKind]Kind{symbols.Class: Class, symbols.Interface: Interface, symbols.Trait: Trait, symbols.Enum: Enum}

// OfClass gives the kind of a class, interface, trait or enum.
func OfClass(kind symbols.ClassKind) Kind { return classKinds[kind] }

var memberKinds = map[symbols.MemberKind]Kind{symbols.Method: Method, symbols.Property: Property, symbols.Constant: ClassConstant, symbols.Case: EnumCase}

// OfMember gives the kind of a member of a class with a name.
func OfMember(kind symbols.MemberKind, name string) Kind {
	if kind == symbols.Method && token.EqualFoldASCII(name, token.TextConstructor) {
		return Constructor
	}
	return memberKinds[kind]
}

// Signature is one declaration. Text has it in one line, and Params the places of its parameters
// there. Value is the type of what it holds, or gives when it is called, and is empty where that is
// not known and for a class.
type Signature struct {
	Kind       Kind
	Text       string
	Params     []ast.Span
	Value      string
	Deprecated bool
}

// Of writes the declaration of a symbol. There is none of a variable.
func Of(in session.Declarations, of session.Symbol) (Signature, bool) {
	w := writer{arena: types.NewArena()}
	switch of.Kind {
	case session.SymbolClass:
		k, ok := in.Class(of.Name)
		if !ok {
			return Signature{}, false
		}
		w.class(k.Decl())
	case session.SymbolFunction:
		fn, ok := in.Function(of.Name)
		if !ok {
			return Signature{}, false
		}
		w.is.Kind = Function
		var params []types.Type
		for p := range fn.Params() {
			params = append(params, p.Type())
		}
		w.function(fn, fn.Name(), params, fn.Type())
	case session.SymbolConstant:
		c, ok := in.Constant(of.Name)
		if !ok {
			return Signature{}, false
		}
		w.is.Kind = Constant
		w.is.Deprecated = c.Doc()&codex.Deprecated != 0
		w.constant(c.Name(), c.Value())
	case session.SymbolMethod, session.SymbolProperty, session.SymbolClassConstant:
		look, ok := of.Lookup(in)
		if !ok {
			return Signature{}, false
		}
		w.member(look)
	default:
		return Signature{}, false
	}
	w.is.Text = w.text.String()
	return w.is, true
}

type writer struct {
	text  strings.Builder
	arena *types.Arena
	is    Signature
}

func (w *writer) add(parts ...string) {
	for _, part := range parts {
		w.text.WriteString(part)
	}
}

func (w *writer) flags(f symbols.Flags) {
	for word := range f.Modifiers() {
		w.add(word, between)
	}
}

func (w *writer) names(word string, names iter.Seq[string]) {
	before := between + word + between
	for name := range names {
		w.add(before, name)
		before = listed
	}
}

func (w *writer) class(k codex.ClassLike) {
	w.is.Kind = OfClass(k.Kind())
	w.is.Deprecated = k.Doc()&codex.Deprecated != 0
	w.flags(k.Flags())
	w.add(k.Kind().String(), between, k.Name())
	if backing := k.Backing(); !backing.IsNil() {
		w.add(typed, backing.Describe())
	}
	if parent := k.Parent(); parent != token.TextNone {
		w.add(between, token.TextExtends, between, parent)
	}
	word := token.TextImplements
	if k.Kind() == symbols.Interface {
		word = token.TextExtends
	}
	w.names(word, k.Interfaces())
}

func (w *writer) function(m codex.Member, name string, params []types.Type, result types.Type) {
	w.is.Deprecated = m.Doc()&codex.Deprecated != 0
	w.add(token.TextFunction, between, name, token.TextLeftParen)
	for p := range m.Params() {
		if len(w.is.Params) > 0 {
			w.add(listed)
		}
		start := uint32(w.text.Len())
		if t := params[len(w.is.Params)]; !t.IsNil() {
			w.add(t.Describe(), between)
		}
		if p.Flags()&symbols.ByRef != 0 {
			w.add(byReference)
		}
		variadic := p.Flags()&symbols.Variadic != 0
		if variadic {
			w.add(token.TextEllipsis)
		}
		w.add(token.TextVariablePrefix, p.Name())
		if value := p.Default(); !value.IsNil() && !variadic {
			w.add(assigned, value.Describe())
		}
		w.is.Params = append(w.is.Params, ast.Span{Start: start, End: uint32(w.text.Len())})
	}
	w.add(token.TextRightParen)
	if w.holds(result); w.is.Value != token.TextNone {
		w.add(typed, w.is.Value)
	}
}

func (w *writer) holds(t types.Type) {
	if !t.IsNil() {
		w.is.Value = t.Describe()
	}
}

func (w *writer) constant(name string, value types.Type) {
	w.add(token.TextConst, between, name)
	w.value(value)
}

func (w *writer) value(t types.Type) {
	if w.holds(t); w.is.Value != token.TextNone {
		w.add(assigned, w.is.Value)
	}
}

func (w *writer) member(look codex.Lookup) {
	m := look.Member()
	w.is.Kind = OfMember(m.Kind(), look.Name())
	w.is.Deprecated = m.Doc()&codex.Deprecated != 0
	if m.Kind() == symbols.Case {
		w.add(token.TextCase, between, look.Name())
		w.value(look.ValueType(w.arena))
		return
	}
	const first = symbols.Abstract | symbols.Final
	w.flags(m.Flags() & first)
	w.add(look.Visibility().String(), between)
	w.flags(m.Flags() &^ first)
	switch m.Kind() {
	case symbols.Method:
		params := make([]types.Type, m.NumParams())
		for i := range params {
			params[i] = look.ParamType(w.arena, i)
		}
		w.function(m, look.Name(), params, look.Type(w.arena))
	case symbols.Property:
		if w.holds(look.Type(w.arena)); w.is.Value != token.TextNone {
			w.add(w.is.Value, between)
		}
		w.add(token.TextVariablePrefix, look.Name())
	default:
		w.constant(look.Name(), look.ValueType(w.arena))
	}
}

// Taking gives the place of the parameter that takes the argument at an offset of a call, also when
// the argument is still to be written. It is that behind the last one where none does.
func Taking(m codex.Member, src string, args ast.ArgList, off uint32) int {
	at, name := 0, token.TextNone
	for _, arg := range args.Args().All() {
		if arg.Span().End >= off {
			if !arg.Name().IsNil() {
				name = arg.Name().Span().Text(src)
			}
			break
		}
		at++
	}
	i := 0
	for p := range m.Params() {
		if name == p.Name() || name == token.TextNone && (i == at || p.Flags()&symbols.Variadic != 0 && at >= i) {
			return i
		}
		i++
	}
	return i
}
