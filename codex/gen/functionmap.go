package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/genfile"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionMapPrefix = "resources/functionMap"
	functionMapBase   = functionMapPrefix + token.TextSourceExtension
	functionMapDelta  = functionMapPrefix + "_php%sdelta" + token.TextSourceExtension
	functionMetadata  = "resources/functionMetadata" + token.TextSourceExtension
	metadataEffects   = "effects"
	metadataCallables = "pureUnlessCallableIsImpureParameters"
	metadataPassed    = "pureUnlessParameterPassedParameters"
	errMetadata       = "%s: entry %q is not an array of effects"
	sideEffectsFile   = "src/Reflection/SideEffects.php"
	sideEffectsClass  = `PHPStan\Reflection\SideEffects`
	readsGlobalName   = "READS_GLOBAL"
	nondeterministic  = "NONDETERMINISTIC"
	writesArgsName    = "WRITES_ARGS"
	writesThisName    = "WRITES_THIS"
	writesGlobalName  = "WRITES_GLOBAL"
	writesErrorName   = "WRITES_GLOBAL_ERROR"
	warnsName         = "WARNS"
	anyEffect         = asterisk
	subEffectSep      = "."
	errSideEffects    = "%s: no constant %s"
	deltaNew          = "new"
	deltaOld          = "old"
	alternativeMarker = "'"
	writeOnlyPrefix   = "w_"
	readWritePrefix   = "rw_"
	readOnlyPrefix    = "r_"
	optionalSuffix    = "="
	errMapValue       = "%s does not return a constant array"
	errMapEntry       = "%s: entry %q is not a signature"
	errMapSignature   = "%s: entry %q: %w"
	errMapParam       = "parameter %s => %s is not a name and a type"
	msgNoReturn       = "no return type"
)

var errNoReturn = errors.New(msgNoReturn)

type mapParam struct {
	name      string
	typ       string
	byRef     bool
	writeOnly bool
	readWrite bool
	variadic  bool
	optional  bool
	overloads []string
}

type entryKind uint8

const (
	unsignedEntry entryKind = iota
	signedEntry
	overloadedEntry
)

type mapEntry struct {
	kind    entryKind
	returns string
	params  []mapParam
	changed []int
	purity  purity
	decided *decidedReturn
}

type decidedReturn struct {
	argument, returns, otherwise string
}

type purity struct {
	listed         bool
	effectFree     bool
	readsStateOnly bool
	writesAll      bool
	writesNothing  bool
	leavesTraces   bool
	writesThis     bool
	writes         []string
	unlessCallable []string
	unlessPassed   []string
}

func (p purity) pure() bool {
	return p.effectFree && len(p.unlessCallable) == 0 && len(p.unlessPassed) == 0
}

func (e mapEntry) changes(index int) bool { return slices.Contains(e.changed, index) }

type functionMap map[string]mapEntry

type functionMaps [target + 1]functionMap

func readFunctionMaps(files genfile.Files) (*functionMaps, error) {
	base, err := evalFile(files, functionMapBase)
	if err != nil {
		return nil, err
	}
	m, overloaded := functionMap{}, map[string][]mapEntry{}
	if err := m.add(functionMapBase, base, overloaded); err != nil {
		return nil, err
	}
	var out functionMaps
	for v := token.PHP74; v <= target; v++ {
		name := fmt.Sprintf(functionMapDelta, v.Digits())
		delta, err := evalFile(files, name)
		if err != nil {
			return nil, err
		}
		replaced := functionMap{}
		if old, ok := delta.Lookup(deltaOld); ok {
			if err := replaced.add(name, old, map[string][]mapEntry{}); err != nil {
				return nil, err
			}
			for key := range replaced {
				delete(m, key)
			}
		}
		added, ok := delta.Lookup(deltaNew)
		if !ok {
			return nil, fmt.Errorf(errMapValue, name)
		}
		if err := m.add(name, added, overloaded); err != nil {
			return nil, err
		}
		for key, before := range replaced {
			if after, ok := m[key]; ok {
				after.changed = changedParams(before, after)
				m[key] = after
			}
		}
		out[v] = maps.Clone(m)
	}
	purities, err := readPurity(files)
	if err != nil {
		return nil, err
	}
	for _, m := range out {
		m.overload(overloaded)
		m.classify(purities)
	}
	return &out, nil
}

