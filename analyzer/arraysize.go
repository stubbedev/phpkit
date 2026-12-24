package analyzer

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

type sizeChange func(args ast.Nodes[ast.Arg]) (int64, bool)

var sizeChanges = map[string]sizeChange{
	functionArrayPop:     itemTaken,
	functionArrayShift:   itemTaken,
	functionArrayPush:    itemsAdded,
	functionArrayUnshift: itemsAdded,
}

func itemTaken(ast.Nodes[ast.Arg]) (int64, bool) { return -1, true }

func itemsAdded(args ast.Nodes[ast.Arg]) (int64, bool) {
	for i := range args.Len() {
		if args.At(i).Unpack() {
			return 0, false
		}
	}
	return int64(args.Len() - 1), true
}

type arraySizeHeld struct {
	array ast.Expr
	key   string
	size  valued
}

// sizeLeft is the size an array has after a call that takes entries from it or
// adds entries to it, when the size before the call is known.
func (a *Analyzer) sizeLeft(call ast.Expr, s *scope) (arraySizeHeld, bool) {
	name, args, ok := a.calledFunction(call)
	if !ok || args.Args().Len() == 0 {
		return arraySizeHeld{}, false
	}
	change, ok := sizeChanges[name]
	if !ok {
		return arraySizeHeld{}, false
	}
	by, ok := change(args.Args())
	array := args.Args().At(0).Value()
	if !ok || !a.refinable(array) {
		return arraySizeHeld{}, false
	}
	of := array.Span().Text(a.src.Text)
	for _, v := range s.vars {
		if v.path && !v.typ.IsNil() && isSizeKey(v.name, of) {
			return arraySizeHeld{array, v.name, v.each(func(size types.Type) types.Type { return a.resized(size, by) })}, true
		}
	}
	return arraySizeHeld{}, false
}

func isSizeKey(key, array string) bool {
	called, ok := strings.CutSuffix(key, string(rune(token.CharRightParen)))
	if !ok {
		return false
	}
	called, ok = strings.CutSuffix(called, array)
	if !ok {
		return false
	}
	called, ok = strings.CutSuffix(called, token.TextLeftParen)
	called = lexer.TrimLeadingSeparator(called)
	return ok && (names.SameName(names.Function, called, functionCount) || names.SameName(names.Function, called, functionSizeof))
}

func (a *Analyzer) resized(size types.Type, by int64) types.Type {
	if size.IsNil() {
		return size
	}
	counts := a.arena.IntRange(types.Range{HasMin: true})
	left := a.check.Intersect(a.arena, a.arithmetic(token.Plus, size, a.arena.IntLit(by)), counts)
	if least, ok := intMin(size); ok && least+by >= 0 {
		return left
	}
	return a.arena.Union(left, a.arena.IntLit(0))
}

func (a *Analyzer) holdSize(held arraySizeHeld, s *scope) {
	if least, ok := intMin(held.size.typ); ok && least > 0 {
		a.refineFilled(held.array, s)
	}
	s.narrowPath(held.key, held.size)
}
