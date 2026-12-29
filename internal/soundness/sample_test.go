package soundness

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	samplesPath = "testdata/samples.txt"
	fieldEnd    = "\t"
	seedHigh    = 1

	maxDepth        = 4
	arrayDepth      = 3
	objectLimit     = 8
	shapesPerType   = 4
	returnsPerType  = 4
	exactFloat      = 'e'
	emptyArray      = "[]"
	quoteMark       = "'"
	escapedQuote    = `\'`
	escapedSlash    = `\\`
	newObject       = "new \\%s(%s)"
	enumCase        = "\\%s::%s"
	classOf         = "(%s)::class"
	returning       = "fn (...$a) => "
	intMinimum      = "PHP_INT_MIN"
	argumentName    = "$phpkit%d"
	assignArgument  = "%s = %s; "
	callArguments   = "%sreturn %s(%s);"
	listKeys        = 4
	callableExample = "strlen"
)

var (
	arraySizes  = [...]int{1, 2, 3, 1, 2}
	sampleKinds = map[types.Kind]string{
		types.KindNull: token.TextNull, types.KindVoid: token.TextNull, types.KindBool: token.TextBool, types.KindTrue: token.TextTrue, types.KindFalse: token.TextFalse,
		types.KindScalar: phpdoc.KeywordScalar, types.KindNumeric: phpdoc.KeywordNumeric, types.KindArrayKey: phpdoc.KeywordArrayKey, types.KindResource: phpdoc.KeywordResource,
	}
)

type sampler struct {
	cb      session.Declarations
	classes []codex.ClassLike
	arena   *types.Arena
	rng     *rand.Rand
	m       *membership
	pool    map[string][]string
}

func readSamples(t *testing.T) map[string][]string {
	t.Helper()
	text, err := os.ReadFile(samplesPath)
	if err != nil {
		t.Fatal(err)
	}
	pool := map[string][]string{}
	for line := range strings.Lines(string(text)) {
		kind, sample, _ := strings.Cut(strings.TrimSuffix(line, token.TextNewline), fieldEnd)
		if kind == token.TextString {
			if sample, err = strconv.Unquote(sample); err != nil {
				t.Fatal(err)
			}
		}
		pool[kind] = append(pool[kind], sample)
	}
	return pool
}

func quote(s string) string {
	return quoteMark + strings.ReplaceAll(strings.ReplaceAll(s, token.TextNamespaceSeparator, escapedSlash), quoteMark, escapedQuote) + quoteMark
}

func (g *sampler) shuffled(xs []string) []string {
	xs = slices.Clone(xs)
	g.rng.Shuffle(len(xs), func(i, j int) { xs[i], xs[j] = xs[j], xs[i] })
	return xs
}

func (g *sampler) one(xs []string) string { return xs[g.rng.IntN(len(xs))] }

// samples are PHP expressions whose values are of type t, in random order;
// none when the sampler cannot make one.
func (g *sampler) samples(t types.Type, depth int) []string {
	if t.IsNil() {
		return g.shuffled(g.pool[token.TextMixed])
	}
	if t.IsUnion() {
		var out []string
		for atom := range t.Atoms() {
			out = append(out, g.samples(atom, depth)...)
		}
		return g.shuffled(out)
	}
	switch t.Kind() {
	case types.KindArray, types.KindList, types.KindIterable:
		return g.arrays(t, depth)
	case types.KindShape:
		return g.shapes(t, depth)
	case types.KindCallable:
		return g.callables(t, depth)
	case types.KindTemplate:
		return g.samples(t.Bound(), depth)
	case types.KindIntersection:
		if t.Len() == 1 && t.At(0).Kind() == types.KindTemplate {
			return g.samples(t.At(0), depth)
		}
		return nil
	case types.KindNamed:
		return g.shuffled(g.objects(t, depth))
	}
	if kind, ok := sampleKinds[t.Kind()]; ok {
		return g.shuffled(g.pool[kind])
	}
	return g.shuffled(g.scalars(t, depth))
}