func (m functionMap) overload(others map[string][]mapEntry) {
	for name, entries := range others {
		if e, ok := m[name]; ok {
			m[name] = e.overloadedWith(entries)
		}
	}
}

func (e mapEntry) overloadedWith(others []mapEntry) mapEntry {
	first := others[0]
	if len(others) == 1 && len(e.params) > 0 && len(first.params) > 0 && e.params[0].typ != first.params[0].typ && first.params[0].typ != token.TextNone && first.returns != token.TextNone {
		e.decided = &decidedReturn{argument: first.params[0].typ, returns: first.returns, otherwise: e.returns}
	}
	e.kind, e.params = overloadedEntry, slices.Clone(e.params)
	for _, other := range others {
		for i := range min(len(e.params), len(other.params)) {
			if typ := other.params[i].typ; typ != token.TextNone {
				e.params[i].overloads = append(e.params[i].overloads, typ)
			}
		}
	}
	if slices.ContainsFunc(others, func(other mapEntry) bool { return other.returns != e.returns }) {
		e.returns = token.TextNone
	}
	return e
}

func (m functionMap) classify(purities map[string]purity) {
	for name, p := range purities {
		e := m[name]
		e.purity = p
		m[name] = e
	}
}

func changedParams(before, after mapEntry) []int {
	var out []int
	for i, p := range after.params {
		if i >= len(before.params) || before.params[i].typ != p.typ {
			out = append(out, i)
		}
	}
	return out
}

func readPurity(files genfile.Files) (map[string]purity, error) {
	src, ok := files[functionMetadata]
	if !ok {
		return nil, phpstan.Missing(functionMetadata)
	}
	kinds, err := readEffectKinds(files)
	if err != nil {
		return nil, err
	}
	purities := map[string]purity{}
	var bad error
	err = parser.Inspect(string(src), target, func(tree *ast.File) {
		m := metadataReader{src: string(src), names: names.Resolve(tree, string(src)), effectKinds: kinds}
		for s := range tree.Program().TopLevel() {
			ret, ok := ast.As[ast.Return](s)
			if !ok {
				continue
			}
			entries, ok := ast.As[ast.Array](ret.Value())
			if !ok {
				bad = fmt.Errorf(errMapValue, functionMetadata)
				return
			}
			for _, item := range entries.Items().All() {
				key, ok := literalText(item.Key(), m.src)
				spec, isArray := ast.As[ast.Array](item.Value())
				if !ok || !isArray {
					bad = fmt.Errorf(errMetadata, functionMetadata, item.Key().Span().Text(m.src))
					return
				}
				p, ok := m.purityOf(spec)
				if !ok {
					bad = fmt.Errorf(errMetadata, functionMetadata, key)
					return
				}
				purities[strings.ToLower(key)] = p
			}
		}
	})
	if err != nil {
		return nil, parser.FileError(functionMetadata, err)
	}
	return purities, bad
}

type effectKinds struct {
	constants    map[string]string
	readsGlobal  string
	varies       string
	writesArgs   string
	writesThis   string
	writesGlobal string
	writesError  string
	warns        string
}

