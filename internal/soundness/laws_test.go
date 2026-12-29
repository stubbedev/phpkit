package soundness

import (
	"flag"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	lawsDir      = "testdata/laws"
	anotherKey   = "other"
	derivedFlag  = "derived"
	derivedUsage = "how many types that the operations gave to check the operations with"
	fixedDerived = 40

	membersPerType = 24
	deepestMember  = 3

	lawUnion                      = "Union"
	lawUnionExactly               = "UnionExactly"
	lawUnionInMixed               = "UnionInMixed"
	lawBenevolent                 = "Benevolent"
	lawWiden                      = "Widen"
	lawIntersect                  = "Intersect"
	lawSubtract                   = "Subtract"
	lawContains                   = "Contains"
	lawDisjoint                   = "Disjoint"
	lawGeneralize                 = "Generalize of Subtract"
	lawGeneralizeTemplateArgument = "GeneralizeTemplateArgument of Subtract"
	lawGeneralizeLessSpecific     = "GeneralizeLessSpecific of Subtract"
	lawGeneralizeSpecific         = "GeneralizeSpecific of Subtract"
	lawUnbounded                  = "Unbounded of Subtract"

	msgLaw  = "%s of %s and %s is %s, which leaves out %s"
	logLaws = "%d types, %d values"
)

var derived = flag.Int(derivedFlag, fixedDerived, derivedUsage)

// law is an operation on two types with the values that have to be in what it gives, by
// whether they are in the one and in the other.
type law struct {
	name  string
	apply func(l *laws, a *types.Arena, x, y types.Type) types.Type
	keeps func(inX, inY bool) bool
}

func inEither(inX, inY bool) bool { return inX || inY }

func inBoth(inX, inY bool) bool { return inX && inY }

func inFirst(inX, inY bool) bool { return inX && !inY }

// generalOfRest gives a more general type of what is left of a type without another.
func generalOfRest(general func(*types.Arena, types.Type) types.Type) func(l *laws, a *types.Arena, x, y types.Type) types.Type {
	return func(l *laws, a *types.Arena, x, y types.Type) types.Type {
		return general(a, l.check.Subtract(a, x, y, l))
	}
}

var typeLaws = [...]law{
	{lawUnion, func(_ *laws, a *types.Arena, x, y types.Type) types.Type { return a.Union(x, y) }, inEither},
	{lawUnionExactly, func(_ *laws, a *types.Arena, x, y types.Type) types.Type { return a.UnionExactly(x, y) }, inEither},
	{lawUnionInMixed, func(_ *laws, a *types.Arena, x, y types.Type) types.Type { return a.UnionInMixed(x, y) }, inEither},
	{lawBenevolent, func(_ *laws, a *types.Arena, x, y types.Type) types.Type { return a.Benevolent(x, y) }, inEither},
	{lawWiden, func(_ *laws, a *types.Arena, x, y types.Type) types.Type { return a.Widen(x, y) }, inEither},
	{lawIntersect, func(l *laws, a *types.Arena, x, y types.Type) types.Type { return l.check.Intersect(a, x, y) }, inBoth},
	{lawSubtract, func(l *laws, a *types.Arena, x, y types.Type) types.Type { return l.check.Subtract(a, x, y, l) }, inFirst},
	{lawContains, func(l *laws, a *types.Arena, x, y types.Type) types.Type {
		if l.check.Contains(x, y) {
			return x
		}
		return types.Type{}
	}, func(_, inY bool) bool { return inY }},
	{lawDisjoint, func(l *laws, a *types.Arena, x, y types.Type) types.Type {
		if l.check.Disjoint(x, y) {
			return a.Never()
		}
		return types.Type{}
	}, inBoth},
	{lawGeneralize, generalOfRest((*types.Arena).Generalize), inFirst},
	{lawGeneralizeTemplateArgument, generalOfRest((*types.Arena).GeneralizeTemplateArgument), inFirst},
	{lawGeneralizeLessSpecific, generalOfRest((*types.Arena).GeneralizeLessSpecific), inFirst},
	{lawGeneralizeSpecific, generalOfRest((*types.Arena).GeneralizeSpecific), inFirst},
	{lawUnbounded, generalOfRest((*types.Arena).Unbounded), inFirst},
}

// laws has the types to check the operations with, and the values that tell them apart.
type laws struct {
	m      *membership
	cb     *codex.Codebase
	check  *types.Checker
	arena  *types.Arena
	rng    *rand.Rand
	types  []types.Type
	values []value
	seen   map[string]bool
	pool   map[types.Kind][]value
	object []value
}

