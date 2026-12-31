package syntax

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/plugins/naming"
	"github.com/stubbedev/phpkit/token"
)

const (
	wordNot       = "not"
	wordIs        = "is"
	wordIn        = "in"
	testSame      = "same as"
	testDivisible = "divisible by"
	testDefined   = "defined"
)

// shape tells what may follow an operand in PHP without parentheses around it.
type shape uint8

const (
	// shapeNone is of an operand that is missing.
	shapeNone shape = iota
	// shapePlace has members, as a variable and a call do.
	shapePlace
	shapeName
	shapeLiteral
	shapeOperation
)

type operand struct {
	// at is the index of its first token.
	at    int
	shape shape
	// chain is the operator of an operation that may go on without parentheses.
	chain token.Kind
}

// wrap puts parentheses around an operand, of which nothing follows yet.
func (r *reader) wrap(o operand) {
	r.insert(o.at, token.LeftParen)
	r.imply(token.RightParen)
}

// insert adds tokens without text before one.
func (r *reader) insert(at int, kinds ...token.Kind) {
	var buf [2]lexer.Token
	added := buf[:0]
	begin := r.tokens[at].Start
	for _, kind := range kinds {
		added = append(added, lexer.Token{Kind: kind, Start: begin, End: begin})
	}
	r.tokens = slices.Insert(r.tokens, at, added...)
}

func (r *reader) expression(binds int) operand {
	o := r.prefix()
	for o.shape != shapeNone {
		next, more := r.infix(o, binds)
		if !more {
			break
		}
		o = next
	}
	return o
}

// operand reads an expression that an operator of PHP is before.
func (r *reader) operand(binds int) {
	if o := r.expression(binds); o.shape == shapeOperation {
		r.wrap(o)
	}
}

func (r *reader) prefix() operand {
	l := r.peek()
	o := operand{at: len(r.tokens)}
	switch l.form {
	case formName:
		return r.named(l, o)
	case formInteger, formFloat, formString:
		r.take(l)
		o.shape = shapeLiteral
	case formTemplate:
		r.template(l)
		o.shape = shapeLiteral
	case formMinus, formPlus:
		r.take(l)
		r.operand(bindsSign)
		o.shape = shapeOperation
	case formLeftParen:
		return r.group(l, o)
	case formLeftBracket:
		r.sequence(l)
		o.shape = shapeLiteral
	case formLeftBrace:
		r.mapping(l)
		o.shape = shapeLiteral
	default:
		r.missing = true
	}
	return o
}

func (r *reader) named(l lexeme, o operand) operand {
	switch r.textOf(l) {
	case wordNot:
		r.takeAs(token.Bang, l)
		r.operand(bindsNot)
		o.shape = shapeOperation
		return o
	case token.TextTrue, token.TextFalse, token.TextNull, upperTrue, upperFalse, upperNull:
		r.take(l)
		o.shape = shapeLiteral
		return o
	case WordNone, upperNone:
		r.use(token.TemplateFunction, l)
		o.shape = shapePlace
		return o
	}
	next := r.behind(l)
	one, macro := r.importedAs(r.textOf(l), true)
	if next.form == formLeftParen {
		o.shape = shapePlace
		if macro {
			r.importedMacro(l, one)
			return o
		}
		r.use(token.TemplateFunction, l)
		r.arguments()
		if r.own.givesBlock(r.textOf(l)) {
			r.usesBlock(r.tokens[o.at:])
		}
		return o
	}
	if macro && next.form == formName && r.textOf(next) == wordIs {
		r.called(naming.Macro, one.macro, l.span(), one.from, uint32(l.from))
	}
	r.takeAs(token.Variable, l)
	o.shape = shapeName
	return o
}

// group reads what is in parentheses, which are the parameters of an arrow function if one follows.
func (r *reader) group(l lexeme, o operand) operand {
	r.take(l)
	o.shape = shapePlace
	r.expression(bindsLowest)
	for r.accept(formComma) {
		r.expression(bindsLowest)
	}
	r.accept(formRightParen)
	if arrow := r.peek(); arrow.form == formArrow {
		r.insert(o.at, token.Fn)
		return r.arrow(arrow, o)
	}
	return o
}