func (g *sampler) scalars(t types.Type, depth int) []string {
	switch t.Kind() {
	case types.KindMixed:
		if t.Subtracted().IsNil() && t.Mixed() == types.MixedAny {
			return g.pool[token.TextMixed]
		}
	case types.KindObject:
		if t.Subtracted().IsNil() {
			return g.pool[token.TextObject]
		}
	case types.KindIntLit:
		return []string{phpInt(t.IntValue())}
	case types.KindInt:
		return g.ints(t)
	case types.KindFloat:
		if _, bounded := t.FloatRange(); !bounded {
			return g.pool[token.TextFloat]
		}
	case types.KindFloatLit:
		return []string{strconv.FormatFloat(t.FloatValue(), exactFloat, -1, bits64)}
	case types.KindStringLit:
		s, _ := t.StringValue()
		return []string{quote(s)}
	case types.KindString:
		var out []string
		for _, s := range g.pool[token.TextString] {
			if inString(t, value{kind: stringValue, text: s, callable: s == callableExample}) {
				out = append(out, quote(s))
			}
		}
		return out
	case types.KindClassStringLit:
		return []string{quote(t.Class())}
	case types.KindClassString:
		return g.classStrings(t.Of(), depth)
	case types.KindEnumCase:
		return []string{fmt.Sprintf(enumCase, t.Class(), t.Name())}
	}
	return nil
}

func (g *sampler) ints(t types.Type) []string {
	var out []string
	add := func(i int64) {
		if g.m.holds(t, value{kind: intValue, integer: i}) {
			out = append(out, phpInt(i))
		}
	}
	for _, s := range g.pool[token.TextInt] {
		i, err := strconv.ParseInt(s, decimal, bits64)
		if err != nil {
			g.m.t.Fatal(err)
		}
		add(i)
	}
	r := t.Range()
	if r.HasMin {
		add(r.Min)
	}
	if r.HasMax {
		add(r.Max)
	}
	return out
}

func phpInt(i int64) string {
	if i == math.MinInt64 {
		return intMinimum
	}
	return strconv.FormatInt(i, decimal)
}

func (g *sampler) classStrings(of types.Type, depth int) []string {
	if of.Kind() == types.KindTemplate {
		of = of.Bound()
	}
	if of.IsNil() || of.Kind() == types.KindObject || of.Kind() == types.KindMixed {
		return g.pool[phpdoc.KeywordClassString]
	}
	var out []string
	for _, o := range g.samples(of, depth+1) {
		out = append(out, fmt.Sprintf(classOf, o))
	}
	return out
}

func (g *sampler) arrays(t types.Type, depth int) []string {
	var out []string
	if t.Kind() == types.KindIterable || !t.NonEmpty() {
		out = append(out, emptyArray)
	}
	if depth > arrayDepth {
		return out
	}
	values, keys := g.samples(t.Value(), depth+1), g.keys(t, depth)
	if len(values) == 0 || len(keys) == 0 {
		return out
	}
	for _, n := range arraySizes {
		items := make([]string, min(n, len(keys)))
		for i := range items {
			items[i] = keys[i] + g.one(values)
		}
		if t.Kind() != types.KindList {
			keys = g.shuffled(keys)
		}
		out = append(out, bracketed(items))
	}
	return g.shuffled(out)
}

func bracketed(items []string) string {
	return arrayOpen + strings.Join(items, itemSeparator) + arrayClose
}

func (g *sampler) keys(t types.Type, depth int) []string {
	if t.Kind() == types.KindList {
		return make([]string, listKeys)
	}
	key := t.Key()
	if key.Kind() == types.KindMixed {
		key = g.arena.ArrayKey()
	}
	var keys []string
	for _, k := range g.samples(key, depth+1) {
		if text := strings.Trim(k, quoteMark); text != k && isDecimalInt(text) && !g.m.holds(key, value{kind: intValue}) {
			continue
		}
		keys = append(keys, k+arrow)
	}
	return keys
}

