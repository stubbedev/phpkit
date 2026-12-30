package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type multilineWhitespaceBeforeSemicolons struct {
	onKind
	chainsOnNewLine bool
}

func newMultilineWhitespaceBeforeSemicolons(o *options) fixer {
	strategy := o.choice(optionStrategy, valueNoMultiLine, valueNoMultiLine, valueNewLineForChainedCalls)
	return multilineWhitespaceBeforeSemicolons{onKind(token.Semicolon), strategy == valueNewLineForChainedCalls}
}

var (
	semicolons       = semicolon
	statementOperand = tokens.SetOf(token.IntegerLiteral, token.FloatLiteral, token.Identifier, token.Variable, token.ConstantString, token.RightParen)
	beforeChain      = tokens.SetOf(token.Semicolon, token.Colon, token.LeftBrace, token.RightBrace, token.OpenTag, token.OpenTagWithEcho, token.Else)
	memberOperators  = tokens.ObjectOperators.With(token.DoubleColon)
)

func (r multilineWhitespaceBeforeSemicolons) fix(f *file) {
	for i, count := 0, f.Len(); i < count; i++ {
		switch f.At(i).Kind {
		case token.Const:
			i = f.NextOf(i, semicolons)
		case token.Semicolon:
			if r.chainsOnNewLine {
				if indent, ok := f.chainedCallsIndent(i); ok {
					i = f.semicolonOnNewLine(i, f.Newline+indent)
					continue
				}
			}
			f.semicolonOnLine(i)
		}
	}
}

func (f *file) semicolonOnLine(i int) {
	space := f.At(i - 1)
	if !space.IsWhitespace() || !space.HasNewline() {
		return
	}
	f.Clear(i - 1)
	if !strings.HasPrefix(space.Text, f.Newline) || !f.At(i-2).IsComment() {
		return
	}
	f.Clear(i)
	f.Insert(max(f.PrevOf(i, statementOperand), 0)+1, tokens.Of(token.Semicolon))
}

// semicolonOnNewLine moves the semicolon at a place to a line of its own, and gives its new place.
func (f *file) semicolonOnNewLine(i int, space string) int {
	if before := f.At(i - 1); before.IsWhitespace() {
		if before.Text == space {
			return i
		}
		f.Clear(i - 1)
	}
	f.Clear(i)
	for ; i < f.Len(); i++ {
		if t := f.At(i); !t.IsWhitespace() && !t.IsComment() || strings.Contains(t.Text, f.Newline) {
			break
		}
	}
	f.Insert(i, tokens.Space(space), tokens.Of(token.Semicolon))
	return i + 1
}

// chainedCallsIndent gives the indent of the statement that ends at a place, or false when it has no
// call on another line than what it is called on.
func (f *file) chainedCallsIndent(i int) (string, bool) {
	multiLine := false
	for before := f.Prev(i); !f.At(before).In(beforeChain); {
		i = before
		if f.At(i).ClosesBlock() {
			before = f.BlockStart(i)
			continue
		}
		before = f.Prev(i)
		if f.At(i).In(memberOperators) {
			multiLine = multiLine || f.HasNewline(before, i)
		}
	}
	if !multiLine {
		return token.TextNone, false
	}
	return f.DetectIndent(i), true
}