func (r *reader) arrow(l lexeme, o operand) operand {
	r.take(l)
	r.expression(bindsLowest)
	return operand{at: o.at, shape: shapeOperation}
}

// template reads a string with expressions in it.
func (r *reader) template(l lexeme) {
	r.take(l)
	for {
		part := partLength(r.src[r.pos:])
		if part > 0 {
			r.word(token.EncapsedAndWhitespace, r.pos, r.pos+part)
			r.pos += part
		}
		rest := r.src[r.pos:]
		switch {
		case strings.HasPrefix(rest, interpolationOpen):
			r.takeAs(token.CurlyOpen, lexeme{from: r.pos, to: r.pos + len(interpolationOpen)})
			r.braces++
			r.expression(bindsLowest)
			r.braces--
			closing := r.peekWithin()
			if closing.form != formRightBrace {
				return
			}
			r.takeAs(token.RightBrace, closing)
		case rest != token.TextNone:
			r.takeAs(token.DoubleQuote, lexeme{from: r.pos, to: r.pos + 1})
			return
		default:
			return
		}
	}
}

// peekWithin is peek where a brace closes one and no echo.
func (r *reader) peekWithin() lexeme {
	r.braces++
	l := r.peek()
	r.braces--
	return l
}

// partLength measures the text of a string up to an expression or the end.
func partLength(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case token.CharBackslash:
			i++
		case token.CharDoubleQuote:
			return i
		case token.CharHash:
			if strings.HasPrefix(s[i:], interpolationOpen) {
				return i
			}
		}
	}
	return len(s)
}

func (r *reader) sequence(l lexeme) {
	r.take(l)
	for {
		if !r.accept(formSpread) || r.peek().form != formComma {
			r.expression(bindsLowest)
		}
		if !r.accept(formComma) {
			break
		}
	}
	r.accept(formRightBracket)
}

func (r *reader) mapping(l lexeme) {
	r.take(l)
	r.braces++
	r.pairs(formRightBrace)
	closing := r.peek()
	r.braces--
	if closing.form == formRightBrace {
		r.take(closing)
	}
}

// pairs reads the keys and values of a mapping up to what ends it.
func (r *reader) pairs(end form) {
	for {
		key := r.peek()
		switch key.form {
		case end, formEnd:
			return
		case formSpread:
			r.take(key)
			r.expression(bindsLowest)
		case formName:
			r.takeText(key)
			if next := r.peek().form; next == formComma || next == end {
				r.imply(token.DoubleArrow)
				r.takeAs(token.Variable, key)
			} else {
				r.value()
			}
		default:
			r.prefix()
			r.value()
		}
		if !r.accept(formComma) {
			return
		}
	}
}

// value reads what a key has. The mark of an optional one is of the tag types.
func (r *reader) value() {
	if l := r.peek(); l.form == formColon || l.form == formElvis {
		r.takeAs(token.DoubleArrow, l)
		r.expression(bindsLowest)
	}
}

// arguments reads those of a call, and implies that there are none if they are not written.
func (r *reader) arguments() {
	if !r.accept(formLeftParen) {
		r.imply(token.LeftParen, token.RightParen)
		return
	}
	for r.peek().form != formRightParen {
		if l := r.peek(); l.form == formName {
			if assign := r.behind(l); assign.form == formAssign || assign.form == formColon {
				r.take(l)
				r.peek()
				r.takeAs(token.Colon, assign)
			}
		} else if l.form == formSpread {
			r.take(l)
		}
		r.expression(bindsLowest)
		if !r.accept(formComma) {
			break
		}
	}
	r.accept(formRightParen)
}

