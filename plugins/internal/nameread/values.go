package nameread

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/phpfile"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

const (
	// maxSteps ends the reading of an expression that goes on, as one that is made from itself.
	maxSteps = 512
	// maxValues is how many an expression may be. One of more is computed.
	maxValues = 128
	// maxAbove is how many parents of a class are looked at.
	maxAbove = 8

	functionGetClass = "get_class"
	functionSprintf  = "sprintf"
	formatMark       = "%"
	joinsArrays      = "array_merge array_replace array_merge_recursive array_replace_recursive"
	keepsItems       = "array_unique array_filter array_reverse"
	changesText      = "str_replace trim rtrim ltrim strtolower strtoupper"
	setsArguments    = "array_push array_unshift array_splice array_walk preg_match preg_match_all parse_str settype"
	functionKeys     = "array_keys"
	functionValues   = "array_values"
)

var (
	arrayJoiners = strings.Fields(joinsArrays)
	itemKeepers  = strings.Fields(keepsItems)
	// argumentSetters are the functions that write to a variable they are given.
	argumentSetters = strings.Fields(setsArguments)
	// pure are the functions that go by nothing but the texts that they are given.
	pure     = pureFunctions()
	computed = Written{Computed: true}
)

func pureFunctions() consteval.Functions {
	all, some := consteval.Builtins(consteval.Host{}, token.Latest), consteval.Functions{}
	for name := range strings.FieldsSeq(changesText) {
		some[name] = all[name]
	}
	return some
}

// In reads what an expression says of a name. Of one that may be several, nothing is known.
func In(f *phpfile.File, x ast.Expr) Written {
	all := All(f, x)
	first := all[0]
	for _, w := range all[1:] {
		if w != first {
			first = Written{Computed: true, Class: first.Class && w.Class}
		}
	}
	return first
}

// All gives what an expression may be, at least one: by what its variables are set to around it, what a
// loop goes through, the cases of an enum and what methods return. What is not known is Computed.
func All(f *phpfile.File, x ast.Expr) []Written {
	steps := maxSteps
	return distinct(reader{File: f, steps: &steps}.values(x))
}

func distinct(all []value) []Written {
	found := make([]Written, 0, len(all))
	for _, v := range all {
		if !slices.Contains(found, v.Written) {
			found = append(found, v.Written)
		}
	}
	return found
}

// enumCase is an object that is the case of an enum.
type enumCase struct{ class, name string }

// value is what an expression may be: a string, or the case of an enum.
type value struct {
	Written
	of enumCase
}

// item is one of an array, whose value is not read yet.
type item struct {
	key    value
	values func() []value
}

type reader struct {
	*phpfile.File
	// this is the case that the method which is read is of.
	this  enumCase
	steps *int
}

func unknown() []value { return []value{{Written: computed}} }

func className() []value { return []value{{Computed: true, Class: true}} }

func whole(text string) value { return value{Written: Whole(text)} }

func (r reader) values(x ast.Expr) []value {
	*r.steps--
	if x.IsNil() || *r.steps < 0 {
		return unknown()
	}
	if of, ok := r.caseOf(x); ok {
		text, _ := r.Text(x)
		return []value{{Written: Whole(text), of: of}}
	}
	if text, ok := r.Text(x); ok {
		return []value{whole(text)}
	}
	found := r.read(x)
	if len(found) == 0 || len(found) > maxValues {
		return unknown()
	}
	return found
}

