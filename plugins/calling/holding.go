package calling

import (
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// property reads what the defaults of a declaration hold.
func (f *fileReader) properties(p ast.Property) {
	for _, item := range p.Items().All() {
		if !item.Default().IsNil() {
			f.held(f.Variable(item.Var()), item.Default(), item.Span())
		}
	}
}

// assigned reads what is put in a property of the object itself, as $this->listen[Paid::class] = ...
func (f *fileReader) assigned(as ast.Assign) {
	target, key := as.Target(), ast.Expr{}
	for target.Kind() == ast.KindArrayDimFetch {
		index := ast.Narrow[ast.ArrayDimFetch](target)
		target, key = index.Array(), index.Dim()
	}
	fetch, ok := ast.As[ast.PropertyFetch](target)
	if !ok || !f.IsThis(fetch.Object()) {
		return
	}
	name := f.Identifier(fetch.Name())
	switch {
	case !f.mayHold(name):
	case target == as.Target():
		f.held(name, as.Value(), as.Span())
	default:
		f.holds(name, key, as.Value(), as.Span())
	}
}

// method reads what a method returns or yields.
func (f *fileReader) method(m ast.Method) {
	name := m.Name().Span().Text(f.Src)
	if m.Body().IsNil() || !f.mayHold(name) {
		return
	}
	for x := range Returned(m.Body().Node()) {
		f.held(name, x, m.Span())
	}
	ast.Walk(m.Body().Node(), func(n ast.Node) bool {
		if yield, ok := ast.As[ast.Yield](n); ok && !yield.Value().IsNil() {
			f.holds(name, yield.Key(), yield.Value(), m.Span())
		}
		return !ownScope(n)
	})
}

// Returned gives what the body of a function returns.
func Returned(body ast.Node) func(yield func(ast.Expr) bool) {
	return func(yield func(ast.Expr) bool) {
		more := true
		ast.Walk(body, func(n ast.Node) bool {
			if ret, ok := ast.As[ast.Return](n); ok && more && !ret.Value().IsNil() {
				more = yield(ret.Value())
			}
			return more && !ownScope(n)
		})
	}
}

// ownScope tells whether a node has code that returns for itself.
func ownScope(n ast.Node) bool {
	if _, class := symbols.ClassDeclOf(n); class {
		return true
	}
	switch n.Kind() {
	case ast.KindFunctionDecl, ast.KindClosure, ast.KindArrowFunction:
		return true
	}
	return false
}

func (f *fileReader) mayHold(member string) bool {
	return slices.ContainsFunc(f.holding, func(h Holding) bool { return h.has(member) })
}

func (h Holding) has(member string) bool {
	return slices.ContainsFunc(h.Members, func(name string) bool { return token.EqualFoldASCII(name, member) })
}

func (f *fileReader) held(member string, x ast.Expr, at ast.Span) {
	if f.mayHold(member) {
		for key, value := range entries(x) {
			f.holds(member, key, value, at)
		}
	}
}

// entries gives what an expression has the keys and values of: an array, or one that is merged with
// others by a call. The key is nil where none is written.
func entries(x ast.Expr) func(yield func(key, value ast.Expr) bool) {
	return func(yield func(key, value ast.Expr) bool) {
		if array, ok := ast.As[ast.Array](x); ok {
			for _, item := range array.Items().All() {
				if !item.IsNil() && !item.Value().IsNil() && !yield(item.Key(), item.Value()) {
					return
				}
			}
			return
		}
		merged := false
		for _, arg := range ast.ArgsOf(x.Node()).Args().All() {
			if array, ok := ast.As[ast.Array](arg.Value()); ok {
				merged = true
				entries(array.Expr())(yield)
			}
		}
		if !merged {
			yield(ast.Expr{}, x)
		}
	}
}

func (f *fileReader) holds(member string, key, value ast.Expr, at ast.Span) {
	class, _ := f.Scan.Around(at.Start)
	k, ok := f.Class(class.Name())
	for i := range f.holding {
		h := &f.holding[i]
		if !ok || !h.has(member) || h.Base != token.TextNone && !k.Extends(h.Base) {
			continue
		}
		rule := &Registering{Kind: h.Kind, Methods: h.Methods, Named: h.Named}
		if h.Own {
			subjects, handler := f.keyed(rule, h.On, key, value)
			f.own(k, h.Kind, subjects, handler)
			continue
		}
		f.entry(rule, h.On, key, value, Certain)
	}
}

// keyed gives the subjects of an entry and what is to run.
func (f *fileReader) keyed(rule *Registering, on Keys, key, value ast.Expr) ([]Subject, ast.Expr) {
	if key.IsNil() {
		return []Subject{{}}, value
	}
	switch on {
	case IsHandler:
		return []Subject{{}}, key
	case IsSubject:
		return f.Subjects(key), value
	case IsClassOfHandler:
		rule.By = OfHandler
		return f.Subjects(key), value
	}
	return []Subject{{}}, value
}

func (f *fileReader) entry(rule *Registering, on Keys, key, value ast.Expr, certainty Certainty) {
	subjects, handler := f.keyed(rule, on, key, value)
	for _, one := range f.Handlers(handler) {
		f.registered(one, subjects, rule, certainty)
	}
}

// own has the methods of a class run that it names itself, as 'onOrder' or ['onOrder', 10].
func (f *fileReader) own(k codex.Class, kind Kind, subjects []Subject, names ast.Expr) {
	for _, h := range f.Handlers(names) {
		target, ok := h.Target, h.Form == IsMethod
		if h.Form == IsName || h.Form == IsFunction {
			if !lexer.IsLabel(h.Target.Function) {
				continue
			}
			target, ok = Target{Class: k.Name(), Method: h.Target.Function}, true
		}
		if !ok {
			if h.Form == IsUnknown {
				f.found.Miss(Gap{Kind: kind, At: h.At, Why: analyzer.UnknownCallable})
			}
			continue
		}
		if _, has := k.Method(target.Method); !has && h.Form != IsMethod {
			continue
		}
		for _, on := range subjects {
			f.found.Run(Call{Kind: kind, On: on, Runs: target, At: h.At})
		}
	}
}
