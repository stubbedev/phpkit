package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/syntax"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const calledStatement = callEnd + statementEnd

type regularCallableCall struct{ onKind }

func (regularCallableCall) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		name := f.At(i)
		spread := name.IsWord(token.Identifier, functionCallUserFuncArray)
		if !spread && !name.IsWord(token.Identifier, functionCallUserFunc) || !f.IsGlobalCall(i) {
			continue
		}
		open := f.Next(i)
		arguments := f.Arguments(open, f.BlockEnd(open))
		if len(arguments) == 0 {
			return
		}
		if callee, span := f.calleeOf(arguments); callee != nil {
			f.callDirectly(i, callee, span, spread)
		}
	}
}

// calleeOf gives what to write before the parentheses of a call of what the first argument is, or nil,
// and the place of that argument.
func (f *file) calleeOf(arguments []tokens.Span) ([]tokens.Token, tokens.Span) {
	start := f.Next(arguments[0].Start - 1)
	span := tokens.Span{Start: start, End: start}
	switch first := f.At(start); {
	case first.Is(token.ConstantString):
		if f.At(f.Next(start)).In(argumentEnds) {
			return f.namedCallee(first.Text), span
		}
	case first.Is(token.Function), first.Is(token.Static) && f.At(f.Next(start)).Is(token.Function):
		span.End = f.BlockEnd(f.NextOf(start, leftBrace))
		return inParentheses(f.Copy(span.Start, span.End)), span
	case first.Is(token.Variable):
		span.End = arguments[0].End
		if f.usesToken(arguments[1:], first) {
			return nil, span
		}
		callee := f.Copy(span.Start, span.End)
		if !f.isPlainAccess(span) {
			callee = inParentheses(callee)
		}
		return callee, span
	}
	return nil, span
}

// namedCallee gives the tokens of the function or method that a string names, or nil when it cannot be
// called by that name.
func (f *file) namedCallee(literal string) []tokens.Token {
	if strings.IndexByte(quoteChars, literal[0]) < 0 {
		return nil
	}
	name := literal[1 : len(literal)-1]
	if name == token.TextNone || name != strings.Trim(name, tokens.Blanks) {
		return nil
	}
	code := codeStart + strings.ReplaceAll(name, escapedBackslash, token.TextNamespaceSeparator) + calledStatement
	if syntax.Check(f.path, code, f.Version) != nil {
		return nil
	}
	call := tokens.Lex(code, f.Version)
	return call.Copy(1, call.Len()-1-len(calledStatement))
}

func inParentheses(all []tokens.Token) []tokens.Token {
	return slices.Concat([]tokens.Token{tokens.Of(token.LeftParen)}, all, []tokens.Token{tokens.Of(token.RightParen)})
}

func (f *file) usesToken(arguments []tokens.Span, used tokens.Token) bool {
	for _, a := range arguments {
		for i := a.Start; i <= a.End; i++ {
			if f.At(i) == used {
				return true
			}
		}
	}
	return false
}

// isPlainAccess tells whether a span has only variables, each with any number of [...] after it.
func (f *file) isPlainAccess(s tokens.Span) bool {
	for i := s.End; i >= s.Start; i-- {
		switch t := f.At(i); {
		case t.Is(token.RightBracket):
			i = f.BlockStart(i)
		case !t.IsWhitespace() && !t.IsComment() && !t.Is(token.Variable):
			return false
		}
	}
	return true
}

func (f *file) callDirectly(name int, callee []tokens.Token, argument tokens.Span, spread bool) {
	f.ClearRange(argument.Start, argument.End)
	if comma := f.Next(argument.End); f.At(comma).Is(token.Comma) {
		if spread {
			f.Insert(f.Next(comma), tokens.Of(token.Ellipsis))
		}
		f.Clear(comma)
		f.RemoveSpaceAfter(comma, tokens.Blanks)
	}
	f.Override(name, name, callee)
	f.clearSeparatorBefore(name)
}
