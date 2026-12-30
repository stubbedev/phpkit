package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	setCompilerOptimized = "@compiler_optimized"
	// compilerOptimized has the functions that PHP compiles to something else than a call when it knows
	// that no function of the namespace is meant.
	compilerOptimized = `
array_key_exists array_slice assert boolval call_user_func call_user_func_array chr count defined
doubleval floatval func_get_args func_num_args get_called_class get_class gettype in_array intval
is_array is_bool is_double is_float is_int is_integer is_long is_null is_object is_real is_resource
is_scalar is_string ord sizeof sprintf strlen strval constant define dirname extension_loaded
function_exists is_callable ini_get
`
)

type nativeFunctionInvocation struct {
	onKind
	all, internal      bool
	included, excluded map[string]bool
	namespacedOnly     bool
	strict             bool
}

func newNativeFunctionInvocation(o *options) fixer {
	sets := []string{setAll, setInternal, setCompilerOptimized}
	include := o.functionNames(optionInclude, []string{setCompilerOptimized}, sets)
	r := nativeFunctionInvocation{
		onKind:         onKind(token.Identifier),
		all:            slices.Contains(include, setAll),
		internal:       slices.Contains(include, setInternal),
		excluded:       lowerNames(o.functionNames(optionExclude, nil, nil)),
		namespacedOnly: o.choice(optionScope, valueAll, valueAll, valueNamespaced) == valueNamespaced,
		strict:         o.flag(optionStrict, true),
	}
	r.included = lowerNames(slices.DeleteFunc(slices.Clone(include), func(name string) bool { return slices.Contains(sets, name) }))
	if !r.internal && slices.Contains(include, setCompilerOptimized) {
		maps.Copy(r.included, lowerNames(strings.Fields(compilerOptimized)))
	}
	return r
}

// functionNames gives an option that is a list of functions, or of sets of them when it takes any.
func (o *options) functionNames(option string, otherwise, sets []string) []string {
	names := o.texts(option, otherwise, nil)
	for _, name := range names {
		if name == token.TextNone || strings.Trim(name, tokens.Blanks) != name ||
			sets != nil && strings.HasPrefix(name, setPrefix) && !slices.Contains(sets, name) {
			o.refuse(optionIs, option, name)
		}
	}
	return names
}

func lowerNames(names []string) map[string]bool {
	all := make(map[string]bool, len(names))
	for _, name := range names {
		all[token.ToLowerASCII(name)] = true
	}
	return all
}

func (r nativeFunctionInvocation) fix(f *file) {
	if !r.namespacedOnly {
		r.fixCalls(f, 0, f.Len()-1, false)
		return
	}
	for _, n := range slices.Backward(f.Namespaces()) {
		r.fixCalls(f, n.Start, n.ScopeEnd, n.IsGlobal())
	}
}

// fixCalls puts a \ before the names of functions between two places, or only takes those out that
// should not be there.
func (r nativeFunctionInvocation) fixCalls(f *file, start, end int, onlyRemove bool) {
	var calls []int
	for i := start; i < end; i++ {
		if !f.At(i).Is(token.Identifier) || !f.IsGlobalCall(i) {
			continue
		}
		if onlyRemove || !r.isNative(f, f.At(i).Text) {
			if r.strict {
				f.clearSeparatorBefore(i)
			}
			continue
		}
		if !f.At(f.Prev(i)).Is(token.NamespaceSeparator) {
			calls = append(calls, i)
		}
	}
	f.InsertAll(tokensAt(calls, tokens.Of(token.NamespaceSeparator)))
}

func (r nativeFunctionInvocation) isNative(f *file, name string) bool {
	name = token.ToLowerASCII(name)
	if r.excluded[name] {
		return false
	}
	if r.all || r.included[name] {
		return true
	}
	_, native := nativeNamesOf(f.Version).functions[name]
	return r.internal && native
}
