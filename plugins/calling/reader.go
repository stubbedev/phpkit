package calling

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	methodMark   = "@"
	callablePair = codex.CallablePairItems
)

// methodDot stands between the name that an object has and that of its method.
const methodDot = "."

// Reader reads files by the rules of all plugins.
type Reader struct {
	registering map[string][]*Registering
	triggering  map[string][]*Triggering
	starters    map[string]struct{}
	// anyStarts tells that some class has code run by whatever method is called on it.
	anyStarts bool
	// gives tells that some class has code run where a call gives an object of it.
	gives       bool
	conventions []Convention
	holding     []Holding
	hidden      []Hidden
	marking     []Marking
	namespaces  []string
	wraps       bool
	code        []Code
	files       []Files
	containers  []Container
	behind      []func(codex.Class) []string
	// kinds are those that some rule is of.
	kinds [NumKinds]bool
}

// NewReader takes in the rules of plugins.
func NewReader(rules []Rules) *Reader {
	r := &Reader{registering: map[string][]*Registering{}, triggering: map[string][]*Triggering{}, starters: map[string]struct{}{}}
	for _, one := range rules {
		for i := range one.Registering {
			for _, name := range one.Registering[i].Functions {
				key := token.ToLowerASCII(name)
				r.registering[key] = append(r.registering[key], &one.Registering[i])
			}
		}
		for i := range one.Triggering {
			for _, name := range one.Triggering[i].Functions {
				key := token.ToLowerASCII(name)
				r.triggering[key] = append(r.triggering[key], &one.Triggering[i])
			}
		}
		for _, c := range one.Conventions {
			r.gives = r.gives || c.Start == ByGiving
			for _, name := range c.Starters {
				r.anyStarts = r.anyStarts || name == Any
				r.starters[token.ToLowerASCII(name)] = struct{}{}
			}
		}
		r.conventions = append(r.conventions, one.Conventions...)
		r.holding = append(r.holding, one.Holding...)
		r.hidden = append(r.hidden, one.Hidden...)
		r.marking = append(r.marking, one.Marking...)
		r.wraps = r.wraps || one.Wraps
		r.kinds[Extension] = r.kinds[Extension] || one.Wraps
		r.namespaces = append(r.namespaces, one.Own...)
		r.code = append(r.code, one.Code...)
		r.files = append(r.files, one.Files...)
		if one.Container.Makes != nil || one.Container.Fills != nil {
			r.containers = append(r.containers, one.Container)
		}
		if one.Behind != nil {
			r.behind = append(r.behind, one.Behind)
		}
		for _, rule := range one.Registering {
			r.kinds[rule.Kind] = true
		}
		for _, rule := range one.Holding {
			r.kinds[rule.Kind] = true
		}
		for _, rule := range one.Marking {
			r.kinds[rule.Kind] = true
		}
	}
	return r
}

// IsEmpty tells that no plugin has any rule, so that there is nothing to read.
func (r *Reader) IsEmpty() bool {
	return len(r.registering)+len(r.triggering)+len(r.conventions)+len(r.holding)+len(r.hidden)+len(r.marking)+len(r.namespaces)+len(r.code)+len(r.files)+len(r.containers) == 0
}

// Files gives the rules for files that are no PHP.
func (r *Reader) Files() []Files { return r.files }

// Read gives what a file registers and triggers.
func (r *Reader) Read(in Reading) Found {
	in.behind = r.behind
	f := fileReader{Reader: r, Reading: in, written: map[ast.NodeID]writing{}}
	f.classes()
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		f.node(n)
		return true
	})
	for _, code := range r.code {
		if code.In(in.Name, in.Src) {
			code.Read(in, &f.found)
		}
	}
	for class := range in.Scan.Classes() {
		if k, ok := in.Class(class.Name()); ok && (isMade(k) || class.Kind() == symbols.Enum) {
			f.hooks(class, k)
		}
	}
	return f.found
}

type writing uint8

const (
	writes writing = iota + 1
	readsAndWrites
)

type fileReader struct {
	*Reader
	Reading
	found Found
	// written are the targets of assignments.
	written map[ast.NodeID]writing
}

// Class gives a class of the project by its name.
func (in Reading) Class(name string) (codex.Class, bool) { return in.Declared.Class(name) }