func (r reader) read(x ast.Expr) []value {
	switch x.Kind() {
	case ast.KindVariable:
		return r.variable(ast.Narrow[ast.Variable](x))
	case ast.KindAssign:
		if set := ast.Narrow[ast.Assign](x); set.Op() == token.Equals {
			return r.values(set.Value())
		}
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](x)
		switch b.Op() {
		case token.Dot:
			return joined(r.values(b.Left()), r.values(b.Right()))
		case token.Coalesce:
			return append(r.values(b.Left()), r.values(b.Right())...)
		}
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](x)
		then := t.Then()
		if then.IsNil() {
			then = t.Cond()
		}
		return append(r.values(then), r.values(t.Else())...)
	case ast.KindInterpolatedString:
		return r.interpolated(ast.Narrow[ast.InterpolatedString](x))
	case ast.KindMatch:
		return r.matched(ast.Narrow[ast.Match](x))
	case ast.KindClassConstFetch:
		fetch := ast.Narrow[ast.ClassConstFetch](x)
		if r.Is(fetch.Name(), token.TextClass) {
			return className()
		}
		if in, held, ok := r.constant(fetch); ok {
			return in.values(held)
		}
	case ast.KindStaticPropertyFetch:
		p := ast.Narrow[ast.StaticPropertyFetch](x)
		if in, held, ok := r.declaredWith(p.Node(), r.staticName(p)); ok && token.IsClassFetchWord(r.classWord(p.Class())) {
			return in.values(held)
		}
	case ast.KindPropertyFetch:
		return r.property(ast.Narrow[ast.PropertyFetch](x))
	case ast.KindMethodCall, ast.KindStaticCall:
		return r.returned(x.Node(), reader.values)
	case ast.KindCall:
		return r.called(ast.Narrow[ast.Call](x))
	}
	return nil
}

func joined(left, right []value) []value {
	if len(left)*len(right) > maxValues {
		return unknown()
	}
	found := make([]value, 0, len(left)*len(right))
	for _, l := range left {
		for _, w := range right {
			found = append(found, value{Written: l.Then(w.Written)})
		}
	}
	return found
}

func (r reader) interpolated(s ast.InterpolatedString) []value {
	all := []value{whole(token.TextNone)}
	for _, part := range s.Parts().All() {
		next := unknown()
		if part.Kind() != ast.KindStringPart {
			next = r.values(part)
		} else if text, ok := consteval.StringPartText(part, r.Src); ok {
			next = []value{whole(text)}
		}
		all = joined(all, next)
	}
	return all
}

// matched gives what the arms are, or the one for the case that $this is.
func (r reader) matched(m ast.Match) (found []value) {
	known := r.IsThis(m.Subject()) && r.this != (enumCase{})
	var otherwise ast.Expr
	for _, arm := range m.Arms().All() {
		if !known {
			found = append(found, r.values(arm.Body())...)
			continue
		}
		if arm.Conds().Len() == 0 {
			otherwise = arm.Body()
		}
		for _, cond := range arm.Conds().All() {
			switch of, ok := r.caseOf(cond); {
			case !ok:
				return nil
			case strings.EqualFold(of.class, r.this.class) && of.name == r.this.name:
				return r.values(arm.Body())
			}
		}
	}
	if known {
		return r.values(otherwise)
	}
	return found
}

func (r reader) property(p ast.PropertyFetch) (found []value) {
	if r.IsThis(p.Object()) && r.this == (enumCase{}) {
		if in, held, ok := r.declaredWith(p.Node(), r.Identifier(p.Name())); ok {
			return in.values(held)
		}
		return nil
	}
	name := r.Identifier(p.Name())
	for _, v := range r.objects(p.Object()) {
		switch {
		case v.of == (enumCase{}):
			return nil
		case name == token.TextEnumName:
			found = append(found, whole(v.of.name))
		case name == token.TextEnumValue:
			found = append(found, value{Written: v.Written})
		default:
			return nil
		}
	}
	return found
}

// objects gives what an expression may be, with $this as the case of an enum.
func (r reader) objects(x ast.Expr) []value {
	if !r.IsThis(x) {
		return r.values(x)
	}
	if v, ok := r.valueOf(r.this); ok {
		return []value{v}
	}
	return unknown()
}

func (r reader) valueOf(of enumCase) (value, bool) {
	if of == (enumCase{}) {
		return value{}, false
	}
	in, decl, ok := r.Declaring(of.class)
	if !ok {
		return value{}, false
	}
	for _, member := range decl.Members.All() {
		if one, ok := ast.As[ast.EnumCase](member); ok && one.Name().Span().Text(in.Src) == of.name {
			held := computed
			if text, ok := in.Text(one.Value()); ok {
				held = Whole(text)
			}
			return value{held, of}, true
		}
	}
	return value{}, false
}

