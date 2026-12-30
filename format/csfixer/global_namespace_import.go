package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// globalUse is what is done with names of the global namespace.
type globalUse uint8

const (
	leaveGlobal globalUse = iota
	importGlobal
	qualifyGlobal
)

type globalNamespaceImport struct {
	constants, functions, classes globalUse
}

func newGlobalNamespaceImport(o *options) fixer {
	return globalNamespaceImport{
		constants: globalUseOf(o, optionImportConstants, leaveGlobal),
		functions: globalUseOf(o, optionImportFunctions, leaveGlobal),
		classes:   globalUseOf(o, optionImportClasses, importGlobal),
	}
}

func globalUseOf(o *options, name string, otherwise globalUse) globalUse {
	v, given := o.value(name)
	switch {
	case !given:
		return otherwise
	case v == nil:
		return leaveGlobal
	case o.flag(name, false):
		return importGlobal
	default:
		return qualifyGlobal
	}
}

var globalNamespaceUses = tokens.SetOf(token.DocComment, token.NamespaceSeparator, token.Use)

func (globalNamespaceImport) candidate(l *tokens.List) bool {
	return l.Count(token.Namespace) == 1 && l.FoundAny(globalNamespaceUses) && l.IsOnlyPHP()
}

func (r globalNamespaceImport) fix(f *file) {
	namespaces := f.Namespaces()
	if len(namespaces) != 1 || namespaces[0].IsGlobal() {
		return
	}
	uses := f.SingleImports()
	at := namespaces[0].End + 1
	if len(uses) > 0 {
		at = uses[len(uses)-1].End + 1
	}
	var imports []newImports
	for _, names := range [...]struct {
		kind tokens.ImportKind
		do   globalUse
	}{{tokens.ImportConst, r.constants}, {tokens.ImportFunction, r.functions}, {tokens.ImportClass, r.classes}} {
		switch names.do {
		case importGlobal:
			imports = append(imports, newImports{kind: names.kind, names: newGlobalNames(f, names.kind, uses).importAll()})
		case qualifyGlobal:
			newGlobalNames(f, names.kind, withoutAliases(uses)).qualifyAll()
		}
	}
	if len(imports) > 0 {
		f.insertImports(imports, at)
	}
}

func withoutAliases(uses []tokens.Import) []tokens.Import {
	return slices.DeleteFunc(slices.Clone(uses), func(use tokens.Import) bool { return use.Aliased })
}

// globalNames is what a file names of one kind.
type globalNames struct {
	*file
	kind tokens.ImportKind
	// global has the short names of what is imported from the global namespace.
	global map[string]tokens.Import
	// other has the names that are of something else.
	other map[string]bool
	// imports are the names to import.
	imports map[string]string
}

func newGlobalNames(f *file, kind tokens.ImportKind, uses []tokens.Import) *globalNames {
	g := &globalNames{file: f, kind: kind, global: map[string]tokens.Import{}, other: map[string]bool{}, imports: map[string]string{}}
	for _, use := range uses {
		if use.Kind != kind {
			continue
		}
		use.Name = strings.TrimLeft(use.Name, token.TextNamespaceSeparator)
		if strings.Contains(use.Name, token.TextNamespaceSeparator) {
			g.other[g.fold(use.Short)] = true
		} else {
			g.global[g.fold(use.Name)] = use
		}
	}
	return g
}

// fold gives what a name of the kind is compared by.
func (g *globalNames) fold(name string) string {
	if g.kind == tokens.ImportConst {
		return name
	}
	return token.ToLowerASCII(name)
}

// names tells whether the name at a place is of the kind.
func (g *globalNames) names(i int) bool {
	switch g.kind {
	case tokens.ImportConst:
		return g.IsConstant(i)
	case tokens.ImportFunction:
		return g.IsGlobalFunction(i)
	default:
		return g.IsClassUse(i)
	}
}

func (g *globalNames) importAll() []string {
	var documented []documentedTypes
	switch g.kind {
	case tokens.ImportConst:
		g.declaredConstants()
	case tokens.ImportFunction:
		g.declaredFunctions(0, g.Len()-1)
	default:
		documented = g.declaredClasses()
	}
	places := g.qualifiedNames()
	for _, d := range documented {
		if d.block.replaceTypes(g.importDocumented) {
			g.SetText(d.index, d.block.String())
		}
	}
	for _, i := range places {
		g.importAt(i)
	}
	return slices.Collect(maps.Values(g.imports))
}

var beforeQualified = tokens.SetOf(tokens.NamespaceOperator, token.Identifier)

// qualifiedNames gives the places of the names with only a \ before them, the last first. A name that is
// somewhere without it is other from there on.
func (g *globalNames) qualifiedNames() []int {
	var places []int
	for i := g.Len() - 1; i >= 0; i-- {
		t := g.At(i)
		if !t.Is(token.Identifier) {
			continue
		}
		name := g.fold(t.Text)
		if g.other[name] || !g.names(i) {
			continue
		}
		slash := g.Prev(i)
		if !g.At(slash).Is(token.NamespaceSeparator) {
			if _, ok := g.global[name]; !ok {
				g.other[name] = true
			}
			continue
		}
		if g.kind == tokens.ImportFunction || !g.At(g.Prev(slash)).In(beforeQualified) {
			places = append(places, i)
		}
	}
	return places
}