// Below tells whether a class is or extends another, or uses the trait.
func (in Reading) Below(class, base string) bool { return below(in.Declared, class, base) }

func below(cb *codex.Codebase, class, base string) bool {
	k, ok := cb.Class(class)
	return token.EqualFoldASCII(class, base) || ok && k.Extends(base)
}

// Of gives the methods of a class that run. One that is abstract does not.
func (m Methods) Of(k codex.Class) (run []string) {
	for _, name := range m.First {
		if run = named(k, name); len(run) > 0 {
			break
		}
	}
	for _, name := range m.Each {
		for _, method := range named(k, name) {
			if !slices.Contains(run, method) {
				run = append(run, method)
			}
		}
	}
	return run
}

func isPattern(name string) bool { return strings.Contains(name, Any) }

func named(k codex.Class, name string) (methods []string) {
	if !isPattern(name) {
		if look, ok := k.Method(name); ok && !look.Abstract() {
			methods = append(methods, look.Name())
		}
		return methods
	}
	pattern := token.ToLowerASCII(name)
	start, _, _ := strings.Cut(pattern, Any)
	for look := range k.MethodsStarting(start) {
		if (look.Visibility() == symbols.Public || name != Any && look.Visibility() == symbols.Protected) && !look.Abstract() && fits(pattern, token.ToLowerASCII(look.Name())) {
			methods = append(methods, look.Name())
		}
	}
	slices.Sort(methods)
	return methods
}

// classes finds what conventions say of the classes of the file.
func (f *fileReader) classes() {
	if len(f.conventions) == 0 {
		return
	}
	for class := range f.Scan.Classes() {
		k, ok := f.Class(class.Name())
		if !ok || !isMade(k) {
			continue
		}
		for _, c := range f.conventions {
			if c.Start != ByItself && c.Start != ByParameter || !f.follows(k, c) {
				continue
			}
			for _, method := range c.Methods.Of(k) {
				look, _ := k.Method(method)
				if slices.ContainsFunc(c.Methods.Each, isPattern) && f.isOwn(look.Declaring().Name()) {
					continue
				}
				call := Call{Kind: c.Kind, On: c.On, Runs: Target{Class: k.Name(), Method: method}, At: class.NameSpan(), Itself: true, Certainty: c.Certainty}
				if c.Start == ByItself {
					f.found.Run(call)
					continue
				}
				for on := range f.firstParameter(look) {
					call.On = Subject{Class: on}
					f.found.Run(call)
				}
			}
		}
	}
}

func isMade(k codex.Class) bool {
	return k.Decl().Kind() == symbols.Class && k.Decl().Flags()&symbols.Abstract == 0
}

func (in Reading) follows(k codex.Class, c Convention) bool {
	if c.Within != token.TextNone && !strings.HasPrefix(k.Decl().File().Path(), c.Within) {
		return false
	}
	if c.Base != token.TextNone && !k.Extends(c.Base) || slices.ContainsFunc(c.Except, k.Extends) {
		return false
	}
	if c.Attribute == token.TextNone {
		return true
	}
	for a := range k.Decl().Attributes() {
		if in.Below(a.Name(), c.Attribute) {
			return true
		}
	}
	return false
}

func (f *fileReader) firstParameter(look codex.Lookup) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for p := range look.Params() {
			for atom := range p.Type().Atoms() {
				if atom.Kind() == types.KindNamed && !yield(atom.Class()) {
					return
				}
			}
			return
		}
	}
}