// caseOf reads Suit::Hearts.
func (r reader) caseOf(x ast.Expr) (enumCase, bool) {
	fetch, ok := ast.As[ast.ClassConstFetch](x)
	if !ok || fetch.Name().IsNil() || r.Is(fetch.Name(), token.TextClass) {
		return enumCase{}, false
	}
	of := enumCase{r.classOf(fetch.Class()), r.Identifier(fetch.Name())}
	if of.class == token.TextNone {
		return enumCase{}, false
	}
	_, ok = r.valueOf(of)
	return of, ok
}

// classOf gives the class that an expression names, and that around it for self and static.
func (r reader) classOf(x ast.Expr) string {
	word := r.classWord(x)
	if !token.IsClassFetchWord(word) {
		return r.ClassName(x)
	}
	if r.this.class != token.TextNone {
		return r.this.class
	}
	if decl, ok := r.around(x.Span().Start); ok && !strings.EqualFold(word, token.TextParent) {
		name, _ := r.Declared(decl)
		return name
	}
	return token.TextNone
}

// classWord gives what a class is written as, which self, static and parent have no name for.
func (r reader) classWord(x ast.Expr) string { return x.Span().Text(r.Src) }

// around gives the class that a place is in.
func (r reader) around(at uint32) (found symbols.ClassDecl, ok bool) {
	ast.Walk(r.Tree.Program().Node(), func(n ast.Node) bool {
		if !holds(n, at) {
			return false
		}
		if decl, is := symbols.ClassDeclOf(n); is {
			found, ok = decl, true
		}
		return true
	})
	return found, ok
}

func holds(n ast.Node, at uint32) bool { return n.Span().Start <= at && at < n.Span().End }

// overridden tells whether another class may have a member in place of one of a class.
func (r reader) overridden(decl symbols.ClassDecl, by ast.Nodes[ast.Modifier]) bool {
	return decl.Kind == symbols.Trait || r.Modified(decl.Modifiers, token.TextAbstract) && !r.Modified(by, token.TextPrivate) && !r.Modified(by, token.TextFinal)
}

// declaredWith gives what a property of the class around it is declared with, there or above, if no file
// of these sets it.
func (r reader) declaredWith(fetch ast.Node, name string) (reader, ast.Expr, bool) {
	decl, ok := r.around(fetch.Span().Start)
	if !ok || name == token.TextNone {
		return r, ast.Expr{}, false
	}
	below, in := decl, r
	for range maxAbove {
		if in.sets(name) {
			break
		}
		for _, member := range decl.Members.All() {
			p, ok := ast.As[ast.Property](member)
			if !ok {
				continue
			}
			for _, one := range p.Items().All() {
				if in.Variable(one.Var()) == name {
					return in, one.Default(), !one.Default().IsNil() && !r.overridden(below, p.Modifiers())
				}
			}
		}
		if decl.Parent.IsNil() {
			break
		}
		above, known := in.Names.Lookup(decl.Parent.ID())
		if !known {
			break
		}
		file, parent, found := in.Declaring(above.Name)
		if !found {
			break
		}
		in, decl = reader{File: file, steps: r.steps}, parent
	}
	return r, ast.Expr{}, false
}

// sets tells whether the file writes to a property of any object.
func (r reader) sets(property string) (found bool) {
	ast.Walk(r.Tree.Program().Node(), func(n ast.Node) bool {
		if set, ok := ast.As[ast.Assign](n); ok {
			found = found || r.propertyOf(set.Target()) == property || set.ByRef() && r.propertyOf(set.Value()) == property
		}
		return !found
	})
	return found
}

// propertyOf gives the property that is written to, itself or an item of it.
func (r reader) propertyOf(x ast.Expr) string {
	for {
		switch x.Kind() {
		case ast.KindArrayDimFetch:
			x = ast.Narrow[ast.ArrayDimFetch](x).Array()
		case ast.KindPropertyFetch:
			return r.Identifier(ast.Narrow[ast.PropertyFetch](x).Name())
		case ast.KindStaticPropertyFetch:
			return r.staticName(ast.Narrow[ast.StaticPropertyFetch](x))
		default:
			return token.TextNone
		}
	}
}

func (r reader) staticName(p ast.StaticPropertyFetch) string {
	if v, ok := ast.As[ast.Variable](p.Name()); ok {
		return r.Variable(v)
	}
	return token.TextNone
}