// infix reads what follows an operand, if it binds as strongly as that.
func (r *reader) infix(o operand, binds int) (operand, bool) {
	l := r.peek()
	if l.form == formEnd {
		return o, false
	}
	if op, length := r.own.Operators.at(r.src[l.from:]); length > 0 {
		if op.binds < binds {
			return o, false
		}
		l.to = l.from + length
		return r.binary(l, op, o), true
	}
	switch l.form {
	case formDot, formSafeDot:
		return r.member(l, o), true
	case formLeftBracket:
		return r.item(l, o), true
	case formFilter:
		r.place(o)
		r.take(l)
		return r.filter(o), true
	case formName:
		return r.infixWord(l, o, binds)
	case formArrow:
		if o.shape != shapeName {
			return o, false
		}
		r.insert(o.at, token.Fn, token.LeftParen)
		r.imply(token.RightParen)
		return r.arrow(l, o), true
	case formAssign:
		if binds > bindsLowest {
			return o, false
		}
		r.take(l)
		r.expression(bindsLowest)
		return operand{at: o.at, shape: shapeOperation}, true
	case formQuestion:
		if binds > bindsLowest {
			return o, false
		}
		r.ternary(l, o)
		return operand{at: o.at, shape: shapeOperation}, true
	case formElvis:
		if binds > bindsElvis {
			return o, false
		}
		r.close(o)
		r.take(l)
		r.imply(token.Colon)
		r.operand(bindsElvis)
		return operand{at: o.at, shape: shapeOperation}, true
	}
	if op := specs[l.form].operator; op.binds > 0 && op.binds >= binds {
		return r.binary(l, op, o), true
	}
	return o, false
}

// close puts parentheses around the left side of an operator if it has one of its own.
func (r *reader) close(o operand) {
	if o.shape == shapeOperation {
		r.wrap(o)
	}
}

// place does so for one that a member follows.
func (r *reader) place(o operand) {
	if o.shape == shapeOperation || o.shape == shapeLiteral {
		r.wrap(o)
	}
}

func (r *reader) ternary(l lexeme, o operand) {
	r.close(o)
	r.take(l)
	r.expression(bindsLowest)
	if r.accept(formColon) {
		r.operand(bindsLowest)
		return
	}
	r.imply(token.Colon, token.DoubleQuote, token.DoubleQuote)
}

func (r *reader) binary(l lexeme, op operator, o operand) operand {
	if op.kind == token.Identifier {
		r.place(o)
		r.imply(token.TemplateOperator)
		r.takeAs(op.kind, l)
		r.imply(token.LeftParen)
		r.expression(op.binds + 1)
		r.imply(token.RightParen)
		return operand{at: o.at, shape: shapePlace}
	}
	if op.kind == token.Coalesce {
		r.tests(o)
	}
	if !op.chains || o.chain != op.kind {
		r.close(o)
	}
	r.takeAs(op.kind, l)
	next := op.binds + 1
	if op.right {
		next = op.binds
	}
	r.operand(next)
	whole := operand{at: o.at, shape: shapeOperation}
	if op.chains {
		whole.chain = op.kind
	}
	return whole
}

func (r *reader) infixWord(l lexeme, o operand, binds int) (operand, bool) {
	rest := r.src[l.from:]
	if r.textOf(l) == wordIs {
		if binds > bindsTest {
			return o, false
		}
		return r.test(l, o), true
	}
	for _, op := range worded {
		if length := phrase(rest, op.text); length > 0 {
			if op.binds < binds {
				return o, false
			}
			return r.binary(lexeme{form: formName, from: l.from, to: l.from + length}, op.operator, o), true
		}
	}
	return o, false
}