func (f *fileReader) node(n ast.Node) {
	f.marked(n)
	switch n.Kind() {
	case ast.KindNew:
		classes := classesOf(f.TypeOf(n.ID()))
		f.makesObject(n.Span(), classes, ByMaking)
		f.meets(Event, classes, n.Span(), Possible)
	case ast.KindThrow:
		thrown := f.TypeOf(ast.Narrow[ast.Throw](n).Operand().ID())
		f.meets(Error, classesOf(thrown), n.Span(), Certain)
		if isOpen(thrown) && f.kinds[Error] {
			f.found.Trigger(Trigger{Kind: Error, On: Subject{Open: true}, At: n.Span(), Certainty: ByName})
		}
	case ast.KindAssign:
		as := ast.Narrow[ast.Assign](n)
		if as.Op() == token.Equals {
			f.written[as.Target().ID()] = writes
		} else {
			f.written[as.Target().ID()] = readsAndWrites
		}
		f.assigned(as)
	case ast.KindParam:
		f.parameter(ast.Narrow[ast.Param](n))
	case ast.KindPropertyFetch:
		f.property(ast.Narrow[ast.PropertyFetch](n))
	case ast.KindCall, ast.KindMethodCall, ast.KindStaticCall:
		f.call(n)
	case ast.KindProperty:
		f.properties(ast.Narrow[ast.Property](n))
	case ast.KindMethod:
		f.method(ast.Narrow[ast.Method](n))
	case ast.KindAttribute:
		f.attribute(ast.Narrow[ast.Attribute](n))
	}
}

// meets has what is registered for some classes run.
func (f *fileReader) meets(kind Kind, classes []string, at ast.Span, certainty Certainty) {
	if !f.kinds[kind] {
		return
	}
	for _, class := range classes {
		f.found.Trigger(Trigger{Kind: kind, On: Subject{Class: class}, At: at, Certainty: certainty})
	}
}

// makesObject finds the methods that run since an object was made or given.
func (f *fileReader) makesObject(at ast.Span, classes []string, start Start) {
	for _, class := range classes {
		k, ok := f.Class(class)
		if !ok {
			continue
		}
		for _, c := range f.conventions {
			if c.Start != start || !f.follows(k, c) {
				continue
			}
			for _, method := range c.Methods.Of(k) {
				f.found.Run(Call{Kind: c.Kind, Runs: Target{Class: k.Name(), Method: method}, At: at, Certainty: c.Certainty})
			}
		}
	}
}

// parameter finds what runs as a container gives something to a parameter.
func (f *fileReader) parameter(p ast.Param) {
	t := p.Type()
	if nullable, ok := ast.As[ast.NullableType](t); ok {
		t = nullable.Inner()
	}
	class, ok := f.TypeName(t)
	if !ok {
		return
	}
	made := f.made(class)
	f.makesObject(p.Span(), []string{made}, ByContainer)
	if f.fills(p.Span()) {
		f.found.Trigger(Trigger{Kind: Service, On: Subject{Class: class}, At: p.Span()})
		if k, ok := f.Class(made); ok && isMade(k) {
			f.constructs(made, Service, p.Span())
		}
	}
}

// fills tells whether a container fills the parameter at a place.
func (f *fileReader) fills(at ast.Span) bool {
	class, method := f.Scan.Around(at.Start)
	if class == (codex.ClassLike{}) || method.Kind() != symbols.Method {
		return false
	}
	k, ok := f.Class(class.Name())
	return ok && slices.ContainsFunc(f.containers, func(c Container) bool { return c.Fills != nil && c.Fills(k, method.Name()) })
}

// classesOf gives the classes that the objects of a type have, those of an intersection too.
func classesOf(t types.Type) (classes []string) {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindNamed:
			classes = append(classes, atom.Class())
		case types.KindIntersection:
			for part := range atom.Elems() {
				classes = append(classes, classesOf(part)...)
			}
		}
	}
	return classes
}

// Lacking gives the classes that the object of a call may be of and that do not have the method. An
// object of an intersection has it where one of the parts does.
func (in Reading) Lacking(c Called) (classes []string) {
	lacks := func(class string) bool {
		k, ok := in.Class(class)
		if !ok {
			return false
		}
		_, has := k.Method(c.Name)
		return !has
	}
	has := func(class string) bool { return !lacks(class) }
	known := map[string]struct{}{}
	if call, ok := ast.As[ast.MethodCall](c.Node); ok {
		for atom := range in.TypeOf(call.Object().ID()).Atoms() {
			parts := classesOf(atom)
			for _, class := range parts {
				known[class] = struct{}{}
			}
			if !slices.ContainsFunc(parts, has) {
				classes = append(classes, parts...)
			}
		}
	}
	for _, class := range c.Classes {
		if _, done := known[class]; !done && lacks(class) {
			classes = append(classes, class)
		}
	}
	return classes
}

