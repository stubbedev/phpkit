package session

import (
	"cmp"
	"slices"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/cursor"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// ranked puts what is of the type that the place asks for before the rest. What the code around
// has goes before what the project declares in either case.
func (c *completing) ranked() {
	wanted := c.expected()
	if len(wanted) == 0 {
		return
	}
	check := types.NewChecker(c.in)
	for i := range c.found {
		of := &c.found[i]
		if of.Argument || of.Type.IsNil() || of.Type.Kind() == types.KindMixed || of.Type.Kind() == types.KindNever || of.Type.Kind() == types.KindVoid {
			continue
		}
		for _, t := range wanted {
			switch {
			case check.Contains(t, of.Type):
				of.Fits = FitCertain
			case check.Contains(of.Type, t):
				of.Fits = max(of.Fits, FitPossible)
			}
		}
	}
	rank := func(of Completion) int {
		rank := int(FitCertain - of.Fits)
		if of.Argument {
			rank = 0
		}
		if of.Symbol.Kind == SymbolClass || of.Symbol.Kind == SymbolFunction || of.Symbol.Kind == SymbolConstant {
			rank += int(fits)
		}
		return rank
	}
	slices.SortStableFunc(c.found, func(x, y Completion) int { return cmp.Compare(rank(x), rank(y)) })
}

// expected gives the types that the value may have which starts at the position, or whose member
// is to be named there: one for each function that the call around may be of.
func (c *completing) expected() (wanted []types.Type) {
	start := c.at.start
	switch c.at.kind {
	case slotExpression, slotVariable:
	case slotMember, slotStaticMember, slotStaticProperty:
		access := cursor.MemberAccessAt(c.seen.Tree.Program().Node(), start)
		if access.IsNil() {
			return nil
		}
		object, _, _ := ast.MemberAccess(access.Node())
		start = object.Span().Start
	default:
		return nil
	}
	before := c.at.tokens
	for len(before) > 0 && before[len(before)-1].End > start {
		before = before[:len(before)-1]
	}
	if len(before) == 0 {
		return nil
	}
	add := func(t types.Type) {
		if !t.IsNil() && t.Kind() != types.KindMixed {
			wanted = append(wanted, t)
		}
	}
	switch before[len(before)-1].Kind {
	case token.LeftParen, token.Comma, token.Colon:
		c.parameters(start, add)
	case token.Return:
		if fn, ok := c.enclosing(start); ok {
			add(fn.Type())
		}
	case token.Equals:
		c.written(before[:len(before)-1], add)
	}
	return wanted
}

// parameters gives the types of the parameter that an argument is for.
func (c *completing) parameters(start uint32, add func(types.Type)) {
	arg, ok := cursor.CallArgAt(c.seen.Tree, c.seen.Src, start)
	if !ok || arg.InArray || arg.Call.IsNil() {
		return
	}
	for _, use := range c.seen.Uses(arg.Call.ID()) {
		of, ok := declared(use, c.in)
		if !ok {
			continue
		}
		look, inherits := codex.Lookup{}, false
		if k, ok := c.in.Class(use.Class); use.Class != token.TextNone && ok {
			look, inherits = k.Method(of.Member.Name())
		}
		i := 0
		for p := range of.Member.Params() {
			if arg.Name == p.Name() || arg.Name == token.TextNone && (i == arg.Index+use.Leading || i < arg.Index+use.Leading && p.Flags()&symbols.Variadic != 0) {
				if inherits {
					add(look.ParamType(c.arena, i))
				} else {
					add(p.Type())
				}
				break
			}
			i++
		}
	}
}

// enclosing gives the function or method whose own code has an offset, and not that of a closure.
func (c *completing) enclosing(offset uint32) (codex.Member, bool) {
	owner := searchVariables(c.seen).aroundOffset(offset)
	_, fn, ok := memberOf(c.seen.Scan, owner[len(owner)-1].Span())
	return fn, ok
}

// written gives the type of the property that is written before the = of an assignment.
func (c *completing) written(before []lexer.Token, add func(types.Type)) {
	if len(before) == 0 {
		return
	}
	last := before[len(before)-1]
	ast.Covering(c.seen.Tree, ast.Span{Start: last.Start, End: last.End}, func(n ast.Node) bool {
		if n.Span().End != last.End {
			return true
		}
		for _, use := range c.seen.Uses(n.ID()) {
			if of, ok := declared(use, c.in); ok && of.Member.Kind() == symbols.Property {
				add(of.Member.Type())
			}
		}
		return true
	})
}
