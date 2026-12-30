// Package highlight tells what each part of a file is, for a reader to see it in colors: which name
// is a class and which an interface, what is a parameter, what is deprecated.
package highlight

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type Kind uint8

const (
	// Namespace is what stands before the last part of a name.
	Namespace Kind = iota
	Class
	Interface
	Trait
	Enum
	Function
	Constant
	Method
	Property
	ClassConstant
	EnumCase
	// Parameter is of one where it is declared and used, and of the name of an argument.
	Parameter
	Variable
	Label
	// Those from here on only All gives.
	Keyword
	Comment
	DocComment
	String
	Number
	Operator
	Kinds
)

const (
	textNamespace     = "namespace"
	textConstant      = "constant"
	textMethod        = "method"
	textProperty      = "property"
	textClassConstant = "class constant"
	textEnumCase      = "enum case"
	textParameter     = "parameter"
	textVariable      = "variable"
	textLabel         = "label"
	textKeyword       = "keyword"
	textComment       = "comment"
	textDocComment    = "doc comment"
	textNumber        = "number"
	textOperator      = "operator"
)

var kindTexts = [Kinds]string{
	Namespace: textNamespace, Class: token.TextClass, Interface: token.TextInterface, Trait: token.TextTrait, Enum: token.TextEnum,
	Function: token.TextFunction, Constant: textConstant, Method: textMethod, Property: textProperty, ClassConstant: textClassConstant,
	EnumCase: textEnumCase, Parameter: textParameter, Variable: textVariable, Label: textLabel, Keyword: textKeyword, Comment: textComment,
	DocComment: textDocComment, String: token.TextString, Number: textNumber, Operator: textOperator,
}

func (k Kind) String() string { return kindTexts[k] }

// Modifiers are what is told of a name besides its kind.
type Modifiers uint8

const (
	// Declared is of the name in its declaration.
	Declared Modifiers = 1 << iota
	Readonly
	Static
	Abstract
	Deprecated
	// Builtin is of what PHP itself or an extension declares.
	Builtin
	modifiers = iota
)

const (
	textDeclared     = "declared"
	textDeprecated   = "deprecated"
	textBuiltin      = "builtin"
	textBetweenFlags = " "
)

var modifierTexts = [modifiers]string{textDeclared, token.TextReadonly, token.TextStatic, token.TextAbstract, textDeprecated, textBuiltin}

func (m Modifiers) String() string {
	var set []string
	for i, text := range modifierTexts {
		if m&(1<<i) != 0 {
			set = append(set, text)
		}
	}
	return strings.Join(set, textBetweenFlags)
}

// Token is one part of a file.
type Token struct {
	Span      ast.Span
	Kind      Kind
	Modifiers Modifiers
}

// Names gives what the names of a part of a file stand for, in their order. The Inspection is one
// that knows Uses.
func Names(in session.Declarations, seen session.Inspection, within ast.Span) []Token {
	r := &reader{seen: seen, in: in, within: within}
	ast.Walk(seen.Tree.Program(), r.enter)
	return r.sorted()
}

// All gives the names with the keywords, comments, texts, numbers and operators around them, for
// a reader that knows nothing of PHP. No two of them overlap.
func All(in session.Declarations, seen session.Inspection, within ast.Span) []Token {
	named := Names(in, seen, within)
	r := &reader{seen: seen, within: within, found: slices.Clip(named)}
	for _, t := range seen.Tree.Tokens(nil, seen.Src) {
		for len(named) > 0 && named[0].Span.End <= t.Start {
			named = named[1:]
		}
		if len(named) > 0 && named[0].Span.Start < t.End {
			continue
		}
		if kind, ok := kindOf(t.Kind); ok {
			r.add(ast.Span{Start: t.Start, End: t.End}, kind, 0)
		}
	}
	return r.sorted()
}

func kindOf(k token.Kind) (Kind, bool) {
	switch k {
	case token.Comment:
		return Comment, true
	case token.DocComment:
		return DocComment, true
	case token.ConstantString, token.EncapsedAndWhitespace:
		return String, true
	case token.IntegerLiteral, token.FloatLiteral:
		return Number, true
	}
	if k.IsKeyword() {
		return Keyword, true
	}
	return Operator, k.IsOperator()
}