func (g *sampler) shapes(t types.Type, depth int) []string {
	var out []string
	for range shapesPerType {
		var items []string
		dropped := false
		for item := range t.Elems() {
			if item.Optional() && (g.rng.IntN(2) == 0 || t.IsList() && dropped) {
				dropped = true
				continue
			}
			keys, values := g.samples(item.Key(), depth+1), g.samples(item.Value(), depth+1)
			if len(keys) == 0 || len(values) == 0 {
				if item.Optional() {
					continue
				}
				return nil
			}
			items = append(items, keys[0]+arrow+values[0])
		}
		if len(items) > 0 || !t.NonEmpty() {
			out = append(out, bracketed(items))
		}
	}
	return out
}

func (g *sampler) callables(t types.Type, depth int) []string {
	switch {
	case !t.HasSignature():
		return g.pool[token.TextCallable]
	case t.Return().Kind() == types.KindVoid:
		return g.pool[token.TextVoid]
	}
	returns := g.samples(t.Return(), depth+1)
	out := make([]string, min(len(returns), returnsPerType))
	for i := range out {
		out[i] = returning + returns[i]
	}
	return out
}

func (g *sampler) objects(t types.Type, depth int) []string {
	if t.Len() == 0 || strings.EqualFold(t.Class(), token.TextClosure) {
		if known, ok := g.pool[token.TextNamespaceSeparator+strings.ToLower(t.Class())]; ok {
			return known
		}
	}
	return g.projectObjects(t.Class(), depth)
}

func (g *sampler) projectObjects(class string, depth int) []string {
	if depth > maxDepth {
		return nil
	}
	var out []string
	for _, decl := range g.classes {
		if len(out) > objectLimit {
			break
		}
		if isAnonymous(decl) || !g.m.isA(decl.Name(), class) {
			continue
		}
		switch decl.Kind() {
		case symbols.Enum:
			for member := range decl.Members(codex.Unnoted{}) {
				if member.Kind() == symbols.Case {
					out = append(out, fmt.Sprintf(enumCase, decl.Name(), member.Name()))
				}
			}
		case symbols.Class:
			if created, ok := g.created(decl, depth); ok {
				out = append(out, created)
			}
		}
	}
	return out
}

func isAnonymous(c codex.ClassLike) bool { return strings.Contains(c.Name(), anonymousClass[:1]) }

// created makes an object. One of SimpleXML gets no options, as phpkit reports those with
// which PHP makes an object that it never initializes.
func (g *sampler) created(decl codex.ClassLike, depth int) (string, bool) {
	k, ok := g.cb.Class(decl.Name())
	if !ok || decl.Flags()&symbols.Abstract != 0 {
		return token.TextNone, false
	}
	constructor, ok := k.Method(token.TextConstructor)
	if !ok {
		return fmt.Sprintf(newObject, decl.Name(), token.TextNone), true
	}
	args, ok := g.arguments(constructor, depth+1)
	if g.m.isA(decl.Name(), token.TextSimpleXMLElement) {
		args = args[:min(len(args), 1)]
	}
	return fmt.Sprintf(newObject, decl.Name(), strings.Join(args, itemSeparator)), ok && constructor.Visibility() == symbols.Public
}

func (g *sampler) arguments(l codex.Lookup, depth int) ([]string, bool) {
	var args []string
	i := 0
	for p := range l.Params() {
		if p.Flags()&symbols.Variadic != 0 {
			break
		}
		s := g.samples(g.cb.Expand(g.arena, l.ParamType(g.arena, i)), depth)
		if len(s) == 0 {
			return nil, false
		}
		args = append(args, g.one(s))
		i++
	}
	return args, true
}

func call(target string, args []string) string {
	var assigned strings.Builder
	names := make([]string, len(args))
	for i, a := range args {
		names[i] = fmt.Sprintf(argumentName, i)
		fmt.Fprintf(&assigned, assignArgument, names[i], a)
	}
	return fmt.Sprintf(callArguments, assigned.String(), target, strings.Join(names, itemSeparator))
}
