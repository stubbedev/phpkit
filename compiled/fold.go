package compiled

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

// foldsWithin tells whether PHP looks for constant expressions inside of a kind when it folds one.
func foldsWithin(kind ast.Kind) bool {
	switch kind {
	case ast.KindBinary, ast.KindUnary, ast.KindTernary, ast.KindArray, ast.KindClassConstFetch, ast.KindArrayDimFetch, ast.KindPropertyFetch, ast.KindNew, ast.KindCast:
		return true
	}
	return false
}

// isWritten tells of what is a value to PHP before it compiles anything.
func isWritten(x ast.Expr) bool {
	switch x.Kind() {
	case ast.KindLiteral, ast.KindIdentifierExpr, ast.KindInterpolatedString:
		return true
	}
	return isJoined(x)
}

// isJoined tells of values with a dot between them, which PHP makes one of as it reads them.
func isJoined(x ast.Expr) bool {
	n, ok := ast.As[ast.Binary](x)
	return ok && n.Op() == token.Dot && isText(n.Left()) && isText(n.Right())
}

func isText(x ast.Expr) bool {
	if n, ok := ast.As[ast.InterpolatedString](x); ok {
		return plain(n)
	}
	return x.Kind() == ast.KindLiteral || isJoined(x)
}

// foldedLine gives the line of an expression that PHP computed before it got to it.
func (c *compiler) foldedLine(x ast.Expr) (uint32, bool) {
	for _, f := range slices.Backward(c.folded) {
		if f.node == x.ID() {
			return f.line, true
		}
	}
	if c.folding == 0 || isWritten(x) {
		return 0, false
	}
	_, folds := c.fold(x)
	return c.landed(x, c.folding), folds
}

// landed gives the line of what PHP puts in the place of an expression that it computes while it
// is at a line: a new value has that line, and an operand that is chosen keeps its own.
func (c *compiler) landed(x ast.Expr, line uint32) uint32 {
	for {
		if isWritten(x) {
			return c.lineOf(x)
		}
		chosen := c.chosen(x)
		if chosen.IsNil() {
			return line
		}
		x = chosen
	}
}

func (c *compiler) chosen(x ast.Expr) ast.Expr {
	if n, ok := ast.As[ast.Ternary](x); ok {
		value, _ := c.fold(n.Cond())
		switch is, known := value.BoolCast(); {
		case !known:
			return ast.Expr{}
		case !is:
			return n.Else()
		case n.Then().IsNil():
			return n.Cond()
		}
		return n.Then()
	}
	if n, ok := ast.As[ast.Binary](x); ok && n.Op() == token.Coalesce {
		value, _ := c.fold(n.Left())
		switch {
		case !value.Known():
			return ast.Expr{}
		case value.Kind() == consteval.Null:
			return n.Right()
		}
		return n.Left()
	}
	return ast.Expr{}
}

// replaced folds an expression ahead of the instructions for it, or as much of it as can be.
func (c *compiler) replaced(x ast.Expr) (consteval.Value, bool) {
	value, folds := c.fold(x)
	switch {
	case !folds:
		c.replacedWithin(x)
	case !isWritten(x):
		c.folded = append(c.folded, foldedAt{node: x.ID(), line: c.landed(x, c.line)})
	}
	return value, folds
}

func (c *compiler) replacedWithin(x ast.Expr) {
	switch x.Kind() {
	case ast.KindUnary:
		c.replaced(ast.Narrow[ast.Unary](x).Operand())
	case ast.KindCast:
		c.replaced(ast.Narrow[ast.Cast](x).Operand())
	case ast.KindBinary:
		n := ast.Narrow[ast.Binary](x)
		c.replaced(n.Left())
		c.replaced(n.Right())
	case ast.KindTernary:
		n := ast.Narrow[ast.Ternary](x)
		c.replaced(n.Cond())
		if then := n.Then(); !then.IsNil() {
			c.replaced(then)
		}
		c.replaced(n.Else())
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](x).Items().All() {
			if item.IsNil() {
				continue
			}
			if key := item.Key(); !key.IsNil() {
				c.replaced(key)
			}
			c.replaced(item.Value())
		}
	case ast.KindArrayDimFetch:
		n := ast.Narrow[ast.ArrayDimFetch](x)
		c.replaced(n.Array())
		if dim := n.Dim(); !dim.IsNil() {
			c.replaced(dim)
		}
	}
}