type reader struct {
	seen   session.Inspection
	in     session.Declarations
	within ast.Span
	// codes are the functions around the node that is looked at.
	codes []ast.Node
	found []Token
}

func (r *reader) add(at ast.Span, is Kind, m Modifiers) {
	if at.Start < at.End && at.Start < r.within.End && at.End > r.within.Start {
		r.found = append(r.found, Token{at, is, m})
	}
}

// sorted leaves out what is within another token.
func (r *reader) sorted() []Token {
	slices.SortStableFunc(r.found, func(x, y Token) int { return cmp.Compare(x.Span.Start, y.Span.Start) })
	var end uint32
	return slices.DeleteFunc(r.found, func(t Token) bool {
		if t.Span.Start < end {
			return true
		}
		end = t.Span.End
		return false
	})
}

func documented(doc codex.DocFlags, file *codex.File) (m Modifiers) {
	if doc&codex.Deprecated != 0 {
		m |= Deprecated
	}
	if (session.Location{Path: file.Path()}).Builtin() {
		m |= Builtin
	}
	return m
}

func flagged(f symbols.Flags) (m Modifiers) {
	if f&symbols.Static != 0 {
		m |= Static
	}
	if f&symbols.Readonly != 0 {
		m |= Readonly
	}
	if f&symbols.Abstract != 0 {
		m |= Abstract
	}
	return m
}

var classKinds = map[symbols.ClassKind]Kind{symbols.Class: Class, symbols.Interface: Interface, symbols.Trait: Trait, symbols.Enum: Enum}

func (r *reader) class(at ast.Span, name string, m Modifiers) {
	k, ok := r.in.Class(name)
	if !ok {
		r.add(at, Class, m)
		return
	}
	d := k.Decl()
	r.add(at, classKinds[d.Kind()], m|documented(d.Doc(), d.File())|flagged(d.Flags()&symbols.Abstract))
}

func (r *reader) resolved(at ast.Span, of names.Resolved) {
	text := at.Text(r.seen.Src)
	if last := lexer.LastSegment(text); len(last) < len(text) {
		cut := at.End - uint32(len(last))
		r.add(ast.Span{Start: at.Start, End: cut - 1}, Namespace, 0)
		at.Start = cut
	}
	switch of.Symbol {
	case names.Class:
		r.class(at, of.Name, 0)
	case names.Function:
		var m Modifiers
		if fn, ok := r.in.Function(of.Name); ok {
			m = documented(fn.Doc(), fn.File())
		} else if fn, ok := r.in.Function(of.Effective()); ok {
			m = documented(fn.Doc(), fn.File())
		}
		r.add(at, Function, m)
	case names.Constant:
		var m Modifiers
		if c, ok := r.in.Constant(of.Name); ok {
			m = documented(c.Doc(), c.File())
		} else if c, ok := r.in.Constant(of.Effective()); ok {
			m = documented(c.Doc(), c.File())
		}
		r.add(at, Constant, m)
	}
}

