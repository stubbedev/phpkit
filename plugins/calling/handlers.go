package calling

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Form is how code gives what is to run.
type Form uint8

const (
	// IsUnknown is of a value that nothing tells anything of.
	IsUnknown Form = iota
	// InPlace is of a closure, whose code stands there.
	InPlace
	IsMethod
	IsFunction
	// IsClass is of a class or an object without a method.
	IsClass
	// IsName is of a string that names no code, as the alias of something. Target.Function has it.
	IsName
)

// Handler is what is given to run.
type Handler struct {
	Form   Form
	Target Target
	At     ast.Span
	// Certainty tells whether that is what is given.
	Certainty Certainty
	expr      ast.Expr
}

// Handlers gives what an expression gives to run, each of an array.
func (in Reading) Handlers(x ast.Expr) []Handler {
	at := x.Span()
	switch x.Kind() {
	case ast.KindClosure, ast.KindArrowFunction:
		return []Handler{{Form: InPlace, At: at, expr: x}}
	case ast.KindArray:
		items := ast.Narrow[ast.Array](x).Items()
		if pairs := in.pairs(items, at); len(pairs) > 0 {
			return pairs
		}
		var all []Handler
		for _, item := range items.All() {
			if !item.IsNil() && !item.Value().IsNil() {
				all = append(all, in.Handlers(item.Value())...)
			}
		}
		return all
	}
	args := ast.ArgsOf(x.Node())
	if args.CreatesClosure() {
		return in.closed(x)
	}
	if h, ok := in.wrapped(args); ok {
		return []Handler{h}
	}
	t := in.TypeOf(x.ID())
	if t.IsNil() {
		if text, ok := in.File.Text(x); ok {
			return []Handler{in.Named(text, at)}
		}
		return []Handler{{At: at}}
	}
	var all []Handler
	for atom := range t.Atoms() {
		all = append(all, in.ofType(atom, at)...)
	}
	return all
}

// closed gives what a first-class callable is of.
func (in Reading) closed(x ast.Expr) (all []Handler) {
	for _, use := range in.Uses(x.ID()) {
		h := Handler{At: x.Span()}
		if use.Known() && use.Kind == analyzer.UseCallable {
			if h.Form, h.Target = IsMethod, (Target{Class: use.Class, Method: use.Name}); use.Class == token.TextNone {
				h.Form, h.Target = IsFunction, Target{Function: use.Name}
			}
		}
		all = append(all, h)
	}
	return all
}

// wrapped gives the closure that is given to a function which makes something to run of it, as
// queueable(fn () => ...).
func (in Reading) wrapped(args ast.ArgList) (Handler, bool) {
	if args.Args().Len() == 0 {
		return Handler{}, false
	}
	switch x := args.Args().At(0).Value(); x.Kind() {
	case ast.KindClosure, ast.KindArrowFunction:
		return Handler{Form: InPlace, At: x.Span(), expr: x}, true
	}
	return Handler{}, false
}

// pairs reads [Post::class, 'show'] and [$this, 'show']. Each public method may run where nothing
// tells the name.
func (in Reading) pairs(items ast.Nodes[ast.ArrayItem], at ast.Span) (all []Handler) {
	if items.Len() != callablePair || items.At(0).IsNil() || items.At(1).IsNil() || !items.At(0).Key().IsNil() || !items.At(1).Key().IsNil() {
		return nil
	}
	var methods []string
	open := false
	second := items.At(1).Value()
	if text, ok := in.File.Text(second); ok {
		methods = append(methods, text)
	} else {
		for atom := range in.TypeOf(second.ID()).Atoms() {
			if text, ok := atom.StringValue(); ok {
				methods = append(methods, text)
			} else {
				open = open || atom.Kind() == types.KindString || atom.Kind() == types.KindMixed
			}
		}
	}
	if slices.ContainsFunc(methods, func(name string) bool { return !lexer.IsLabel(name) || in.isClass(name) }) {
		return nil
	}
	for _, h := range in.Handlers(items.At(0).Value()) {
		if h.Form != IsClass {
			continue
		}
		certainty := Certain
		if k, ok := in.Class(h.Target.Class); ok && open {
			methods, certainty = named(k, Any), Possible
		}
		for _, method := range methods {
			all = append(all, Handler{Form: IsMethod, Target: Target{Class: h.Target.Class, Method: method}, At: at, Certainty: certainty})
		}
		break
	}
	return all
}

func (in Reading) isClass(name string) bool {
	_, ok := in.Class(name)
	return ok
}

