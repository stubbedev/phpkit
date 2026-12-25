package analyzer

import (
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
)

// conditionUse is what a condition decides about.
type conditionUse uint8

const (
	branching conditionUse = iota
	looping
)

// untrackedItem is an item of an unknown value a condition tests: the branches
// that remember what the test said of it.
type untrackedItem struct {
	path, base     string
	set            bool
	then, rejected bool
}

// untrackedItems lists the items of unknown values that Psalm forgets a
// condition tested once it is decided. Only the operands of an && tell the
// ones after them, and so the branch the last of them leads to; an item that
// was known before, that is tested where it is set, or whose container the
// condition tests as well stays known.
func (a *Analyzer) untrackedItems(cond ast.Expr, s *scope, decides conditionUse) int {
	from := len(a.untracked)
	if !a.infersFromValidParts() || cond.Kind() == ast.KindAssign || decides == looping && conjoins(cond) {
		return from
	}
	ast.Walk(cond, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction:
			return false
		case ast.KindArrayDimFetch:
		default:
			return true
		}
		item := ast.Narrow[ast.Expr](n)
		path, ok := a.pathOf(item)
		if !ok || s.tracks(path) {
			return true
		}
		base, beside, ok := a.unknownBase(item, cond, s)
		if !ok {
			return true
		}
		set := a.testsWhereSet(cond, path)
		a.untracked = append(a.untracked, untrackedItem{
			path: path, base: base, set: set,
			then:     set || beside || a.testsBeforeLast(cond, path),
			rejected: set || beside && !a.testsPresence(cond, path),
		})
		return true
	})
	return from
}

func (a *Analyzer) forgetUntracked(from int, then, rejected *scope) {
	for _, item := range a.untracked[from:] {
		if !item.then {
			then.untrack(item.path)
		}
		if !item.rejected {
			rejected.untrack(item.path)
		}
		if item.set {
			then.presentPath(item.path)
		}
	}
	for _, item := range a.untracked[from:] {
		if !item.then && then.indexes(item.base) {
			then.track(item.path)
		}
	}
	clear(a.untracked[from:])
	a.untracked = a.untracked[:from]
}

func (a *Analyzer) untrackedRead(d ast.ArrayDimFetch, s *scope) bool {
	path, ok := a.pathOf(d.Expr())
	return ok && !s.tracks(path)
}

// indexed tells whether Psalm knows from a test that an unknown value has an
// item under a literal key, and so that others can be read from it.
func (a *Analyzer) indexed(e ast.Expr, s *scope) bool {
	return a.infersFromValidParts() && e.Kind() != ast.KindArrayDimFetch && s.indexes(a.pathKey(e))
}

func conjoins(cond ast.Expr) bool { return !conjoinedTail(cond).IsNil() }

// unknownBase gives the path of the unknown value an item is of, unless the
// condition is about that value too, and whether only one of two joined paths
// left it unknown. Of such a value Psalm only forgets the items that a failed
// test found.
func (a *Analyzer) unknownBase(item, cond ast.Expr, s *scope) (path string, beside, ok bool) {
	for base := inner(item); !base.IsNil(); base = inner(base) {
		if !a.tracked(base, s) || !isUnknown(a.quietlyApart(base, s).typ) {
			continue
		}
		path := a.pathKey(base)
		held, _ := s.get(path)
		return path, held.beside, !a.testsItself(cond, path) && !s.indexes(path)
	}
	return token.TextNone, false, false
}

func (a *Analyzer) tracked(e ast.Expr, s *scope) bool {
	switch e.Kind() {
	case ast.KindVariable:
		return s.find(ast.VariableName(a.src.Text, ast.Narrow[ast.Variable](e))) >= 0
	case ast.KindPropertyFetch:
		if isThis(ast.Narrow[ast.PropertyFetch](e).Object(), a.src.Text) {
			return true
		}
	}
	path, ok := a.pathOf(e)
	return ok && s.tracks(path)
}

// testsItself tells whether an operand of a condition is about the value of the
// path and not only about what is beneath it.
func (a *Analyzer) testsItself(cond ast.Expr, path string) bool {
	switch cond.Kind() {
	case ast.KindUnary:
		return a.testsItself(ast.Narrow[ast.Unary](cond).Operand(), path)
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](cond)
		return a.testsItself(b.Left(), path) || a.testsItself(b.Right(), path)
	case ast.KindEmpty:
		return a.testsItself(ast.Narrow[ast.Empty](cond).Operand(), path)
	case ast.KindIsset:
		for _, v := range ast.Narrow[ast.Isset](cond).Vars().All() {
			if a.testsItself(v, path) {
				return true
			}
		}
		return false
	case ast.KindInstanceOf, ast.KindCall:
		subject, ok := a.kindTested(cond)
		return ok && a.testsItself(subject, path)
	}
	return a.pathKey(cond) == path
}

func (a *Analyzer) testsBeforeLast(cond ast.Expr, path string) bool {
	for conjoins(cond) {
		b := ast.Narrow[ast.Binary](cond)
		if a.testsAnywhere(b.Left(), path) {
			return true
		}
		cond = b.Right()
	}
	return false
}

func (a *Analyzer) testsAnywhere(e ast.Expr, path string) bool {
	found := false
	ast.Walk(e, func(n ast.Node) bool {
		found = found || n.Kind() == ast.KindArrayDimFetch && a.pathKey(ast.Narrow[ast.Expr](n)) == path
		return !found
	})
	return found
}

// testsPresence tells whether a condition asks only whether the item is there.
func (a *Analyzer) testsPresence(cond ast.Expr, path string) bool {
	found := false
	ast.Walk(cond, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindIsset, ast.KindEmpty:
			found = found || a.testsAnywhere(ast.Narrow[ast.Expr](n), path)
			return false
		}
		return !found
	})
	return found
}

// testsWhereSet tells whether a condition that holds says both that the item is
// set and what it is, as is_int($a['k'] ?? null) does.
func (a *Analyzer) testsWhereSet(cond ast.Expr, path string) bool {
	if conjoins(cond) {
		b := ast.Narrow[ast.Binary](cond)
		return a.testsWhereSet(b.Left(), path) || a.testsWhereSet(b.Right(), path)
	}
	subject, ok := a.kindTested(cond)
	if !ok {
		return false
	}
	c, ok := ast.As[ast.Binary](subject)
	return ok && c.Op() == token.Coalesce && a.pathKey(c.Left()) == path
}

// kindTested gives what an instanceof or a call that asserts something of its
// argument asks about.
func (a *Analyzer) kindTested(cond ast.Expr) (ast.Expr, bool) {
	switch cond.Kind() {
	case ast.KindInstanceOf:
		return ast.Narrow[ast.InstanceOf](cond).Operand(), true
	case ast.KindCall:
		args := ast.Narrow[ast.Call](cond).Args().Args()
		if _, asserts := a.asserting.at(cond.ID()); asserts && args.Len() > 0 {
			return args.At(0).Value(), true
		}
	}
	return ast.Expr{}, false
}
