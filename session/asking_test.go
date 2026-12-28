package session_test

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/parallel"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	askedMethods  = "asked.txt"
	notAsked      = "-"
	methodOf      = "."
	askedWith     = "%s(%s)"
	askedLookup   = "%s %s %s"
	askedClass    = "Class"
	askedDecl     = "Decl"
	askedMethod   = "method"
	askedProperty = "property"
	askedConstant = "constant"
	askedCase     = "case"
	askedBody     = "Body"
	askedCode     = "Code"
	plainValue    = "%v"
	foundIn       = "%s of %s %d %t"
	namesClass    = `(?:class|trait|interface|enum) (\w+)|(\\\w+)`
	namesAlias    = `'Shape\\(\w+)'`
	namesFunction = `(?m)^(?:.*[;}] )?function (\w+)`
	namesConstant = `const (\w+)|'(\w+)', |(ABSENT\w+)`
	namesMember   = `(?:function|const|case) (\w+)|\$(\w+)|as \w+ (\w+)`
	namesHidden   = `(?:private|protected) (?:\S+ )*?(?:function |\$)(\w+)|as (?:private|protected) (\w+)`
	shape         = "Shape"
	askedNumbers  = 2
	askedShares   = 32

	ofClass         = "class"
	ofFunction      = "function"
	ofConstant      = "constant"
	ofMember        = "member"
	ofFile          = "file"
	ofCallable      = "callable"
	ofClassLike     = "class-like"
	ofAnywhere      = "anywhere"
	ofNumber        = "number"
	ofDecision      = "decision"
	ofTemplate      = "template"
	ofType          = "type"
	ofGlobals       = "global return"
	ofConstantValue = "constant-value"
	ofDefinition    = "definition"
	ofMemberValue   = "member-value"
	ofMemberKind    = "member-kind"
	ofShown         = "shown"

	errUnasked     = "%s takes %s: testdata/asked.txt has to tell what to ask it with, or why an edit cannot change what it gives"
	errNoMethod    = "%s of testdata/asked.txt is no method"
	errUnconcerned = "%s gives\n%s\nand gave\n%s\nof which nothing is told"
)

var (
	readerType   = reflect.TypeFor[codex.Reader]()
	arenaType    = reflect.TypeFor[*types.Arena]()
	askableTypes = []reflect.Type{reflect.TypeFor[*codex.Codebase](), reflect.TypeFor[codex.Class](), reflect.TypeFor[codex.ClassLike](), reflect.TypeFor[codex.Lookup]()}
	lookedUpBy   = [...]struct {
		kind string
		find func(codex.Class, string) (codex.Lookup, bool)
	}{{askedMethod, codex.Class.Method}, {askedProperty, codex.Class.Property}, {askedConstant, codex.Class.Constant}, {askedCase, codex.Class.Case}}
)

// given are arguments by what they are called in every version of the project. Of gives
// them, or nothing where this one has no such thing.
type given struct {
	name string
	of   func(cb *codex.Codebase, dst *types.Arena) []any
}

// noted is an argument that whoever asks has from the codebase itself.
type noted func(cb *codex.Codebase) reflect.Value

func one[T any](name string, of func(cb *codex.Codebase, dst *types.Arena) (T, bool)) given {
	return given{name, func(cb *codex.Codebase, dst *types.Arena) []any {
		if v, ok := of(cb, dst); ok {
			return []any{v}
		}
		return nil
	}}
}

func always[T any](name string, v T) given {
	return one(name, func(*codex.Codebase, *types.Arena) (T, bool) { return v, true })
}

func eachOf(names []string, of func(name string) given) []given {
	all := make([]given, len(names))
	for i, name := range names {
		all[i] = of(name)
	}
	return all
}

// asking holds what each method is asked with, and what there is of each kind of that.
type asking struct {
	with  map[string][]string
	kinds map[string][]given
	shown func(class string) []given
}

