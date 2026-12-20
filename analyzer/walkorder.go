package analyzer

import (
	"cmp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/zendsort"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

type walkedKind uint8

const (
	walkedOther walkedKind = iota
	walkedProperty
	walkedMethod
)

const (
	unranked = -1
	ranking  = -2
)

type walkedStmt struct {
	index       int
	kind        walkedKind
	instance    bool
	rank        int
	constructor bool
	name        string
}

func compareWalked(a, b walkedStmt) int {
	if c := compareWalkedUnstable(a, b); c != 0 {
		return c
	}
	return cmp.Compare(a.index, b.index)
}

func compareWalkedUnstable(a, b walkedStmt) int {
	switch {
	case a.kind == walkedProperty:
		return 1
	case b.kind == walkedProperty:
		return -1
	case a.kind != walkedMethod || b.kind != walkedMethod:
		return 0
	}
	if c := compareBool(a.instance, b.instance); c != 0 {
		return c
	}
	if c := cmp.Compare(a.rank, b.rank); c != 0 {
		return c
	}
	return compareBool(!a.constructor, !b.constructor)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func (c *classScan) walkPositions(members ast.Nodes[ast.Member], src string) []int {
	stmts := make([]walkedStmt, 0, members.Len())
	for i, m := range members.All() {
		s := walkedStmt{index: i, rank: unranked}
		switch m.Kind() {
		case ast.KindProperty:
			s.kind = walkedProperty
		case ast.KindMethod:
			method := ast.Narrow[ast.Method](m)
			_, _, flags := symbols.Modifiers(method.Modifiers())
			s.name = method.Name().Span().Text(src)
			s.kind, s.instance, s.constructor = walkedMethod, flags&symbols.Static == 0, strings.EqualFold(s.name, token.TextConstructor)
		}
		stmts = append(stmts, s)
	}
	c.rankWalked(stmts)
	zendsort.Sort(stmts, compareWalked)
	positions := make([]int, len(stmts))
	for at, s := range stmts {
		positions[s.index] = at
	}
	return positions
}

func (c *classScan) rankWalked(stmts []walkedStmt) {
	next := 0
	for _, constructors := range [...]bool{true, false} {
		for i := range stmts {
			if stmts[i].kind != walkedMethod || stmts[i].constructor != constructors {
				continue
			}
			c.rankWalkedMethod(stmts, firstWalked(stmts, stmts[i].name), &next)
			if stmts[i].rank == unranked {
				stmts[i].rank = next
				next++
			}
		}
	}
}

func (c *classScan) rankWalkedMethod(stmts []walkedStmt, i int, next *int) {
	if stmts[i].rank != unranked {
		return
	}
	stmts[i].rank = ranking
	if m, ok := c.declaredAt(i); ok {
		for _, call := range m.calls {
			if j := firstWalked(stmts, call.name); j >= 0 {
				c.rankWalkedMethod(stmts, j, next)
			}
		}
	}
	stmts[i].rank = *next
	*next++
}

func firstWalked(stmts []walkedStmt, name string) int {
	for i, s := range stmts {
		if s.kind == walkedMethod && strings.EqualFold(s.name, name) {
			return i
		}
	}
	return -1
}
