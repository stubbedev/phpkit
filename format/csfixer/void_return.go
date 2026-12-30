package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type voidReturn struct {
	onKind
	lambdas bool
}

func newVoidReturn(o *options) fixer {
	return voidReturn{onKind(token.Function), o.flag(optionFixLambda, true)}
}

// notVoidMethods are the methods that may not declare void, or for which it says nothing.
var notVoidMethods = [...]string{
	token.TextCloneMethod, token.TextConstructor, token.TextDebugInfo, token.TextDestructor, token.TextIssetMethod,
	token.TextSerializeMethod, token.TextSetState, token.TextSleep, token.TextToString,
}

func (r voidReturn) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		if !f.At(i).Is(token.Function) || !r.lambdas && f.IsLambda(i) {
			continue
		}
		name := f.At(f.Next(i))
		if slices.ContainsFunc(notVoidMethods[:], func(method string) bool { return name.IsWord(token.Identifier, method) }) {
			continue
		}
		body := f.NextOf(i, bodyOrEnd)
		end, typed := f.signatureEnd(body)
		if typed {
			continue
		}
		returns := f.returnTags(i)
		void := slices.ContainsFunc(returns, isVoidTag)
		if f.At(body).Is(token.LeftBrace) {
			others := slices.ContainsFunc(returns, func(a *docs.Annotation) bool { return !isVoidTag(a) })
			void = !others && f.returnsNothing(body, f.BlockEnd(body))
		}
		if void {
			f.Insert(end+1, returnType(tokens.Name(token.TextVoid))...)
		}
	}
}

// signatureEnd gives the place of the last parenthesis before the body of a function, and whether a
// return type follows it.
func (f *file) signatureEnd(body int) (end int, typed bool) {
	end = f.PrevOf(body, rightParen)
	return end, f.At(f.Next(end)).Is(tokens.TypeColon)
}

// returnType gives a type as it is written after the parentheses of a function.
func returnType(name ...tokens.Token) []tokens.Token {
	return append([]tokens.Token{tokens.Of(token.Colon).WithKind(tokens.TypeColon), tokens.Space(oneSpace)}, name...)
}

func isVoidTag(a *docs.Annotation) bool {
	return slices.Equal(a.TypeList(), []string{token.TextVoid})
}

var beforeFunction = tokens.SetOf(token.Abstract, token.Final, token.Private, token.Protected, token.Public,
	token.Static, token.Attribute)

// returnTags gives what the docblock of the function at a place says that it returns.
func (f *file) returnTags(i int) []*docs.Annotation {
	for {
		i = f.PrevNonSpace(i)
		if f.At(i).Is(tokens.AttributeClose) {
			i = f.PrevOf(i, tokens.SetOf(token.Attribute))
		}
		if !f.At(i).In(beforeFunction) {
			break
		}
	}
	if !f.At(i).Is(token.DocComment) {
		return nil
	}
	return docs.Parse(f.At(i).Text).Tagged(docs.TagReturn)
}

var yields = tokens.SetOf(token.Yield, token.YieldFrom)

// returnsNothing tells whether the body of a function between two places neither returns a value nor
// yields one.
func (f *file) returnsNothing(open, end int) bool {
	for i := open; i < end; i++ {
		switch t := f.At(i); {
		case f.IsAnonymousClass(i), t.Is(token.Function) && f.IsLambda(i):
			i = f.BlockEnd(f.NextOf(i, leftBrace))
		case t.In(yields):
			return false
		case t.Is(token.Return):
			i = f.Next(i)
			if !f.At(i).Is(token.Semicolon) {
				return false
			}
		}
	}
	return true
}
