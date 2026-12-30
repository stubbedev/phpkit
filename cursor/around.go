package cursor

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// WordAt gives the name around an offset, one part of it for a name with namespaces. It is empty
// where there is none.
func WordAt(src string, off uint32) ast.Span {
	at := ast.Span{Start: off, End: off}
	for at.Start > 0 && lexer.IsLabelChar(src[at.Start-1]) {
		at.Start--
	}
	for int(at.End) < len(src) && lexer.IsLabelChar(src[at.End]) {
		at.End++
	}
	return at
}

// Around gives what an offset is in, each time a part of the one before: the whole source, the
// statements and expressions, and the word. An editor widens a selection by them.
func Around(tree *ast.File, src string, off uint32) []ast.Span {
	spans := []ast.Span{{End: uint32(len(src))}}
	ast.Covering(tree, ast.Span{Start: off, End: off}, func(n ast.Node) bool {
		if at := n.Span(); at != spans[len(spans)-1] {
			spans = append(spans, at)
		}
		return true
	})
	if word, last := WordAt(src, off), spans[len(spans)-1]; word.Start < word.End && word != last && last.Covers(word) {
		spans = append(spans, word)
	}
	return spans
}

// Values gives the variables and properties that the code around a place names up to there, in the
// function that the place is in: what a debugger that stopped at the place can show without running
// anything. A property is given with the object that it is of, and none that needs a call or a write
// to get to. $this is left out.
func Values(tree *ast.File, src string, stopped ast.Span) (found []ast.Expr) {
	body := tree.Program().Node()
	ast.Covering(tree, ast.Span{Start: stopped.Start, End: stopped.Start}, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethod, ast.KindFunctionDecl, ast.KindClosure, ast.KindArrowFunction, ast.KindPropertyHook:
			body = n
		}
		return true
	})
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		if n.Span().Start >= stopped.End {
			return false
		}
		switch n.Kind() {
		case ast.KindMethod, ast.KindFunctionDecl, ast.KindArrowFunction, ast.KindPropertyHook:
			return n.ID() == body.ID()
		case ast.KindClosure:
			if n.ID() != body.ID() {
				for _, use := range ast.Narrow[ast.Closure](n).Uses().All() {
					ast.Walk(use, visit)
				}
				return false
			}
		case ast.KindVariable:
			if ast.VariableName(src, ast.Narrow[ast.Variable](n)) != token.TextThis {
				found = append(found, ast.Narrow[ast.Expr](n))
			}
		case ast.KindPropertyFetch, ast.KindStaticPropertyFetch:
			if onlyReads(n) {
				found = append(found, ast.Narrow[ast.Expr](n))
				return false
			}
		}
		return true
	}
	ast.WalkOwnCode(body, visit)
	return found
}

// onlyReads tells whether an expression names values and does nothing else.
func onlyReads(root ast.Node) bool {
	reads := true
	ast.Walk(root, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindArrayDimFetch, ast.KindVariable, ast.KindIdentifierExpr,
			ast.KindIdentifier, ast.KindLiteral, ast.KindConstFetch, ast.KindClassConstFetch, ast.KindName:
		default:
			reads = false
		}
		return reads
	})
	return reads
}
