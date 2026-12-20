package main

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	functionMapPrefix = "resources/functionMap"
	functionMapBase   = functionMapPrefix + token.TextSourceExtension
	functionMapDelta  = functionMapPrefix + "_php%sdelta" + token.TextSourceExtension
	functionMetadata  = "resources/functionMetadata" + token.TextSourceExtension
	metadataEffects   = "effects"
	errMetadata       = "%s: entry %q is not an array of effects"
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
	name     string
	typ      string
	byRef    bool
	out      bool
	variadic bool
}

type mapEntry struct {
	returns string
	params  []mapParam
	pure    bool
}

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
		if old, ok := delta.Lookup(deltaOld); ok {
			for _, item := range old.Items() {
				key, ok := item.Key.Text()
				if !ok {
					return nil, fmt.Errorf(errMapEntry, name, item.Key.Kind())
				}
				delete(m, strings.ToLower(key))
			}
		}
		added, ok := delta.Lookup(deltaNew)
		if !ok {
			return nil, fmt.Errorf(errMapValue, name)
		}
		if err := m.add(name, added, overloaded); err != nil {
			return nil, err
		}
		out[v] = maps.Clone(m)
	}
	pure, err := readPure(files)
	if err != nil {
		return nil, err
	}
	for _, m := range out {
		for name := range overloaded {
			delete(m, name)
		}
		for _, name := range pure {
			e := m[name]
			e.pure = true
			m[name] = e
		}
	}
	return &out, nil
}

func readPure(files genfile.Files) ([]string, error) {
	src, ok := files[functionMetadata]
	if !ok {
		return nil, phpstan.Missing(functionMetadata)
	}
	var pure []string
	var bad error
	err := parser.Inspect(string(src), target, func(tree *ast.File) {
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
				key, ok := literalText(item.Key(), string(src))
				spec, isArray := ast.As[ast.Array](item.Value())
				if !ok || !isArray {
					bad = fmt.Errorf(errMetadata, functionMetadata, item.Key().Span().Text(string(src)))
					return
				}
				if effectless(spec, string(src)) {
					pure = append(pure, strings.ToLower(key))
				}
			}
		}
	})
	if err != nil {
		return nil, parser.FileError(functionMetadata, err)
	}
	return pure, bad
}

func effectless(spec ast.Array, src string) bool {
	if spec.Items().Len() != 1 {
		return false
	}
	item := spec.Items().At(0)
	name, ok := literalText(item.Key(), src)
	effects, isArray := ast.As[ast.Array](item.Value())
	return ok && name == metadataEffects && isArray && effects.Items().Len() == 0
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
	for _, item := range entries.Items() {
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
	if len(items) == 0 {
		return mapEntry{}, errNoReturn
	}
	returns, ok := items[0].Value.Text()
	if !ok {
		return mapEntry{}, errNoReturn
	}
	e := mapEntry{returns: returns, params: make([]mapParam, 0, len(items)-1)}
	for _, item := range items[1:] {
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
		name, p.out = strings.CutPrefix(name, writeOnlyPrefix)
		name = strings.TrimPrefix(strings.TrimPrefix(name, readWritePrefix), readOnlyPrefix)
	}
	p.name = name
	return p
}
