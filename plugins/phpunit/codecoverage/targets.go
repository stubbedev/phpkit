package codecoverage

import (
	"cmp"
	"iter"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
)

// Declarations is what Locate asks of a project, as session.Declarations and codex.Codebase tell it.
type Declarations interface {
	Files() iter.Seq[*codex.File]
	Builtin(file *codex.File) bool
	Class(name string) (codex.Class, bool)
	Function(name string) (codex.Member, bool)
	Subtypes(class string) (subtypes []codex.Class, all bool)
}

// Locate gives the code that a target of a test stands for, as php-code-coverage has it: a class
// with its traits and the classes that it extends, a namespace with those below it, the classes that
// extend a class or implement an interface by their own words. Only files of the source count,
// which mostly tests.Selection.Has tells, and a class is not followed past one that is not of it.
//
// It gives each place once, with an empty Span for a whole file, and none for a target that
// names nothing of the source, which PHPUnit calls invalid.
func Locate(cb Declarations, source func(path string) bool, target tests.Target) []tests.Place {
	l := locator{cb: cb, source: source}
	switch target.Kind {
	case tests.TargetClass:
		l.class(target.Name)
	case tests.TargetTrait:
		l.trait(target.Name)
	case tests.TargetMethod:
		l.method(target.Name, target.Method)
	case tests.TargetFunction:
		if f, ok := cb.Function(target.Name); ok && l.measured(f.File()) {
			l.add(f.File(), f)
		}
	case tests.TargetNamespace:
		l.namespace(token.ToLowerASCII(target.Name) + token.TextNamespaceSeparator)
	case tests.TargetExtending:
		l.extending(target.Name)
	case tests.TargetImplementing:
		l.implementing(target.Name)
	case tests.TargetFile:
		l.files(func(path string) bool { return path == target.Name })
	case tests.TargetDirectory:
		l.files(func(path string) bool { return filepath.Dir(path) == target.Name })
	case tests.TargetTree:
		below := strings.TrimSuffix(target.Name, string(filepath.Separator)) + string(filepath.Separator)
		l.files(func(path string) bool { return strings.HasPrefix(path, below) })
	}
	slices.SortFunc(l.found, func(x, y tests.Place) int {
		return cmp.Or(cmp.Compare(x.File, y.File), cmp.Compare(x.Span.Start, y.Span.Start), cmp.Compare(x.Span.End, y.Span.End))
	})
	return slices.Compact(l.found)
}

type locator struct {
	cb     Declarations
	source func(path string) bool
	found  []tests.Place
}

// measured tells whether a file is of the source, which what PHP itself declares never is.
func (l *locator) measured(f *codex.File) bool { return !l.cb.Builtin(f) && l.source(f.Path()) }

func (l *locator) add(file *codex.File, declared interface{ Span() ast.Span }) {
	l.found = append(l.found, tests.Place{File: file.Path(), Span: declared.Span()})
}

func (l *locator) declared(name string) (codex.Class, bool) {
	k, ok := l.cb.Class(name)
	return k, ok && l.measured(k.Decl().File())
}

// isClass tells whether php-code-coverage takes something for a class, as it does an enum.
func isClass(k codex.Class) bool {
	return k.Decl().Kind() == symbols.Class || k.Decl().Kind() == symbols.Enum
}

// class adds a class and the classes above it.
func (l *locator) class(name string) {
	seen := map[string]bool{}
	for k, ok := l.declared(name); ok && isClass(k) && !seen[k.Name()]; k, ok = l.declared(k.Decl().Parent()) {
		seen[k.Name()] = true
		l.add(k.Decl().File(), k.Decl())
		l.traits(k, seen)
	}
}

func (l *locator) trait(name string) {
	if k, ok := l.declared(name); ok && k.Decl().Kind() == symbols.Trait {
		l.add(k.Decl().File(), k.Decl())
		l.traits(k, map[string]bool{k.Name(): true})
	}
}

func (l *locator) traits(of codex.Class, seen map[string]bool) {
	for name := range of.Decl().Traits() {
		if k, ok := l.declared(name); ok && !seen[k.Name()] {
			seen[k.Name()] = true
			l.add(k.Decl().File(), k.Decl())
			l.traits(k, seen)
		}
	}
}

func (l *locator) method(class, name string) {
	k, ok := l.declared(class)
	if !ok || !isClass(k) && k.Decl().Kind() != symbols.Trait {
		return
	}
	for look := range k.OwnMembers() {
		if m := look.Member(); m.Kind() == symbols.Method && look.Declaring().Name() == k.Name() && token.EqualFoldASCII(m.Name(), name) {
			l.add(k.Decl().File(), m)
		}
	}
}

// namespace adds the classes, traits and functions whose name starts with a prefix in lower case.
func (l *locator) namespace(prefix string) {
	under := func(name string) bool { return strings.HasPrefix(token.ToLowerASCII(name), prefix) }
	for f := range l.cb.Files() {
		if !l.measured(f) {
			continue
		}
		for k := range f.Classes() {
			if k.Kind() != symbols.Interface && under(k.Name()) {
				l.add(f, k)
			}
		}
		for m := range f.Functions() {
			if under(m.Name()) {
				l.add(f, m)
			}
		}
	}
}

func (l *locator) files(is func(path string) bool) {
	for f := range l.cb.Files() {
		if is(f.Path()) && l.measured(f) {
			l.found = append(l.found, tests.Place{File: f.Path()})
		}
	}
}

func (l *locator) extending(name string) {
	above, ok := l.declared(name)
	if !ok || above.Decl().Kind() != symbols.Class {
		return
	}
	heirs, _ := l.cb.Subtypes(name)
	for _, heir := range heirs {
		seen := map[string]bool{}
		for k, ok := l.declared(heir.Name()); ok && !seen[k.Name()]; k, ok = l.declared(k.Decl().Parent()) {
			if k.Name() == above.Name() {
				l.add(heir.Decl().File(), heir.Decl())
				break
			}
			seen[k.Name()] = true
		}
	}
}

func (l *locator) implementing(name string) {
	wanted, ok := l.declared(name)
	if !ok || wanted.Decl().Kind() != symbols.Interface {
		return
	}
	heirs, _ := l.cb.Subtypes(name)
	for _, heir := range heirs {
		if heir.Decl().Kind() != symbols.Class || !l.measured(heir.Decl().File()) {
			continue
		}
		for own := range heir.Decl().Interfaces() {
			if k, ok := l.cb.Class(own); ok && k.Name() == wanted.Name() {
				l.add(heir.Decl().File(), heir.Decl())
			}
		}
	}
}