func (r reader) called(call ast.Call) []value {
	args := call.Args().Args()
	callee, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok || args.Len() == 0 {
		return nil
	}
	switch r.Function(callee) {
	case functionGetClass:
		return className()
	case functionSprintf:
		var found []value
		for _, format := range r.values(args.At(0).Value()) {
			begins, _, open := strings.Cut(format.Begins, formatMark)
			found = append(found, value{Pattern: Whole(begins).Pattern, Computed: open || format.Computed})
		}
		return found
	}
	function, ok := pure[r.Function(callee)]
	if !ok || args.Len() < function.MinArgs || args.Len() > function.MaxArgs {
		return nil
	}
	given := make([]consteval.Value, 0, args.Len())
	for _, arg := range args.All() {
		text := r.values(arg.Value())
		if len(text) != 1 || text[0].Computed || arg.Unpack() || !arg.Name().IsNil() {
			return nil
		}
		given = append(given, consteval.StringValue(text[0].Begins))
	}
	if text, ok := function.Call(given).Text(); ok {
		return []value{whole(text)}
	}
	return nil
}

// returned reads what the method of the same class or of the case of an enum gives, as read does.
func (r reader) returned(call ast.Node, read func(reader, ast.Expr) []value) (found []value) {
	if c, ok := ast.As[ast.StaticCall](call); ok {
		in, decl, ok := r.Declaring(r.classOf(c.Class()))
		if !ok {
			return nil
		}
		return reader{File: in, steps: r.steps}.returns(decl, r.Identifier(c.Name()), read)
	}
	c := ast.Narrow[ast.MethodCall](call)
	name := r.Identifier(c.Name())
	if r.IsThis(c.Object()) && r.this == (enumCase{}) {
		decl, ok := r.around(call.Span().Start)
		if !ok {
			return nil
		}
		return r.returns(decl, name, read)
	}
	for _, on := range r.objects(c.Object()) {
		if on.of == (enumCase{}) {
			return nil
		}
		in, decl, ok := r.Declaring(on.of.class)
		if !ok {
			return nil
		}
		given := reader{File: in, this: on.of, steps: r.steps}.returns(decl, name, read)
		if len(given) == 0 {
			return nil
		}
		found = append(found, given...)
	}
	return found
}

func (r reader) returns(decl symbols.ClassDecl, name string, read func(reader, ast.Expr) []value) (found []value) {
	for _, x := range r.returnsOf(decl, name) {
		found = append(found, read(r, x)...)
	}
	return found
}

// returnsOf gives what the method of a class returns, unless another class may have one in its place.
func (r reader) returnsOf(decl symbols.ClassDecl, name string) (found []ast.Expr) {
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok || !strings.EqualFold(m.Name().Span().Text(r.Src), name) || m.Body().IsNil() || r.overridden(decl, m.Modifiers()) {
			continue
		}
		inScope(m.Body().Node(), func(n ast.Node) {
			if ret, ok := ast.As[ast.Return](n); ok {
				found = append(found, ret.Value())
			} else if n.Kind() == ast.KindYield {
				found = append(found, ast.Expr{})
			}
		})
	}
	return found
}

// inScope walks what has the variables of a scope: not the functions and classes within.
func inScope(scope ast.Node, use func(ast.Node)) {
	ast.Walk(scope, func(n ast.Node) bool {
		if n != scope {
			if n.Kind() == ast.KindClosure {
				use(n)
			}
			switch n.Kind() {
			case ast.KindClosure, ast.KindFunctionDecl, ast.KindMethod:
				return false
			}
			if _, ok := symbols.ClassDeclOf(n); ok {
				return false
			}
		}
		use(n)
		return true
	})
}

// scopes gives the functions around a place, the innermost last.
func (r reader) scopes(at uint32) (found []ast.Node) {
	ast.Walk(r.Tree.Program().Node(), func(n ast.Node) bool {
		if !holds(n, at) && n.Kind() != ast.KindProgram {
			return false
		}
		switch n.Kind() {
		case ast.KindProgram, ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl, ast.KindMethod:
			found = append(found, n)
		}
		return true
	})
	return found
}

