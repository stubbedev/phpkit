package phpunit

import (
	"iter"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/doctags"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	attributes            = `PHPUnit\Framework\Attributes\`
	classTest             = attributes + "Test"
	classDataProviderCall = attributes + "DataProviderClosure"
	classTestWith         = attributes + "TestWith"
	classTestWithJSON     = attributes + "TestWithJson"
	classGroup            = attributes + "Group"
	classTicket           = attributes + "Ticket"
	classTestDox          = attributes + "TestDox"
	classCoversNothing    = attributes + "CoversNothing"
	classDepends          = attributes + "Depends"
	classDependsExternal  = attributes + "DependsExternal"
	classDependsOnClass   = attributes + "DependsOnClass"
	classCovers           = attributes + "Covers"
	classUses             = attributes + "Uses"
	classAnnotations      = `PHPUnit\Metadata\Parser\AnnotationParser`
	deepClone             = "UsingDeepClone"
	shallowClone          = "UsingShallowClone"
	targetClass           = "Class"
	targetTrait           = "Trait"
	targetMethod          = "Method"
	targetFunction        = "Function"
	targetNamespace       = "Namespace"
	targetExtending       = "ClassesThatExtendClass"
	targetImplementing    = "ClassesThatImplementInterface"
	targetFile            = "File"
	targetDirectory       = "Directory"
	targetTree            = "DirectoryRecursively"
	groupSmall            = "small"
	parameterClass        = "className"
	parameterMethod       = "methodName"
	parameterInterface    = "interfaceName"
	parameterTrait        = "traitName"
	parameterFunction     = "functionName"
	parameterNamespace    = "namespace"
	parameterPath         = "path"
	parameterDirectory    = "directory"
	parameterName         = "name"
	parameterText         = "text"
	hookBefore            = "Before"
	hookAfter             = "After"
	hookBeforeClass       = "BeforeClass"
	hookAfterClass        = "AfterClass"
	hookPreCondition      = "PreCondition"
	hookPostCondition     = "PostCondition"
	tagTest               = "test"
	tagTestDox            = "testdox"
	tagGroup              = "group"
	tagTicket             = "ticket"
	tagDepends            = "depends"
	tagCovers             = "covers"
	tagUses               = "uses"
	tagCoversNothing      = "coversNothing"
	tagCoversDefault      = "coversDefaultClass"
	tagUsesDefault        = "usesDefaultClass"
	tagBefore             = "before"
	tagAfter              = "after"
	tagBeforeClass        = "beforeClass"
	tagAfterClass         = "afterClass"
	tagPreCondition       = "preCondition"
	tagPostCondition      = "postCondition"
	cloneMark             = "clone "
	shallowMark           = "shallowClone "
	notMark               = "!"
	callEnd               = "() \t"
)

type markKind uint8

const (
	markTest markKind = iota
	markProvider
	markSet
	markList
	markGroup
	markNeed
	markNothing
	markTarget
	markHook
	markTitle
	// markDefault names the class of the targets that name none.
	markDefault
)

// mark is what an attribute or a tag says of a test or its class. Class is empty when the mark
// names none, and unread is set when only running the code tells what it says.
type mark struct {
	class, name string
	kind        markKind
	target      tests.TargetKind
	use         tests.Use
	hook        tests.HookKind
	unread      bool
	// short tells that the target is written as ::name, which is a function where no class
	// is given for such.
	short bool
}

func (m mark) part() tests.Part {
	switch m.kind {
	case markProvider, markSet, markList:
		return tests.PartData
	case markGroup:
		return tests.PartGroup
	case markNeed:
		return tests.PartNeed
	case markTarget:
		return tests.PartTarget
	case markTest, markNothing, markHook, markTitle, markDefault:
	}
	return tests.PartName
}

type parameter struct {
	name string
	at   uint8
}

func (p parameter) absent() bool { return p.name == token.TextNone }

type markSpec struct {
	mark
	classAt, textAt parameter
}

type targetSpec struct {
	name        string
	kind        tests.TargetKind
	class, text parameter
}

var targetSpecs = [...]targetSpec{
	{name: targetClass, kind: tests.TargetClass, text: parameter{name: parameterClass}},
	{name: targetTrait, kind: tests.TargetTrait, text: parameter{name: parameterTrait}},
	{name: targetMethod, kind: tests.TargetMethod, class: parameter{name: parameterClass}, text: parameter{name: parameterMethod, at: 1}},
	{name: targetFunction, kind: tests.TargetFunction, text: parameter{name: parameterFunction}},
	{name: targetNamespace, kind: tests.TargetNamespace, text: parameter{name: parameterNamespace}},
	{name: targetExtending, kind: tests.TargetExtending, text: parameter{name: parameterClass}},
	{name: targetImplementing, kind: tests.TargetImplementing, text: parameter{name: parameterInterface}},
	{name: targetFile, kind: tests.TargetFile, text: parameter{name: parameterPath}},
	{name: targetDirectory, kind: tests.TargetDirectory, text: parameter{name: parameterDirectory}},
	{name: targetTree, kind: tests.TargetTree, text: parameter{name: parameterDirectory}},
}

