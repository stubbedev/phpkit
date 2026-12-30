package csfixer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	importGroupStart = token.TextNamespaceSeparator + string(rune(token.CharLeftBrace))
	importGroupEnd   = string(rune(token.CharRightBrace)) + statementEnd
)

type groupImport struct {
	onKind
	grouped [len(importKinds)]bool
}

// importKinds are the kinds of imports in the order of their groups, with what a use statement has for them.
var importKinds = [...]struct{ option, keyword string }{
	tokens.ImportClass:    {valueClassy, token.TextNone},
	tokens.ImportFunction: {valueFunctions, token.TextFunction + oneSpace},
	tokens.ImportConst:    {valueConstants, token.TextConst + oneSpace},
}

var importedParts = tokens.SetOf(token.Use, token.Whitespace, token.Identifier, token.NamespaceSeparator, token.As).
	Or(importKeywords)

func newGroupImport(o *options) fixer {
	every := []string{valueClassy, valueFunctions, valueConstants}
	r := groupImport{onKind: onKind(token.Use)}
	names := o.texts(optionGroupTypes, every, every)
	for kind, k := range importKinds {
		r.grouped[kind] = slices.Contains(names, k.option)
	}
	return r
}

// namespacedImport is an import of a name that has a namespace.
type namespacedImport struct {
	tokens.Import
	namespace string
}

func (r groupImport) fix(f *file) {
	for _, n := range slices.Backward(f.Namespaces()) {
		r.fixNamespace(f, f.ImportsIn(n))
	}
}

func (r groupImport) fixNamespace(f *file, imports []tokens.Import) {
	type group struct {
		kind      tokens.ImportKind
		namespace string
	}
	sizes := map[group]int{}
	var all []namespacedImport
	for _, i := range imports {
		if last := strings.LastIndex(i.Name, token.TextNamespaceSeparator); last > 0 && r.grouped[i.Kind] {
			all = append(all, namespacedImport{i, i.Name[:last]})
			sizes[group{i.Kind, i.Name[:last]}]++
		}
	}
	all = slices.DeleteFunc(all, func(i namespacedImport) bool { return sizes[group{i.Kind, i.namespace}] == 1 })
	slices.SortStableFunc(all, func(a, b namespacedImport) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(len(a.namespace), len(b.namespace)), cmp.Compare(a.Name, b.Name))
	})
	for _, i := range all {
		f.clearUse(i.Import)
	}
	for start := 0; start < len(all); {
		kind, at := all[start].Kind, all[start].Start
		var code strings.Builder
		for start < len(all) && all[start].Kind == kind {
			end := start + sizes[group{kind, all[start].namespace}]
			f.writeImportGroup(&code, all[start:end])
			start = end
		}
		f.Insert(f.clearedFrom(at), f.lexCode(code.String())...)
	}
}

// clearedFrom gives the first place from one on that has nothing. The groups of one kind move the places
// of the next, and PHP CS Fixer puts those where that leaves them.
func (f *file) clearedFrom(i int) int {
	for f.At(i) != (tokens.Token{}) {
		i++
	}
	return i
}

func (f *file) clearUse(i tokens.Import) {
	for at := i.Start; at < i.End; at++ {
		if f.At(at).In(importedParts) {
			f.Clear(at)
		}
	}
	if !f.At(i.End).Is(token.Semicolon) {
		return
	}
	f.Clear(i.End)
	if f.At(i.End + 1).IsWhitespace() {
		f.Clear(i.End + 1)
	}
}

func (f *file) writeImportGroup(code *strings.Builder, imports []namespacedImport) {
	first := imports[0]
	code.WriteString(token.TextUse + oneSpace + importKinds[first.Kind].keyword + first.namespace + importGroupStart)
	for n, i := range imports {
		if n > 0 {
			code.WriteString(listSeparator)
		}
		code.WriteString(i.Name[len(i.namespace)+1:])
		if i.Aliased {
			code.WriteString(aliasJoin + i.Short)
		}
	}
	code.WriteString(importGroupEnd + f.Newline)
}