// write is one place where a variable gets a value.
type write struct {
	// value is what it is set to, or what a loop goes through.
	value ast.Expr
	how   writing
}

type writing uint8

const (
	// writesAny is of what is not known.
	writesAny writing = iota
	writesValue
	// writesMore puts something behind what there is.
	writesMore
	writesKeyOf
	writesItemOf
	// writesItem sets an item of an array, by the key that the write has.
	writesItem
)

// writes gives all places in which a variable may get a value that it has at a place, and none if that is
// not known. A parameter is known where the method is private: by the calls.
func (r reader) writes(v ast.Variable) (found []write) {
	name := r.Variable(v)
	scopes := r.scopes(v.Span().Start)
	for _, scope := range slices.Backward(scopes) {
		outward := scope.Kind() == ast.KindArrowFunction
		if closure, ok := ast.As[ast.Closure](scope); ok {
			for _, use := range closure.Uses().All() {
				if r.Variable(use.Var()) == name {
					outward = true
				}
			}
		}
		for at, param := range paramsOf(scope).All() {
			if r.Variable(param.Var()) != name {
				continue
			}
			given, ok := r.given(scope, at, param)
			if !ok {
				return nil
			}
			found = append(found, given...)
		}
		inScope(scope, func(n ast.Node) { found = append(found, r.writesIn(n, name)...) })
		if !outward {
			break
		}
	}
	return found
}

// given has what the calls in the file give a parameter of a private method, which nothing else calls.
func (r reader) given(scope ast.Node, at int, param ast.Param) (found []write, ok bool) {
	m, isMethod := ast.As[ast.Method](scope)
	if !isMethod || !r.Modified(m.Modifiers(), token.TextPrivate) || param.Variadic() || param.ByRef() {
		return nil, false
	}
	name := m.Name().Span().Text(r.Src)
	ok = true
	ast.Walk(r.Tree.Program().Node(), func(n ast.Node) bool {
		var called ast.Expr
		switch n.Kind() {
		case ast.KindMethodCall:
			called = ast.Narrow[ast.MethodCall](n).Name()
		case ast.KindStaticCall:
			called = ast.Narrow[ast.StaticCall](n).Name()
		default:
			return ok
		}
		if !r.Is(called, name) {
			return ok
		}
		x, passed := ast.ArgsOf(n).Find(at, r.Variable(param.Var()), r.Src)
		if !passed {
			x = param.Default()
		}
		ok = ok && !x.IsNil()
		found = append(found, write{x, writesValue})
		return ok
	})
	return found, ok
}

func (r reader) writesIn(n ast.Node, name string) (found []write) {
	is := func(x ast.Expr) bool {
		v, ok := ast.As[ast.Variable](x)
		return ok && r.Variable(v) == name
	}
	switch n.Kind() {
	case ast.KindClosure:
		for _, use := range ast.Narrow[ast.Closure](n).Uses().All() {
			if use.ByRef() && r.Variable(use.Var()) == name {
				inScope(ast.Narrow[ast.Closure](n).Body().Node(), func(n ast.Node) { found = append(found, r.writesIn(n, name)...) })
			}
		}
	case ast.KindAssign:
		set := ast.Narrow[ast.Assign](n)
		if set.ByRef() && is(set.Value()) {
			return []write{{}}
		}
		target := set.Target()
		switch {
		case is(target):
			switch {
			case set.ByRef():
				return []write{{}}
			case set.Op() == token.Equals, set.Op() == token.CoalesceEqual:
				return []write{{set.Value(), writesValue}}
			case set.Op() == token.ConcatEqual:
				return []write{{set.Value(), writesMore}}
			}
			return []write{{}}
		case target.Kind() == ast.KindArrayDimFetch:
			at := ast.Narrow[ast.ArrayDimFetch](target)
			if is(at.Array()) && set.Op() == token.Equals {
				return []write{{at.Dim(), writesItem}}
			}
		}
		if r.mentions(target, name) {
			return []write{{}}
		}
	case ast.KindForeach:
		loop := ast.Narrow[ast.Foreach](n)
		if loop.ByRef() && is(loop.Subject()) {
			found = append(found, write{})
		}
		if is(loop.Key()) {
			found = append(found, write{loop.Subject(), writesKeyOf})
		}
		switch {
		case is(loop.Value()) && !loop.ByRef():
			found = append(found, write{loop.Subject(), writesItemOf})
		case !loop.Value().IsNil() && r.mentions(loop.Value(), name):
			found = append(found, write{})
		}
	case ast.KindCall:
		call := ast.Narrow[ast.Call](n)
		if callee, ok := ast.As[ast.ConstFetch](call.Callee()); ok && slices.Contains(argumentSetters, r.Function(callee)) {
			for _, arg := range call.Args().Args().All() {
				if is(arg.Value()) {
					found = append(found, write{})
				}
			}
		}
	case ast.KindPostfix:
		if is(ast.Narrow[ast.Postfix](n).Operand()) {
			found = append(found, write{})
		}
	case ast.KindUnary:
		if step := ast.Narrow[ast.Unary](n); (step.Op() == token.Increment || step.Op() == token.Decrement) && is(step.Operand()) {
			found = append(found, write{})
		}
	case ast.KindStaticVar:
		if r.Variable(ast.Narrow[ast.StaticVar](n).Var()) == name {
			found = append(found, write{})
		}
	case ast.KindGlobal:
		if anyOf(ast.Narrow[ast.Global](n).Vars(), is) {
			found = append(found, write{})
		}
	case ast.KindCatch:
		if v := ast.Narrow[ast.Catch](n).Var(); !v.IsNil() && r.Variable(v) == name {
			found = append(found, write{})
		}
	}
	return found
}

