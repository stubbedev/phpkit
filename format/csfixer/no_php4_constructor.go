package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noPhp4Constructor struct{ onKind }

var (
	objectOperators    = [...]token.Kind{token.ObjectOperator, token.NullsafeObjectOperator}
	matchThis          = tokens.Match{Kind: token.Variable, Text: variableThis, Exact: true}
	matchLeftParen     = tokens.Match{Kind: token.LeftParen}
	parentName         = tokens.Name(token.TextParent)
	constructorName    = tokens.Name(token.TextConstructor)
	doubleColon        = tokens.Of(token.DoubleColon)
	php4MethodVariable = tokens.SetOf(token.Variable)
)

func (noPhp4Constructor) fix(f *file) {
	for i := range f.Len() {
		if !f.At(i).Is(token.Class) || f.IsAnonymousClass(i) {
			continue
		}
		if n, ok := f.NamespaceAt(i); ok && !n.IsGlobal() {
			continue
		}
		name := f.Next(i)
		open := f.NextOf(name, leftBrace)
		body := tokens.Span{Start: open, End: f.BlockEnd(open)}
		f.renameConstructor(f.At(name).Text, body)
		f.callParentConstructor(body)
	}
}

// classMethod is a method, from what is before its modifiers to its end.
type classMethod struct {
	tokens.Span
	name, open int
	modifiers  tokens.Modifiers
}

func (f *file) findMethod(name string, class tokens.Span) (classMethod, bool) {
	at := f.FindSequence(class.Start, class.End, tokens.Match{Kind: token.Function},
		tokens.Match{Kind: token.Identifier, Text: name}, matchLeftParen)
	if at == nil {
		return classMethod{}, false
	}
	m := classMethod{Start: f.methodStart(at[0]), name: at[1], open: tokens.None, modifiers: f.MethodModifiers(at[0])}
	if m.modifiers.Abstract != tokens.None {
		m.End = f.NextOf(at[2], semicolon)
		return m, true
	}
	m.open = f.NextOf(at[2], leftBrace)
	m.End = f.BlockEnd(m.open)
	return m, true
}

// methodStart gives the place after what is before the modifiers of the method at a place.
func (f *file) methodStart(function int) int {
	i := f.Prev(function)
	for f.At(i).In(methodModifiers) {
		i = f.Prev(i)
	}
	return i + 1
}

func (f *file) renameConstructor(class string, body tokens.Span) {
	old, ok := f.findMethod(class, body)
	if !ok || old.modifiers.Abstract != tokens.None || old.modifiers.Static != tokens.None {
		return
	}
	now, ok := f.findMethod(token.TextConstructor, body)
	if !ok {
		f.Set(old.name, constructorName)
		f.constructParent(old)
		return
	}
	parameters := f.variablesBetween(old.Start, old.open)
	if f.onlyCalls(old, token.TextConstructor, parameters) {
		f.ClearRange(old.Start, old.End)
		return
	}
	if f.onlyCalls(now, class, parameters) {
		f.ClearRange(now.Start, now.End)
		f.Set(old.name, constructorName)
	}
}

func (f *file) variablesBetween(start, end int) []tokens.Match {
	var all []tokens.Match
	for i := f.NextOf(start, php4MethodVariable); i != tokens.None && i < end; i = f.NextOf(i, php4MethodVariable) {
		if len(all) > 0 {
			all = append(all, tokens.Match{Kind: token.Comma})
		}
		all = append(all, tokens.Match{Kind: token.Variable, Text: f.At(i).Text, Exact: true})
	}
	return all
}

// onlyCalls tells whether all that a method does is to call another one with the parameters.
func (f *file) onlyCalls(m classMethod, method string, parameters []tokens.Match) bool {
	if m.open == tokens.None {
		return false
	}
	return slices.ContainsFunc(objectOperators[:], func(operator token.Kind) bool {
		call := []tokens.Match{
			{Kind: token.LeftBrace}, matchThis, {Kind: operator}, {Kind: token.Identifier, Text: method}, matchLeftParen,
		}
		call = append(call, parameters...)
		call = append(call, tokens.Match{Kind: token.RightParen}, tokens.Match{Kind: token.Semicolon}, tokens.Match{Kind: token.RightBrace})
		return f.FindSequence(m.open-1, m.End, call...) != nil
	})
}

// constructParent makes calls of __construct on $this, which were those of the parent, no calls of the
// method that has the name now.
func (f *file) constructParent(m classMethod) {
	for {
		at := f.FindSequence(m.open, m.End, matchThis, tokens.Match{Kind: token.ObjectOperator},
			tokens.Match{Kind: token.Identifier, Text: token.TextConstructor})
		if at == nil {
			return
		}
		f.Set(at[0], parentName)
		f.Set(at[1], doubleColon)
	}
}

func (f *file) callParentConstructor(class tokens.Span) {
	extends := tokens.SetOf(token.Extends)
	for i := f.NextOf(0, extends); i != tokens.None; i = f.NextOf(i, extends) {
		parent := f.At(f.Next(i)).Text
		matchParent := tokens.Match{Kind: token.Identifier, Text: parent}
		at := f.FindSequence(class.Start, class.End, tokens.Match{Kind: token.Identifier},
			tokens.Match{Kind: token.DoubleColon}, matchParent, matchLeftParen)
		if at != nil {
			if of := f.At(at[0]).Text; token.EqualFoldASCII(of, token.TextParent) || token.EqualFoldASCII(of, parent) {
				f.Set(at[0], parentName)
				f.Set(at[2], constructorName)
			}
		}
		for _, operator := range objectOperators {
			at := f.FindSequence(class.Start, class.End, matchThis, tokens.Match{Kind: operator}, matchParent, matchLeftParen)
			if at == nil {
				continue
			}
			f.Set(at[0], parentName)
			f.Set(at[1], doubleColon)
			f.Set(at[2], constructorName)
		}
	}
}