func readEffectKinds(files genfile.Files) (effectKinds, error) {
	src, ok := files[sideEffectsFile]
	if !ok {
		return effectKinds{}, phpstan.Missing(sideEffectsFile)
	}
	constants := map[string]string{}
	err := parser.Inspect(string(src), target, func(tree *ast.File) {
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			c, ok := ast.As[ast.ClassConst](n)
			if !ok {
				return true
			}
			for _, item := range c.Items().All() {
				if value, ok := literalText(item.Value(), string(src)); ok {
					constants[item.Name().Span().Text(string(src))] = value
				}
			}
			return false
		})
	})
	if err != nil {
		return effectKinds{}, parser.FileError(sideEffectsFile, err)
	}
	out := effectKinds{constants: constants}
	for _, kind := range [...]struct {
		into *string
		name string
	}{
		{&out.readsGlobal, readsGlobalName},
		{&out.varies, nondeterministic},
		{&out.writesArgs, writesArgsName},
		{&out.writesThis, writesThisName},
		{&out.writesGlobal, writesGlobalName},
		{&out.writesError, writesErrorName},
		{&out.warns, warnsName},
	} {
		effect, ok := constants[kind.name]
		if !ok {
			return effectKinds{}, fmt.Errorf(errSideEffects, sideEffectsFile, kind.name)
		}
		*kind.into = effect
	}
	return out, nil
}

type metadataReader struct {
	src   string
	names *names.Table
	effectKinds
}

func (m metadataReader) purityOf(spec ast.Array) (purity, bool) {
	p := purity{listed: true}
	for _, item := range spec.Items().All() {
		name, ok := literalText(item.Key(), m.src)
		values, isArray := ast.As[ast.Array](item.Value())
		if !ok || !isArray {
			return purity{}, false
		}
		switch name {
		case metadataEffects:
			effects, ok := m.effects(values)
			if !ok {
				return purity{}, false
			}
			p.effectFree = len(effects) == 0
			p.readsStateOnly = !p.effectFree && !slices.ContainsFunc(effects, func(e string) bool { return !isEffect(e, m.readsGlobal) && !isEffect(e, m.varies) })
			p.writesAll = slices.Equal(effects, []string{anyEffect}) || slices.Contains(effects, m.writesArgs)
			p.writes = m.writtenParams(effects)
			p.writesThis = slices.ContainsFunc(effects, func(e string) bool { return isEffect(e, m.writesThis) })
			p.writesNothing = !p.effectFree && !p.writesThis && !slices.ContainsFunc(effects, func(e string) bool {
				return e == anyEffect || strings.HasPrefix(e, m.writesArgs) || isEffect(e, m.writesGlobal)
			})
			p.leavesTraces = !p.effectFree && !p.writesAll && !slices.ContainsFunc(effects, func(e string) bool {
				return !strings.HasPrefix(e, m.writesArgs) && !isEffect(e, m.writesError) && !isEffect(e, m.warns)
			})
		case metadataCallables:
			p.unlessCallable = flaggedParams(values, m.src)
		case metadataPassed:
			p.unlessPassed = flaggedParams(values, m.src)
		default:
			return purity{}, false
		}
	}
	return p, true
}

func isEffect(effect, kind string) bool {
	return effect == kind || strings.HasPrefix(effect, kind+subEffectSep)
}

func (m metadataReader) effects(values ast.Array) ([]string, bool) {
	out := make([]string, 0, values.Items().Len())
	for _, item := range values.Items().All() {
		effect, ok := m.effect(item.Value())
		if !ok {
			return nil, false
		}
		out = append(out, effect)
	}
	return out, true
}

func (m metadataReader) writtenParams(effects []string) []string {
	var out []string
	for _, effect := range effects {
		list, ok := strings.CutPrefix(effect, m.writesArgs)
		if !ok || list == token.TextNone {
			continue
		}
		for name := range strings.SplitSeq(strings.TrimSuffix(strings.TrimPrefix(list, token.TextLeftParen), closeParen), listSep) {
			out = append(out, strings.TrimPrefix(name, token.TextVariablePrefix))
		}
	}
	return out
}