func anyOf(all ast.Nodes[ast.Expr], is func(ast.Expr) bool) bool {
	for _, x := range all.All() {
		if is(x) {
			return true
		}
	}
	return false
}

// mentions tells whether what is assigned to has a variable, as list($a, $b), without what it only reads.
func (r reader) mentions(target ast.Expr, name string) (found bool) {
	if target.Kind() == ast.KindPropertyFetch || target.Kind() == ast.KindStaticPropertyFetch {
		return false
	}
	ast.Walk(target.Node(), func(n ast.Node) bool {
		if v, ok := ast.As[ast.Variable](n); ok {
			found = found || r.Variable(v) == name
		}
		return !found
	})
	return found
}

func (r reader) variable(v ast.Variable) (found []value) {
	found = r.written(v)
	if (len(found) == 0 || slices.ContainsFunc(found, func(v value) bool { return v.Computed })) && r.isClass(v) {
		return className()
	}
	return found
}

// isClass tells whether the code around a variable takes it for a class: $v::make() or new $v.
func (r reader) isClass(v ast.Variable) (found bool) {
	scopes, name := r.scopes(v.Span().Start), r.Variable(v)
	ast.Walk(scopes[len(scopes)-1], func(n ast.Node) bool {
		var class ast.Expr
		switch n.Kind() {
		case ast.KindStaticCall:
			class = ast.Narrow[ast.StaticCall](n).Class()
		case ast.KindClassConstFetch:
			class = ast.Narrow[ast.ClassConstFetch](n).Class()
		case ast.KindNew:
			class = ast.Narrow[ast.New](n).Class()
		}
		of, ok := ast.As[ast.Variable](class)
		found = found || ok && r.Variable(of) == name
		return !found
	})
	return found
}

func (r reader) written(v ast.Variable) (found []value) {
	writes := r.writes(v)
	more := false
	for _, w := range writes {
		switch w.how {
		case writesValue:
			found = append(found, r.values(w.value)...)
		case writesMore:
			more = true
		case writesKeyOf, writesItemOf:
			items, ok := r.items(w.value)
			if !ok {
				return nil
			}
			for _, one := range items {
				if w.how == writesKeyOf {
					found = append(found, one.key)
				} else {
					found = append(found, one.values()...)
				}
			}
			if len(items) == 0 {
				found = append(found, whole(token.TextNone))
			}
		default:
			return nil
		}
	}
	if more {
		for i, v := range found {
			found[i] = value{Written: v.Then(computed)}
		}
	}
	return found
}

