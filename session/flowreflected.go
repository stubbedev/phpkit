package session

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/token"
)

const (
	methodGetArguments    = "getArguments"
	methodNewInstance     = "newInstance"
	methodGetDefaultValue = "getDefaultValue"
	reflectionAttribute   = "ReflectionAttribute"
	reflectionParameter   = "ReflectionParameter"
)

// attribute leads the arguments of an attribute to its constructor, which newInstance() calls, and
// to what getArguments() gives.
func (f *flowReader) attribute(a ast.Attribute) {
	n := a.Node()
	for i, arg := range a.Args().Args().All() {
		item := itemAt(i)
		if !arg.Name().IsNil() {
			item = namedItem(arg.Name().Span().Text(f.seen.Src))
		}
		f.connect(keyedEdge{from: f.valueOf(arg.Value()), to: reflected(anyArguments), item: item, op: flowInto, kind: FlowArgument, pass: passAnywhere})
	}
	f.anywhere(f.value(n.ID()), reflected(anyAttribute), FlowIs)
	class, ok := codex.ClassNamed(a.Name(), codex.Source{Path: f.path, Text: f.seen.Src, Names: f.seen.Names})
	if !ok {
		return
	}
	k, ok := f.in.Class(class.Name)
	if !ok {
		return
	}
	if constructor, ok := k.Method(token.TextConstructor); ok && constructor.Member().File().Path() != builtins.Path {
		c := calleeOf(constructor.Member())
		f.arguments(n, a.Args(), c)
		f.connect(keyedEdge{from: f.value(n.ID()), to: cellKey{kind: cellThis, path: c.path, at: c.start}, site: f.value(n.ID()), kind: FlowArgument, pass: passCall})
	}
}

// reflected is what reflection reads of all code of a kind.
func reflected(what string) cellKey { return cellKey{kind: cellHeldOut, path: what} }

// readsReflected follows what a method of reflection gives of attributes and of the defaults of
// parameters, and tells whether it is one of these.
func (f *flowReader) readsReflected(use analyzer.Use, at cellKey) bool {
	switch {
	case use.Class == reflectionAttribute && token.EqualFoldASCII(use.Name, methodGetArguments):
		f.anywhere(reflected(anyArguments), at, FlowArgument)
	case use.Class == reflectionAttribute && token.EqualFoldASCII(use.Name, methodNewInstance):
		f.anywhere(reflected(anyAttribute), at, FlowResult)
	case use.Class == reflectionParameter && token.EqualFoldASCII(use.Name, methodGetDefaultValue):
		f.anywhere(reflected(anyDefault), at, FlowDefault)
	default:
		return false
	}
	return true
}