type hookSpec struct {
	attribute, tag string
	kind           tests.HookKind
}

var hookSpecs = [...]hookSpec{
	{attribute: hookBeforeClass, tag: tagBeforeClass, kind: tests.BeforeAll},
	{attribute: hookBefore, tag: tagBefore, kind: tests.BeforeEach},
	{attribute: hookPreCondition, tag: tagPreCondition, kind: tests.BeforeEach},
	{attribute: hookPostCondition, tag: tagPostCondition, kind: tests.AfterEach},
	{attribute: hookAfter, tag: tagAfter, kind: tests.AfterEach},
	{attribute: hookAfterClass, tag: tagAfterClass, kind: tests.AfterAll},
}

// GroupMedium and GroupLarge are the groups of tests that may take longer.
const (
	GroupMedium = "medium"
	GroupLarge  = "large"
)

// groupSizes are the sizes of tests, which are groups. The name of the group is that of the tag
// as well, and of the attribute.
var groupSizes = [...]string{groupSmall, GroupMedium, GroupLarge}

var attributeSpecs = sync.OnceValue(func() map[string]markSpec {
	specs := map[string]markSpec{}
	add := func(class string, spec markSpec) { specs[token.ToLowerASCII(class)] = spec }
	text := func(name string, at uint8) parameter { return parameter{name: name, at: at} }
	add(classTest, markSpec{kind: markTest})
	add(classTestDox, markSpec{kind: markTitle, textAt: text(parameterText, 0)})
	add(classDataProvider, markSpec{kind: markProvider, textAt: text(parameterMethod, 0)})
	add(classDataProviderExternal, markSpec{kind: markProvider, classAt: text(parameterClass, externalClassArg), textAt: text(parameterMethod, externalMethodArg)})
	add(classDataProviderCall, markSpec{kind: markList})
	add(classTestWith, markSpec{kind: markSet, textAt: text(parameterName, 1)})
	add(classTestWithJSON, markSpec{kind: markSet, textAt: text(parameterName, 1)})
	add(classGroup, markSpec{kind: markGroup, textAt: text(parameterName, 0)})
	add(classTicket, markSpec{kind: markGroup, textAt: text(parameterText, 0)})
	add(classCoversNothing, markSpec{kind: markNothing})
	for _, size := range groupSizes {
		add(attributes+size, markSpec{kind: markGroup, name: size})
	}
	for _, clone := range [...]string{token.TextNone, deepClone, shallowClone} {
		add(classDepends+clone, markSpec{kind: markNeed, textAt: text(parameterMethod, 0)})
		add(classDependsExternal+clone, markSpec{kind: markNeed, classAt: text(parameterClass, 0), textAt: text(parameterMethod, 1)})
		add(classDependsOnClass+clone, markSpec{kind: markNeed, classAt: text(parameterClass, 0)})
	}
	for _, t := range targetSpecs {
		add(classCovers+t.name, markSpec{kind: markTarget, target: t.kind, use: tests.Covers, classAt: t.class, textAt: t.text})
		add(classUses+t.name, markSpec{kind: markTarget, target: t.kind, use: tests.Uses, classAt: t.class, textAt: t.text})
	}
	for _, h := range hookSpecs {
		add(attributes+h.attribute, markSpec{kind: markHook, hook: h.kind})
	}
	return specs
})

// marker reads what is said of tests. PHPUnit reads the doc comment of what has no attribute of
// its own, until its release 12 leaves doc comments alone.
type marker struct {
	cb        *codex.Codebase
	files     tests.Files
	annotated bool
	doc       phpdoc.Doc
	arena     *types.Arena
}

func newMarker(cb *codex.Codebase, files tests.Files) *marker {
	_, annotated := cb.Class(classAnnotations)
	return &marker{cb: cb, files: files, annotated: annotated, arena: types.NewArena()}
}

func (m *marker) read(dst []mark, attrs iter.Seq[codex.Attribute], at tests.Place) ([]mark, error) {
	first, nth := len(dst), 0
	for attr := range attrs {
		if spec, ok := attributeSpecs()[token.ToLowerASCII(attr.Name())]; ok {
			found := m.attribute(spec, attr.Args())
			if found.unread && found.kind == markTarget && found.target.OnDisk() {
				if err := m.placed(&found, at, nth, spec.textAt); err != nil {
					return dst, err
				}
			}
			dst = append(dst, found)
		}
		nth++
	}
	if len(dst) > first || !m.annotated || at.File == token.TextNone {
		return dst, nil
	}
	return m.tags(dst, at)
}

func (m *marker) attribute(spec markSpec, args types.Type) mark {
	found := spec.mark
	if !spec.classAt.absent() {
		found.class, found.unread = m.argument(args, spec.classAt)
		found.class = lexer.TrimLeadingSeparator(found.class)
	}
	if !spec.textAt.absent() {
		var unread bool
		found.name, unread = m.argument(args, spec.textAt)
		found.unread = found.unread || unread
	}
	if found.kind == markTarget {
		found.name = lexer.TrimLeadingSeparator(found.name)
	}
	return found
}

