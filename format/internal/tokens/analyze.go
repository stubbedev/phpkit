package tokens

import (
	"github.com/stubbedev/phpkit/token"
)

// IsLambda tells whether the function or fn at a place has no name.
func (l *List) IsLambda(i int) bool {
	next := l.Next(i)
	if l.At(next).Is(ReturnRef) {
		next = l.Next(next)
	}
	return l.At(next).Is(token.LeftParen)
}

var arrowEnds = SetOf(token.RightParen, token.RightBracket, token.Comma, token.Semicolon, token.CloseTag).Or(BlockEnds)

// ArrowFunctionEnd gives the place of the last token of the arrow function that starts with the fn at
// a place.
func (l *List) ArrowFunctionEnd(i int) int {
	i = l.NextOf(i, SetOf(token.DoubleArrow))
	for {
		i = l.Next(i)
		if i == None {
			return l.Prev(len(l.tokens))
		}
		if l.tokens[i].In(arrowEnds) {
			return l.Prev(i)
		}
		if l.tokens[i].OpensBlock() {
			i = l.BlockEnd(i)
		}
	}
}

// IsAnonymousClass tells whether the class at a place follows a new.
func (l *List) IsAnonymousClass(i int) bool {
	if !l.At(i).Is(token.Class) {
		return false
	}
	i = l.Prev(i)
	if l.At(i).Is(token.Readonly) {
		i = l.Prev(i)
	}
	for l.At(i).Is(AttributeClose) {
		i = l.Prev(l.BlockStart(i))
	}
	return l.At(i).Is(token.New)
}

// Modifiers are those before a class or a method, with the place of each, or None.
type Modifiers struct {
	Final, Abstract, Readonly, Static int
	// Visibility is the place of public, protected or private.
	Visibility int
}

func noModifiers() Modifiers {
	return Modifiers{Final: None, Abstract: None, Readonly: None, Static: None, Visibility: None}
}

func (l *List) ClassModifiers(i int) Modifiers {
	m := noModifiers()
	for i = l.Prev(i); ; i = l.Prev(i) {
		switch l.At(i).Kind {
		case token.Final:
			m.Final = i
		case token.Abstract:
			m.Abstract = i
		case token.Readonly:
			m.Readonly = i
		default:
			return m
		}
	}
}

func (l *List) MethodModifiers(i int) Modifiers {
	m := noModifiers()
	for i = l.Prev(i); ; i = l.Prev(i) {
		switch l.At(i).Kind {
		case token.Static:
			m.Static = i
		case token.Final:
			m.Final = i
		case token.Abstract:
			m.Abstract = i
		case token.Private, token.Protected, token.Public:
			m.Visibility = i
		default:
			return m
		}
	}
}

var arrayStarts = SetOf(token.Array, ArrayBracketOpen)

// IsArray tells whether an array starts at a place.
func (l *List) IsArray(i int) bool {
	return l.At(i).In(arrayStarts)
}

// IsArrayMultiLine tells whether the array at a place has a line break of its own, not one within an
// item.
func (l *List) IsArrayMultiLine(i int) bool {
	if l.tokens[i].Is(token.Array) {
		i = l.Next(i)
	}
	return l.IsBlockMultiLine(i)
}

func (l *List) IsBlockMultiLine(i int) bool {
	for end := l.BlockEnd(i); ; {
		i++
		if i >= end {
			return false
		}
		t := l.tokens[i]
		if t.OpensBlock() {
			i = l.BlockEnd(i)
			continue
		}
		if t.IsWhitespace() && !l.tokens[i-1].Is(token.EndHeredoc) && t.HasNewline() {
			return true
		}
	}
}

// IsBlock tells whether what starts at one place ends at the other.
func (l *List) IsBlock(open, end int) bool {
	return l.At(open).OpensBlock() && l.BlockEnd(open) == end
}

