// Package hints finds what code leaves out that a reader may want to see beside it: the names of
// parameters where a call gives values, and the types that nobody wrote.
package hints

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Kind is what a hint tells, and a set of these when several are asked for.
type Kind uint8

const (
	// ParameterName stands before an argument that does not name what the parameter does itself.
	ParameterName Kind = 1 << iota
	// ParameterType stands before a parameter of a closure without a type.
	ParameterType
	// ReturnType stands behind the parameters of a closure without one.
	ReturnType
	// VariableType stands behind a variable that a value is assigned to.
	VariableType

	Every = ParameterName | ParameterType | ReturnType | VariableType
)

const (
	textParameterName = "parameter name"
	textParameterType = "parameter type"
	textReturnType    = "return type"
	textVariableType  = "variable type"
)

func (k Kind) String() string {
	switch k {
	case ParameterName:
		return textParameterName
	case ParameterType:
		return textParameterType
	case ReturnType:
		return textReturnType
	case VariableType:
		return textVariableType
	}
	return token.TextNone
}

// Hint is one text to show at an offset. Text is a name, with ... before that of a variadic
// parameter, or a type. Of is the function or method that has the parameter of a ParameterName.
type Hint struct {
	At   uint32
	Kind Kind
	Text string
	Of   session.Symbol
}

// Of gives the hints of some kinds in a part of a file. The Inspection is one that knows Uses. It
// tells of no type that is not known, and names no parameter where a call may run several functions.
func Of(in session.Declarations, seen session.Inspection, within ast.Span, kinds Kind) []Hint {
	r := &reader{seen: seen, in: in, kinds: kinds}
	ast.Walk(seen.Tree.Program(), func(n ast.Node) bool {
		if n.Span().End <= within.Start || n.Span().Start >= within.End {
			return false
		}
		r.enter(n)
		return true
	})
	return r.found
}

type reader struct {
	seen  session.Inspection
	in    session.Declarations
	kinds Kind
	found []Hint
}

func (r *reader) enter(n ast.Node) {
	switch n.Kind() {
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindNew:
		if r.kinds&ParameterName != 0 {
			r.arguments(n)
		}
	case ast.KindClosure:
		f := ast.Narrow[ast.Closure](n)
		r.closure(n, f.Attrs(), f.ReturnType(), f.Body().Span().Start)
	case ast.KindArrowFunction:
		f := ast.Narrow[ast.ArrowFunction](n)
		r.closure(n, f.Attrs(), f.ReturnType(), f.Body().Span().Start)
	case ast.KindAssign:
		if a := ast.Narrow[ast.Assign](n); a.Target().Kind() == ast.KindVariable {
			r.typed(VariableType, a.Target().Span().End, r.seen.TypeOf(n.ID()))
		}
	}
}

func (r *reader) typed(kind Kind, at uint32, t types.Type) {
	if r.kinds&kind != 0 && !t.IsNil() && t.Kind() != types.KindMixed {
		r.found = append(r.found, Hint{At: at, Kind: kind, Text: t.Describe()})
	}
}

func (r *reader) closure(n ast.Node, attrs ast.Nodes[ast.AttributeGroup], written ast.Type, body uint32) {
	t := r.seen.TypeOf(n.ID())
	if t.IsNil() || t.Kind() != types.KindCallable {
		return
	}
	params := ast.ParamsOf(n)
	if written.IsNil() {
		from := n.Span().Start
		if attrs.Len() > 0 {
			from = attrs.At(attrs.Len() - 1).Span().End
		}
		if params.Len() > 0 {
			from = params.At(params.Len() - 1).Span().End
		}
		if at, ok := r.closing(ast.Span{Start: from, End: body}); ok {
			r.typed(ReturnType, at, t.Return())
		}
	}
	i := 0
	for known := range t.Elems() {
		if i == params.Len() {
			break
		}
		if param := params.At(i); param.Type().IsNil() {
			r.typed(ParameterType, param.Span().Start, known.ParamType())
		}
		i++
	}
}

// closing gives where the first parenthesis ends that is closed in a part of the code.
func (r *reader) closing(within ast.Span) (uint32, bool) {
	if within.End < within.Start {
		return 0, false
	}
	for _, t := range lexer.LexCode(within.Text(r.seen.Src), r.seen.Tree.Version) {
		if t.Kind == token.RightParen {
			return within.Start + t.End, true
		}
	}
	return 0, false
}

func (r *reader) arguments(call ast.Node) {
	args, callees := ast.ArgsOf(call).Args(), r.seen.Callees(call.ID())
	if args.Len() == 0 || len(callees) != 1 {
		return
	}
	of := session.SymbolCalled(callees[0])
	m, ok := of.Member(r.in)
	if !ok {
		return
	}
	params := slices.Collect(m.Params())
	for i, arg := range args.All() {
		if !arg.Name().IsNil() || arg.Unpack() || arg.Placeholder() || i >= len(params) {
			return
		}
		name := params[i].Name()
		if names(arg.Value().Span().Text(r.seen.Src), name) {
			continue
		}
		if params[i].Flags()&symbols.Variadic != 0 {
			name = token.TextEllipsis + name
		}
		r.found = append(r.found, Hint{At: arg.Span().Start, Kind: ParameterName, Text: name, Of: of})
	}
}

const (
	underscore = string(rune(token.CharUnderscore))
	emptyCall  = token.TextLeftParen + token.TextRightParen
)

var signs = strings.NewReplacer(underscore, token.TextNone, token.TextVariablePrefix, token.TextNone, emptyCall, token.TextNone)

// names tells whether an argument ends with the name of the parameter already, as $user->lastName()
// does for $last_name.
func names(argument, parameter string) bool {
	return token.HasSuffixFold(signs.Replace(argument), signs.Replace(parameter))
}
