package tokens

import (
	"strings"

	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

// Lex gives the tokens of a file that PHP parses.
func Lex(src string, version token.Version) *List {
	raw := lexer.Lex(src, version)
	l := &List{tokens: make([]Token, 0, len(raw)+len(raw)/8)}
	for _, r := range raw {
		l.append(r.Kind, r.Text(src), src, int(r.Start))
	}
	for _, t := range l.tokens {
		l.found[t.Kind]++
	}
	l.nameKeywords()
	l.transform()
	l.changed = false
	return l
}

func (l *List) append(kind token.Kind, text, src string, start int) {
	switch kind {
	case token.NameQualified, token.NameFullyQualified, token.NameRelative:
		l.appendName(kind, text)
	case token.Comment, token.DocComment:
		trimmed := strings.TrimRight(text, Blanks)
		l.tokens = append(l.tokens, Token{Kind: kind, Text: trimmed})
		if len(trimmed) < len(text) {
			l.tokens = append(l.tokens, Space(text[len(trimmed):]))
		}
	case token.Whitespace:
		if last := len(l.tokens) - 1; last >= 0 && l.tokens[last].Is(token.Whitespace) {
			l.tokens[last].Text = src[start-len(l.tokens[last].Text) : start+len(text)]
			return
		}
		l.tokens = append(l.tokens, Space(text))
	default:
		l.tokens = append(l.tokens, Token{Kind: kind, Text: text})
	}
}

func (l *List) appendName(kind token.Kind, text string) {
	first := token.Identifier
	if kind == token.NameRelative {
		first = token.Namespace
		text = token.TextNamespace + text[len(token.TextNamespace):]
	}
	l.tokens = append(l.tokens, nameTokens(text, first)...)
}

// NameTokens gives the tokens of a name that may be qualified.
func NameTokens(name string) []Token {
	return nameTokens(name, token.Identifier)
}

func nameTokens(name string, first token.Kind) []Token {
	parts := make([]Token, 0, 2*strings.Count(name, token.TextNamespaceSeparator)+1)
	kind := first
	for {
		part, rest, more := strings.Cut(name, token.TextNamespaceSeparator)
		if part != token.TextNone {
			parts = append(parts, Token{Kind: kind, Text: part})
		}
		if !more {
			return parts
		}
		kind = token.Identifier
		parts = append(parts, Of(token.NamespaceSeparator))
		name = rest
	}
}

var (
	reserved = SetOf(token.Abstract, token.Array, token.As, token.Break, token.Callable, token.Case, token.Catch,
		token.Class, token.Clone, token.Const, token.Continue, token.Declare, token.Default, token.Do, token.Echo,
		token.Else, token.ElseIf, token.Empty, token.EndDeclare, token.EndFor, token.EndForeach, token.EndIf,
		token.EndSwitch, token.EndWhile, token.Enum, token.Eval, token.Exit, token.Extends, token.Final,
		token.Finally, token.Fn, token.For, token.Foreach, token.Function, token.Global, token.Goto, token.If,
		token.Implements, token.Include, token.IncludeOnce, token.InstanceOf, token.InsteadOf, token.Interface,
		token.Isset, token.List, token.And, token.Or, token.Xor, token.Match, token.Namespace, token.New,
		token.Print, token.Private, token.Protected, token.Public, token.Readonly, token.Require,
		token.RequireOnce, token.Return, token.Static, token.Switch, token.Throw, token.Trait, token.Try,
		token.Unset, token.Use, token.Var, token.While, token.Yield, token.ClassConst, token.DirConst,
		token.FileConst, token.FunctionConst, token.LineConst, token.MethodConst, token.NamespaceConst,
		token.PropertyConst, token.TraitConst)
	adaptationWords = SetOf(token.As, token.InsteadOf)
	aliasModifiers  = SetOf(token.Public, token.Protected, token.Private, token.Final, token.Abstract, token.Static)
)

// nameKeywords makes the keywords names that the parser of PHP reads as such: those of members, of
// named arguments and in what follows the use of a trait.
func (l *List) nameKeywords() {
	inConst := false
	for i := range l.tokens {
		kind := l.tokens[i].Kind
		if inConst && (kind == token.Semicolon || kind == token.LeftParen) {
			inConst = false
		}
		if !reserved.Has(kind) {
			continue
		}
		before := l.At(l.Prev(i)).Kind
		name := false
		switch before {
		case token.DoubleColon:
			name = kind != token.Class
		case token.Function:
			name = true
		case token.Case:
			name = l.At(l.Next(i)).In(caseNameEnds)
		case token.LeftParen, token.Comma:
			name = l.At(l.Next(i)).Is(token.Colon)
		default:
			name = Ampersands.Has(before) && l.At(l.Prev(l.Prev(i))).Is(token.Function)
		}
		if inConst && l.At(l.Next(i)).Is(token.Equals) {
			name = true
		}
		if kind == token.Const {
			inConst = before != token.Use
		}
		if name {
			l.rename(i, token.Identifier)
		}
	}
	l.nameAdaptations()
}

var caseNameEnds = SetOf(token.Semicolon, token.Equals)

func (l *List) nameAdaptations() {
	if !l.FoundAny(adaptationWords) {
		return
	}
	for i := range l.tokens {
		if !l.tokens[i].Is(token.Use) {
			continue
		}
		open := l.NextOf(i, traitUseEnds)
		if !l.At(open).Is(token.LeftBrace) || l.At(l.Prev(open)).In(openers) {
			continue
		}
		for at := l.Next(open); at != None && !l.tokens[at].Is(token.RightBrace); at = l.Next(at) {
			kind := l.tokens[at].Kind
			before := l.At(l.Prev(at)).Kind
			switch {
			case !reserved.Has(kind):
			case before == token.As && aliasModifiers.Has(kind) && !l.At(l.Next(at)).Is(token.Semicolon):
			case before == token.As && SetOf(token.Public, token.Protected, token.Private).Has(kind):
			case adaptationWords.Has(kind) && before != token.LeftBrace && before != token.Semicolon && before != token.As:
			default:
				l.rename(at, token.Identifier)
			}
		}
	}
}

var (
	traitUseEnds = SetOf(token.Semicolon, token.LeftBrace, token.LeftParen, token.CloseTag)
	openers      = SetOf(token.NamespaceSeparator)
)

func (l *List) rename(i int, kind token.Kind) {
	l.Set(i, l.tokens[i].WithKind(kind))
}
