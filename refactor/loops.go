package refactor

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/fixes"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	titleLoop = "Write %s()"

	functionInArray      = "in_array"
	functionArrayAny     = "array_any"
	functionArrayAll     = "array_all"
	functionArrayFind    = "array_find"
	functionArrayFindKey = "array_find_key"
)

// loopToFunction has a function of PHP in place of a loop that looks for an item.
func (w *work) loopToFunction(n ast.Node) {
	loop := ast.Narrow[ast.Foreach](n)
	f, ok := functionOf(w.chain)
	if !ok || loop.ByRef() || loop.Value().Kind() != ast.KindVariable || !loop.Key().IsNil() && loop.Key().Kind() != ast.KindVariable || ast.ReturnsReference(f.node) {
		return
	}
	i, ok := ast.As[ast.If](only(loop.Body()))
	if !ok || !i.Else().IsNil() || i.ElseIfs().Len() > 0 || !w.isOnly(loop.Subject(), types.KindArray, types.KindList, types.KindShape) {
		return
	}
	found, ok := ast.As[ast.Return](only(i.Then()))
	after, last := ast.As[ast.Return](w.nextTo(loop.Stmt()))
	if !ok || !last || found.Value().IsNil() || after.Value().IsNil() {
		return
	}
	at := ast.Span{Start: n.Span().Start, End: after.Span().End}
	if !w.bare(at, loop.Subject().OuterSpan(), i.Cond().OuterSpan()) || !w.ownLoop(f.node, loop) || !w.repeatable(i.Cond()) {
		return
	}
	call := w.callFor(loop, i.Cond(), found.Value(), after.Value())
	if call != token.TextNone && w.oneLine(n.Span().Start, call) {
		name, _, _ := strings.Cut(call, token.TextLeftParen)
		w.offer(strings.Replace(titleLoop, verb, strings.TrimLeft(name, exclaims), 1), at, ast.Span{}, ast.TextEdit{Span: at, Text: token.TextReturn + phpedit.Space + call + statementEnds})
	}
}

const verb = "%s"

// callFor writes the call that gives what a loop does, of which the condition decides whether it
// gives what it found or goes on to what comes after.
func (w *work) callFor(loop ast.Foreach, cond, found, after ast.Expr) string {
	subject := w.text(loop.Subject().OuterSpan())
	holds, isTruth := w.truth(found)
	other, same := w.truth(after)
	if isTruth && same && holds != other {
		if sought, strict, ok := w.sought(loop, cond); ok {
			args := []string{sought, subject}
			if strict {
				args = append(args, token.TextTrue)
			}
			call := w.function(functionInArray) + parenthesized(strings.Join(args, phpedit.And))
			if !holds {
				return exclaims + call
			}
			return call
		}
		if w.seen.Tree.Version < token.PHP84 {
			return token.TextNone
		}
		if holds {
			return w.function(functionArrayAny) + w.searching(loop, subject, w.codeOf(cond))
		}
		return w.function(functionArrayAll) + w.searching(loop, subject, w.negated(cond))
	}
	if w.seen.Tree.Version < token.PHP84 || !w.isWord(after, token.TextNull) {
		return token.TextNone
	}
	switch {
	case w.alike(found, loop.Value()):
		return w.function(functionArrayFind) + w.searching(loop, subject, w.codeOf(cond))
	case !loop.Key().IsNil() && w.alike(found, loop.Key()):
		return w.function(functionArrayFindKey) + w.searching(loop, subject, w.codeOf(cond))
	}
	return token.TextNone
}

func (w *work) searching(loop ast.Foreach, subject string, cond code) string {
	params := w.text(loop.Value().Span())
	if key := loop.Key(); !key.IsNil() {
		params += phpedit.And + w.text(key.Span())
	}
	return parenthesized(subject + phpedit.And + wordFn + parenthesized(params) + arrow + cond.in(bindsTernary))
}

func (w *work) function(name string) string {
	return fixes.NewImporter(w.seen, w.at.Start).Reads(w.in, names.Function, name)
}

// sought gives what a condition compares each item with, when that is the same each time.
func (w *work) sought(loop ast.Foreach, cond ast.Expr) (text string, strict, ok bool) {
	c, is := ast.As[ast.Binary](cond)
	if !is || c.Op() != token.IsEqual && c.Op() != token.IsIdentical {
		return text, false, false
	}
	other := c.Right()
	if !w.alike(c.Left(), loop.Value()) {
		if other = c.Left(); !w.alike(c.Right(), loop.Value()) {
			return text, false, false
		}
	}
	varies := w.alike(other, loop.Value()) || !loop.Key().IsNil() && w.alike(other, loop.Key())
	if varies || !isLiteral(other) && !w.sureAt(other) || len(w.doing(loop.Subject().Node()).Writes) > 0 {
		return text, false, false
	}
	return w.text(other.Span()), c.Op() == token.IsIdentical, true
}

// ownLoop tells whether only the loop has the variables that it gives the items to.
func (w *work) ownLoop(f ast.Node, loop ast.Foreach) bool {
	places, unnamed := w.inside(f)
	if unnamed {
		return false
	}
	for _, v := range []ast.Expr{loop.Value(), loop.Key()} {
		if v.IsNil() {
			continue
		}
		for _, place := range places[w.text(v.Span())] {
			if !loop.Span().Covers(place.Span()) || loop.Subject().Span().Covers(place.Span()) {
				return false
			}
		}
	}
	return true
}

// repeatable tells whether a condition does the same in a function of its own, which has copies of
// the variables.
func (w *work) repeatable(cond ast.Expr) bool {
	fine := len(w.doing(cond.Node()).Writes) == 0
	ast.Walk(cond, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMagicConst, ast.KindArrowFunction:
			fine = false
		case ast.KindCall:
			fine = fine && !readsArguments[token.ToLowerASCII(ast.FunctionName(w.seen.Src, ast.Narrow[ast.Call](n)))]
		}
		return fine
	})
	return fine
}