// isOpen tells whether nothing is known of the class that an object of a type may have.
func isOpen(t types.Type) bool {
	if t.IsNil() {
		return false
	}
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindMixed, types.KindObject:
			return true
		}
	}
	return false
}

// HeldClasses gives with the classes of a type those in its arguments, as Post for Builder<Post>.
func HeldClasses(t types.Type) []string {
	classes := classesOf(t)
	for atom := range t.Atoms() {
		if atom.Kind() == types.KindNamed {
			for arg := range atom.Elems() {
				classes = append(classes, classesOf(arg)...)
			}
		}
	}
	return classes
}

// property finds the methods that stand behind a property.
func (f *fileReader) property(fetch ast.PropertyFetch) {
	name, ok := codex.PropertyName(fetch, f.Src)
	if !ok || len(f.hidden) == 0 {
		return
	}
	mode := f.written[fetch.ID()]
	object := f.TypeOf(fetch.Object().ID())
	if isOpen(object) {
		for _, h := range f.hidden {
			if mode != writes && h.Reads != nil {
				f.behindAny(h, name, h.Reads(name), fetch.Name().Span())
			}
			if mode != 0 && h.Writes != nil {
				f.behindAny(h, name, h.Writes(name), fetch.Name().Span())
			}
		}
	}
	for _, class := range classesOf(object) {
		k, ok := f.Class(class)
		if !ok {
			continue
		}
		for _, h := range f.hidden {
			if !k.Extends(h.Base) {
				continue
			}
			if look, ok := k.Property(name); ok && look.Member().Origin() == codex.Declared {
				continue
			}
			if h.Held != nil {
				f.holder(k, h, name, mode, fetch.Name().Span())
			}
			if mode != writes && h.Reads != nil {
				f.behind(k, h, name, h.Reads(name), fetch.Name().Span(), Certain)
			}
			if mode != 0 && h.Writes != nil {
				f.behind(k, h, name, h.Writes(name), fetch.Name().Span(), Certain)
			}
		}
	}
}

// Writes adds what runs as a property of a class is written.
func (in Reading) Writes(k codex.Class, h Hidden, property string, at ast.Span, found *Found) {
	f := fileReader{Reading: in}
	if h.Writes != nil {
		f.behind(k, h, property, h.Writes(property), at, Certain)
	}
	if h.Held != nil {
		f.holder(k, h, property, writes, at)
	}
	found.Calls = append(found.Calls, f.found.Calls...)
}

func (f *fileReader) holder(k codex.Class, h Hidden, property string, mode writing, at ast.Span) {
	holder, ok := h.Held(k, property)
	if !ok {
		return
	}
	by, ok := f.Class(holder.Class)
	if !ok {
		return
	}
	run := func(methods Methods) {
		for _, method := range methods.Of(by) {
			f.found.Run(Call{Kind: h.Kind, Runs: Target{Class: by.Name(), Method: method}, At: at})
		}
	}
	if mode != writes {
		run(holder.Reads)
	}
	if mode != 0 {
		run(holder.Writes)
	}
}

func (f *fileReader) behind(k codex.Class, h Hidden, written string, methods []string, at ast.Span, certainty Certainty) {
	for _, method := range methods {
		if look, ok := k.Method(method); ok && look.Member().Origin() == codex.Declared && (h.Is == nil || !token.EqualFoldASCII(method, written) || h.Is(look)) {
			f.found.Run(Call{Kind: h.Kind, Runs: Target{Class: k.Name(), Method: look.Name()}, At: at, Certainty: certainty})
		}
	}
}

// behindAny finds the methods of every class that an object of which nothing is known may have.
func (f *fileReader) behindAny(h Hidden, written string, methods []string, at ast.Span) {
	for _, method := range methods {
		classes, _ := f.Declared.Having(method)
		for _, k := range classes {
			if k.Extends(h.Base) {
				f.behind(k, h, written, []string{method}, at, ByName)
			}
		}
	}
}

// Called is a call of a function, or of a method of an object or a class. At is where its name is.
type Called struct {
	ast.Node
	Name string
	At   ast.Span
	Args ast.ArgList
	// Classes are those that the object may have, and Held these with those that they are of, as
	// the model of a query.
	Classes, Held []string
	// Open tells that the object may be of any class.
	Open bool
	// Callee is the declaration of what is called, if that is known.
	Callee codex.Member
}

