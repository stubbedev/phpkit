package twig

import (
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/plugins/twig/syntax"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	namespaceFilter   = `Twig\Filter\`
	namespaceFunction = `Twig\Function\`
	namespaceTest     = `Twig\Test\`
	namespaceOperator = `Twig\Operator\`
	namespaceTag      = `Twig\Tag\`

	filterDefault     = "default"
	filterSlice       = "slice"
	testDefined       = "defined"
	textRange         = ".."
	textFloor         = "//"
	functionConstant  = "constant"
	functionAttribute = "attribute"
	functionMax       = "max"
	functionMin       = "min"
	functionRange     = "range"
	operatorFloor     = "floor"

	variableSelf    = "_self"
	variableContext = "_context"
	variableCharset = "_charset"
	variableLoop    = "loop"
	variableVarargs = "varargs"

	loopParent    = "parent"
	loopIndex     = "index"
	loopIndex0    = "index0"
	loopRevIndex  = "revindex"
	loopRevIndex0 = "revindex0"
	loopFirst     = "first"
	loopLast      = "last"
	loopLength    = "length"

	blank = " "

	prefixGet = "get"
	prefixIs  = "is"
	prefixHas = "has"
)

// readings follow CoreExtension::getAttribute().
var readings = [...]analyzer.Reading{
	{Kind: analyzer.ReadItem},
	{Kind: analyzer.ReadProperty},
	{Kind: analyzer.ReadConstant},
	{Kind: analyzer.ReadMethod},
	{Kind: analyzer.ReadMethod, Prefix: prefixGet},
	{Kind: analyzer.ReadMethod, Prefix: prefixIs},
	{Kind: analyzer.ReadMethod, Prefix: prefixHas},
}

// marked are the operators whose names are no words.
var marked = map[string]string{textRange: functionRange, textFloor: operatorFloor}

// testable are the functions of which Twig can tell whether what they name is there, as it can of a macro.
var testable = [...]string{functionBlock, functionConstant, functionAttribute}

// speaker answers for the templates of an application in a codebase.
type speaker struct {
	app *App
	cb  *codex.Codebase
}

// Extend gives the extensions for a codebase.
func (app *App) Extend(*codex.Codebase) analyzer.Extender {
	checks := extension.Checks(app.checks())
	return func(cb *codex.Codebase) analyzer.Extensions {
		s := &speaker{app, cb}
		return analyzer.Extensions{Checks: checks, Templates: []analyzer.TemplateExtension{s}, Variables: []analyzer.VariablesExtension{s}}
	}
}

// Declared gives the variables whose types a template declares. Twig leaves open how it writes one: a
// type that is none of PHPDoc says nothing.
func (s *speaker) Declared(dst *types.Arena, src string) iter.Seq2[string, types.Type] {
	return func(yield func(string, types.Type) bool) {
		phpdoc.Inspect(func(doc *phpdoc.Doc) {
			for name, written := range syntax.Declared(src) {
				read, ok := doc.ParseType(written)
				if !ok {
					continue
				}
				if t, err := dst.FromDoc(read, types.GlobalScope{}); err == nil && !yield(name, dst.Evaluate(s.cb.Expand(dst, t))) {
					return
				}
			}
		})
	}
}

func (s *speaker) SkipsLoops() bool { return true }

func (s *speaker) OpensTag(mark string) bool { return syntax.OpensTag(mark) }

func (s *speaker) Readings() []analyzer.Reading { return readings[:] }

func (s *speaker) Callable(dst *types.Arena, use token.Kind, name string) (analyzer.TemplateCallable, bool) {
	runs, known := s.callable(dst, use, name)
	switch use {
	case token.TemplateTest:
		runs.MayLack = name == testDefined
		if known && runs.Callee.Name == token.TextNone {
			runs.Returns = dst.Bool()
		}
	case token.TemplateFilter:
		runs.MayLack = name == filterDefault
	case token.TemplateFunction:
		runs.Absent = name == token.TextNone || slices.Contains(testable[:], name) || slices.Contains(s.app.additions.Blocks, name)
	}
	return runs, known
}

func (s *speaker) callable(dst *types.Arena, use token.Kind, name string) (analyzer.TemplateCallable, bool) {
	for _, one := range slices.Backward(s.app.callables) {
		if one.use == use {
			if texts, ok := one.match(name); ok {
				return s.runs(dst, one, texts), true
			}
		}
	}
	switch use {
	case token.TemplateFilter:
		switch name {
		case syntax.Slice:
			return s.own(token.TemplateFilter, filterSlice)
		case syntax.SliceStart:
			runs, ok := s.own(token.TemplateFilter, filterSlice)
			runs.Then = []types.Type{dst.IntLit(0)}
			return runs, ok
		}
		return s.own(token.TemplateFilter, name)
	case token.TemplateFunction:
		if name == token.TextNone {
			return s.macro(dst), true
		}
		if strings.EqualFold(name, syntax.WordNone) {
			return analyzer.TemplateCallable{Returns: dst.Null()}, true
		}
		switch name {
		case functionMax, functionMin, functionRange:
			return analyzer.TemplateCallable{Callee: analyzer.Callee{Name: name}}, true
		}
		return s.own(token.TemplateFunction, name)
	case token.TemplateTest:
		return s.own(token.TemplateTest, name)
	case token.TemplateOperator:
		if named, ok := marked[name]; ok {
			name = named
		}
		return s.own(token.TemplateOperator, name)
	case token.TemplateTag:
		if name == token.TextNone {
			return analyzer.TemplateCallable{Returns: textOf(dst)}, true
		}
		runs, _ := s.own(token.TemplateTag, name)
		return runs, true
	}
	return analyzer.TemplateCallable{}, false
}

// macro is what the call of any macro gives: a text, unless the application has a tag of its own that
// declares some, which may return anything.
func (s *speaker) macro(dst *types.Arena) analyzer.TemplateCallable {
	if slices.ContainsFunc(s.app.additions.Tags, func(t syntax.Tag) bool { return t.Like == syntax.LikeMacro }) {
		return analyzer.TemplateCallable{}
	}
	return analyzer.TemplateCallable{Returns: textOf(dst)}
}

// textOf is what a part of a template gives.
func textOf(dst *types.Arena) types.Type {
	return dst.Union(dst.String(0), dst.Named(classMarkup, types.Exact))
}

func (s *speaker) Speaks(path string) bool { return hostfs.HasSuffix(path, syntax.Extension) }

// namespaces are those of what Twig has itself.
var namespaces = map[token.Kind]string{
	token.TemplateFilter: namespaceFilter, token.TemplateFunction: namespaceFunction, token.TemplateTest: namespaceTest,
	token.TemplateOperator: namespaceOperator, token.TemplateTag: namespaceTag,
}

func (s *speaker) Names(use token.Kind) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, one := range s.app.callables {
			if one.use == use && !strings.Contains(one.name, wildcard) && !yield(one.name) {
				return
			}
		}
		if use == token.TemplateTag {
			_ = each(syntax.Tags(s.app.additions), yield) && each(s.app.tags, yield)
			return
		}
		if use == token.TemplateFunction && (!yield(functionMax) || !yield(functionMin) || !yield(functionRange)) {
			return
		}
		for f := range s.cb.Files() {
			if !isLanguage(f.Path()) {
				continue
			}
			for fn := range f.Functions() {
				name, ok := strings.CutPrefix(fn.Name(), namespaces[use])
				if use == token.TemplateTest {
					name = strings.ReplaceAll(name, joint, blank)
				}
				if ok && !yield(name) {
					return
				}
			}
		}
	}
}

func each(names []string, yield func(string) bool) bool {
	return !slices.ContainsFunc(names, func(name string) bool { return !yield(name) })
}

// own gives what Twig has itself. A name of more words has any blanks between them.
func (s *speaker) own(use token.Kind, name string) (analyzer.TemplateCallable, bool) {
	if strings.ContainsAny(name, token.TextBlanks+token.TextNewline) {
		name = strings.Join(strings.Fields(name), joint)
	}
	callee := analyzer.Callee{Name: namespaces[use] + name}
	if _, ok := s.cb.Function(callee.Name); !ok {
		return analyzer.TemplateCallable{}, false
	}
	return analyzer.TemplateCallable{Callee: callee}, true
}

func (s *speaker) runs(dst *types.Arena, one registered, texts []string) analyzer.TemplateCallable {
	runs := analyzer.TemplateCallable{Callee: one.callee}
	if !one.returns.IsNil() {
		runs.Returns = dst.Import(one.returns)
	}
	for i, needed := range one.needs {
		if !needed {
			continue
		}
		switch need(i) {
		case needCharset:
			runs.Given = append(runs.Given, dst.String(types.NonEmpty))
		case needEnvironment:
			runs.Given = append(runs.Given, dst.Named(classEnvironment, types.Exact))
		case needContext:
			runs.Given = append(runs.Given, contextOf(dst))
		case needIsSandboxed:
			runs.Given = append(runs.Given, dst.Bool())
		}
	}
	for _, text := range texts {
		runs.Given = append(runs.Given, dst.StringLit(text))
	}
	return runs
}

func contextOf(dst *types.Arena) types.Type {
	return dst.Array(dst.String(0), dst.Mixed(types.MixedAny), types.MaybeEmpty)
}

// Variables gives those that Twig sets for each template, and for its loops.
func (s *speaker) Variables(dst *types.Arena, path, _ string) iter.Seq2[string, types.Type] {
	return func(yield func(string, types.Type) bool) {
		if s.Speaks(path) {
			if s.everywhere(dst, yield) && s.app.additions.Components != nil {
				s.variablesOf(dst, path, yield)
			}
		}
	}
}

// Yields holds for a global.
func (s *speaker) Yields(name string) bool {
	return slices.ContainsFunc(s.app.globals, func(g global) bool { return g.name == name })
}

// WithinFunctions gives those of a macro.
func (s *speaker) WithinFunctions(dst *types.Arena) iter.Seq2[string, types.Type] {
	return func(yield func(string, types.Type) bool) {
		if s.everywhere(dst, yield) {
			yield(variableVarargs, dst.Array(dst.ArrayKey(), dst.Mixed(types.MixedAny), types.MaybeEmpty))
		}
	}
}

func (s *speaker) everywhere(dst *types.Arena, yield func(string, types.Type) bool) bool {
	if !yield(variableSelf, dst.String(types.NonEmpty)) || !yield(variableContext, contextOf(dst)) || !yield(variableCharset, dst.String(types.NonEmpty)) || !yield(variableLoop, loopOf(dst)) {
		return false
	}
	for _, global := range s.app.globals {
		if !global.of.IsNil() && !yield(global.name, dst.Import(global.of)) {
			return false
		}
	}
	return true
}

// loopOf gives what tells of the round of a loop. How many are left is known only of what can be
// counted, and nothing of that is said.
func loopOf(dst *types.Arena) types.Type {
	from := func(least int64) types.Type { return dst.IntRange(types.Range{Min: least, HasMin: true}) }
	item := func(name string, of types.Type) types.Type { return dst.ShapeItem(dst.StringLit(name), of, false) }
	return dst.Shape(types.ShapeSpec{Items: []types.Type{
		item(loopParent, contextOf(dst)), item(loopIndex, from(1)), item(loopIndex0, from(0)), item(loopFirst, dst.Bool()),
		item(loopRevIndex, from(1)), item(loopRevIndex0, from(0)), item(loopLength, from(1)), item(loopLast, dst.Bool()),
	}})
}