// TestTypeOperationsHoldForValues checks what the operations on types are to mean with
// values: whether a value is in a type is decided by membership, not by the operations.
func TestTypeOperationsHoldForValues(t *testing.T) {
	l := readLaws(t)
	within := make([][]bool, len(l.types))
	for i, typ := range l.types {
		within[i] = l.within(typ)
	}
	for i := range l.types {
		for j := range l.types {
			for _, rule := range typeLaws {
				l.holds(rule, l.types[i], l.types[j], within[i], within[j])
			}
		}
	}
	t.Logf(logLaws, len(l.types), len(l.values))
	var made []types.Type
	for range *derived {
		x, y := l.types[l.rng.IntN(len(l.types))], l.types[l.rng.IntN(len(l.types))]
		if given := typeLaws[l.rng.IntN(len(typeLaws))].apply(l, l.arena, x, y); !given.IsNil() && !slices.Contains(l.types, given) && !slices.Contains(made, given) {
			made = append(made, given)
		}
	}
	for _, x := range made {
		inX := l.within(x)
		for j, y := range l.types {
			for _, rule := range typeLaws {
				l.holds(rule, x, y, inX, within[j])
				l.holds(rule, y, x, within[j], inX)
			}
		}
	}
}

func readLaws(t *testing.T) *laws {
	t.Helper()
	cb, files := codextest.Load(t, lawsDir)
	l := &laws{
		m: &membership{t: t, cb: cb}, cb: cb, check: types.NewChecker(cb), arena: types.NewArena(),
		rng: rand.New(rand.NewPCG(*seed, seedHigh)), seen: map[string]bool{},
	}
	l.arena.NormalizeAgainst(cb)
	l.readPool(t, readSamples(t))
	for _, f := range files {
		for class := range f.Scan.Classes() {
			l.readClass(class)
		}
	}
	for _, typ := range slices.Clone(l.types) {
		for _, v := range l.members(typ, 0) {
			l.add(v)
		}
	}
	return l
}

func (l *laws) readClass(class codex.ClassLike) {
	if class.Kind() == symbols.Class && class.Flags()&symbols.Abstract == 0 {
		l.object = append(l.object, value{kind: objectValue, text: class.Name()})
	}
	for member := range class.Members(codex.Unnoted{}) {
		if member.Kind() == symbols.Case {
			l.object = append(l.object, value{kind: caseValue, text: class.Name() + token.TextDoubleColon + member.Name()})
		}
		if class.Kind() != symbols.Interface {
			continue
		}
		for p := range member.Params() {
			l.types = append(l.types, l.cb.Expand(l.arena, l.arena.Import(p.Type())))
		}
	}
}

// readPool reads the samples that PHP and this test write alike.
func (l *laws) readPool(t *testing.T, samples map[string][]string) {
	t.Helper()
	l.pool = map[types.Kind][]value{
		types.KindNull: {{kind: nullValue}},
		types.KindBool: {{kind: boolValue}, {kind: boolValue, yes: true}},
	}
	for _, s := range samples[token.TextInt] {
		i, err := strconv.ParseInt(s, decimal, bits64)
		if err != nil {
			t.Fatal(err)
		}
		l.pool[types.KindInt] = append(l.pool[types.KindInt], value{kind: intValue, integer: i})
	}
	for _, s := range samples[token.TextFloat] {
		if f, err := strconv.ParseFloat(s, bits64); err == nil {
			l.pool[types.KindFloat] = append(l.pool[types.KindFloat], value{kind: floatValue, float: f})
		}
	}
	for _, s := range samples[token.TextString] {
		l.pool[types.KindString] = append(l.pool[types.KindString], value{kind: stringValue, text: s, callable: s == callableExample})
	}
}

func (l *laws) add(v value) {
	if text := v.String(); !l.seen[text] {
		l.seen[text] = true
		l.values = append(l.values, v)
	}
}

func (l *laws) within(t types.Type) []bool {
	in := make([]bool, len(l.values))
	for i, v := range l.values {
		in[i] = l.m.holds(t, v)
	}
	return in
}

func (l *laws) holds(rule law, x, y types.Type, inX, inY []bool) {
	l.m.t.Helper()
	given := rule.apply(l, l.arena, x, y)
	if given.IsNil() {
		return
	}
	for i, v := range l.values {
		if rule.keeps(inX[i], inY[i]) && !l.m.holds(given, v) {
			l.m.t.Errorf(msgLaw, rule.name, x, y, given, v)
			return
		}
	}
}