var (
	notConstantAfter = SetOf(token.LeftParen, token.LeftBrace, token.DoubleColon, token.Ellipsis,
		token.NamespaceSeparator, ReturnRef, TypeAlternation, TypeIntersection, token.Variable)
	notConstantBefore = Classy.Or(ObjectOperators).With(token.As, token.Const, token.DoubleColon, token.Function,
		token.Goto, GroupImportOpen, TypeColon, TypeAlternation, TypeIntersection)
	nameParts          = SetOf(NamespaceOperator, token.NamespaceSeparator, token.Identifier)
	notConstantOfNames = SetOf(ConstImport, token.Extends, FunctionImport, token.Implements, token.InstanceOf,
		token.InsteadOf, token.Namespace, token.New, NullableType, TypeColon, token.Use, UseTrait, TypeIntersection,
		TypeAlternation, token.Const, TypeParenClose)
	statementOrFunction = SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.Function, token.OpenTag, token.OpenTagWithEcho)
	nameLists           = nameParts.With(token.Comma, token.As)
	nameListStarts      = SetOf(token.Extends, GroupImportOpen, token.Implements, token.Use, UseTrait)
	interpolationAfter  = SetOf(token.DoubleQuote, token.CurlyOpen, token.DollarOpenCurlyBraces, token.EncapsedAndWhitespace, token.Variable)
	enumOrSwitch        = SetOf(token.Switch, token.Enum)
)

// IsConstant tells whether the name at a place is that of a constant that is used.
func (l *List) IsConstant(i int) bool {
	next, prev := l.Next(i), l.Prev(i)
	after, before := l.At(next), l.At(prev)
	switch {
	case after.In(notConstantAfter),
		after.Is(token.As) && !before.Is(token.LeftParen),
		before.In(notConstantBefore),
		before.Is(token.Case) && l.Found(token.Enum) && !l.At(l.PrevOf(i, enumOrSwitch)).Is(token.Switch):
		return false
	}
	names := nameParts.With(ArrayTypeHint)
	for l.At(prev).In(names) {
		prev = l.Prev(prev)
	}
	before = l.At(prev)
	switch {
	case before.In(notConstantOfNames),
		after.IsAmpersand() && l.At(l.Next(next)).Is(token.Variable) && l.At(l.PrevOf(prev, statementOrFunction)).Is(token.Function),
		before.Is(token.Comma) && l.At(l.PrevNotOf(prev, nameLists.Or(trivia))).In(nameListStarts),
		before.Is(token.LeftBracket) && after.Is(token.RightBracket) && l.At(l.Next(next)).In(interpolationAfter),
		l.InAttribute(i),
		after.Is(token.Colon) && l.IsLabelColon(next):
		return false
	}
	names = nameParts.With(TypeAlternation)
	for l.At(prev).In(names) {
		prev = l.Prev(prev)
	}
	return !l.At(prev).Is(token.LeftParen) || !l.At(l.Prev(prev)).Is(token.Catch)
}

var labelBefore = SetOf(token.Colon, token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag)

// IsLabelColon tells whether the colon at a place is that of a label for goto.
func (l *List) IsLabelColon(i int) bool {
	name := l.Prev(i)
	return l.At(i).Is(token.Colon) && l.At(name).Is(token.Identifier) && l.At(l.Prev(name)).In(labelBefore)
}

var notInAttribute = SetOf(token.Semicolon, token.LeftBrace, token.Attribute, token.Function, token.OpenTag,
	token.OpenTagWithEcho, token.Private, token.Protected, token.Public, token.Return, token.Variable, AttributeClose)

// InAttribute tells whether the name at a place is that of an attribute.
func (l *List) InAttribute(i int) bool {
	if !l.At(i).Is(token.Identifier) || !l.Found(token.Attribute) {
		return false
	}
	start := l.PrevOf(i, notInAttribute)
	if !l.At(start).Is(token.Attribute) {
		return false
	}
	level := 0
	for _, t := range l.tokens[start+1 : i] {
		switch t.Kind {
		case token.LeftParen:
			level++
		case token.RightParen:
			level--
		}
	}
	return level == 0
}