func (r *reader) enter(n ast.Node) bool {
	if n.Span().End <= r.within.Start || n.Span().Start >= r.within.End {
		return false
	}
	switch n.Kind() {
	case ast.KindName:
		if of, ok := r.seen.Names.Lookup(n.ID()); ok {
			r.resolved(n.Span(), of)
		}
	case ast.KindVariable:
		r.variable(ast.Narrow[ast.Variable](n))
	case ast.KindMethodCall, ast.KindStaticCall:
		r.member(n, Method)
	case ast.KindPropertyFetch:
		r.member(n, Property)
	case ast.KindStaticPropertyFetch:
		fetch := ast.Narrow[ast.StaticPropertyFetch](n)
		ast.Walk(fetch.Class(), r.enter)
		if name := fetch.Name(); name.Kind() == ast.KindVariable {
			r.add(name.Span(), Property, Static)
		} else {
			ast.Walk(name, r.enter)
		}
		return false
	case ast.KindClassConstFetch:
		r.constant(ast.Narrow[ast.ClassConstFetch](n))
	case ast.KindConst:
		for _, item := range ast.Narrow[ast.Const](n).Items().All() {
			r.add(item.Name().Span(), Constant, Declared)
		}
	case ast.KindArg:
		if name := ast.Narrow[ast.Arg](n).Name(); !name.IsNil() {
			r.add(name.Span(), Parameter, 0)
		}
	case ast.KindLabel:
		r.add(ast.Narrow[ast.Label](n).Name().Span(), Label, Declared)
	case ast.KindGoto:
		r.add(ast.Narrow[ast.Goto](n).Label().Span(), Label, 0)
	case ast.KindProgram:
		r.declared()
	case ast.KindFunctionDecl, ast.KindMethod, ast.KindPropertyHook, ast.KindClosure, ast.KindArrowFunction:
		r.codes = append(r.codes, n)
	}
	return true
}

func (r *reader) member(n ast.Node, is Kind) {
	_, name, static := ast.MemberAccess(n)
	if name.IsNil() || name.Kind() != ast.KindIdentifierExpr {
		return
	}
	var m Modifiers
	if static {
		m = Static
	}
	for _, use := range r.seen.Uses(n.ID()) {
		if of, ok := use.Declared(r.in); ok {
			m |= documented(of.Member.Doc(), of.Member.File())
		}
	}
	r.add(name.Span(), is, m)
}

func (r *reader) constant(fetch ast.ClassConstFetch) {
	name := fetch.Name()
	if name.Kind() != ast.KindIdentifierExpr {
		return
	}
	is := ClassConstant
	if token.EqualFoldASCII(name.Span().Text(r.seen.Src), token.TextClass) {
		is = Keyword
	}
	for _, use := range r.seen.Uses(fetch.ID()) {
		if k, ok := r.in.Class(use.Class); ok {
			if _, isCase := k.Case(use.Name); isCase {
				is = EnumCase
			}
		}
	}
	r.add(name.Span(), is, 0)
}

var declaredKinds = map[symbols.MemberKind]Kind{symbols.Method: Method, symbols.Property: Property, symbols.Constant: ClassConstant, symbols.Case: EnumCase}

// declared gives the names of the declarations of the file. A property that is a parameter too is
// shown as that.
func (r *reader) declared() {
	for k := range r.seen.Scan.Classes() {
		if _, _, anonymous := codex.ParseAnonymousClassName(k.Name()); !anonymous {
			r.class(k.NameSpan(), k.Name(), Declared)
		}
		for m := range k.Members(codex.Unnoted{}) {
			if m.Origin() == codex.Declared && m.Flags()&symbols.Promoted == 0 {
				r.add(m.NameSpan(), declaredKinds[m.Kind()], Declared|flagged(m.Flags())|documented(m.Doc(), m.File()))
			}
		}
	}
	for fn := range r.seen.Scan.Functions() {
		r.add(fn.NameSpan(), Function, Declared|documented(fn.Doc(), fn.File()))
	}
}

func (r *reader) variable(v ast.Variable) {
	at := v.Span()
	for len(r.codes) > 0 && !r.codes[len(r.codes)-1].Span().Covers(at) {
		r.codes = r.codes[:len(r.codes)-1]
	}
	name := ast.VariableName(r.seen.Src, v)
	switch {
	case name == token.TextThis:
		r.add(at, Variable, Readonly)
	case r.isParameter(name):
		r.add(at, Parameter, 0)
	default:
		r.add(at, Variable, 0)
	}
}

// isParameter looks into the code around an arrow function too, whose variables it has.
func (r *reader) isParameter(name string) bool {
	for _, code := range slices.Backward(r.codes) {
		for _, p := range ast.ParamsOf(code).All() {
			if ast.VariableName(r.seen.Src, p.Var()) == name {
				return true
			}
		}
		if code.Kind() != ast.KindArrowFunction {
			return false
		}
	}
	return false
}
