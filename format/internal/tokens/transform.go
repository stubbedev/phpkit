package tokens

import (
	"github.com/stubbedev/phpkit/token"
)

// transform gives tokens the kinds that PHP has none for. The order of the steps is that of the
// Transformers of PHP CS Fixer.
func (l *List) transform() {
	if l.Found(token.Attribute) {
		l.closeAttributes()
	}
	l.simpleKinds()
	if l.Found(token.Function) {
		l.promotions()
	}
	l.imports()
	if l.Found(token.LeftBracket) {
		l.brackets()
	}
	if l.Found(token.New) {
		l.instantiations()
	}
	if l.Found(token.Use) {
		l.uses()
	}
	if l.Found(token.Colon) {
		l.typeColons()
		l.namedArguments()
	}
	if l.Found(token.BitwiseOr) {
		l.typeOperators(token.BitwiseOr, TypeAlternation)
	}
	if l.Found(token.AmpersandNotFollowedByVarOrVararg) {
		l.typeOperators(token.AmpersandNotFollowedByVarOrVararg, TypeIntersection)
	}
	if l.Found(TypeAlternation) {
		l.typeParens()
	}
	if l.Found(token.Question) {
		l.nullableTypes()
	}
}

func (l *List) closeAttributes() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Attribute) {
			continue
		}
		at := i
		for {
			at++
			if l.At(at).Is(token.LeftParen) {
				at = l.BlockEnd(at) + 1
			}
			if at >= len(l.tokens) || l.tokens[at].Is(token.RightBracket) {
				break
			}
		}
		if at < len(l.tokens) {
			l.rename(at, AttributeClose)
		}
	}
}

func (l *List) simpleKinds() {
	for i := range l.tokens {
		switch t := l.tokens[i]; t.Kind {
		case token.Array:
			if !l.At(l.Next(i)).Is(token.LeftParen) {
				l.rename(i, ArrayTypeHint)
			}
		case token.CurlyOpen:
			l.closeCurly(i)
		case token.DollarOpenCurlyBraces:
			if end := l.NextOf(i, SetOf(token.RightBrace)); end != None {
				l.rename(end, DollarCurlyClose)
			}
		case token.ObjectOperator, token.NullsafeObjectOperator:
			if l.At(i + 1).Is(token.LeftBrace) {
				l.braces(i+1, DynamicPropOpen, DynamicPropClose)
			}
		case token.Dollar:
			if open := l.Next(i); l.At(open).Is(token.LeftBrace) {
				l.braces(open, DynamicVarOpen, DynamicVarClose)
			}
		case token.LeftBrace:
			l.leftBrace(i)
		case token.Class:
			if l.At(l.Prev(i)).Is(token.DoubleColon) {
				l.rename(i, ClassConstant)
			}
		case token.Identifier:
			if t.IsWord(token.Identifier, token.TextClass) && l.At(l.Prev(i)).Is(token.DoubleColon) {
				l.rename(i, ClassConstant)
			}
		case token.Ellipsis:
			if l.At(l.Prev(i)).Is(token.LeftParen) && l.At(l.Next(i)).Is(token.RightParen) {
				l.rename(i, FirstClassCallable)
			}
		case token.Namespace:
			if l.At(l.Next(i)).Is(token.NamespaceSeparator) {
				l.rename(i, NamespaceOperator)
			}
		case token.Ampersand, token.AmpersandFollowedByVarOrVararg, token.AmpersandNotFollowedByVarOrVararg:
			if l.At(l.Prev(i)).In(Functions) {
				l.rename(i, ReturnRef)
			}
		}
	}
}

// Functions are the kinds that start a function.
var Functions = SetOf(token.Function, token.Fn)

func (l *List) closeCurly(i int) {
	level := 1
	for i++; i < len(l.tokens); i++ {
		switch l.tokens[i].Kind {
		case token.LeftBrace, token.CurlyOpen:
			level++
		case token.RightBrace:
			level--
			if level == 0 {
				l.rename(i, CurlyClose)
				return
			}
		}
	}
}

// braces gives a { and its } kinds of their own. Every { and } counts, whatever its kind.
func (l *List) braces(open int, opening, closing token.Kind) {
	if end := l.braceEnd(open); end != None {
		l.rename(open, opening)
		l.rename(end, closing)
	}
}

func (l *List) braceEnd(open int) int {
	level := 0
	for i := open; i < len(l.tokens); i++ {
		text := l.tokens[i].Text
		if len(text) != 1 {
			continue
		}
		switch text[0] {
		case token.CharLeftBrace:
			level++
		case token.CharRightBrace:
			level--
			if level == 0 {
				return i
			}
		}
	}
	return None
}