var (
	steps         = SetOf(token.Increment, token.Decrement)
	steppedBefore = SetOf(token.RightBracket, token.Identifier, token.Variable, DynamicPropClose, DynamicVarClose)
	alwaysUnary   = SetOf(token.Bang, token.Tilde, token.At, token.Ellipsis)
	maybeUnary    = Ampersands.With(token.Plus, token.Minus)
	operandEnds   = SetOf(token.RightBracket, token.RightBrace, token.RightParen, token.DoubleQuote, token.Backtick,
		ArrayBracketClose, DynamicPropClose, DynamicVarClose, token.ClassConst, token.ConstantString,
		token.Decrement, token.DirConst, token.FloatLiteral, token.FileConst, token.FunctionConst, token.Increment,
		token.LineConst, token.IntegerLiteral, token.MethodConst, token.NamespaceConst, token.Identifier,
		token.TraitConst, token.Variable)
	referenceBefore = SetOf(token.Semicolon, token.LeftBrace, token.RightBrace, token.DoubleArrow, token.Fn,
		token.Function, token.OpenTag, token.OpenTagWithEcho)
	// Assignments are the operators that give a variable a value.
	Assignments = SetOf(token.Equals, token.PlusEqual, token.MinusEqual, token.MulEqual, token.DivEqual, token.ModEqual,
		token.PowEqual, token.AndEqual, token.OrEqual, token.XorEqual, token.ShiftLeftEqual, token.ShiftRightEqual,
		token.CoalesceEqual, token.ConcatEqual)
	alwaysBinary = Assignments.With(token.BooleanAnd, token.BooleanOr, token.DoubleArrow, token.IsEqual,
		token.IsGreaterOrEqual, token.IsIdentical, token.IsNotEqual, token.IsNotIdentical, token.IsSmallerOrEqual,
		token.And, token.Or, token.Xor, token.Pow, token.ShiftLeft, token.ShiftRight, token.Spaceship,
		token.Coalesce, token.Asterisk, token.Slash, token.Percent, token.LessThan, token.GreaterThan,
		token.BitwiseOr, token.BitwiseXor, token.Dot)
)

// IsUnaryAfter tells whether the token at a place is a ++ or -- after what it changes.
func (l *List) IsUnaryAfter(i int) bool {
	return l.At(i).In(steps) && l.At(l.Prev(i)).In(steppedBefore)
}

// IsUnaryBefore tells whether the token at a place is an operator with one operand, which follows it.
func (l *List) IsUnaryBefore(i int) bool {
	t := l.At(i)
	switch {
	case t.In(steps):
		return !l.IsUnaryAfter(i)
	case t.In(alwaysUnary):
		return true
	case !t.In(maybeUnary) && !t.Is(ReturnRef):
		return false
	}
	before := l.At(l.Prev(i))
	if !before.In(operandEnds) {
		return true
	}
	return t.IsAmpersand() && before.Is(token.Identifier) && l.At(l.PrevOf(i, referenceBefore)).In(Functions)
}

// IsBinary tells whether the token at a place is an operator with two operands.
func (l *List) IsBinary(i int) bool {
	t := l.At(i)
	if t.In(maybeUnary) || t.Is(ReturnRef) {
		return !l.IsUnaryBefore(i)
	}
	return t.In(alwaysBinary)
}

// IsWhileOfDo tells whether the while at a place ends a do.
func (l *List) IsWhileOfDo(i int) bool {
	end := l.Prev(i)
	return l.At(end).Is(token.RightBrace) && l.At(l.Prev(l.BlockStart(end))).Is(token.Do)
}

