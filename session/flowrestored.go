package session

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	// refusingClasses are those of PHP that it does not unserialize, nor any class below them.
	// It would restore a DOMNode with a __wakeup() of its own.
	refusingClasses      = "SplFileInfo PDO PDOStatement SimpleXMLElement CURLFile finfo SQLite3 SQLite3Stmt SQLite3Result ReflectionFunctionAbstract ReflectionParameter ReflectionType ReflectionClass ReflectionProperty ReflectionClassConstant ReflectionExtension ReflectionZendExtension ReflectionAttribute ReflectionConstant"
	optionAllowedClasses = "allowed_classes"
	parameterOptions     = "options"
	unserializeOptionsAt = 1
)

var refusesRestoring = strings.Fields(refusingClasses)

// unserializes follows a call of unserialize(): what it gives comes from elsewhere, and so do the
// properties of the objects that it may make.
func (f *flowReader) unserializes(n ast.Node) {
	made := analyzer.Use{Kind: analyzer.UseWrite, Why: analyzer.UnknownHeld}
	f.open(f.value(n.ID()), n.ID(), made, true)
	classes, any := f.allowedClasses(ast.ArgsOf(n))
	if any {
		f.class(anyClass)
		f.open(cellKey{kind: cellHeldOut, path: anyClass}, n.ID(), made, false)
		f.open(cellKey{kind: cellHeldIn, path: anyRestored}, n.ID(), made, false)
		return
	}
	for _, name := range classes {
		k, ok := f.in.Class(name)
		if !ok || !f.restores(k) {
			continue
		}
		above := f.class(k.Name())
		f.open(cellKey{kind: cellHeldOut, path: k.Name()}, n.ID(), made, false)
		f.open(cellKey{kind: cellHeldInBelow, path: k.Name()}, n.ID(), made, false)
		for _, a := range above {
			f.open(cellKey{kind: cellHeldInBelow, path: a}, n.ID(), made, false)
		}
	}
}

// allowedClasses gives the classes that a call of unserialize() may make objects of, or tells that
// these are any.
func (f *flowReader) allowedClasses(args ast.ArgList) (classes []string, any bool) {
	var options ast.Expr
	for i, arg := range args.Args().All() {
		switch {
		case arg.Unpack():
			return nil, true
		case !arg.Name().IsNil() && arg.Name().Span().Text(f.seen.Src) == parameterOptions, arg.Name().IsNil() && i == unserializeOptionsAt:
			options = arg.Value()
		}
	}
	if options.IsNil() {
		return nil, true
	}
	given := f.seen.TypeOf(options.ID())
	if given.IsNil() {
		return nil, true
	}
	for shape := range given.Atoms() {
		allowed, ok := itemUnder(shape, optionAllowedClasses)
		if !ok {
			return nil, true
		}
		for atom := range allowed.Atoms() {
			if atom.Kind() == types.KindFalse {
				continue
			}
			named, ok := classesListed(atom)
			if !ok {
				return nil, true
			}
			classes = append(classes, named...)
		}
	}
	return classes, false
}

// itemUnder gives what a shape is sure to have under a key.
func itemUnder(shape types.Type, key string) (types.Type, bool) {
	if shape.Kind() != types.KindShape {
		return types.Type{}, false
	}
	for item := range shape.Elems() {
		if name, ok := item.Key().StringValue(); ok && name == key {
			return item.Value(), !item.Optional()
		}
	}
	return types.Type{}, false
}

func classesListed(list types.Type) (classes []string, ok bool) {
	if list.Kind() != types.KindShape || list.Unsealed() {
		return nil, false
	}
	for item := range list.Elems() {
		switch name := item.Value(); name.Kind() {
		case types.KindClassStringLit:
			classes = append(classes, name.Class())
		case types.KindStringLit:
			classes = append(classes, name.Literal())
		default:
			return nil, false
		}
	}
	return classes, true
}

// restoredBelow tells whether unserialize() may write the properties of a class: those of an object
// of it, or of a class that extends it.
func (f *flowReader) restoredBelow(k codex.Class) bool {
	known, ok := f.restored[k.Name()]
	if ok {
		return known
	}
	known = f.restores(k)
	if !known && k.Decl().Flags()&symbols.Final == 0 && k.Decl().Kind() == symbols.Class {
		below, all := f.in.Subtypes(k.Name())
		known = !all
		for _, heir := range below {
			known = known || f.restores(heir)
		}
	}
	f.restored[k.Name()] = known
	return known
}

// restores tells whether unserialize() may write the properties of an object of exactly a class. It
// hands them to a __unserialize() instead, which wins over a __wakeup().
func (f *flowReader) restores(k codex.Class) bool {
	if k.Decl().Kind() != symbols.Class || k.Decl().Flags()&symbols.Abstract != 0 {
		return false
	}
	if _, _, anonymous := codex.ParseAnonymousClassName(k.Name()); anonymous {
		return false
	}
	if slices.ContainsFunc(refusesRestoring, k.Extends) {
		return false
	}
	if m, ok := k.Method(token.TextUnserializeMethod); ok {
		return m.Member().File().Path() == builtins.Path
	}
	m, ok := k.Method(token.TextWakeup)
	return !ok || !f.onlyThrows(m.Member())
}

// onlyThrows tells whether a method throws whatever it is called with: nothing before the throw
// decides anything.
func (f *flowReader) onlyThrows(m codex.Member) bool {
	in := f.s.load(m.File().Path())
	if in.Tree == nil {
		return false
	}
	method, ok := ast.As[ast.Method](codeAt(Inspection{Tree: in.Tree, Src: in.Src}, codeOf(m, false)))
	if !ok || method.Body().IsNil() {
		return false
	}
	for _, statement := range method.Body().Stmts().All() {
		run, ok := ast.As[ast.ExprStmt](statement.Node())
		if !ok {
			return false
		}
		if run.Expr().Kind() == ast.KindThrow {
			return true
		}
	}
	return false
}