func (g *globalNames) importAt(i int) {
	name := g.At(i).Text
	folded := g.fold(name)
	if g.other[folded] {
		return
	}
	if use, ok := g.global[folded]; !ok {
		g.imports[folded] = name
	} else if use.Short != use.Name {
		g.SetText(i, use.Short)
	}
	g.Clear(g.Prev(i))
}

func (g *globalNames) importDocumented(name string) string {
	short, ok := strings.CutPrefix(name, token.TextNamespaceSeparator)
	folded := g.fold(short)
	if !ok || strings.Contains(short, token.TextNamespaceSeparator) || g.other[folded] {
		return name
	}
	if use, ok := g.global[folded]; !ok {
		g.imports[folded] = short
	} else if use.Short != use.Name {
		return use.Short
	}
	return short
}

func (g *globalNames) declaredConstants() {
	for i := 0; i < g.Len(); i++ {
		switch t := g.At(i); {
		case t.IsClassy():
			i = g.BlockEnd(g.NextOf(i, leftBrace))
		case t.Is(token.Const):
			i = g.Next(i)
			g.other[g.At(i).Text] = true
		}
	}
}

func (g *globalNames) declaredFunctions(start, end int) {
	for i := start; i <= end; i++ {
		t := g.At(i)
		if t.IsClassy() {
			i = g.functionsInMethods(i) + 1
			continue
		}
		if !t.Is(token.Function) {
			continue
		}
		i = g.Next(i)
		if g.At(i).Is(tokens.ReturnRef) {
			i = g.Next(i)
		}
		if name := g.At(i); name.Is(token.Identifier) {
			g.other[g.fold(name.Text)] = true
		}
	}
}

// functionsInMethods reads the class at a place and gives where it ends.
func (g *globalNames) functionsInMethods(class int) int {
	start := g.NextOf(class, leftBrace)
	end := g.BlockEnd(start)
	for i := start; i <= end; i++ {
		if !g.At(i).Is(token.Function) {
			continue
		}
		body := g.NextOf(i, bodyOrEnd)
		i = body
		if g.At(body).Is(token.LeftBrace) {
			i = g.BlockEnd(body)
			g.declaredFunctions(body, i)
		}
	}
	return end
}

type documentedTypes struct {
	index int
	block docTypes
}

func (g *globalNames) declaredClasses() []documentedTypes {
	var documented []documentedTypes
	for i := 0; i < g.Len(); i++ {
		t := g.At(i)
		if t.Is(token.DocComment) {
			d := documentedTypes{index: i, block: docTypes{docs.Parse(t.Text)}}
			d.block.replaceTypes(func(name string) string {
				folded := g.fold(name)
				if _, ok := g.global[folded]; !ok && !strings.Contains(name, token.TextNamespaceSeparator) {
					g.other[folded] = true
				}
				return name
			})
			documented = append(documented, d)
		}
		if !t.IsClassy() {
			continue
		}
		i = g.Next(i)
		if name := g.At(i); name.Is(token.Identifier) {
			g.other[g.fold(name.Text)] = true
		}
	}
	return documented
}

func (g *globalNames) qualifyAll() {
	if len(g.global) == 0 {
		return
	}
	for i := g.Len() - 1; i >= 0; i-- {
		t := g.At(i)
		if t.Is(token.DocComment) && g.kind == tokens.ImportClass {
			if d := (docTypes{docs.Parse(t.Text)}); d.replaceTypes(g.qualifyDocumented) {
				g.SetText(i, d.String())
			}
			continue
		}
		if !t.Is(token.Identifier) {
			continue
		}
		if _, ok := g.global[g.fold(t.Text)]; ok && !g.At(g.Prev(i)).Is(token.NamespaceSeparator) && g.names(i) {
			g.Insert(i, tokens.Of(token.NamespaceSeparator))
		}
	}
}

func (g *globalNames) qualifyDocumented(name string) string {
	if _, ok := g.global[g.fold(name)]; ok {
		return token.TextNamespaceSeparator + name
	}
	return name
}

// docTypes is a docblock of which the types are read and changed.
type docTypes struct{ *docs.Block }

// replaceTypes puts what the function gives in the place of each name in the types, and tells whether
// that changed anything.
func (d docTypes) replaceTypes(to func(name string) string) bool {
	changed := false
	for _, a := range d.Tagged(docs.TagsWithTypes...) {
		types := a.TypeList()
		now := make([]string, len(types))
		for i, t := range types {
			now[i] = replaceNames(t, to)
		}
		if !slices.Equal(types, now) {
			a.SetTypes(now)
			changed = true
		}
	}
	return changed
}

// replaceNames replaces the names in a type but for those before a :, the last first.
func replaceNames(text string, to func(name string) string) string {
	w := newWordText(text)
	var spans []tokens.Span
	for i := 0; i < len(text); {
		end := w.qualifiedEnd(i)
		if end == i {
			_, size := w.runeAt(i)
			i += size
			continue
		}
		if end == len(text) || text[end] != token.CharColon {
			spans = append(spans, tokens.Span{Start: i, End: end})
		}
		i = end
	}
	for _, s := range slices.Backward(spans) {
		text = text[:s.Start] + to(text[s.Start:s.End]) + text[s.End:]
	}
	return text
}

func (w wordText) qualifiedEnd(i int) int {
	for {
		end := w.wordEnd(i)
		for end < len(w.text) && w.text[end] == token.CharBackslash {
			end++
		}
		if end == i {
			return i
		}
		i = end
	}
}