var (
	hookNameEnds  = SetOf(token.LeftParen, token.LeftBrace, token.Semicolon, token.DoubleArrow)
	hookBodies    = SetOf(token.LeftBrace, token.DoubleArrow)
	constantEnds  = SetOf(token.Semicolon, token.CloseTag, token.DoubleColon)
	functionsUses = SetOf(token.Function, ReturnRef, UseLambda, token.Fn)
)

func (l *List) leftBrace(i int) {
	before := l.At(l.Prev(i))
	switch {
	case l.opensHooks(i):
		l.braces(i, HookOpen, HookClose)
	case before.Is(token.NamespaceSeparator):
		l.braces(i, GroupImportOpen, GroupImportClose)
	case l.fetchesConstant(i):
		l.braces(i, DynamicConstOpen, DynamicConstClose)
	}
}

func (l *List) opensHooks(i int) bool {
	name := l.SkipAttributes(l.Next(i))
	if t := l.At(name); !t.IsWord(token.Identifier, token.TextHookGet) && !t.IsWord(token.Identifier, token.TextHookSet) {
		return false
	}
	after := l.Next(name)
	if !l.At(after).In(hookNameEnds) {
		return false
	}
	return !l.At(after).Is(token.LeftParen) || l.At(l.Next(l.BlockEnd(after))).In(hookBodies)
}

// SkipAttributes gives the place of the first token from i on that is after any attributes there.
func (l *List) SkipAttributes(i int) int {
	for l.At(i).Is(token.Attribute) {
		i = l.Next(l.BlockEnd(i))
	}
	return i
}

func (l *List) fetchesConstant(i int) bool {
	before := l.Prev(i)
	for !l.At(before).Is(token.DoubleColon) {
		if !l.At(before).Is(token.RightParen) {
			return false
		}
		before = l.Prev(l.BlockStart(before))
		if !l.At(before).Is(token.RightBrace) {
			return false
		}
		before = l.Prev(l.BlockStart(before))
	}
	end := l.braceEnd(i)
	return end != None && l.At(l.Next(end)).In(constantEnds)
}

func (l *List) promotions() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Function) {
			continue
		}
		name := l.Next(i)
		if !l.At(name).IsWord(token.Identifier, token.TextConstructor) {
			continue
		}
		open := l.Next(name)
		for at, end := open, l.BlockEnd(open); at < end; at++ {
			switch l.tokens[at].Kind {
			case token.Public:
				l.rename(at, PromotedPublic)
			case token.Protected:
				l.rename(at, PromotedProtected)
			case token.Private:
				l.rename(at, PromotedPrivate)
			}
		}
	}
}

var importEnds = SetOf(token.Equals, token.LeftParen, ReturnRef, GroupImportClose)

func (l *List) imports() {
	for i := range l.tokens {
		kind := l.tokens[i].Kind
		if kind != token.Const && kind != token.Function {
			continue
		}
		if !l.At(l.Prev(i)).Is(token.Use) && !l.At(l.NextOf(i, importEnds)).Is(GroupImportClose) {
			continue
		}
		if kind == token.Function {
			l.rename(i, FunctionImport)
		} else {
			l.rename(i, ConstImport)
		}
	}
}

var (
	indexed = SetOf(token.RightParen, token.RightBracket, token.DoubleQuote, token.ConstantString, token.Identifier,
		token.StringVarname, token.Variable, ArrayBracketClose, DynamicPropClose, DynamicVarClose)
	destructuringStarts = SetOf(DestructuringOpen, token.Comma)
)

func (l *List) brackets() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.LeftBracket) {
			continue
		}
		before := l.Prev(i)
		if l.At(before).In(indexed) {
			continue
		}
		end := l.BlockEnd(i)
		if l.destructures(before, end) {
			l.destructuring(i, end)
		} else if !l.At(before).Is(token.RightBrace) {
			l.rename(i, ArrayBracketOpen)
			l.rename(end, ArrayBracketClose)
		}
	}
}

func (l *List) destructures(before, end int) bool {
	switch l.At(before).Kind {
	case token.As:
		return true
	case token.DoubleArrow:
		variable := l.Prev(before)
		if !l.At(variable).Is(token.Variable) {
			return false
		}
		if l.At(l.Prev(variable)).Is(token.As) {
			return true
		}
	}
	return l.At(l.Next(end)).Is(token.Equals)
}

func (l *List) destructuring(open, end int) {
	l.rename(open, DestructuringOpen)
	l.rename(end, DestructuringClose)
	before := open
	for i := l.Next(open); i < end; i = l.Next(i) {
		if l.tokens[i].Is(token.LeftBracket) && l.tokens[before].In(destructuringStarts) {
			l.rename(l.BlockEnd(i), DestructuringClose)
			l.rename(i, DestructuringOpen)
		}
		before = i
	}
}