// members gives values of a type, and others near to it, by what the type says. Not all of
// them are in it.
func (l *laws) members(t types.Type, depth int) []value {
	if depth > deepestMember {
		return nil
	}
	if t.IsUnion() {
		var out []value
		for atom := range t.Atoms() {
			out = append(out, l.members(atom, depth)...)
		}
		return l.some(out, depth)
	}
	switch t.Kind() {
	case types.KindTemplate:
		return l.members(t.Bound(), depth)
	case types.KindRecursive:
		return l.members(l.arena.Unfold(t), depth)
	case types.KindIntersection:
		var out []value
		for part := range t.Elems() {
			out = append(out, l.members(part, depth)...)
		}
		return l.some(out, depth)
	case types.KindArray, types.KindList, types.KindIterable:
		return l.some(l.arrays(t, depth), depth)
	case types.KindShape:
		return l.some(l.shapes(t, depth), depth)
	case types.KindIntLit, types.KindInt:
		r, out := t.Range(), slices.Clone(l.pool[types.KindInt])
		if r.HasMin {
			out = append(out, value{kind: intValue, integer: r.Min}, value{kind: intValue, integer: r.Min - 1})
		}
		if r.HasMax {
			out = append(out, value{kind: intValue, integer: r.Max}, value{kind: intValue, integer: r.Max + 1})
		}
		return l.inside(t, out, depth)
	case types.KindStringLit:
		s, _ := t.StringValue()
		return []value{{kind: stringValue, text: s}}
	case types.KindFloatLit:
		return []value{{kind: floatValue, float: t.FloatValue()}}
	}
	out := slices.Clone(l.object)
	for _, kind := range [...]types.Kind{types.KindNull, types.KindBool, types.KindInt, types.KindFloat, types.KindString} {
		out = append(out, l.pool[kind]...)
	}
	for _, object := range l.object {
		out = append(out, value{kind: stringValue, text: object.text})
	}
	return l.inside(t, append(out, value{kind: arrayValue}), depth)
}

// inside gives those of some values that are in a type.
func (l *laws) inside(t types.Type, values []value, depth int) []value {
	return l.some(slices.DeleteFunc(values, func(v value) bool { return !l.m.holds(t, v) }), depth)
}

// some gives a few of many values, but for a type that is not within another.
func (l *laws) some(values []value, depth int) []value {
	if depth == 0 || len(values) <= membersPerType {
		return values
	}
	l.rng.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	return values[:membersPerType]
}

func (l *laws) one(values []value) value { return values[l.rng.IntN(len(values))] }

// keyed puts a value under a key, as PHP keeps it.
func (v *value) keyed(key, held value) {
	if key.kind == stringValue && isDecimalInt(key.text) {
		i, _ := strconv.ParseInt(key.text, decimal, bits64)
		key = value{kind: intValue, integer: i}
	}
	if at := slices.IndexFunc(v.keys, func(k value) bool { return k.String() == key.String() }); at >= 0 {
		v.values[at] = held
		return
	}
	v.keys, v.values = append(v.keys, key), append(v.values, held)
}

func (l *laws) arrays(t types.Type, depth int) []value {
	out, held := []value{{kind: arrayValue}}, l.members(t.Value(), depth+1)
	if len(held) == 0 {
		return out
	}
	var keys []value
	if t.Kind() != types.KindList {
		keys = slices.DeleteFunc(l.members(t.Key(), depth+1), func(k value) bool { return k.kind != intValue && k.kind != stringValue })
	}
	for i := range held {
		array := value{kind: arrayValue}
		for n := range arraySizes[i%len(arraySizes)] {
			key := value{kind: intValue, integer: int64(n)}
			if len(keys) > 0 && i%2 == 0 {
				key = l.one(keys)
			}
			array.keyed(key, l.one(held))
		}
		out = append(out, array)
	}
	return out
}

func (l *laws) shapes(t types.Type, depth int) []value {
	var out []value
	for range membersPerType {
		array := value{kind: arrayValue}
		for item := range t.Elems() {
			held := l.members(item.Value(), depth+1)
			if len(held) == 0 || item.Optional() && l.rng.IntN(2) == 0 {
				continue
			}
			for _, key := range l.members(item.Key(), depth+1) {
				array.keyed(key, l.one(held))
			}
		}
		out = append(out, array)
		if held := l.members(t.Value(), depth+1); t.Unsealed() && len(held) > 0 {
			more := value{kind: arrayValue, keys: slices.Clone(array.keys), values: slices.Clone(array.values)}
			more.keyed(value{kind: stringValue, text: anotherKey}, l.one(held))
			out = append(out, more)
		}
	}
	return out
}

// Cases gives the cases of an enum of the test.
func (l *laws) Cases(dst *types.Arena, enum string) (types.Type, bool) {
	var cases []types.Type
	for _, v := range l.object {
		if class, name, _ := strings.Cut(v.text, token.TextDoubleColon); v.kind == caseValue && class == enum {
			cases = append(cases, dst.EnumCase(enum, name))
		}
	}
	return dst.Union(cases...), len(cases) > 0
}

func (l *laws) Permitted(*types.Arena, string) (types.Type, bool) { return types.Type{}, false }