// items gives those of an array, if all of them are known.
func (r reader) items(x ast.Expr) (found []item, ok bool) {
	*r.steps--
	if x.IsNil() || *r.steps < 0 {
		return nil, false
	}
	both := func(all ...ast.Expr) (found []item, ok bool) {
		for _, x := range all {
			more, ok := r.items(x)
			if !ok {
				return nil, false
			}
			found = append(found, more...)
		}
		return found, true
	}
	switch x.Kind() {
	case ast.KindArray:
		return r.itemsOf(ast.Narrow[ast.Array](x))
	case ast.KindTernary:
		t := ast.Narrow[ast.Ternary](x)
		if t.Then().IsNil() {
			return both(t.Cond(), t.Else())
		}
		return both(t.Then(), t.Else())
	case ast.KindBinary:
		if b := ast.Narrow[ast.Binary](x); b.Op() == token.Coalesce || b.Op() == token.Plus {
			return both(b.Left(), b.Right())
		}
	case ast.KindVariable:
		for _, w := range r.writes(ast.Narrow[ast.Variable](x)) {
			if w.how == writesItem {
				key := unknown()
				if !w.value.IsNil() {
					key = r.values(w.value)
				}
				for _, k := range key {
					found = append(found, item{k, unknown})
				}
				continue
			}
			more, known := r.items(w.value)
			if w.how != writesValue || !known {
				return nil, false
			}
			found, ok = append(found, more...), true
		}
		return found, ok
	case ast.KindPropertyFetch:
		p := ast.Narrow[ast.PropertyFetch](x)
		if in, held, known := r.declaredWith(p.Node(), r.Identifier(p.Name())); known && r.IsThis(p.Object()) {
			return in.items(held)
		}
	case ast.KindStaticPropertyFetch:
		p := ast.Narrow[ast.StaticPropertyFetch](x)
		if in, held, known := r.declaredWith(p.Node(), r.staticName(p)); known && token.IsClassFetchWord(r.classWord(p.Class())) {
			return in.items(held)
		}
	case ast.KindClassConstFetch:
		if in, held, known := r.constant(ast.Narrow[ast.ClassConstFetch](x)); known {
			return in.items(held)
		}
	case ast.KindStaticCall:
		if cases, known := r.cases(ast.Narrow[ast.StaticCall](x)); known {
			return cases, true
		}
		return r.itemsReturned(x.Node())
	case ast.KindMethodCall:
		return r.itemsReturned(x.Node())
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		return r.listed(call, both)
	}
	return nil, false
}

func (r reader) itemsOf(array ast.Array) (found []item, ok bool) {
	for i, one := range array.Items().All() {
		if one.IsNil() {
			continue
		}
		if one.Unpack() {
			more, known := r.items(one.Value())
			if !known {
				return nil, false
			}
			found = append(found, more...)
			continue
		}
		keys := []value{whole(strconv.Itoa(i))}
		if !one.Key().IsNil() {
			keys = r.values(one.Key())
		}
		for _, key := range keys {
			found = append(found, item{key, func() []value { return r.values(one.Value()) }})
		}
	}
	return found, true
}

// itemsReturned gives the items of what a method returns, of each return.
func (r reader) itemsReturned(call ast.Node) (found []item, ok bool) {
	ok = true
	given := r.returned(call, func(in reader, x ast.Expr) []value {
		more, known := in.items(x)
		found, ok = append(found, more...), ok && known
		return unknown()
	})
	return found, ok && len(given) > 0
}

// constant gives the value that a constant is declared with, in its file.
func (r reader) constant(fetch ast.ClassConstFetch) (reader, ast.Expr, bool) {
	in, decl, ok := r.Declaring(r.classOf(fetch.Class()))
	if !ok {
		return r, ast.Expr{}, false
	}
	name := r.Identifier(fetch.Name())
	of := reader{File: in, steps: r.steps}
	for _, member := range decl.Members.All() {
		constant, ok := ast.As[ast.ClassConst](member)
		if !ok || strings.EqualFold(r.classWord(fetch.Class()), token.TextStatic) && of.overridden(decl, constant.Modifiers()) {
			continue
		}
		for _, one := range constant.Items().All() {
			if one.Name().Span().Text(in.Src) == name {
				return of, one.Value(), true
			}
		}
	}
	return r, ast.Expr{}, false
}