func (m metadataReader) effect(e ast.Expr) (string, bool) {
	if concat, ok := ast.As[ast.Binary](e); ok {
		left, okLeft := m.effect(concat.Left())
		right, okRight := m.effect(concat.Right())
		return left + right, okLeft && okRight && concat.Op() == token.Dot
	}
	fetch, ok := ast.As[ast.ClassConstFetch](e)
	if !ok {
		return literalText(e, m.src)
	}
	class := fetch.Class().Span()
	if !strings.EqualFold(m.names.Class(class.Text(m.src), class.Start), sideEffectsClass) {
		return token.TextNone, false
	}
	effect, ok := m.constants[fetch.Name().Span().Text(m.src)]
	return effect, ok
}

func flaggedParams(values ast.Array, src string) []string {
	var out []string
	for _, item := range values.Items().All() {
		name, ok := literalText(item.Key(), src)
		if ok && strings.EqualFold(item.Value().Span().Text(src), token.TextTrue) {
			out = append(out, name)
		}
	}
	return out
}

func literalText(e ast.Expr, src string) (string, bool) {
	lit, ok := ast.As[ast.Literal](e)
	if !ok {
		return token.TextNone, false
	}
	return lexer.Unquote(lit.Span().Text(src))
}

func evalFile(files genfile.Files, name string) (consteval.Value, error) {
	src, ok := files[name]
	if !ok {
		return consteval.Value{}, phpstan.Missing(name)
	}
	var value consteval.Value
	var found bool
	err := parser.Inspect(string(src), target, func(tree *ast.File) {
		value, found = consteval.Returned(tree, string(src), names.Resolve(tree, string(src)))
	})
	if err != nil {
		return consteval.Value{}, parser.FileError(name, err)
	}
	if !found || value.Kind() != consteval.Array {
		return consteval.Value{}, fmt.Errorf(errMapValue, name)
	}
	return value, nil
}

func (m functionMap) add(file string, entries consteval.Value, overloaded map[string][]mapEntry) error {
	for _, item := range entries.Items().All() {
		key, ok := item.Key.Text()
		if !ok || item.Value.Kind() != consteval.Array {
			return fmt.Errorf(errMapEntry, file, key)
		}
		entry, err := readEntry(item.Value)
		if err != nil {
			return fmt.Errorf(errMapSignature, file, key, err)
		}
		if name, _, alternative := strings.Cut(key, alternativeMarker); alternative {
			name = strings.ToLower(name)
			overloaded[name] = append(overloaded[name], entry)
			continue
		}
		m[strings.ToLower(key)] = entry
	}
	return nil
}

func readEntry(v consteval.Value) (mapEntry, error) {
	items := v.Items()
	if items.Len() == 0 {
		return mapEntry{}, errNoReturn
	}
	returns, ok := items.At(0).Value.Text()
	if !ok {
		return mapEntry{}, errNoReturn
	}
	e := mapEntry{kind: signedEntry, returns: returns, params: make([]mapParam, 0, items.Len()-1)}
	for i := 1; i < items.Len(); i++ {
		item := items.At(i)
		name, ok := item.Key.Text()
		typ, okType := item.Value.Text()
		if !ok || !okType {
			return mapEntry{}, fmt.Errorf(errMapParam, item.Key.Kind(), item.Value.Kind())
		}
		e.params = append(e.params, readMapParam(name, typ))
	}
	return e, nil
}

func readMapParam(name, typ string) mapParam {
	p := mapParam{typ: typ}
	name, p.optional = strings.CutSuffix(name, optionalSuffix)
	name, p.byRef = strings.CutPrefix(name, string(rune(token.CharAmpersand)))
	name, p.variadic = strings.CutPrefix(name, token.TextEllipsis)
	if p.byRef {
		name, p.writeOnly = strings.CutPrefix(name, writeOnlyPrefix)
		name, p.readWrite = strings.CutPrefix(name, readWritePrefix)
		name = strings.TrimPrefix(name, readOnlyPrefix)
	}
	p.name = name
	return p
}
