package calling

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// Parameter is one of an attribute, by its position and its name. Without a name there is none.
type Parameter struct {
	At   int
	Name string
}

// Marking is an attribute by which a framework runs the method that it is on, or one of the class
// that it is on.
type Marking struct {
	Kind      Kind
	Attribute string
	// On has what makes it run, or else that is what the first parameter of the method takes where
	// Taken is set.
	On    Parameter
	Taken bool
	// Method names the method that runs, if it is not the one that the attribute is on. Of a class it
	// is one of the Methods where that is not given.
	Method  Parameter
	Methods Methods
	// Named gives the name of the method for a subject, where nothing else tells it.
	Named func(subject string) string
	// Subject gives the name that stands for one, as that of a command without its aliases.
	Subject func(string) string
}

// marked finds what the attributes of a class and its methods have a framework run.
func (f *fileReader) marked(n ast.Node) {
	decl, ok := symbols.ClassDeclOf(n)
	if !ok || len(f.marking) == 0 {
		return
	}
	name, ok := f.File.Declared(decl)
	if !ok {
		return
	}
	k, ok := f.Class(name)
	if !ok {
		return
	}
	f.marks(k, token.TextNone, decl.Attrs)
	for _, member := range decl.Members.All() {
		if m, ok := ast.As[ast.Method](member); ok {
			f.marks(k, m.Name().Span().Text(f.Src), m.Attrs())
		}
	}
}

func (f *fileReader) marks(k codex.Class, method string, groups ast.Nodes[ast.AttributeGroup]) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			r, ok := f.Names.Lookup(a.Name().ID())
			if !ok {
				continue
			}
			for i := range f.marking {
				if f.Below(r.Name, f.marking[i].Attribute) {
					f.mark(k, method, a, &f.marking[i])
				}
			}
		}
	}
}

func (f *fileReader) mark(k codex.Class, method string, a ast.Attribute, rule *Marking) {
	var subjects []Subject
	if x, ok := f.passed(a, rule.On); ok {
		subjects = f.Subjects(x)
	}
	methods := []string{method}
	if x, ok := f.passed(a, rule.Method); ok {
		text, ok := f.File.Text(x)
		if !ok {
			f.found.Miss(Gap{Kind: rule.Kind, At: x.Span(), Why: analyzer.UnknownCallable})
			return
		}
		methods[0] = text
	} else if method == token.TextNone {
		methods = rule.Methods.Of(k)
		if rule.Named != nil && len(subjects) == 1 {
			methods = append(Methods{Each: []string{rule.Named(subjects[0].String())}}.Of(k), methods...)
		}
	}
	for _, name := range methods {
		target := Target{Class: k.Name(), Method: name}
		on := subjects
		if len(on) == 0 && rule.Taken {
			on = f.taken(Handler{Form: IsMethod, Target: target})
		}
		if len(on) == 0 {
			on = []Subject{{}}
		}
		for _, one := range on {
			if rule.Subject != nil {
				one.Name = rule.Subject(one.Name)
			}
			f.found.Run(Call{Kind: rule.Kind, On: one, Runs: target, At: a.Span(), Itself: true})
		}
	}
}

func (in Reading) passed(a ast.Attribute, p Parameter) (ast.Expr, bool) {
	if p.Name == token.TextNone {
		return ast.Expr{}, false
	}
	return a.Args().Find(p.At, p.Name, in.Src)
}

// hooks finds the methods and properties that a class has in place of one of a framework, which may
// call or read it.
func (f *fileReader) hooks(class codex.ClassLike, k codex.Class) {
	if len(f.namespaces) == 0 || f.isOwn(k.Name()) {
		return
	}
	known := map[Target]struct{}{}
	for _, call := range f.found.Calls {
		known[call.Runs] = struct{}{}
	}
	for look := range k.Members() {
		if kind := look.Member().Kind(); kind != symbols.Method && kind != symbols.Property || look.Abstract() || look.Visibility() == symbols.Private || f.isOwn(look.Declaring().Name()) || token.EqualFoldASCII(look.Name(), token.TextConstructor) {
			continue
		}
		target := Target{Class: k.Name(), Method: look.Name()}
		if look.Member().Kind() == symbols.Property {
			target = Target{Class: k.Name(), Property: look.Name()}
		}
		if _, told := known[target]; told {
			continue
		}
		if f.overrides(k, look) {
			hook := Call{Kind: Hook, Runs: target, At: class.NameSpan(), Certainty: Possible}
			f.found.Run(hook)
			hook.Itself = true
			f.found.Run(hook)
		}
	}
}

// overrides tells whether a member stands in place of one of the framework.
func (f *fileReader) overrides(k codex.Class, look codex.Lookup) bool {
	if look.Member().Kind() == symbols.Property {
		for above := range k.Ancestors() {
			if of, ok := f.Class(above.Name()); ok && f.isOwn(above.Name()) {
				if _, has := of.Property(look.Name()); has {
					return true
				}
			}
		}
		return false
	}
	for over := range look.Overridden() {
		if f.isOwn(over.Declaring().Name()) {
			return true
		}
	}
	return false
}

// MayTrigger tells whether the framework itself may trigger what is registered for a subject: a name,
// as that of an event, or a class of its own.
func (r *Reader) MayTrigger(kind Kind, on Subject) bool {
	return kind == Event && on != Subject{} && (on.Class == token.TextNone || r.isOwn(on.Class))
}

func (r *Reader) isOwn(class string) bool {
	return slices.ContainsFunc(r.namespaces, func(namespace string) bool { return token.HasPrefixFold(class, namespace) })
}

// Method gives the method that a text of a configuration names, as Class::method, or the First of a
// class that it names alone.
func Method(text, alone string) (Target, bool) {
	text = strings.TrimPrefix(text, token.TextNamespaceSeparator)
	for _, mark := range [...]string{token.TextDoubleColon, methodMark} {
		if class, method, ok := strings.Cut(text, mark); ok {
			return Target{Class: class, Method: method}, lexer.IsLabel(method)
		}
	}
	return Target{Class: text, Method: alone}, text != token.TextNone
}

// Methods gives the methods that the classes of the file declare, with the name of the class.
func (in Reading) Methods() iter.Seq2[string, ast.Method] {
	return func(yield func(string, ast.Method) bool) {
		more := true
		ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
			decl, ok := symbols.ClassDeclOf(n)
			if !ok {
				return more
			}
			if class, ok := in.File.Declared(decl); ok {
				for _, member := range decl.Members.All() {
					if m, ok := ast.As[ast.Method](member); ok && more {
						more = yield(class, m)
					}
				}
			}
			return more
		})
	}
}