// Written gives the call that a node is, without what the types tell of it.
func (in Reading) Written(n ast.Node) (Called, bool) {
	c := Called{Node: n, At: n.Span()}
	switch n.Kind() {
	case ast.KindCall:
		fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee())
		if !ok {
			return Called{}, false
		}
		c.Name = lexer.LastSegment(in.Function(fetch))
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		c.Name, c.At = in.Identifier(call.Name()), call.Name().Span()
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](n)
		c.Name, c.At = in.Identifier(call.Name()), call.Name().Span()
	default:
		return Called{}, false
	}
	c.Args = ast.ArgsOf(n)
	return c, c.Name != token.TextNone
}

// Call gives the call that a node is.
func (in Reading) Call(n ast.Node) (Called, bool) {
	c, ok := in.Written(n)
	if ok {
		in.receiver(&c)
	}
	return c, ok
}

// receiver finds the classes that a method is called on.
func (in Reading) receiver(c *Called) {
	switch c.Kind() {
	case ast.KindMethodCall:
		t := in.TypeOf(ast.Narrow[ast.MethodCall](c.Node).Object().ID())
		c.Classes, c.Held, c.Open = classesOf(t), HeldClasses(t), isOpen(t)
	case ast.KindStaticCall:
		class := ast.Narrow[ast.StaticCall](c.Node).Class()
		if ref, ok := codex.ClassOf(class, codex.Source{Text: in.Src, Names: in.Names}); ok && ref.Name != token.TextNone {
			c.Classes = []string{ref.Name}
		} else if t := in.TypeOf(class.ID()); !t.IsNil() {
			c.Classes, c.Held, c.Open = classesOf(t), HeldClasses(t), isOpen(t)
			for atom := range t.Atoms() {
				if of, ok := atom.StringValue(); ok {
					c.Classes = append(c.Classes, of)
				}
			}
		} else if around, _ := in.Scan.Around(class.Span().Start); around != (codex.ClassLike{}) {
			c.Classes = []string{around.Name()}
			if token.EqualFoldASCII(class.Span().Text(in.Src), token.TextParent) {
				c.Classes[0] = around.Parent()
			}
		}
		c.Held = c.Classes
	}
	// Held is the same list, so what is added has to go into another one.
	c.Classes = slices.Clip(c.Classes)
	for _, use := range in.Uses(c.ID()) {
		if of, ok := use.Declared(in.Declared); ok && of.Member.Kind() == symbols.Method && (use.Kind == analyzer.UseCall || use.Kind == analyzer.UseCallable) {
			c.Callee = of.Member
			if c.Kind() != ast.KindCall && use.Class != token.TextNone && !slices.Contains(c.Classes, use.Class) {
				c.Classes = append(c.Classes, use.Class)
			}
		} else if ok && c.Kind() == ast.KindCall {
			c.Callee = of.Member
		}
	}
	c.Held = slices.Clip(c.Held)
	for _, class := range c.Classes {
		if k, ok := in.Class(class); ok {
			for _, behind := range in.behind {
				others := behind(k)
				c.Classes, c.Held = append(c.Classes, others...), append(c.Held, others...)
			}
		}
	}
}

// IsOf tells whether a call is on an object of one of some classes, or of a function if there are none.
func (in Reading) IsOf(c Called, classes []string) (Certainty, bool) {
	if len(classes) == 0 || c.Kind() == ast.KindCall {
		return Certain, len(classes) == 0 && c.Kind() == ast.KindCall
	}
	for _, class := range c.Classes {
		if slices.ContainsFunc(classes, func(base string) bool { return in.Below(class, base) }) {
			return Certain, true
		}
	}
	return ByName, c.Open
}

// Argument gives what a call passes for a parameter. Where nothing is known of what is called, one
// passed by its name is taken as if it stood in the order of the parameters.
func (in Reading) Argument(c Called, position int) (ast.Expr, bool) {
	if position == None {
		return ast.Expr{}, false
	}
	name := token.TextNone
	if c.Callee != (codex.Member{}) && position < c.Callee.NumParams() {
		name = c.Callee.Param(position).Name()
	}
	x, ok := c.Args.Find(position, name, in.Src)
	if !ok && c.Callee == (codex.Member{}) && position < c.Args.Args().Len() {
		x = c.Args.Args().At(position).Value()
		ok = !x.IsNil()
	}
	return x, ok
}

