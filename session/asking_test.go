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
	askedCode     = "Code"
	askedSigned   = "Signature"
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
	askedAnyway   = 16

	ofClass         = "class"
	ofAnyClass      = "any-class"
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
	name     string
	of       func(cb *codex.Codebase, dst *types.Arena) []any
	class    string
	anywhere bool
}

// naming tells the class that an answer rests on by an argument.
func (g given) naming(class string) given {
	g.class = class
	return g
}

// restingAnywhere tells that an answer may rest on any class by an argument.
func (g given) restingAnywhere() given {
	g.anywhere = true
	return g
}

// noted is an argument that whoever asks has from the codebase itself.
type noted func(cb *codex.Codebase) reflect.Value

func one[T any](name string, of func(cb *codex.Codebase, dst *types.Arena) (T, bool)) given {
	return given{name: name, of: func(cb *codex.Codebase, dst *types.Arena) []any {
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
		}).naming(name)
	}
	documented := func(i int) func(name string) given {
		return func(name string) given {
			return one(fmt.Sprintf(askedWith, name, strconv.Itoa(i)), func(cb *codex.Codebase, dst *types.Arena) (types.Type, bool) {
				f, ok := cb.Function(name)
				if !ok || f.NumParams() <= i || f.Param(i).DocType().IsNil() {
					return types.Type{}, false
				}
				return dst.Import(f.Param(i).DocType()), true
			}).restingAnywhere()
		}
	}
	returned := func(name string) given {
		return one(fmt.Sprintf(askedWith, name, ofGlobals), func(cb *codex.Codebase, dst *types.Arena) (types.Type, bool) {
			f, ok := cb.Function(name)
			if !ok || f.GlobalReturn().IsNil() {
				return types.Type{}, false
			}
			return dst.Import(f.GlobalReturn()), true
		}).restingAnywhere()
	}
	a := asking{with: map[string][]string{}, kinds: map[string][]given{
		ofClass: eachOf(classes, func(name string) given { return text(name).naming(name) }), ofFunction: eachOf(functions, text),
		ofAnyClass: eachOf(classes, func(name string) given { return text(name).restingAnywhere() }), ofConstant: eachOf(constants, text), ofMember: eachOf(members, text),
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
			}).naming(name)
		}), append(eachOf(functions, documented(0)), slices.Concat(eachOf(functions, documented(1)), eachOf(functions, returned))...)...),
		ofConstantValue: eachOf(constants, func(name string) given {
			return one(name, func(cb *codex.Codebase, _ *types.Arena) (codex.Constant, bool) { return cb.Constant(name) })
		}),
		ofDefinition: eachOf(constants, func(name string) given {
			return given{name: name, of: func(cb *codex.Codebase, _ *types.Arena) []any {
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
			}).naming(name))
		}
	}
	for _, k := range classes {
		for _, m := range members {
			a.kinds[ofCallable] = append(a.kinds[ofCallable], text(k+token.TextDoubleColon+m).naming(k))
			a.kinds[ofMemberValue] = append(a.kinds[ofMemberValue], one(k+token.TextDoubleColon+m, func(cb *codex.Codebase, _ *types.Arena) (codex.Member, bool) {
				if decl, ok := cb.Class(k); ok && decl.Name() == k {
					return decl.Decl().DeclaredMethod(codex.Unnoted{}, m)
				}
				return codex.Member{}, false
			}).naming(k))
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
					all = append(all, given{name: fmt.Sprintf(askedWith, fmt.Sprintf(askedWith, by.kind, member), to), class: to, of: func(cb *codex.Codebase, _ *types.Arena) []any {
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
	*askable
	args []given
}

// askable is a method as it is called, with its receiver first.
type askable struct {
	name  string
	call  reflect.Value
	takes []taking
}

type taking uint8

const (
	takesTold taking = iota
	takesArena
	takesReader
)

func askableOf(method reflect.Method) *askable {
	of := &askable{name: method.Name, call: method.Func}
	for p := range method.Type.Ins() {
		switch {
		case p == arenaType:
			of.takes = append(of.takes, takesArena)
		case handed(p):
			of.takes = append(of.takes, takesReader)
		default:
			of.takes = append(of.takes, takesTold)
		}
	}
	return of
}

// asker is what questions are asked of, by one way to find it. One question of so many is asked
// as shares says, which is told by its place among all of them.
type asker struct {
	name          string
	class         string
	of            reflect.Type
	find          func(cb *codex.Codebase) (reflect.Value, bool)
	questions     []question
	first         int
	shares, share int
}

func (a *asker) picks(at int) bool { return (a.first+at)%a.shares == a.share }

func (a *asker) label(q question) string {
	label := a.name + methodOf + q.name
	for _, arg := range q.args {
		label = fmt.Sprintf(askedWith, label, arg.name)
	}
	return label
}

// askers gives all that the test may ask.
func (a asking) askers(shares, share int) []*asker {
	class := func(name string) func(*codex.Codebase) (codex.Class, bool) {
		return func(cb *codex.Codebase) (codex.Class, bool) { return cb.Class(name) }
	}
	all := []*asker{{name: typeName(askableTypes[0]), of: askableTypes[0], find: func(cb *codex.Codebase) (reflect.Value, bool) { return reflect.ValueOf(cb), true }}}
	for _, g := range a.kinds[ofClass] {
		find := class(g.name)
		all = append(all, &asker{name: fmt.Sprintf(askedWith, askedClass, g.name), class: g.name, of: askableTypes[1], find: func(cb *codex.Codebase) (reflect.Value, bool) {
			k, ok := find(cb)
			return reflect.ValueOf(k), ok
		}}, &asker{name: fmt.Sprintf(askedWith, askedDecl, g.name), class: g.name, of: askableTypes[2], find: func(cb *codex.Codebase) (reflect.Value, bool) {
			k, ok := find(cb)
			if !ok {
				return reflect.Value{}, false
			}
			return reflect.ValueOf(k.Decl()), true
		}})
		for _, by := range lookedUpBy {
			for _, member := range a.kinds[ofMember] {
				all = append(all, &asker{name: fmt.Sprintf(askedLookup, g.name, by.kind, member.name), class: g.name, of: askableTypes[3], find: func(cb *codex.Codebase) (reflect.Value, bool) {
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
	same, n := map[reflect.Type][]question{}, 0
	for _, on := range all {
		questions, known := same[on.of]
		if !known {
			var own bool
			if questions, own = a.questions(on); !own {
				same[on.of] = questions
			}
		}
		on.questions, on.first, on.shares, on.share = questions, n, shares, share
		n += len(questions)
	}
	return all
}

// questions gives what is asked of one asker, and whether that differs from the others of its
// type.
func (a asking) questions(on *asker) (all []question, own bool) {
	for method := range on.of.Methods() {
		with := a.with[typeName(on.of)+methodOf+method.Name]
		if len(with) > 0 && with[0] == notAsked {
			continue
		}
		kinds := make([][]given, len(with))
		for at, kind := range with {
			if kinds[at] = a.kinds[kind]; kind == ofShown {
				kinds[at], own = a.shown(on.class), true
			}
		}
		of := askableOf(method)
		each(kinds, nil, func(args []given) { all = append(all, question{of, slices.Clone(args)}) })
	}
	return all, own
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

func (t told) concernedBy(changed codex.Changed) bool {
	return t.asks != nil && changed.Concerns(t.asks)
}

// reading keeps nothing of the bodies that are read, which Config.Asked is told of.
type reading struct{ *codex.Codebase }

func (reading) ReadsBodies(*codex.File, codex.BodyPart) {}

// round asks one version of the codebase, each question by itself.
type round struct {
	view, plain *codex.Codebase
	dst         *types.Arena
	text        strings.Builder
	values      []any
	in          []reflect.Value
	tells       map[reflect.Type][]*askable
}

func newRound(cb *codex.Codebase) *round {
	return &round{view: cb.View(nil), plain: cb.View(nil), dst: types.NewArena(), tells: map[reflect.Type][]*askable{}}
}

// answers gives what each question of each asker gives, and none for an asker that is not there.
func answers(cb *codex.Codebase, askers []*asker) [][]told {
	return onAllCores(cb, askers, func(r *round, i int) []told { return r.answers(askers[i]) })
}

func onAllCores(cb *codex.Codebase, askers []*asker, answers func(r *round, i int) []told) [][]told {
	all := make([][]told, len(askers))
	parallel.For(len(askers), 1, func(int) func(int) {
		r := newRound(cb)
		return func(i int) { all[i] = answers(r, i) }
	})
	return all
}

func (r *round) answers(on *asker) []told {
	if _, ok := on.find(r.plain); !ok {
		return nil
	}
	all := make([]told, len(on.questions))
	for i, q := range on.questions {
		if on.picks(i) {
			all[i] = r.answer(on, q)
		}
	}
	return all
}

// askedAgain gives the answers after an update that touches some names.
type askedAgain func(cb *codex.Codebase, askers []*asker, before [][]told, by touching) [][]told

func askedAll(cb *codex.Codebase, askers []*asker, _ [][]told, _ touching) [][]told {
	return answers(cb, askers)
}

// askedWhereTouched keeps the answers that are the same as before, with what was noted for them
// then, so that only the others are asked with something to note in. It is for an update that
// is taken back next: an answer that is the same may be found in another way.
func askedWhereTouched(cb *codex.Codebase, askers []*asker, before [][]told, by touching) [][]told {
	return onAllCores(cb, askers, func(r *round, i int) []told { return r.answeredAgain(askers[i], before[i], by) })
}

// askConcerned asks what an update concerns, as the codebase tells of a change only to who asked
// since it last told of one.
func askConcerned(cb *codex.Codebase, askers []*asker, before [][]told, changed codex.Changed) {
	parallel.For(len(askers), 1, func(int) func(int) {
		r := newRound(cb)
		return func(i int) {
			if _, ok := askers[i].find(r.plain); !ok {
				return
			}
			for j, was := range before[i] {
				if was.concernedBy(changed) {
					r.ask(askers[i], askers[i].questions[j], nil)
				}
			}
		}
	})
}

func (r *round) answeredAgain(on *asker, before []told, by touching) []told {
	if before == nil {
		return r.answers(on)
	}
	if _, ok := on.find(r.plain); !ok {
		return nil
	}
	after, copied := before, false
	for i, q := range on.questions {
		if !on.picks(i) || !by.reaches(on, q, on.first+i) && !before[i].concernedBy(by.changed) {
			continue
		}
		asked := r.ask(on, q, nil)
		if asked == (before[i].asks != nil) && (!asked || r.text.String() == before[i].gives) {
			continue
		}
		if !copied {
			after, copied = slices.Clone(before), true
		}
		after[i] = r.answer(on, q)
	}
	return after
}

// lines gives the declarations that each name rests on: those of the class, of what it extends,
// implements, uses and mixes in, and of the function and the constant of that name.
func lines(cb *codex.Codebase, names []given) map[string][]any {
	all := make(map[string][]any, len(names))
	for _, class := range names {
		var line []any
		for pending := []string{class.name}; len(pending) > 0; pending = pending[1:] {
			k, ok := cb.Class(pending[0])
			if !ok || slices.Contains(line, any(k.Decl())) {
				continue
			}
			decl := k.Decl()
			line = append(line, decl)
			pending = slices.AppendSeq(slices.AppendSeq(append(pending, decl.Parent()), decl.Interfaces()), decl.Traits())
			for mixin := range decl.Mixins() {
				pending = append(pending, mixin.Class())
			}
		}
		if f, ok := cb.Function(class.name); ok {
			line = append(line, f)
		}
		if c, ok := cb.Constant(class.name); ok {
			line = append(line, c)
		}
		all[class.name] = line
	}
	return all
}

// touching tells which questions an update may give another answer to, by the classes that they
// name: those that rest on another declaration than before and, for what is asked of the whole
// codebase, those on which these rest. Who is concerned by what changed asks again too. So that
// nothing hangs on that alone, some of the other questions are asked each time, which are
// others at each turn.
type touching struct {
	own, around map[string]bool
	changed     codex.Changed
	turn        int
}

func touched(was, is map[string][]any, changed codex.Changed, turn int) touching {
	t := touching{own: map[string]bool{}, around: map[string]bool{}, changed: changed, turn: turn}
	near := map[any]bool{}
	for name := range is {
		if slices.Equal(was[name], is[name]) {
			continue
		}
		t.own[name], t.around[name] = true, true
		for _, decl := range slices.Concat(was[name], is[name]) {
			near[decl] = true
		}
	}
	for _, all := range [...]map[string][]any{was, is} {
		for name, line := range all {
			if len(line) > 0 && near[line[0]] {
				t.around[name] = true
			}
		}
	}
	return t
}

func (t touching) reaches(on *asker, q question, at int) bool {
	among, named := t.own, on.class != token.TextNone
	if !named {
		among = t.around
	}
	reached := among[on.class]
	for _, arg := range q.args {
		if arg.anywhere {
			return true
		}
		named = named || arg.class != token.TextNone
		reached = reached || among[arg.class]
	}
	return reached || !named || (at+t.turn)%askedAnyway == 0
}

func (r *round) answer(on *asker, q question) told {
	asks := codex.NewAsks()
	if !r.ask(on, q, asks) {
		return told{}
	}
	return told{r.text.String(), asks}
}

// ask writes what a question gives, and tells whether there was somebody to ask.
func (r *round) ask(on *asker, q question, asks *codex.Asks) bool {
	r.values = r.values[:0]
	for _, arg := range q.args {
		of := arg.of(r.plain, r.dst)
		if of == nil {
			return false
		}
		r.values = append(r.values, of...)
	}
	r.view.Keep(asks)
	self, _ := on.find(r.view)
	r.text.Reset()
	for _, out := range q.call.Call(r.arguments(self, q.takes, r.values)) {
		r.describe(&r.text, out)
	}
	return true
}

func (r *round) arguments(self reflect.Value, takes []taking, values []any) []reflect.Value {
	r.in = append(r.in[:0], self)
	for _, takes := range takes[1:] {
		switch takes {
		case takesArena:
			r.in = append(r.in, reflect.ValueOf(r.dst))
		case takesReader:
			r.in = append(r.in, reflect.ValueOf(reading{r.view}))
		case takesTold:
			v := reflect.ValueOf(values[0])
			if of, ok := values[0].(noted); ok {
				v = of(r.view)
			}
			r.in, values = append(r.in, v), values[1:]
		}
	}
	return r.in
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
// member and its signature are that member again, and of its body codex.BodyReader is told.
func (r *round) fields(to *strings.Builder, v reflect.Value) {
	of := v.Type()
	for i := range of.NumField() {
		if f := of.Field(i); f.IsExported() {
			to.WriteString(f.Name)
			r.describe(to, v.Field(i))
		}
	}
	for _, tells := range r.telling(of) {
		to.WriteString(tells.name)
		for _, out := range tells.call.Call(r.arguments(v, tells.takes, nil)) {
			r.describe(to, out)
		}
		to.WriteString(separator)
	}
}

// readsBody tells whether a method tells of what a body does.
func readsBody(method reflect.Type) bool {
	return slices.Contains(slices.Collect(method.Ins()), reflect.TypeFor[codex.BodyReader]())
}

// telling gives the methods that tell of a value without being told anything.
func (r *round) telling(of reflect.Type) []*askable {
	all, known := r.tells[of]
	if !known {
		for m := range of.Methods() {
			if len(taken(m.Type)) == 1 && !readsBody(m.Type) && m.Name != askedCode && m.Name != askedSigned {
				all = append(all, askableOf(m))
			}
		}
		r.tells[of] = all
	}
	return all
}

// heeds fails when a question has another answer after an update that is told to concern none
// of what was asked for it.
func (d *declared) heeds(before [][]told, changed codex.Changed, after [][]told) {
	d.Helper()
	for i, on := range d.askers {
		if before[i] == nil || after[i] == nil || &before[i][0] == &after[i][0] {
			continue
		}
		for j, q := range on.questions {
			was, now := before[i][j], after[i][j]
			if now.asks != nil && now.gives != was.gives && was.asks != nil && !was.concernedBy(changed) {
				d.Errorf(errUnconcerned, on.label(q), now.gives, was.gives)
			}
		}
	}
}
