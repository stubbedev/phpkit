package session

import (
	"fmt"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/builtins"
	"github.com/stubbedev/phpkit/stub"
	"github.com/stubbedev/phpkit/token"
)

const (
	stubRoot      = "php://builtins/"
	stubExtension = ".php"
	stubSeparator = "/"
	stubClasses   = "classes/"
	stubFunctions = "functions/"
	stubConstants = "constants/"
)

var stubDirs = map[SymbolKind]string{SymbolClass: stubClasses, SymbolFunction: stubFunctions, SymbolConstant: stubConstants}

// Builtin tells of a place in what PHP itself declares, which is no file.
func (l Location) Builtin() bool {
	return l.Path == builtins.Path || strings.HasPrefix(l.Path, stubRoot)
}

func stubPath(kind SymbolKind, name string) string {
	return stubRoot + stubDirs[kind] + strings.ReplaceAll(name, token.TextNamespaceSeparator, stubSeparator) + stubExtension
}

// stubOf gives what a path of stubPath declares.
func stubOf(path string) (of Symbol, ok bool) {
	rest, root := strings.CutPrefix(path, stubRoot)
	rest, php := strings.CutSuffix(rest, stubExtension)
	if !root || !php {
		return Symbol{}, false
	}
	for kind, dir := range stubDirs {
		if name, in := strings.CutPrefix(rest, dir); in {
			return Symbol{Kind: kind, Name: strings.ReplaceAll(name, stubSeparator, token.TextNamespaceSeparator)}, true
		}
	}
	return Symbol{}, false
}

// stubbed gives where the stub of what PHP declares has the name of a symbol.
func stubbed(of Symbol, in Declarations) Location {
	switch of.Kind {
	case SymbolClass, SymbolFunction, SymbolConstant:
		text, name, _ := writeStub(of, in)
		return Location{Path: stubPath(of.Kind, name), Span: text.Name}
	}
	k, _ := in.Class(of.Class)
	look, _ := declares(k, of)
	at, _ := stub.Class(look.Declaring()).Member(look.Member().Kind(), look.Name())
	return Location{Path: stubPath(SymbolClass, look.Declaring().Name()), Span: at}
}

// writeStub writes the declaration that PHP has of a class, function or constant.
func writeStub(of Symbol, in Declarations) (text stub.Text, name string, ok bool) {
	switch of.Kind {
	case SymbolClass:
		if k, found := in.Class(of.Name); found && k.Decl().File().Path() == builtins.Path {
			return stub.Class(k.Decl()), k.Name(), true
		}
	case SymbolFunction:
		if fn, found := in.Function(of.Name); found && fn.File().Path() == builtins.Path {
			return stub.Function(fn), fn.Name(), true
		}
	case SymbolConstant:
		if c, found := in.Constant(of.Name); found && c.File().Path() == builtins.Path {
			return stub.Constant(c), c.Name(), true
		}
	}
	return stub.Text{}, token.TextNone, false
}

// written gives the text of what PHP or a plugin declares.
func (s *Session) written(path string) (src string, ok bool) {
	of, ok := stubOf(path)
	if !ok {
		src, ok = s.declared[path]
		return src, ok
	}
	s.Read(func(in Declarations) {
		var text stub.Text
		text, _, ok = writeStub(of, in)
		src = text.Src
	})
	return src, ok
}

// Source gives the text of an analysed file as the session has it, of what a plugin declares,
// and that of a path which Declaration gives for what PHP itself declares: its signature with all that phpkit knows of
// its types.
func (s *Session) Source(path string) (src string, err error) {
	if src, ok := s.written(path); ok {
		return src, nil
	}
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return token.TextNone, fmt.Errorf(errSource, path, err)
	}
	return f.body.text(), nil
}

// Lines gives where the lines of the text begin that Source gives, for who does not need that.
func (s *Session) Lines(path string) (ast.Lines, error) {
	if src, ok := s.written(path); ok {
		return ast.NewLines(src), nil
	}
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return nil, fmt.Errorf(errSource, path, err)
	}
	return f.body.broken.lines(), nil
}

// Tree gives the source and the tree of an analysed file as the session has them, without
// analysing it. The tree tells what PHP does not parse, and is shared: do not close it.
func (s *Session) Tree(path string) (src string, tree *ast.File, err error) {
	if src, ok := s.written(path); ok {
		tree, err := s.templates.Parse(path, src, s.version)
		if err != nil {
			return token.TextNone, nil, fmt.Errorf(errSource, path, err)
		}
		return src, tree, nil
	}
	s.gate.read()
	defer s.gate.leave()
	f, err := s.file(path)
	if err != nil {
		return token.TextNone, nil, fmt.Errorf(errSource, path, err)
	}
	tree, _ = f.read()
	return f.body.text(), tree, nil
}