var beforeArguments = SetOf(token.RightParen, token.RightBracket, ArrayBracketClose, NewClose, token.Array, token.Class,
	token.ElseIf, token.For, token.Foreach, token.If, token.Static, token.Identifier, token.Switch, token.Variable,
	token.While)

func (l *List) instantiations() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.LeftParen) || !l.At(l.Next(i)).Is(token.New) || l.At(l.Prev(i)).In(beforeArguments) {
			continue
		}
		end := l.BlockEnd(i)
		l.rename(i, NewOpen)
		l.rename(end, NewClose)
	}
}

func (l *List) uses() {
	for i := 0; i < len(l.tokens); i++ {
		switch l.tokens[i].Kind {
		case token.Use:
			l.lambdaUse(i)
			continue
		case token.Class:
			if l.At(l.Prev(i)).Is(token.DoubleColon) {
				continue
			}
		case token.Trait, token.Enum:
		default:
			continue
		}
		open := i
		if next := l.Next(i); l.At(next).Is(token.LeftParen) {
			open = l.BlockEnd(next)
		}
		open = l.NextOf(open, SetOf(token.LeftBrace))
		if open == None {
			return
		}
		for end := l.BlockEnd(open); i < end; {
			i++
			if l.tokens[i].Is(token.Use) && !l.lambdaUse(i) {
				l.rename(i, UseTrait)
			}
		}
	}
}

func (l *List) lambdaUse(i int) bool {
	if !l.At(l.Next(i)).Is(token.LeftParen) {
		return false
	}
	l.rename(i, UseLambda)
	return true
}

func (l *List) typeColons() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Colon) {
			continue
		}
		end := l.Prev(i)
		if l.At(l.Prev(end)).Is(token.Enum) {
			l.rename(i, TypeColon)
			continue
		}
		if !l.At(end).Is(token.RightParen) {
			continue
		}
		before := l.Prev(l.BlockStart(end))
		if l.At(before).Is(token.Identifier) {
			before = l.Prev(before)
		}
		if l.At(before).In(functionsUses) {
			l.rename(i, TypeColon)
		}
	}
}

var argumentStarts = SetOf(token.Comma, token.LeftParen)

func (l *List) namedArguments() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Colon) {
			continue
		}
		name := l.Prev(i)
		if l.At(name).Is(token.Identifier) && l.At(l.Prev(name)).In(argumentStarts) {
			l.rename(name, NamedArgumentName)
			l.rename(i, NamedArgumentColon)
		}
	}
}

var (
	typeEnds          = SetOf(token.RightParen, token.Callable, token.NamespaceSeparator, token.Static, token.Identifier, ArrayTypeHint)
	typeKinds         = typeEnds.Or(Ampersands).Or(trivia).With(token.BitwiseOr, token.LeftParen, TypeAlternation, TypeIntersection)
	typeStarts        = SetOf(token.Catch, TypeColon, token.Const)
	parameterPrevious = SetOf(token.LeftBrace, token.RightBrace, token.Semicolon, token.CloseTag, token.Fn, token.Function)
)

func (l *List) typeOperators(from, to token.Kind) {
	for i := range l.tokens {
		if l.tokens[i].Is(from) && l.inType(i) {
			l.rename(i, to)
		}
	}
}

func (l *List) inType(i int) bool {
	if l.At(l.PrevNotOf(i, typeKinds)).In(typeStarts) {
		return true
	}
	after := l.NextNotOf(i, typeKinds)
	if l.At(after).Is(token.Ellipsis) {
		return true
	}
	if !l.At(after).Is(token.Variable) {
		return false
	}
	before := l.At(l.Prev(after))
	if before.IsAmpersand() {
		return l.At(l.PrevOf(i, parameterPrevious)).In(Functions)
	}
	return before.In(typeEnds)
}

func (l *List) typeParens() {
	for i := range l.tokens {
		var open, end int
		switch {
		case l.tokens[i].Is(token.LeftParen) && l.At(l.Prev(i)).Is(TypeAlternation):
			open, end = i, l.BlockEnd(i)
		case l.tokens[i].Is(token.RightParen) && l.At(l.Next(i)).Is(TypeAlternation):
			open, end = l.BlockStart(i), i
		default:
			continue
		}
		l.rename(open, TypeParenOpen)
		l.rename(end, TypeParenClose)
	}
}

var beforeNullable = Promotions.Or(SetScopes).With(token.LeftParen, token.Comma, TypeColon, AttributeClose, token.Private,
	token.Protected, token.Public, token.Var, token.Static, token.Const, token.Abstract, token.Final, token.Readonly)

func (l *List) nullableTypes() {
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Question) {
			continue
		}
		before := l.Prev(i)
		if !l.At(before).In(beforeNullable) || l.At(before).Is(token.Static) && l.At(l.Prev(before)).Is(token.InstanceOf) {
			continue
		}
		l.rename(i, NullableType)
	}
}
