package phpunit

import (
	"cmp"
	"iter"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

const (
	testPrefix     = "test"
	hiddenPart     = "."
	methodSetUp    = "setUp"
	methodTearDown = "tearDown"
	methodSetUpAll = "setUpBeforeClass"
	methodEndAll   = "tearDownAfterClass"
	methodAssure   = "assertPreConditions"
	methodVerify   = "assertPostConditions"
)

var templateHooks = [...]struct {
	method string
	kind   tests.HookKind
}{
	{method: methodSetUpAll, kind: tests.BeforeAll},
	{method: methodSetUp, kind: tests.BeforeEach},
	{method: methodAssure, kind: tests.BeforeEach},
	{method: methodVerify, kind: tests.AfterEach},
	{method: methodTearDown, kind: tests.AfterEach},
	{method: methodEndAll, kind: tests.AfterAll},
}

// Runner reads tests as PHPUnit does. It takes the settings from the phpunit.xml of the project,
// and a test from every class that PHPUnit would run when it is given the file of the class.
type Runner struct {
	IDs
	project plugins.Project
}

func NewRunner(p plugins.Project) Runner { return Runner{project: p} }

func (r Runner) Open(cb *codex.Codebase, files tests.Files) (tests.Finder, error) {
	return &finder{cb: cb, readers: sync.Pool{New: func() any { return NewReader(cb, files) }}}, nil
}

type finder struct {
	cb *codex.Codebase
	// readers are as many as there are files read at once.
	readers sync.Pool
}

func (f *finder) Find(dst *tests.Table, path string) error {
	k, ok := f.testClass(path)
	if !ok {
		return nil
	}
	reader := f.readers.Get().(*Reader)
	defer f.readers.Put(reader)
	return reader.Class(dst, k)
}

func (f *finder) Read(path string) (func(dst *tests.Table) error, error) {
	var found tests.Table
	if err := f.Find(&found, path); err != nil {
		return nil, err
	}
	return func(dst *tests.Table) error {
		dst.Add(found)
		return nil
	}, nil
}

// Reader reads what PHPUnit makes of a class, for what runs PHPUnit's tests beside its own.
type Reader struct {
	cb      *codex.Codebase
	marks   *marker
	classes []codex.Class
	own     []codex.Lookup
	class   []mark
	method  []mark
}

func NewReader(cb *codex.Codebase, files tests.Files) *Reader {
	return &Reader{cb: cb, marks: newMarker(cb, files)}
}

// Class adds the tests and hooks of a class that extends PHPUnit's TestCase.
func (f *Reader) Class(dst *tests.Table, k codex.Class) error {
	at, err := f.readClass(k)
	if err != nil {
		return err
	}
	f.unread(dst, f.class, tests.Place{File: at.File, Span: k.Decl().NameSpan()})
	for look := range f.Methods(k) {
		if err := f.member(dst, k, look); err != nil {
			return err
		}
	}
	return nil
}

func (f *Reader) readClass(k codex.Class) (at tests.Place, err error) {
	decl := k.Decl()
	at = tests.Place{File: decl.File().Path(), Span: decl.Span()}
	f.class, err = f.marks.read(f.class[:0], decl.Attributes(), at)
	return at, err
}

// Cover adds to a test, which may be of any class, what PHPUnit's attributes and tags say that it
// covers and uses.
func (f *Reader) Cover(test *tests.Test, k codex.Class, look codex.Lookup) error {
	if _, err := f.readClass(k); err != nil {
		return err
	}
	var err error
	if f.method, err = f.marks.read(f.method[:0], look.Member().Attributes(), placeOf(look)); err != nil {
		return err
	}
	var said tests.Test
	f.describe(&said, k)
	test.Targets, test.CoversNothing = append(test.Targets, said.Targets...), said.CoversNothing
	return nil
}

// testClass gives the class that PHPUnit takes the file for: the first whose name ends as that of
// the file does.
func (f *finder) testClass(path string) (codex.Class, bool) {
	file := f.cb.FileVersion(path).Scan
	if file == nil {
		return codex.Class{}, false
	}
	base, _, _ := strings.Cut(filepath.Base(path), hiddenPart)
	for decl := range file.Classes() {
		name := decl.Name()
		if _, _, anonymous := codex.ParseAnonymousClassName(name); anonymous || decl.Kind() != symbols.Class || decl.Flags()&symbols.Abstract != 0 || !endsWithFold(lexer.LastSegment(name), base) {
			continue
		}
		if k := f.cb.Declared(decl); k.Extends(ClassTestCase) {
			return k, true
		}
	}
	return codex.Class{}, false
}

func endsWithFold(name, end string) bool {
	return len(name) >= len(end) && strings.EqualFold(name[len(name)-len(end):], end)
}

// Methods gives the methods of a class that its own code or that of its tests declares, those of
// the class furthest up first, as PHPUnit orders tests.
func (f *Reader) Methods(k codex.Class) iter.Seq[codex.Lookup] {
	f.classes = f.classes[:0]
	for at, ok := k, true; ok && !strings.EqualFold(at.Name(), ClassTestCase); at, ok = f.cb.Class(at.Decl().Parent()) {
		f.classes = append(f.classes, at)
	}
	return func(yield func(codex.Lookup) bool) {
		for _, from := range slices.Backward(f.classes) {
			f.own = slices.AppendSeq(f.own[:0], from.OwnMembers())
			slices.SortFunc(f.own, func(x, y codex.Lookup) int { return written(from.Decl(), x, y) })
			for _, own := range f.own {
				if own.Member().Kind() != symbols.Method {
					continue
				}
				look, ok := k.Method(own.Name())
				if ok && placeOf(look) == placeOf(own) && !yield(look) {
					return
				}
			}
		}
	}
}

// written orders the members of a class as PHP does: those in its own code, then those of its traits.
func written(class codex.ClassLike, x, y codex.Lookup) int {
	rank := func(look codex.Lookup) int {
		if look.Declaring().Name() == class.Name() {
			return 0
		}
		used := 1 + slices.IndexFunc(slices.Collect(class.Traits()), func(trait string) bool { return strings.EqualFold(trait, look.Declaring().Name()) })
		if used == 0 {
			return class.NumTraits() + 1
		}
		return used
	}
	return cmp.Or(cmp.Compare(rank(x), rank(y)), cmp.Compare(x.Member().Span().Start, y.Member().Span().Start))
}

func placeOf(look codex.Lookup) tests.Place {
	m := look.Member()
	return tests.Place{File: m.File().Path(), Span: m.Span()}
}

func (f *Reader) member(dst *tests.Table, k codex.Class, look codex.Lookup) error {
	at := placeOf(look)
	var err error
	if f.method, err = f.marks.read(f.method[:0], look.Member().Attributes(), at); err != nil {
		return err
	}
	if hook, ok := f.hook(look); ok {
		dst.Hooks = append(dst.Hooks, tests.Hook{Place: at, Class: k.Name(), Name: look.Name(), Kind: hook})
		return nil
	}
	if look.Visibility() != symbols.Public || !strings.HasPrefix(look.Name(), testPrefix) && !slices.ContainsFunc(f.method, isTest) {
		return nil
	}
	id := tests.ID{Class: k.Name(), Name: look.Name()}
	test := tests.Test{ID: id, Filter: id, Place: at, Title: look.Name(), Base: k.Decl().Parent(), Kind: tests.KindMethod}
	f.describe(&test, k)
	dst.Tests = append(dst.Tests, test)
	f.unread(dst, f.method, at)
	return nil
}

func isTest(m mark) bool { return m.kind == markTest }

func (f *Reader) hook(look codex.Lookup) (tests.HookKind, bool) {
	for _, h := range templateHooks {
		if strings.EqualFold(h.method, look.Name()) {
			return h.kind, true
		}
	}
	for _, m := range f.method {
		if m.kind == markHook {
			return m.hook, true
		}
	}
	return 0, false
}

func (f *Reader) unread(dst *tests.Table, marks []mark, at tests.Place) {
	for _, m := range marks {
		if m.unread {
			dst.Unread = append(dst.Unread, tests.Unread{Place: at, Part: m.part()})
		}
	}
}

func (f *Reader) describe(test *tests.Test, k codex.Class) {
	var defaults [2]string
	for _, m := range f.class {
		if m.kind == markDefault {
			defaults[m.use] = m.class
		}
	}
	for m := range said(f.class, f.method) {
		if m.class == token.TextNone && (m.kind == markProvider || m.kind == markNeed) {
			m.class = k.Name()
		}
		switch m.kind {
		case markProvider:
			data := tests.Data{Class: m.class, Name: m.name, Kind: tests.DataMethod}
			if from, ok := f.cb.Class(m.class); ok {
				if look, ok := from.Method(m.name); ok {
					data.Place = placeOf(look)
				}
			}
			test.Data = append(test.Data, data)
		case markSet:
			if m.name == token.TextNone {
				m.name = strconv.Itoa(unnamed(test.Data))
			}
			test.Data = append(test.Data, tests.Data{Place: test.Place, Name: m.name, Kind: tests.DataSet})
		case markList:
			test.Data = append(test.Data, tests.Data{Place: test.Place, Kind: tests.DataList})
		case markGroup:
			if !slices.Contains(test.Groups, m.name) {
				test.Groups = append(test.Groups, m.name)
			}
		case markNeed:
			test.Needs = append(test.Needs, tests.Need{Class: m.class, Name: m.name})
		case markNothing:
			test.CoversNothing = true
		case markTarget:
			test.Targets = append(test.Targets, target(m, defaults[m.use]))
		case markTitle:
			test.Title = m.name
		case markTest, markHook, markDefault:
		}
	}
}

// said gives what can be told of the marks of a class and of its method.
func said(class, method []mark) iter.Seq[mark] {
	return func(yield func(mark) bool) {
		for _, m := range class {
			if !m.unread && m.kind != markTitle && !yield(m) {
				return
			}
		}
		for _, m := range method {
			if !m.unread && !yield(m) {
				return
			}
		}
	}
}

func unnamed(sets []tests.Data) (count int) {
	for _, set := range sets {
		if set.Name == strconv.Itoa(count) {
			count++
		}
	}
	return count
}

func target(m mark, byDefault string) tests.Target {
	switch {
	case m.target == tests.TargetMethod:
		return tests.Target{Name: m.class, Method: m.name, Kind: m.target, Use: m.use}
	case m.target == tests.TargetFunction && m.short && byDefault != token.TextNone:
		return tests.Target{Name: byDefault, Method: m.name, Kind: tests.TargetMethod, Use: m.use}
	}
	return tests.Target{Name: m.name, Kind: m.target, Use: m.use}
}
