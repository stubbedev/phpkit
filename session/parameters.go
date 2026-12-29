package session

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
)

// Parameter is one that a piece of code takes. Code is the function, method, hook, closure or
// arrow function that has it, At its place among the others, and Class and Member what
// declares it, which for a closure is what is around it, if anything.
type Parameter struct {
	Node   ast.Param
	Code   ast.Node
	At     int
	Class  codex.ClassLike
	Member codex.Member
}

// ParameterAt gives the parameter at an offset of the file, as the start of its ast.Param and
// the Location of its Symbol are.
func (i Inspection) ParameterAt(offset uint32) (found Parameter, ok bool) {
	ast.Walk(i.Tree.Program(), func(n ast.Node) bool {
		if at := n.Span(); offset < at.Start || at.End <= offset {
			return false
		}
		for at, p := range ast.ParamsOf(n).All() {
			if span := p.Span(); span.Start <= offset && offset < span.End {
				found, ok = Parameter{Node: p, Code: n, At: at}, true
			}
		}
		return true
	})
	if ok {
		found.Class, found.Member = i.Scan.Around(offset)
	}
	return found, ok
}