// test reads a test: an operator of PHP if that has it, and one by its name otherwise.
func (r *reader) test(is lexeme, o operand) operand {
	at, not := is.to, phrase(r.src[is.from:], wordIs+blank+wordNot)
	if not > 0 {
		at = is.from + not
	}
	begin := at + len(r.src[at:]) - len(strings.TrimLeft(r.src[at:], spaces))
	name := r.src[begin:]
	if phrase(name, testDefined) > 0 {
		r.tests(o)
	}
	whole := operand{at: o.at, shape: shapeOperation}
	identical := token.IsIdentical
	if not > 0 {
		identical = token.IsNotIdentical
	}
	if phrase(name, token.TextNull) > 0 || phrase(name, WordNone) > 0 {
		r.close(o)
		r.takeAs(identical, lexeme{from: is.from, to: at})
		r.take(r.peek())
		return whole
	}
	if length := phrase(name, testSame); length > 0 {
		r.close(o)
		r.takeAs(identical, lexeme{from: is.from, to: begin + length})
		if l := r.peek(); l.form == formLeftParen {
			r.group(l, operand{at: len(r.tokens)})
		} else {
			r.operand(bindsTest)
		}
		return whole
	}
	if not > 0 {
		r.insert(o.at, token.Bang)
		o.at++
	}
	r.place(o)
	r.takeAs(token.TemplateTest, lexeme{from: is.from, to: at})
	length := phrase(name, testDivisible)
	divisible := length > 0
	if !divisible {
		if length = labelLength(name); length == 0 {
			return whole
		}
	}
	r.takeAs(token.Identifier, lexeme{from: begin, to: begin + length})
	if divisible && r.peek().form != formLeftParen {
		r.imply(token.LeftParen)
		r.expression(bindsTest)
		r.imply(token.RightParen)
	} else {
		r.arguments()
	}
	return whole
}

// member reads what follows a dot: a name, a number or an expression in parentheses.
func (r *reader) member(l lexeme, o operand) operand {
	if from, ok := r.ofMacros(o); ok && l.form == formDot {
		if next := r.behind(l).form; next == formName || next == formEnd {
			return r.macroOf(l, o, from)
		}
	}
	r.place(o)
	whole := operand{at: o.at, shape: shapePlace}
	name := r.behind(l)
	switch name.form {
	case formInteger, formFloat:
		r.takeAs(token.LeftBracket, l)
		r.blanks()
		r.takeAs(token.IntegerLiteral, lexeme{from: name.from, to: name.from + digits(r.src[name.from:])})
		r.imply(token.RightBracket)
		return whole
	case formLeftParen:
		r.take(l)
		r.blanks()
		r.takeAs(token.LeftBrace, name)
		r.expression(bindsLowest)
		if closing := r.peek(); closing.form == formRightParen {
			r.takeAs(token.RightBrace, closing)
		}
	case formName:
		r.take(l)
		r.blanks()
		r.take(name)
	default:
		r.take(l)
		r.missing = true
		return whole
	}
	if r.peek().form == formLeftParen {
		r.arguments()
	}
	return whole
}

// filter reads the name and the arguments of one.
func (r *reader) filter(o operand) operand {
	whole := operand{at: o.at, shape: shapePlace}
	if r.accept(formName) {
		r.arguments()
	}
	return whole
}

// item reads an item, or a part as a[1:2], which is a filter of the name Slice, or SliceStart without a start.
func (r *reader) item(l lexeme, o operand) operand {
	r.place(o)
	whole := operand{at: o.at, shape: shapePlace}
	open := len(r.tokens)
	if colon := r.behind(l); colon.form == formColon {
		r.imply(token.TemplateFilter)
		r.takeAs(token.Identifier, lexeme{from: l.from, to: colon.to})
		r.imply(token.LeftParen)
		r.expression(bindsLowest)
		r.closeSlice()
		return whole
	}
	r.take(l)
	r.expression(bindsLowest)
	if !r.accept(formColon) {
		r.accept(formRightBracket)
		return whole
	}
	r.tokens[len(r.tokens)-1].Kind = token.Comma
	r.tokens[open].Kind = token.Identifier
	r.insert(open, token.TemplateFilter)
	r.insert(open+2, token.LeftParen)
	r.expression(bindsLowest)
	r.closeSlice()
	return whole
}

func (r *reader) closeSlice() {
	if closing := r.peek(); closing.form == formRightBracket {
		r.takeAs(token.RightParen, closing)
	}
}