// cases gives those of an enum, which its method for them does.
func (r reader) cases(call ast.StaticCall) (found []item, ok bool) {
	class := r.classOf(call.Class())
	if !r.Is(call.Name(), token.TextCases) {
		return nil, false
	}
	in, decl, ok := r.Declaring(class)
	if !ok || decl.Kind != symbols.Enum {
		return nil, false
	}
	for _, member := range decl.Members.All() {
		if one, ok := ast.As[ast.EnumCase](member); ok {
			of, _ := r.valueOf(enumCase{class, one.Name().Span().Text(in.Src)})
			found = append(found, item{whole(strconv.Itoa(len(found))), func() []value { return []value{of} }})
		}
	}
	return found, true
}

func (r reader) listed(call ast.Call, both func(...ast.Expr) ([]item, bool)) ([]item, bool) {
	args := call.Args().Args()
	callee, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok || args.Len() == 0 {
		return nil, false
	}
	function := r.Function(callee)
	if slices.Contains(arrayJoiners, function) {
		var all []ast.Expr
		for _, arg := range args.All() {
			if arg.Unpack() {
				return nil, false
			}
			all = append(all, arg.Value())
		}
		return both(all...)
	}
	items, ok := r.items(args.At(0).Value())
	switch {
	case slices.Contains(itemKeepers, function):
		return items, ok
	case function == functionKeys, function == functionValues:
		for i, one := range items {
			if function == functionKeys {
				items[i].values = func() []value { return []value{one.key} }
			}
			items[i].key = whole(strconv.Itoa(i))
		}
		return items, ok
	}
	return nil, false
}

// Items gives the texts that the keys of an array may be, each with the value there, if all are known.
func Items(f *phpfile.File, x ast.Expr) (found []Item, ok bool) {
	steps := maxSteps
	items, ok := reader{File: f, steps: &steps}.items(x)
	for _, one := range items {
		found = append(found, Item{one.key.Written, func() []Written { return distinct(one.values()) }})
	}
	return found, ok
}

// Below gives what an array may have at a key, and an empty text where it may have none, as one that is
// not written there may.
func Below(f *phpfile.File, x ast.Expr, key string) (found []Written) {
	items, ok := Items(f, x)
	if !ok {
		return []Written{computed}
	}
	for _, item := range items {
		switch {
		case item.Key.Computed:
			return []Written{computed}
		case item.Key.Begins == key:
			found = append(found, item.Values()...)
		}
	}
	if len(found) == 0 || x.Kind() != ast.KindArray {
		found = append(found, Whole(token.TextNone))
	}
	return found
}

// Joined gives each of some names with each of others behind it.
func Joined(names, others []Written) (found []Written) {
	for _, name := range names {
		for _, other := range others {
			found = append(found, name.Then(other))
		}
	}
	return found
}

// Item is one of an array.
type Item struct {
	Key    Written
	Values func() []Written
}

// Sources gives what a variable is set to around a place, and the types of the parameters that it is. More
// tells that it may hold something else.
func Sources(f *phpfile.File, v ast.Variable) (set []ast.Expr, types []ast.Type, more bool) {
	steps := maxSteps
	r := reader{File: f, steps: &steps}
	name, scopes := f.Variable(v), r.scopes(v.Span().Start)
	for _, scope := range scopes {
		for _, param := range paramsOf(scope).All() {
			if f.Variable(param.Var()) == name {
				types = append(types, param.Type())
			}
		}
	}
	if len(types) > 0 {
		return nil, types, false
	}
	writes := r.writes(v)
	for _, w := range writes {
		if w.how == writesValue {
			set = append(set, w.value)
		} else if w.how != writesItem {
			more = true
		}
	}
	return set, nil, more || len(set) == 0
}

func paramsOf(function ast.Node) ast.Nodes[ast.Param] {
	switch function.Kind() {
	case ast.KindArrowFunction:
		return ast.Narrow[ast.ArrowFunction](function).Params()
	case ast.KindClosure:
		return ast.Narrow[ast.Closure](function).Params()
	case ast.KindFunctionDecl:
		return ast.Narrow[ast.FunctionDecl](function).Params()
	case ast.KindMethod:
		return ast.Narrow[ast.Method](function).Params()
	}
	return ast.Nodes[ast.Param]{}
}