func namesIn(texts []string, pattern string) []string {
	found := map[string]struct{}{}
	expression := regexp.MustCompile(pattern)
	for _, text := range texts {
		for _, match := range expression.FindAllStringSubmatch(text, -1) {
			for _, name := range match[1:] {
				if name != token.TextNone {
					found[name] = struct{}{}
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

func inNamespace(names []string) []string {
	var all []string
	for _, name := range names {
		if global, ok := strings.CutPrefix(name, token.TextNamespaceSeparator); ok {
			all = append(all, global)
			continue
		}
		all = append(all, shape+token.TextNamespaceSeparator+name)
	}
	return all
}

func newAsking(d *declared, edits []textEdit) asking {
	texts := slices.Collect(maps.Values(d.written))
	for _, e := range edits {
		texts = append(texts, e.after)
	}
	classes := inNamespace(append(namesIn(texts, namesClass), namesIn(texts, namesAlias)...))
	functions, constants := inNamespace(namesIn(texts, namesFunction)), inNamespace(namesIn(texts, namesConstant))
	for _, name := range constants {
		constants = append(constants, token.TextNamespaceSeparator+strings.TrimPrefix(name, shape+token.TextNamespaceSeparator))
	}
	members := namesIn(texts, namesMember)
	text := func(name string) given { return always(name, name) }
	class := func(name string) given {
		return one(name, func(cb *codex.Codebase, _ *types.Arena) (codex.ClassLike, bool) {
			k, ok := cb.Class(name)
			if !ok || k.Name() != name {
				return codex.ClassLike{}, false
			}
			return k.Decl(), true
		})
	}
	documented := func(i int) func(name string) given {
		return func(name string) given {
			return one(fmt.Sprintf(askedWith, name, strconv.Itoa(i)), func(cb *codex.Codebase, dst *types.Arena) (types.Type, bool) {
				f, ok := cb.Function(name)
				if !ok || f.NumParams() <= i || f.Param(i).DocType().IsNil() {
					return types.Type{}, false
				}
				return dst.Import(f.Param(i).DocType()), true
			})
		}
	}
	returned := func(name string) given {
		return one(fmt.Sprintf(askedWith, name, ofGlobals), func(cb *codex.Codebase, dst *types.Arena) (types.Type, bool) {
			f, ok := cb.Function(name)
			if !ok || f.GlobalReturn().IsNil() {
				return types.Type{}, false
			}
			return dst.Import(f.GlobalReturn()), true
		})
	}
	a := asking{with: map[string][]string{}, kinds: map[string][]given{
		ofClass: eachOf(classes, text), ofFunction: eachOf(functions, text), ofConstant: eachOf(constants, text), ofMember: eachOf(members, text),
		ofFile: eachOf(slices.Sorted(maps.Keys(d.written)), text), ofCallable: eachOf(functions, text), ofClassLike: eachOf(classes, class),
		ofAnywhere: {always(ofAnywhere, func(string) bool { return true })}, ofNumber: numbers(),
		ofDecision: {always(ofDecision, func(native, doc types.Type) types.Type {
			if doc.IsNil() {
				return native
			}
			return doc
		})},
		ofType: append(eachOf(classes, func(name string) given {
			return one(name, func(_ *codex.Codebase, dst *types.Arena) (types.Type, bool) {
				return dst.Named(name, types.Exact), true
			})
		}), append(eachOf(functions, documented(0)), slices.Concat(eachOf(functions, documented(1)), eachOf(functions, returned))...)...),
		ofConstantValue: eachOf(constants, func(name string) given {
			return one(name, func(cb *codex.Codebase, _ *types.Arena) (codex.Constant, bool) { return cb.Constant(name) })
		}),
		ofDefinition: eachOf(constants, func(name string) given {
			return given{name, func(cb *codex.Codebase, _ *types.Arena) []any {
				k, ok := cb.Constant(name)
				if !ok {
					return nil
				}
				return []any{name, k.File().Path(), k.NameSpan()}
			}}
		}),
	}}
	for _, name := range classes {
		if k, ok := session.CodebaseOf(d.s).Class(name); ok && k.Decl().NumTemplates() > 0 {
			a.kinds[ofTemplate] = append(a.kinds[ofTemplate], one(name, func(cb *codex.Codebase, dst *types.Arena) (types.Type, bool) {
				k, ok := cb.Class(name)
				if !ok || k.Decl().NumTemplates() == 0 {
					return types.Type{}, false
				}
				return dst.Template(k.Decl().Template(0).Name(), k.Decl().Name(), dst.Mixed(types.MixedAny)), true
			}))
		}
	}
	for _, k := range classes {
		for _, m := range members {
			a.kinds[ofCallable] = append(a.kinds[ofCallable], text(k+token.TextDoubleColon+m))
			a.kinds[ofMemberValue] = append(a.kinds[ofMemberValue], one(k+token.TextDoubleColon+m, func(cb *codex.Codebase, _ *types.Arena) (codex.Member, bool) {
				if decl, ok := cb.Class(k); ok && decl.Name() == k {
					return decl.Decl().DeclaredMethod(codex.Unnoted{}, m)
				}
				return codex.Member{}, false
			}))
		}
	}
	for _, kind := range [...]symbols.MemberKind{symbols.Method, symbols.Property, symbols.Constant} {
		a.kinds[ofMemberKind] = append(a.kinds[ofMemberKind], always(kind.String(), kind))
	}
	a.shown = shownIn(classes, namesIn(texts, namesHidden))
	a.reads(d)
	return a
}

// shownIn gives for a class each member that is hidden in some version, and who may see it.
func shownIn(classes, hidden []string) func(class string) []given {
	return func(class string) (all []given) {
		for _, by := range lookedUpBy {
			for _, member := range hidden {
				look := func(cb *codex.Codebase) (codex.Lookup, bool) {
					k, ok := cb.Class(class)
					if !ok {
						return codex.Lookup{}, false
					}
					return by.find(k, member)
				}
				for _, to := range classes {
					all = append(all, given{fmt.Sprintf(askedWith, fmt.Sprintf(askedWith, by.kind, member), to), func(cb *codex.Codebase, _ *types.Arena) []any {
						found, ok := look(cb)
						if !ok {
							return nil
						}
						return []any{
							noted(func(cb *codex.Codebase) reflect.Value { found, _ := look(cb); return reflect.ValueOf(found) }),
							found.Visibility(),
							noted(func(cb *codex.Codebase) reflect.Value { k, _ := cb.Class(to); return reflect.ValueOf(k) }),
						}
					}})
				}
			}
		}
		return all
	}
}

// reads tells of every method that could be asked but of which asked.txt does not say how.
func (a asking) reads(tb testing.TB) {
	tb.Helper()
	unused := map[string]bool{}
	for _, c := range casefile.Read(tb, askedMethods) {
		a.with[c[0]], unused[c[0]] = c[1:], true
	}
	for _, of := range askableTypes {
		for method := range of.Methods() {
			name := typeName(of) + methodOf + method.Name
			if _, told := a.with[name]; !told && len(taken(method.Type)) > 1 {
				tb.Errorf(errUnasked, name, taken(method.Type)[1:])
			}
			delete(unused, name)
		}
	}
	for name := range unused {
		tb.Errorf(errNoMethod, name)
	}
}

func typeName(of reflect.Type) string {
	if of.Kind() == reflect.Pointer {
		of = of.Elem()
	}
	return of.Name()
}

func handed(p reflect.Type) bool {
	return p == arenaType || p.Kind() == reflect.Interface && readerType.Implements(p)
}

// taken gives the parameters that are to be told, of a method with its receiver.
func taken(method reflect.Type) []reflect.Type {
	var all []reflect.Type
	for p := range method.Ins() {
		if !handed(p) {
			all = append(all, p)
		}
	}
	return all
}

func numbers() []given {
	all := make([]given, askedNumbers)
	for i := range all {
		all[i] = always(strconv.Itoa(i), i)
	}
	return all
}

// question is one method with what it is asked with.
type question struct {
	method int
	args   []given
}

// asker is what questions are asked of, by one way to find it.
type asker struct {
	name      string
	class     string
	of        reflect.Type
	find      func(cb *codex.Codebase) (reflect.Value, bool)
	questions []question
}

func (a *asker) label(q question) string {
	label := a.name + methodOf + a.of.Method(q.method).Name
	for _, arg := range q.args {
		label = fmt.Sprintf(askedWith, label, arg.name)
	}
	return label
}

// askers gives every question that the test may ask, of which each comes one in shares.
func (a asking) askers(shares, share int) []*asker {
	n := 0
	picked := func() bool { n++; return n%shares == share }
	class := func(name string) func(*codex.Codebase) (codex.Class, bool) {
		return func(cb *codex.Codebase) (codex.Class, bool) { return cb.Class(name) }
	}
	all := []*asker{{name: typeName(askableTypes[0]), of: askableTypes[0], find: func(cb *codex.Codebase) (reflect.Value, bool) { return reflect.ValueOf(cb), true }}}
	for _, g := range a.kinds[ofClass] {
		find := class(g.name)
		all = append(all, &asker{name: fmt.Sprintf(askedWith, askedClass, g.name), class: g.name, of: askableTypes[1], find: func(cb *codex.Codebase) (reflect.Value, bool) {
			k, ok := find(cb)
			return reflect.ValueOf(k), ok
		}}, &asker{name: fmt.Sprintf(askedWith, askedDecl, g.name), of: askableTypes[2], find: func(cb *codex.Codebase) (reflect.Value, bool) {
			k, ok := find(cb)
			if !ok {
				return reflect.Value{}, false
			}
			return reflect.ValueOf(k.Decl()), true
		}})
		for _, by := range lookedUpBy {
			for _, member := range a.kinds[ofMember] {
				all = append(all, &asker{name: fmt.Sprintf(askedLookup, g.name, by.kind, member.name), of: askableTypes[3], find: func(cb *codex.Codebase) (reflect.Value, bool) {
					k, ok := find(cb)
					if !ok {
						return reflect.Value{}, false
					}
					look, ok := by.find(k, member.name)
					return reflect.ValueOf(look), ok
				}})
			}
		}
	}
	for _, on := range all {
		for i := range on.of.NumMethod() {
			with := a.with[typeName(on.of)+methodOf+on.of.Method(i).Name]
			if len(with) > 0 && with[0] == notAsked {
				continue
			}
			kinds := make([][]given, len(with))
			for at, kind := range with {
				if kinds[at] = a.kinds[kind]; kind == ofShown {
					kinds[at] = a.shown(on.class)
				}
			}
			each(kinds, nil, func(args []given) {
				if picked() {
					on.questions = append(on.questions, question{i, slices.Clone(args)})
				}
			})
		}
	}
	return slices.DeleteFunc(all, func(on *asker) bool { return len(on.questions) == 0 })
}

// each calls use with one of each kind, in every combination.
func each(kinds [][]given, args []given, use func([]given)) {
	if len(kinds) == len(args) {
		use(args)
		return
	}
	for _, g := range kinds[len(args)] {
		each(kinds, append(args, g), use)
	}
}

// told is what a question gave, and what the codebase noted for it. Nothing is noted where
// there was nobody to ask.
type told struct {
	gives string
	asks  *codex.Asks
}

// reading keeps nothing of the bodies that are read, which Config.Asked is told of.
type reading struct{ *codex.Codebase }

func (reading) ReadsBodies(*codex.File) {}

// round asks one version of the codebase, each question by itself.
type round struct {
	view, plain *codex.Codebase
	dst         *types.Arena
	text        strings.Builder
}

// answers gives what each question of each asker gives.
func answers(cb *codex.Codebase, askers []*asker) [][]told {
	all := make([][]told, len(askers))
	parallel.For(len(askers), 1, func(int) func(int) {
		r := round{view: cb.View(nil), plain: cb.View(nil), dst: types.NewArena()}
		return func(i int) { all[i] = r.answers(askers[i]) }
	})
	return all
}

func (r *round) answers(on *asker) []told {
	all := make([]told, len(on.questions))
	if _, ok := on.find(r.plain); !ok {
		return all
	}
	for i, q := range on.questions {
		all[i] = r.answer(on, q)
	}
	return all
}

func (r *round) answer(on *asker, q question) told {
	var values []any
	for _, arg := range q.args {
		of := arg.of(r.plain, r.dst)
		if of == nil {
			return told{}
		}
		values = append(values, of...)
	}
	asks := codex.NewAsks()
	r.view.Keep(asks)
	self, _ := on.find(r.view)
	r.text.Reset()
	for _, out := range self.Method(q.method).Call(r.arguments(on.of.Method(q.method).Type, values)) {
		r.describe(&r.text, out)
	}
	return told{r.text.String(), asks}
}

func (r *round) arguments(method reflect.Type, values []any) []reflect.Value {
	var in []reflect.Value
	for i := 1; i < method.NumIn(); i++ {
		switch p := method.In(i); {
		case p == arenaType:
			in = append(in, reflect.ValueOf(r.dst))
		case handed(p):
			in = append(in, reflect.ValueOf(reading{r.view}))
		default:
			v := reflect.ValueOf(values[0])
			if of, ok := values[0].(noted); ok {
				v = of(r.view)
			}
			in, values = append(in, v), values[1:]
		}
	}
	return in
}

// describe writes what a value tells, but not where it is, as no other file is told of that.
// A class and what is looked up in it are told of by their names, as each is asked too.
func (r *round) describe(to *strings.Builder, v reflect.Value) {
	switch v := v.Interface().(type) {
	case types.Type:
		if !v.IsNil() {
			to.WriteString(v.String())
		}
		return
	case ast.Span:
		return
	case *codex.File:
		if v != nil {
			to.WriteString(v.Path())
		}
		return
	case codex.Class:
		if v != (codex.Class{}) {
			to.WriteString(v.Name())
		}
		return
	case codex.ClassLike:
		if v != (codex.ClassLike{}) {
			to.WriteString(v.Name())
		}
		return
	case codex.Lookup:
		if v != (codex.Lookup{}) {
			fmt.Fprintf(to, foundIn, v.Name(), v.Declaring().Name(), v.Visibility(), v.Final())
		}
		return
	}
	switch of := v.Type(); {
	case v.IsZero():
	case of.Kind() == reflect.Func && of.CanSeq2():
		for x, y := range v.Seq2() {
			r.describe(to, x)
			r.describe(to, y)
			to.WriteString(separator)
		}
	case of.Kind() == reflect.Func:
		for x := range v.Seq() {
			r.describe(to, x)
			to.WriteString(separator)
		}
	case of.Kind() == reflect.Slice:
		for i := range v.Len() {
			r.describe(to, v.Index(i))
			to.WriteString(separator)
		}
	case of.Kind() != reflect.Struct:
		fmt.Fprintf(to, plainValue, v)
	default:
		r.fields(to, v)
	}
}

// fields writes what a value has and what its methods give that need nothing. The code of a
// member is that member again, and of its body codex.BodyReader is told.
func (r *round) fields(to *strings.Builder, v reflect.Value) {
	of := v.Type()
	for i := range of.NumField() {
		if f := of.Field(i); f.IsExported() {
			to.WriteString(f.Name)
			r.describe(to, v.Field(i))
		}
	}
	for i := range of.NumMethod() {
		m := of.Method(i)
		if len(taken(m.Type)) > 1 || m.Name == askedBody || m.Name == askedCode {
			continue
		}
		to.WriteString(m.Name)
		for _, out := range v.Method(i).Call(r.arguments(m.Type, nil)) {
			r.describe(to, out)
		}
		to.WriteString(separator)
	}
}

// heeds fails when a question has another answer after an update that is told to concern none
// of what was asked for it.
func (d *declared) heeds(before [][]told, changed codex.Changed, after [][]told) {
	d.Helper()
	for i, on := range d.askers {
		for j, q := range on.questions {
			was, now := before[i][j], after[i][j]
			if was.asks != nil && now.asks != nil && now.gives != was.gives && !changed.Concerns(was.asks) {
				d.Errorf(errUnconcerned, on.label(q), now.gives, was.gives)
			}
		}
	}
}