// IsEnumCase tells whether the case at a place is that of an enum and not of a switch.
func (l *List) IsEnumCase(i int) bool {
	if !l.Found(token.Enum) {
		return false
	}
	for {
		i = l.PrevOf(i, enumOrSwitch.With(token.RightBrace))
		if !l.At(i).Is(token.RightBrace) {
			return l.At(i).Is(token.Enum)
		}
		i = l.BlockStart(i)
	}
}

const (
	superCookie  = "$_COOKIE"
	superEnv     = "$_ENV"
	superFiles   = "$_FILES"
	superGet     = "$_GET"
	superPost    = "$_POST"
	superRequest = "$_REQUEST"
	superServer  = "$_SERVER"
	superSession = "$_SESSION"
	superGlobals = "$GLOBALS"
)

func (l *List) IsSuperGlobal(i int) bool {
	if !l.At(i).Is(token.Variable) {
		return false
	}
	switch token.ToUpperASCII(l.At(i).Text) {
	case superCookie, superEnv, superFiles, superGet, superPost, superRequest, superServer, superSession, superGlobals:
		return true
	default:
		return false
	}
}

var reservedTypes = map[string]bool{
	token.TextArray: true, token.TextBool: true, token.TextCallable: true, token.TextFalse: true,
	token.TextFloat: true, token.TextInt: true, token.TextIterable: true, token.TextList: true,
	token.TextMixed: true, token.TextNever: true, token.TextNull: true, token.TextObject: true,
	token.TextParent: true, textResource: true, token.TextSelf: true, token.TextStatic: true,
	token.TextString: true, token.TextTrue: true, token.TextVoid: true,
}

const textResource = "resource"

// IsReservedType tells whether a type is one that PHP CS Fixer knows by its name.
func IsReservedType(name string) bool {
	return reservedTypes[token.ToLowerASCII(name)]
}

var (
	classAfter  = SetOf(token.DoubleColon, token.Ellipsis, TypeAlternation, TypeIntersection, token.Variable)
	classBefore = SetOf(token.Extends, token.InstanceOf, token.InsteadOf, token.Implements, token.New, NullableType,
		TypeAlternation, TypeIntersection, TypeColon, UseTrait)
	classLists = SetOf(token.Implements, UseTrait)
)

// IsClassUse tells whether the name at a place is that of a class that is used.
func (l *List) IsClassUse(i int) bool {
	if IsReservedType(l.At(i).Text) {
		return false
	}
	next := l.Next(i)
	after := l.At(next)
	switch {
	case after.Is(token.NamespaceSeparator):
		return false
	case after.In(classAfter):
		return true
	}
	prev := l.PrevNotOf(i, nameParts.Or(trivia))
	before := l.At(prev)
	switch {
	case before.In(classBefore),
		after.Is(token.RightParen) && before.Is(token.LeftParen) && l.At(l.Prev(prev)).Is(token.Catch),
		l.InAttribute(i):
		return true
	case after.IsAmpersand() && l.At(l.Next(next)).Is(token.Variable):
		return l.At(l.PrevOf(prev+1, statementOrFunction)).Is(token.Function)
	}
	return before.Is(token.Comma) && l.At(l.PrevNotOf(prev, nameParts.Or(trivia).With(token.Comma))).In(classLists)
}

// Element is something that a class declares: its place, that of its class and what it is.
type Element struct {
	Index int
	Class int
	Kind  ElementKind
}

type ElementKind uint8

const (
	ElementProperty ElementKind = iota
	ElementPromoted
	ElementMethod
	ElementConst
	ElementTrait
	ElementCase
)

// Elements gives what all classes declare, in the order of the file. The place of a property is that
// of its variable, and of the others that of the keyword.
func (l *List) Elements() []Element {
	e := elements{l: l}
	for i := 1; i < len(l.tokens)-2; i++ {
		if l.tokens[i].IsClassy() {
			i = e.read(i, i)
		}
	}
	return e.sorted()
}
