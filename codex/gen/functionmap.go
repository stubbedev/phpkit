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
	variadic  bool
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
}

type purity struct {
	effectFree     bool
	readsStateOnly bool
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
	m, overloaded := functionMap{}, map[string]bool{}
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
			if err := replaced.add(name, old, map[string]bool{}); err != nil {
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
		for name := range overloaded {
			if e, ok := m[name]; ok {
				e.kind = overloadedEntry
				m[name] = e
			}
		}
		for name, p := range purities {
			e := m[name]
			e.purity = p
			m[name] = e
		}
	}
	return &out, nil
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
	unobserved, err := readUnobservedEffects(files)
	if err != nil {
		return nil, err
	}
	purities := map[string]purity{}
	var bad error
	err = parser.Inspect(string(src), target, func(tree *ast.File) {
		m := metadataReader{src: string(src), names: names.Resolve(tree, string(src)), constants: unobserved.constants, unobserved: unobserved.effects}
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
				if p := m.purityOf(spec); p.effectFree || p.readsStateOnly {
					purities[strings.ToLower(key)] = p
				}
			}
		}
	})
	if err != nil {
		return nil, parser.FileError(functionMetadata, err)
	}
	return purities, bad
}

type unobservedEffects struct {
	constants map[string]string
	effects   [2]string
}

func readUnobservedEffects(files genfile.Files) (unobservedEffects, error) {
	src, ok := files[sideEffectsFile]
	if !ok {
		return unobservedEffects{}, phpstan.Missing(sideEffectsFile)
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
		return unobservedEffects{}, parser.FileError(sideEffectsFile, err)
	}
	out := unobservedEffects{constants: constants}
	for i, name := range [...]string{readsGlobalName, nondeterministic} {
		effect, ok := constants[name]
		if !ok {
			return unobservedEffects{}, fmt.Errorf(errSideEffects, sideEffectsFile, name)
		}
		out.effects[i] = effect
	}
	return out, nil
}

type metadataReader struct {
	src        string
	names      *names.Table
	constants  map[string]string
	unobserved [2]string
}

func (m metadataReader) purityOf(spec ast.Array) purity {
	var p purity
	for _, item := range spec.Items().All() {
		name, ok := literalText(item.Key(), m.src)
		values, isArray := ast.As[ast.Array](item.Value())
		if !ok || !isArray {
			return purity{}
		}
		switch name {
		case metadataEffects:
			p.effectFree = values.Items().Len() == 0
			p.readsStateOnly = !p.effectFree && m.onlyUnobserved(values)
		case metadataCallables:
			p.unlessCallable = flaggedParams(values, m.src)
		case metadataPassed:
			p.unlessPassed = flaggedParams(values, m.src)
		default:
			return purity{}
		}
	}
	return p
}

func (m metadataReader) onlyUnobserved(effects ast.Array) bool {
	for _, item := range effects.Items().All() {
		effect, ok := m.effect(item.Value())
		if !ok || !slices.ContainsFunc(m.unobserved[:], func(base string) bool {
			return effect == base || strings.HasPrefix(effect, base+subEffectSep)
		}) {
			return false
		}
	}
	return true
}

func (m metadataReader) effect(e ast.Expr) (string, bool) {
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

func (m functionMap) add(file string, entries consteval.Value, overloaded map[string]bool) error {
	for _, item := range entries.Items().All() {
		key, ok := item.Key.Text()
		if !ok || item.Value.Kind() != consteval.Array {
			return fmt.Errorf(errMapEntry, file, key)
		}
		if name, _, alternative := strings.Cut(key, alternativeMarker); alternative {
			overloaded[strings.ToLower(name)] = true
			continue
		}
		entry, err := readEntry(item.Value)
		if err != nil {
			return fmt.Errorf(errMapSignature, file, key, err)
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
	name = strings.TrimSuffix(name, optionalSuffix)
	name, p.byRef = strings.CutPrefix(name, string(rune(token.CharAmpersand)))
	name, p.variadic = strings.CutPrefix(name, token.TextEllipsis)
	if p.byRef {
		name, p.writeOnly = strings.CutPrefix(name, writeOnlyPrefix)
		name = strings.TrimPrefix(strings.TrimPrefix(name, readWritePrefix), readOnlyPrefix)
	}
	p.name = name
	return p
}