// fold gives the value of an expression that PHP computes as it compiles. The value is unknown
// when PHP does so but what it gives is not told here.
func (c *compiler) fold(x ast.Expr) (consteval.Value, bool) {
	unknown := consteval.UnknownValue()
	switch x.Kind() {
	case ast.KindLiteral:
		return c.evaluator.Eval(x), true
	case ast.KindInterpolatedString:
		value := c.evaluator.Eval(x)
		return value, value.Known() && plain(ast.Narrow[ast.InterpolatedString](x))
	case ast.KindIdentifierExpr:
		return consteval.StringValue(x.Span().Text(c.Text)), true
	case ast.KindConstFetch:
		return c.foldConst(ast.Narrow[ast.ConstFetch](x))
	case ast.KindMagicConst:
		return unknown, !c.class.trait || ast.Narrow[ast.MagicConst](x).Token() != token.ClassConst
	case ast.KindClassConstFetch:
		return c.foldClassConst(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindUnary:
		n := ast.Narrow[ast.Unary](x)
		if value, ok := c.fold(n.Operand()); ok {
			return foldUnary(n.Op(), value)
		}
	case ast.KindCast:
		if value, ok := c.fold(ast.Narrow[ast.Cast](x).Operand()); ok {
			return castTo(ast.Narrow[ast.Cast](x).Token(), value), true
		}
	case ast.KindBinary:
		return c.foldBinary(ast.Narrow[ast.Binary](x))
	case ast.KindTernary:
		return c.foldTernary(ast.Narrow[ast.Ternary](x))
	case ast.KindArray:
		return c.foldArray(ast.Narrow[ast.Array](x))
	case ast.KindArrayDimFetch:
		n := ast.Narrow[ast.ArrayDimFetch](x)
		if n.Dim().IsNil() {
			return unknown, false
		}
		_, array := c.fold(n.Array())
		_, dim := c.fold(n.Dim())
		return unknown, array && dim
	}
	return unknown, false
}

func plain(n ast.InterpolatedString) bool {
	for _, part := range n.Parts().All() {
		if part.Kind() != ast.KindStringPart {
			return false
		}
	}
	return n.Token() != token.Backtick
}

func castTo(to token.Kind, v consteval.Value) consteval.Value {
	switch to {
	case token.BoolCast:
		if is, known := v.BoolCast(); known {
			return consteval.BoolValue(is)
		}
	case token.IntCast:
		if v.Known() {
			return consteval.IntValue(v.IntCast())
		}
	case token.StringCast:
		if text, known := v.StringCast(); known {
			return consteval.StringValue(text)
		}
	}
	return consteval.UnknownValue()
}

func foldUnary(op token.Kind, x consteval.Value) (consteval.Value, bool) {
	switch op {
	case token.Bang:
		if is, known := x.BoolCast(); known {
			return consteval.BoolValue(!is), true
		}
		return consteval.UnknownValue(), true
	case token.Minus, token.Plus:
		if !x.Known() {
			return x, true
		}
		factor := int64(1)
		if op == token.Minus {
			factor = -1
		}
		return consteval.Binary(token.Asterisk, x, consteval.IntValue(factor))
	case token.Tilde:
		return consteval.UnknownValue(), x.Kind() != consteval.Array && x.Kind() != consteval.Null && x.Kind() != consteval.Bool
	}
	return consteval.UnknownValue(), false
}

// foldBinary computes an operator, but not where PHP would report something as it runs.
func foldBinary(op token.Kind, left, right consteval.Value) (consteval.Value, bool) {
	if op == token.Dot {
		return concatenated(left, right)
	}
	value, known := consteval.Binary(op, left, right)
	if known {
		return value, true
	}
	return consteval.UnknownValue(), !left.Known() || !right.Known()
}

func concatenated(left, right consteval.Value) (consteval.Value, bool) {
	if left.Kind() == consteval.Array || right.Kind() == consteval.Array {
		return consteval.UnknownValue(), false
	}
	before, known := left.StringCast()
	after, alsoKnown := right.StringCast()
	if !known || !alsoKnown {
		return consteval.UnknownValue(), true
	}
	return consteval.StringValue(before + after), true
}

func (c *compiler) foldBinary(n ast.Binary) (consteval.Value, bool) {
	unknown := consteval.UnknownValue()
	left, ok := c.fold(n.Left())
	op := n.Op()
	kind, short := shortCircuits[op]
	switch {
	case !ok || op == token.Pipe:
		return unknown, false
	case op == token.Coalesce:
		if left.Known() && left.Kind() != consteval.Null {
			return left, true
		}
		return c.fold(n.Right())
	case short:
		or := kind == shortCircuits[token.Or] || kind == shortCircuits[token.BooleanOr]
		if is, known := left.BoolCast(); known && is == or {
			return consteval.BoolValue(is), true
		}
	}
	right, ok := c.fold(n.Right())
	if !ok {
		return unknown, false
	}
	if short {
		if is, known := right.BoolCast(); known {
			return consteval.BoolValue(is), true
		}
		return unknown, true
	}
	return foldBinary(op, left, right)
}

func (c *compiler) foldTernary(n ast.Ternary) (consteval.Value, bool) {
	if cond, ok := c.fold(n.Cond()); !ok {
		return cond, false
	}
	if chosen := c.chosen(n.Expr()); !chosen.IsNil() {
		return c.fold(chosen)
	}
	return consteval.UnknownValue(), true
}

func (c *compiler) foldArray(n ast.Array) (consteval.Value, bool) {
	unknown := consteval.UnknownValue()
	for _, item := range n.Items().All() {
		if item.IsNil() || item.ByRef() {
			return unknown, false
		}
		if key := item.Key(); !key.IsNil() {
			if _, ok := c.fold(key); !ok {
				return unknown, false
			}
		}
		if _, ok := c.fold(item.Value()); !ok {
			return unknown, false
		}
	}
	return unknown, true
}

const windowsPrefix = "PHP_WINDOWS_"

// ofPlatform gives a constant of PHP as it is on the command line of Linux and in the first release
// of the version.
// The streams of the command line are none while PHP compiles.
func (c *compiler) ofPlatform(name string) (consteval.Value, bool) {
	if value, differs := consteval.Unix.Constant(name); differs {
		return value, true
	}
	switch name {
	case codex.ConstantPHPVersionID:
		return consteval.IntValue(c.Tree.Version.ID()), true
	case codex.ConstantPHPOSFamily, codex.ConstantPHPOS:
		return consteval.StringValue(codex.OSFamilyLinux), true
	case codex.ConstantPHPSAPI:
		return consteval.StringValue(codex.SAPICLI), true
	case codex.ConstantStdin, codex.ConstantStdout, codex.ConstantStderr:
		return consteval.UnknownValue(), false
	}
	constant, known := c.known.Constant(name)
	if !known || !ofPHP(constant.File()) || strings.HasPrefix(name, windowsPrefix) {
		return consteval.UnknownValue(), false
	}
	return scalar(constant.Value()), true
}

func scalar(t types.Type) consteval.Value {
	if value, known := t.ScalarValue(); known {
		return value
	}
	return consteval.UnknownValue()
}

func (c *compiler) foldConst(n ast.ConstFetch) (consteval.Value, bool) {
	name := n.Name().Span().Text(c.Text)
	if token.IsSpecialConstant(name) || name[0] == token.CharBackslash && token.IsSpecialConstant(name[1:]) {
		return c.evaluator.Eval(n.Expr()), true
	}
	of, found := c.Names.Lookup(n.Name().ID())
	if !found || of.Fallback {
		return consteval.UnknownValue(), false
	}
	return c.ofPlatform(of.Name)
}

// foldClassConst computes a constant of the class that the code is in, declared before the code,
// and X::class.
func (c *compiler) foldClassConst(n ast.ClassConstFetch) (consteval.Value, bool) {
	unknown := consteval.UnknownValue()
	if !c.isNamed(n.Class()) || n.Name().Kind() != ast.KindIdentifierExpr {
		return unknown, false
	}
	class, name := n.Class().Span().Text(c.Text), n.Name().Span().Text(c.Text)
	if token.EqualFoldASCII(name, token.TextClass) {
		switch {
		case token.EqualFoldASCII(class, token.TextStatic), token.EqualFoldASCII(class, token.TextParent):
			return unknown, false
		case token.EqualFoldASCII(class, token.TextSelf):
			return consteval.StringValue(c.class.name), c.scopeKnown()
		}
		return consteval.StringValue(c.className(n.Class())), true
	}
	if token.EqualFoldASCII(class, token.TextSelf) {
		if !c.scopeKnown() {
			return unknown, false
		}
		return c.constantOf(c.class.node, name, c.class.at)
	}
	if token.IsReservedClassName(class, c.Tree.Version) {
		return unknown, false
	}
	named := c.className(n.Class())
	if !c.class.node.IsNil() && token.EqualFoldASCII(named, c.class.name) {
		return c.constantOf(c.class.node, name, c.class.at)
	}
	if node, ok := c.classes[token.ToLowerASCII(named)]; ok {
		return c.constantOf(node, name, node.Span().End)
	}
	if k, ok := c.builtinClass(named); ok {
		if found, has := k.Constant(name); has {
			return scalar(found.ValueType(types.NewArena())), true
		}
	}
	return unknown, false
}

// scopeKnown tells whether self is the class that is written around the code.
func (c *compiler) scopeKnown() bool {
	return !c.class.node.IsNil() && !c.class.trait && !c.inClosure()
}

func (c *compiler) className(x ast.Expr) string {
	return c.Names.Class(x.Span().Text(c.Text), x.Span().Start)
}

func (c *compiler) builtinClass(name string) (codex.Class, bool) {
	k, ok := c.known.Class(name)
	return k, ok && ofPHP(k.Decl().File())
}

// longestArray is how many items a constant array has at most when PHP puts it in its place.
const longestArray = 50

func movable(x ast.Expr) bool {
	n, is := ast.As[ast.Array](x)
	if !is {
		return true
	}
	for _, item := range n.Items().All() {
		if !item.IsNil() && item.Value().Kind() == ast.KindArray {
			return false
		}
	}
	return n.Items().Len() <= longestArray
}

// constantOf gives a constant that a class declares before a place.
func (c *compiler) constantOf(class ast.Node, name string, before uint32) (consteval.Value, bool) {
	if _, indexed := c.constants[classConstant{class: class.ID()}]; !indexed {
		c.indexConstants(class)
	}
	declared := c.constants[classConstant{class.ID(), name}]
	if declared.IsNil() || declared.Span().Start >= before || !movable(declared) {
		return consteval.UnknownValue(), false
	}
	return c.fold(declared)
}

// classConstant names a constant of a class of the file, and by no name the class.
type classConstant struct {
	class ast.NodeID
	name  string
}

func (c *compiler) indexConstants(class ast.Node) {
	if c.constants == nil {
		c.constants = make(map[classConstant]ast.Expr)
	}
	c.constants[classConstant{class: class.ID()}] = ast.Expr{}
	ast.Children(class, func(n ast.Node) {
		if declared, ok := ast.As[ast.ClassConst](n); ok {
			for _, item := range declared.Items().All() {
				c.constants[classConstant{class.ID(), item.Name().Span().Text(c.Text)}] = item.Value()
			}
		}
	})
}