func (f *fileReader) call(n ast.Node) {
	c, ok := f.Written(n)
	if !ok {
		return
	}
	key := token.ToLowerASCII(c.Name)
	registering, triggering := f.registering[key], f.triggering[key]
	_, starts := f.starters[key]
	starts = starts || f.anyStarts && n.Kind() != ast.KindCall
	if n.Kind() == ast.KindCall && len(registering)+len(triggering) == 0 {
		return
	}
	if len(registering)+len(triggering) == 0 && !starts && len(f.hidden) == 0 && !f.kinds[Extension] && !f.gives {
		return
	}
	f.receiver(&c)
	f.lacks(c)
	f.given(c)
	for _, rule := range registering {
		if certainty, ok := f.IsOf(c, rule.Classes); ok {
			f.registers(c, rule, certainty)
		}
	}
	for _, rule := range triggering {
		if certainty, ok := f.IsOf(c, rule.Classes); ok {
			f.triggers(c, rule, certainty)
		}
	}
	if starts {
		f.started(c, key)
	}
	for _, h := range f.hidden {
		if h.Calls == nil {
			continue
		}
		for _, class := range c.Held {
			if k, ok := f.Class(class); ok && k.Extends(h.Base) {
				methods := h.Calls(c.Name)
				if f.has(c) {
					methods = slices.DeleteFunc(methods, func(method string) bool { return !token.EqualFoldASCII(method, c.Name) })
				}
				f.behind(k, h, c.Name, methods, c.At, Certain)
			}
		}
		if c.Open {
			f.behindAny(h, c.Name, h.Calls(c.Name), c.At)
		}
	}
}

// has tells whether what is called is there, so that nothing stands for it.
func (f *fileReader) has(c Called) bool {
	return !c.Open && c.Callee != (codex.Member{}) && c.Callee.Origin() == codex.Declared && c.Callee.Visibility() == symbols.Public &&
		token.EqualFoldASCII(c.Callee.Name(), c.Name) && len(f.Uses(c.ID())) == 1
}

// lacks finds a call of a method that a class does not have itself, or that others may run around.
func (f *fileReader) lacks(c Called) {
	if !f.kinds[Extension] || c.Kind() == ast.KindCall {
		return
	}
	for _, class := range c.Classes {
		k, ok := f.Class(class)
		if !ok {
			continue
		}
		if look, has := k.Method(c.Name); f.wraps || !has || look.Member().Origin() != codex.Declared {
			f.found.Trigger(Trigger{Kind: Extension, On: Subject{Class: k.Name(), Name: c.Name}, At: c.At})
		}
	}
	if c.Open {
		f.found.Trigger(Trigger{Kind: Extension, On: Subject{Name: c.Name, Open: true}, At: c.At, Certainty: ByName})
	}
}

// given finds what runs of the object that a call gives.
func (f *fileReader) given(c Called) {
	if !f.gives {
		return
	}
	for _, class := range classesOf(f.TypeOf(c.ID())) {
		if !slices.ContainsFunc(c.Classes, func(on string) bool { return f.Below(on, class) || f.Below(class, on) }) {
			f.makesObject(c.At, []string{class}, ByGiving)
		}
	}
}

func (f *fileReader) started(c Called, name string) {
	for _, class := range c.Held {
		k, ok := f.Class(class)
		if !ok {
			continue
		}
		for _, rule := range f.conventions {
			if !slices.ContainsFunc(rule.Starters, func(s string) bool { return s == Any || token.EqualFoldASCII(s, name) }) || !f.follows(k, rule) {
				continue
			}
			for _, method := range rule.Methods.Of(k) {
				f.found.Run(Call{Kind: rule.Kind, Runs: Target{Class: k.Name(), Method: method}, At: c.At, Certainty: rule.Certainty})
			}
		}
	}
}