func (in Reading) ofType(t types.Type, at ast.Span) []Handler {
	switch t.Kind() {
	case types.KindStringLit, types.KindClassStringLit:
		text, _ := t.StringValue()
		return []Handler{in.Named(text, at)}
	case types.KindNamed:
		if token.EqualFoldASCII(t.Class(), token.TextClosure) {
			return []Handler{{At: at}}
		}
		all := []Handler{{Form: IsClass, Target: Target{Class: t.Class()}, At: at}}
		if in.Below(t.Class(), token.TextTraversable) {
			for held := range t.Elems() {
				for _, class := range classesOf(held) {
					all = append(all, Handler{Form: IsClass, Target: Target{Class: class}, At: at})
				}
			}
		}
		return all
	case types.KindShape:
		return in.ofShape(t, at)
	case types.KindNull, types.KindTrue, types.KindFalse:
		return nil
	}
	return []Handler{{At: at}}
}

func (in Reading) ofShape(t types.Type, at ast.Span) (all []Handler) {
	var values []types.Type
	for item := range t.Elems() {
		values = append(values, item.Value())
	}
	if len(values) == callablePair {
		if method, ok := values[1].StringValue(); ok && lexer.IsLabel(method) {
			for _, class := range in.ofType(values[0], at) {
				if class.Form == IsClass {
					return []Handler{{Form: IsMethod, Target: Target{Class: class.Target.Class, Method: method}, At: at}}
				}
			}
		}
	}
	for _, value := range values {
		for atom := range value.Atoms() {
			all = append(all, in.ofType(atom, at)...)
		}
	}
	return all
}

// Named gives what a string names: a method, as Class::method and Class@method, a class or a function.
func (in Reading) Named(text string, at ast.Span) Handler {
	text = strings.TrimPrefix(text, token.TextNamespaceSeparator)
	for _, mark := range [...]string{token.TextDoubleColon, methodMark} {
		if class, method, ok := strings.Cut(text, mark); ok && lexer.IsLabel(method) {
			if k, ok := in.Class(class); ok {
				return Handler{Form: IsMethod, Target: Target{Class: k.Name(), Method: method}, At: at}
			}
		}
	}
	if k, ok := in.Class(text); ok {
		return Handler{Form: IsClass, Target: Target{Class: k.Name()}, At: at}
	}
	if fn, ok := in.Declared.Function(text); ok {
		return Handler{Form: IsFunction, Target: Target{Function: fn.Name()}, At: at}
	}
	return Handler{Form: IsName, Target: Target{Function: text}, At: at}
}

// Subjects gives what an expression names: the class of a string or an object, or a name, each of
// an array. One of which nothing is known is Open.
func (in Reading) Subjects(x ast.Expr) []Subject {
	if x.Kind() == ast.KindArray {
		var all []Subject
		for _, item := range ast.Narrow[ast.Array](x).Items().All() {
			if !item.IsNil() && !item.Value().IsNil() {
				all = append(all, in.Subjects(item.Value())...)
			}
		}
		return all
	}
	t := in.TypeOf(x.ID())
	if t.IsNil() {
		if text, ok := in.File.Text(x); ok {
			return []Subject{in.SubjectOf(text)}
		}
		return []Subject{{Open: true}}
	}
	var all []Subject
	for atom := range t.Atoms() {
		all = append(all, in.subject(atom)...)
	}
	for i, one := range all {
		if one == (Subject{Open: true}) {
			if like, ok := in.like(x); ok {
				all[i] = Subject{Name: like, Like: like}
			}
		}
	}
	return all
}

// like gives the pattern of a text of which a part is known, as "save_post_$type".
func (in Reading) like(x ast.Expr) (string, bool) {
	var out strings.Builder
	known := false
	for _, part := range in.Result.Text(x.ID()) {
		if part.Of == 0 && part.Kind == consteval.PartText {
			known = known || part.Text != token.TextNone
			out.WriteString(part.Text)
			continue
		}
		out.WriteString(Any)
	}
	return out.String(), known
}

// SubjectOf gives what a string names: a class of the project, or a name.
func (in Reading) SubjectOf(text string) Subject {
	if k, ok := in.Class(strings.TrimPrefix(text, token.TextNamespaceSeparator)); ok {
		return Subject{Class: k.Name()}
	}
	return Subject{Name: text}
}

func (in Reading) subject(t types.Type) []Subject {
	switch t.Kind() {
	case types.KindStringLit, types.KindClassStringLit:
		text, _ := t.StringValue()
		return []Subject{in.SubjectOf(text)}
	case types.KindEnumCase:
		return []Subject{{Name: in.caseValue(t)}}
	case types.KindNamed:
		return []Subject{{Class: t.Class()}}
	case types.KindShape:
		var all []Subject
		for item := range t.Elems() {
			for atom := range item.Value().Atoms() {
				all = append(all, in.subject(atom)...)
			}
		}
		return all
	case types.KindNull, types.KindTrue, types.KindFalse:
		return nil
	}
	return []Subject{{Open: true}}
}

// caseValue gives the text of a case of an enum, or its name where it has none.
func (in Reading) caseValue(t types.Type) string {
	if k, ok := in.Class(t.Class()); ok && k.Decl().Kind() == symbols.Enum {
		if look, ok := k.Case(t.Name()); ok {
			if text, ok := look.Member().Value().StringValue(); ok {
				return text
			}
		}
	}
	return t.Name()
}
