package refactor

import (
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpedit"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// binding is how tightly an expression holds together, from the loosest on.
type binding uint8

const (
	bindsAny binding = iota
	bindsTernary
	bindsCoalesce
	bindsOr
	bindsAnd
	bindsBits
	bindsEqual
	bindsOrder
	bindsMath
	bindsNot
	bindsAlone
)

var operatorBinds = map[token.Kind]binding{
	token.And: bindsAny, token.Or: bindsAny, token.Xor: bindsAny, token.Coalesce: bindsCoalesce, token.BooleanOr: bindsOr, token.BooleanAnd: bindsAnd,
	token.IsEqual: bindsEqual, token.IsNotEqual: bindsEqual, token.IsIdentical: bindsEqual, token.IsNotIdentical: bindsEqual, token.Spaceship: bindsEqual,
	token.LessThan: bindsOrder, token.IsSmallerOrEqual: bindsOrder, token.GreaterThan: bindsOrder, token.IsGreaterOrEqual: bindsOrder,
	token.BitwiseOr: bindsBits, token.BitwiseXor: bindsBits, token.Ampersand: bindsBits, token.AmpersandFollowedByVarOrVararg: bindsBits,
	token.AmpersandNotFollowedByVarOrVararg: bindsBits, token.Pipe: bindsAny,
}

// bindingOf is of an expression without the parentheses around it.
func bindingOf(e ast.Expr) binding {
	if phpedit.BindsAlone(e.Kind()) {
		return bindsAlone
	}
	switch e.Kind() {
	case ast.KindIsset, ast.KindEmpty:
		return bindsAlone
	case ast.KindUnary, ast.KindCast, ast.KindInstanceOf, ast.KindNew:
		return bindsNot
	case ast.KindTernary:
		return bindsTernary
	case ast.KindBinary:
		if binds, ok := operatorBinds[ast.Narrow[ast.Binary](e).Op()]; ok {
			return binds
		}
		return bindsMath
	}
	return bindsAny
}

// code is an expression that is written anew.
type code struct {
	text  string
	binds binding
}

// codeOf gives an expression as it is written, without parentheses around it.
func (w *work) codeOf(e ast.Expr) code { return code{w.text(e.Span()), bindingOf(e)} }

// outerOf gives an expression with the parentheses that are around it.
func (w *work) outerOf(e ast.Expr) code {
	if e.Parenthesized() {
		return code{w.text(e.OuterSpan()), bindsAlone}
	}
	return w.codeOf(e)
}

// in writes an expression where only one that binds as much can be.
func (c code) in(least binding) string {
	if c.binds < least {
		return parenthesized(c.text)
	}
	return c.text
}

// room tells how tightly an expression has to hold together to stand in a place of another.
func room(parent ast.Node, e ast.Expr) binding {
	if parent.Kind() == ast.KindAssign && !e.Parenthesized() {
		return bindsTernary
	}
	if delimited(parent, e) {
		return bindsAny
	}
	switch parent.Kind() {
	case ast.KindElseIf, ast.KindDoWhile, ast.KindFor, ast.KindCase:
		return bindsAny
	case ast.KindTernary:
		if ast.Narrow[ast.Ternary](parent).Then().ID() == e.ID() {
			return bindsTernary
		}
		return bindsCoalesce
	case ast.KindBinary:
		switch of := ast.Narrow[ast.Binary](parent); of.Op() {
		case token.BooleanAnd:
			return bindsBits
		case token.BooleanOr:
			return bindsAnd
		case token.And, token.Or, token.Xor:
			return bindsTernary
		}
	}
	return bindsAlone
}

// replace gives the edit that writes an expression in place of the last one of the chain, which
// is false where a variable would now be lent to a call that takes a reference.
func (w *work) replace(e, by ast.Expr, c code) (ast.TextEdit, bool) {
	parent := w.chain[len(w.chain)-2]
	if arg, ok := ast.As[ast.Arg](parent); ok && !by.IsNil() && refers(by) {
		call := w.chain[len(w.chain)-4]
		for i, other := range ast.ArgsOf(call).Args().All() {
			if other.ID() == arg.ID() && w.lent(call, i, arg) {
				return ast.TextEdit{}, false
			}
		}
	}
	return ast.TextEdit{Span: e.Span(), Text: w.apart(e.Span().Start, c.in(room(parent, e)))}, true
}

// apart puts a space before a text that would become one word with what is before it.
func (w *work) apart(at uint32, text string) string {
	if at == 0 || text == token.TextNone {
		return text
	}
	before := w.seen.Src[at-1]
	if lexer.IsLabelChar(before) && lexer.IsLabelChar(text[0]) || before == text[0] && strings.IndexByte(signs, before) >= 0 {
		return phpedit.Space + text
	}
	return text
}

const signs = "+-"

// bare tells whether nothing is lost when of a place only some parts are kept, in their order: no
// comment and no text outside PHP.
func (w *work) bare(at ast.Span, kept ...ast.Span) bool {
	for _, part := range kept {
		if !w.blank(ast.Span{Start: at.Start, End: part.Start}) {
			return false
		}
		at.Start = part.End
	}
	return w.blank(at)
}

func (w *work) blank(at ast.Span) bool {
	for _, t := range w.tokensIn(at) {
		switch t.Kind {
		case token.Comment, token.DocComment, token.InlineHTML, token.OpenTag, token.OpenTagWithEcho, token.CloseTag:
			return false
		}
	}
	return true
}

// widest is how long a line may get that is made of several.
const widest = 120

// oneLine tells whether code that was on several lines can be read on one.
func (w *work) oneLine(at uint32, text string) bool {
	return !strings.Contains(text, token.TextNewline) && len(phpedit.Indentation(w.seen.Src, at))+len(text) <= widest
}

// enforced gives the type that PHP makes sure an expression has.
func (w *work) enforced(e ast.Expr) (types.Type, bool) {
	t := w.seen.NativeTypeOf(e.ID())
	return t, !t.IsNil() && !w.seen.Beside(e.ID())
}

// isOnly tells whether PHP makes sure that an expression is of some kinds.
func (w *work) isOnly(e ast.Expr, of ...types.Kind) bool {
	t, ok := w.enforced(e)
	if !ok {
		return false
	}
	for atom := range t.Atoms() {
		found := false
		for _, kind := range of {
			found = found || atom.Kind() == kind
		}
		if !found {
			return false
		}
	}
	return true
}

func (w *work) isBool(e ast.Expr) bool {
	return w.isOnly(e, types.KindBool, types.KindTrue, types.KindFalse)
}

func (w *work) isInt(e ast.Expr) bool { return w.isOnly(e, types.KindInt, types.KindIntLit) }

// isWord tells whether an expression is one of the constants true, false and null.
func (w *work) isWord(e ast.Expr, word string) bool {
	return e.Kind() == ast.KindConstFetch && token.EqualFoldASCII(strings.TrimPrefix(w.text(e.Span()), token.TextNamespaceSeparator), word)
}

// truth gives the value of an expression that is true or false as it is written.
func (w *work) truth(e ast.Expr) (value, ok bool) {
	if e.IsNil() {
		return false, false
	}
	value = w.isWord(e, token.TextTrue)
	return value, value || w.isWord(e, token.TextFalse)
}

const castBool = "(bool) "

// asBool writes an expression as a bool, with a cast only where it is not one already.
func (w *work) asBool(e ast.Expr) code {
	if w.isBool(e) {
		return w.codeOf(e)
	}
	return code{castBool + w.codeOf(e).in(bindsNot), bindsNot}
}

var opposite = map[token.Kind]string{
	token.IsIdentical: token.TextIsNotIdentical, token.IsNotIdentical: token.TextIsIdentical, token.IsEqual: token.TextIsNotEqual, token.IsNotEqual: token.TextIsEqual,
}

var oppositeOrder = map[token.Kind]string{
	token.LessThan: token.TextIsGreaterOrEqual, token.IsSmallerOrEqual: token.TextGreaterThan, token.GreaterThan: token.TextIsSmallerOrEqual, token.IsGreaterOrEqual: lessThan,
}

// turned writes a comparison as the one that is true when it is false. Only of integers is the
// order always the one or the other.
func (w *work) turned(e ast.Expr) (code, bool) {
	c, ok := ast.As[ast.Binary](e)
	if !ok {
		return code{}, false
	}
	operator, ok := opposite[c.Op()]
	if !ok {
		if operator, ok = oppositeOrder[c.Op()]; !ok || !w.isInt(c.Left()) || !w.isInt(c.Right()) {
			return code{}, false
		}
	}
	between := ast.Span{Start: c.Left().OuterSpan().End, End: c.Right().OuterSpan().Start}
	if !w.blank(between) {
		return code{}, false
	}
	gap := w.text(between)
	return code{w.text(c.Left().OuterSpan()) + strings.Replace(gap, strings.TrimSpace(gap), operator, 1) + w.text(c.Right().OuterSpan()), bindingOf(c.Expr())}, true
}

// negated writes the opposite of an expression.
func (w *work) negated(e ast.Expr) code {
	if c, ok := w.turned(e); ok {
		return c
	}
	if not, ok := ast.As[ast.Unary](e); ok && not.Op() == token.Bang {
		return w.asBool(not.Operand())
	}
	if value, ok := w.truth(e); ok {
		if value {
			return code{token.TextFalse, bindsAlone}
		}
		return code{token.TextTrue, bindsAlone}
	}
	return code{exclaims + w.codeOf(e).in(bindsNot), bindsNot}
}

const (
	exclaims = "!"
	lessThan = "<"
)