// takenBy gives the classes that the first parameter of a closure takes.
func (f *fileReader) takenBy(closure ast.Expr) (all []Subject) {
	params, ok := parametersOf(closure)
	if !ok || params.Len() == 0 {
		return nil
	}
	ast.Walk(params.At(0).Type(), func(n ast.Node) bool {
		if named, ok := ast.As[ast.NamedType](n); ok {
			if r, ok := f.Names.Lookup(named.Name().ID()); ok {
				all = append(all, Subject{Class: r.Name})
			}
		}
		return true
	})
	return all
}

// taken gives what the first parameter of a handler takes.
func (f *fileReader) taken(h Handler) (all []Subject) {
	switch h.Form {
	case InPlace:
		all = f.takenBy(h.expr)
	case IsMethod:
		if k, ok := f.Class(h.Target.Class); ok {
			if look, ok := k.Method(h.Target.Method); ok {
				for class := range f.firstParameter(look) {
					all = append(all, Subject{Class: class})
				}
			}
		}
	}
	if len(all) == 0 {
		return []Subject{{Name: Any}}
	}
	return all
}

func (f *fileReader) registers(c Called, rule *Registering, certainty Certainty) {
	value, ok := f.Argument(c, rule.Handler)
	on, given := f.Argument(c, rule.On)
	if !ok && given && rule.By == OfArgument {
		for _, h := range f.Handlers(on) {
			if h.Form == InPlace {
				f.registered(h, f.takenBy(h.expr), rule, certainty)
			}
		}
	}
	if !ok {
		return
	}
	if rule.Keys != NoSubject {
		for key, value := range entries(value) {
			each := *rule
			f.entry(&each, rule.Keys, key, value, certainty)
		}
		return
	}
	subjects := f.subjects(c, rule.By, on)
	for _, h := range f.Handlers(value) {
		if certainty != ByName || h.Form == IsMethod || h.Form == IsClass {
			f.registered(h, subjects, rule, certainty)
		}
	}
}

func parametersOf(x ast.Expr) (ast.Nodes[ast.Param], bool) {
	switch x.Kind() {
	case ast.KindClosure:
		return ast.Narrow[ast.Closure](x).Params(), true
	case ast.KindArrowFunction:
		return ast.Narrow[ast.ArrowFunction](x).Params(), true
	}
	return ast.Nodes[ast.Param]{}, false
}

// subjects gives what a call is about, by the argument that names it, which may be nil.
func (f *fileReader) subjects(c Called, by Subjects, on ast.Expr) (all []Subject) {
	switch {
	case by == OfAll:
		return []Subject{{Name: Any}}
	case by == OfItsName:
		return []Subject{{Name: c.Name}}
	case by == OfFunction:
		return classNamed(c.Held, []Subject{{Name: c.Name}})
	case by == OfReceiver, by == OfHandler && on.IsNil():
		return classNamed(c.Held, []Subject{{}})
	case on.IsNil():
		return []Subject{{}}
	case by == OfBoth:
		return classNamed(c.Held, f.Subjects(on))
	}
	return f.Subjects(on)
}

func classNamed(classes []string, names []Subject) (both []Subject) {
	if len(classes) == 0 {
		classes = []string{token.TextNone}
	}
	for _, class := range classes {
		for _, name := range names {
			both = append(both, Subject{Class: class, Name: name.Name, Open: name.Open || class == token.TextNone})
		}
	}
	return both
}