func (m *marker) argument(args types.Type, p parameter) (text string, unread bool) {
	m.arena.Reset()
	for item := range args.Elems() {
		key := item.Key()
		if name, named := key.StringValue(); named && name != p.name || !named && key.IntValue() != int64(p.at) {
			continue
		}
		value := item.Value()
		if value.Kind() == types.KindClassConst {
			value = m.cb.Expand(m.arena, value)
		}
		text, ok := value.StringValue()
		if !ok && value.Kind() == types.KindNull {
			return token.TextNone, false
		}
		return strings.Clone(text), !ok
	}
	return token.TextNone, false
}

// placed reads the path of a target from the code of the class at a place, as it mostly is written
// with __DIR__, which the type of an argument does not tell.
func (m *marker) placed(target *mark, at tests.Place, attribute int, p parameter) error {
	file, err := m.files.File(at.File)
	if err != nil {
		return err
	}
	evaluator := consteval.New(file.Src, file.Names, consteval.Options{
		File:     consteval.StringValue(filepath.ToSlash(file.Path)),
		Constant: func(name names.Resolved) (consteval.Value, bool) { return consteval.Unix.Constant(name.Effective()) },
	})
	ast.Covering(file.Tree, at.Span, func(n ast.Node) bool {
		class, is := ast.As[ast.ClassDecl](n)
		if !is || n.Span() != at.Span {
			return true
		}
		nth := 0
		for _, group := range class.Attrs().All() {
			for _, attr := range group.Attrs().All() {
				if nth == attribute {
					target.name, target.unread = argumentOf(&evaluator, file.Src, attr.Args(), p)
				}
				nth++
			}
		}
		return true
	})
	return nil
}

func argumentOf(evaluator *consteval.Evaluator, src string, args ast.ArgList, p parameter) (text string, unread bool) {
	for i, arg := range args.Args().All() {
		if name := arg.Name(); name.IsNil() && i == int(p.at) || !name.IsNil() && name.Span().Text(src) == p.name {
			text, known := evaluator.Eval(arg.Value()).Text()
			return strings.Clone(filepath.FromSlash(text)), !known
		}
	}
	return token.TextNone, true
}

func (m *marker) tags(dst []mark, at tests.Place) ([]mark, error) {
	file, err := m.files.File(at.File)
	if err != nil {
		return dst, err
	}
	for name, value := range doctags.At(&m.doc, file, at.Span) {
		dst = m.tag(dst, name, value)
	}
	return dst, nil
}

func (m *marker) tag(dst []mark, name, value string) []mark {
	switch name {
	case tagTest:
		return append(dst, mark{kind: markTest})
	case tagTestDox:
		return append(dst, mark{kind: markTitle, name: value})
	case tagDataProvider:
		return append(dst, memberMark(markProvider, strings.TrimRight(value, callEnd)))
	case tagGroup, tagTicket:
		return append(dst, mark{kind: markGroup, name: value})
	case tagCoversNothing:
		return append(dst, mark{kind: markNothing})
	case tagDepends:
		value = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(value, notMark), cloneMark), shallowMark)
		need := memberMark(markNeed, value)
		if need.name == token.TextClass {
			need.name = token.TextNone
		}
		return append(dst, need)
	case tagCoversDefault:
		return append(dst, mark{kind: markDefault, use: tests.Covers, class: lexer.TrimLeadingSeparator(value)})
	case tagUsesDefault:
		return append(dst, mark{kind: markDefault, use: tests.Uses, class: lexer.TrimLeadingSeparator(value)})
	case tagCovers:
		return append(dst, m.target(value, tests.Covers))
	case tagUses:
		return append(dst, m.target(value, tests.Uses))
	}
	if slices.Contains(groupSizes[:], name) {
		return append(dst, mark{kind: markGroup, name: name})
	}
	for _, h := range hookSpecs {
		if h.tag == name {
			return append(dst, mark{kind: markHook, hook: h.kind})
		}
	}
	return dst
}

func memberMark(kind markKind, value string) mark {
	if class, name, named := strings.Cut(value, token.TextDoubleColon); named {
		return mark{kind: kind, class: lexer.TrimLeadingSeparator(class), name: name}
	}
	return mark{kind: kind, name: value}
}

func (m *marker) target(value string, use tests.Use) mark {
	class, name, member := strings.Cut(lexer.TrimLeadingSeparator(firstWord(strings.TrimRight(value, callEnd))), token.TextDoubleColon)
	found := mark{kind: markTarget, use: use}
	switch {
	case member && class == token.TextNone:
		found.name, found.target, found.short = lexer.TrimLeadingSeparator(name), tests.TargetFunction, true
	case member:
		found.class, found.name, found.target = class, name, tests.TargetMethod
	default:
		found.name, found.target = class, tests.Named(m.cb, class, use).Kind
	}
	return found
}

func firstWord(line string) string {
	if end := strings.IndexAny(line, token.TextBlanks); end >= 0 {
		return line[:end]
	}
	return line
}
