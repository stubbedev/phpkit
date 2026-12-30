// Package declaring follows the code of a file that declares tests by calling functions, as it runs
// when the file is loaded: with loops unrolled where their turns are known.
package declaring

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/tests"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// Script is a file that is followed.
type Script struct {
	Codebase *codex.Codebase
	File     tests.File
	arena    *types.Arena
}

func New(cb *codex.Codebase, file tests.File) *Script {
	return &Script{Codebase: cb, File: file, arena: types.NewArena()}
}

// Take is given each expression that is a statement, and reports whether it was a declaration. If
// not, the expression is evaluated.
type Take func(e ast.Expr, eval *consteval.Evaluator) bool

// Run follows the file from its start.
func (s *Script) Run(version token.Version, take Take) {
	eval := consteval.New(s.File.Src, s.File.Names, consteval.Options{File: consteval.StringValue(s.File.Path), IndexRule: consteval.IndexRuleFor(version), Member: s.member})
	s.within(s.File.Tree.Program().Node(), &eval, take)
}

func (s *Script) member(m consteval.Member) (consteval.Value, bool) {
	k, ok := s.Codebase.Class(m.Class)
	if !ok || m.Kind != consteval.MemberConstant {
		return consteval.Value{}, false
	}
	look, ok := k.Constant(m.Name)
	if !ok {
		return consteval.Value{}, false
	}
	return look.ValueType(s.arena).ScalarValue()
}

// within runs the statements in a node, and leaves alone what a function or class in it holds.
func (s *Script) within(n ast.Node, eval *consteval.Evaluator, take Take) {
	ast.Children(n, func(child ast.Node) {
		switch child.Kind() {
		case ast.KindExprStmt:
			statement := ast.Narrow[ast.ExprStmt](child)
			if !take(statement.Expr(), eval) {
				eval.Exec(statement.Stmt())
			}
		case ast.KindForeach:
			loop := ast.Narrow[ast.Foreach](child)
			turns, known := eval.Iterations(loop)
			if !known {
				once := eval.Fork()
				once.Forget(child)
				s.within(child, &once, take)
			}
			for i := range turns {
				s.within(child, &turns[i], take)
			}
			eval.Forget(child)
		case ast.KindBlock, ast.KindNamespace, ast.KindProgram:
			s.within(child, eval, take)
		case ast.KindIf, ast.KindElseIf, ast.KindSwitch, ast.KindCase, ast.KindTry, ast.KindCatch, ast.KindFor, ast.KindWhile, ast.KindDoWhile:
			branch := eval.Fork()
			branch.Forget(child)
			s.within(child, &branch, take)
			eval.Forget(child)
		}
	})
}

// Body follows the code of a closure, which declares what is inside a call.
func (s *Script) Body(closure ast.Expr, eval *consteval.Evaluator, take Take) {
	switch closure.Kind() {
	case ast.KindClosure:
		s.within(ast.Narrow[ast.Closure](closure).Body().Node(), eval, take)
	case ast.KindArrowFunction:
		take(ast.Narrow[ast.ArrowFunction](closure).Body(), eval)
	}
}

// Function gives the global function that a call may be of.
func (s *Script) Function(call ast.Call) (string, bool) {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok {
		return token.TextNone, false
	}
	found, ok := s.File.Names.Lookup(fetch.Name().ID())
	if !ok || found.Symbol != names.Function {
		return token.TextNone, false
	}
	if found.Fallback {
		if _, own := s.Codebase.Function(found.Name); own {
			return token.TextNone, false
		}
		return found.Global(), true
	}
	return lexer.TrimLeadingSeparator(found.Name), true
}

// Text gives the text of an argument, which a call has at a position or by a name.
func (s *Script) Text(args ast.ArgList, position int, name string, eval *consteval.Evaluator) (string, bool) {
	value, ok := args.Find(position, name, s.File.Src)
	if !ok {
		return token.TextNone, false
	}
	return eval.Eval(value).Text()
}

// texts gives the strings among the arguments of a call and in the arrays among them, and notes
// those that are not known.