func (f *fileReader) registered(h Handler, subjects []Subject, rule *Registering, certainty Certainty) {
	call := Call{Kind: rule.Kind, At: h.At}
	certainty = max(certainty, h.Certainty)
	if rule.By == OfParameter {
		subjects = f.taken(h)
	}
	run := func(target Target) {
		call.Runs = target
		for _, on := range subjects {
			if rule.By == OfHandler {
				if on.Name != token.TextNone {
					on.Name += methodDot
				}
				on.Name += target.Method
			}
			if rule.Named != nil {
				on.Name = rule.Named(on.Name)
			}
			call.On, call.Certainty = on, certainty
			if on.Open {
				call.Certainty = max(certainty, Possible)
			}
			f.found.Run(call)
		}
	}
	switch h.Form {
	case InPlace, IsFunction:
		run(h.Target)
	case IsMethod:
		run(h.Target)
		if k, ok := f.Class(h.Target.Class); ok {
			for _, method := range (Methods{Each: rule.Methods.Each}).Of(k) {
				if rule.By != OfHandler && !token.EqualFoldASCII(method, h.Target.Method) {
					run(Target{Class: k.Name(), Method: method})
				}
			}
		}
		f.constructs(h.Target.Class, call.Kind, h.At)
	case IsClass:
		k, ok := f.Class(f.made(h.Target.Class))
		if !ok {
			f.found.Miss(Gap{Kind: rule.Kind, At: h.At, Why: analyzer.UnknownClass})
			return
		}
		for _, method := range rule.Methods.Of(k) {
			run(Target{Class: k.Name(), Method: method})
		}
		f.constructs(k.Name(), rule.Kind, h.At)
		f.makesObject(h.At, []string{k.Name()}, ByContainer)
	case IsName:
		name := h.Target.Function
		if rule.Named != nil {
			name = rule.Named(name)
			if of := f.Named(name, h.At); of.Form == IsClass {
				f.registered(of, subjects, rule, certainty)
				return
			}
		}
		t := Trigger{Kind: rule.Kind, On: Subject{Name: name}, At: h.At, Certainty: certainty}
		f.found.Trigger(t)
		for _, on := range subjects {
			if on != (Subject{}) {
				f.found.Run(Call{Kind: rule.Kind, On: on, At: h.At, Certainty: certainty, Leads: &t})
			}
		}
	case IsUnknown:
		f.found.Miss(Gap{Kind: rule.Kind, At: h.At, Why: analyzer.UnknownCallable})
	}
}

// made gives the class of which a container makes an object where another one is asked for.
func (f *fileReader) made(class string) string {
	for _, c := range f.containers {
		if c.Makes == nil {
			continue
		}
		if of, ok := c.Makes(class); ok {
			return of
		}
	}
	return class
}

// constructs has the constructor run of a class that a framework makes an object of.
func (f *fileReader) constructs(class string, kind Kind, at ast.Span) {
	if k, ok := f.Class(class); ok {
		if look, ok := k.Method(token.TextConstructor); ok {
			f.found.Run(Call{Kind: kind, Runs: Target{Class: k.Name(), Method: look.Name()}, At: at})
		}
	}
}

func (f *fileReader) triggers(c Called, rule *Triggering, certainty Certainty) {
	on, given := f.Argument(c, rule.On)
	if !given && (rule.By == OfArgument || rule.By == OfBoth) {
		return
	}
	subjects := f.subjects(c, rule.By, on)
	if of, ok := f.Argument(c, rule.Of); ok && rule.Of != None {
		var classes []string
		for _, s := range f.Subjects(of) {
			classes = append(classes, s.Class)
		}
		subjects = classNamed(classes, subjects)
	}
	for _, s := range subjects {
		if rule.Named != nil {
			s.Name = rule.Named(s.Name)
		}
		if len(rule.Names) == 0 {
			f.found.Trigger(Trigger{Kind: rule.Kind, On: s, At: c.At, Certainty: certainty})
			continue
		}
		for _, name := range rule.Names {
			s.Name = name
			f.found.Trigger(Trigger{Kind: rule.Kind, On: s, At: c.At, Certainty: certainty})
		}
	}
}

// attribute finds what an attribute registers by its arguments, as a constructor.
func (f *fileReader) attribute(a ast.Attribute) {
	class, ok := codex.ClassNamed(a.Name(), codex.Source{Text: f.Src, Names: f.Names})
	if !ok {
		return
	}
	for _, rule := range f.registering[token.TextConstructor] {
		if !slices.ContainsFunc(rule.Classes, func(base string) bool { return f.Below(class.Name, base) }) {
			continue
		}
		c := Called{Node: a.Node(), At: a.Span(), Args: a.Args(), Classes: []string{class.Name}}
		if k, ok := f.Class(class.Name); ok {
			if look, ok := k.Method(token.TextConstructor); ok {
				c.Callee = look.Member()
			}
		}
		if around, _ := f.Scan.Around(a.Span().Start); around != (codex.ClassLike{}) {
			c.Held = []string{around.Name()}
		}
		f.registers(c, rule, Certain)
	}
}
