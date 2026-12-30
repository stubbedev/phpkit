package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// bracePosition is a kind of body and the option that places the brace which opens it.
type bracePosition uint8

const (
	braceOfClass bracePosition = iota
	braceOfAnonymousClass
	braceOfFunction
	braceOfLambda
	braceOfControl
	numBracePositions
)

type bracesPosition struct {
	onKind
	nextLine                       [numBracePositions]bool
	emptyClassInLine, lambdaInLine bool
}

func newBracesPosition(o *options) fixer {
	r := bracesPosition{onKind: onKind(token.LeftBrace)}
	for _, p := range [...]struct {
		at              bracePosition
		name, otherwise string
	}{
		{braceOfControl, optionControlStructuresOpeningBrace, valueSameLine},
		{braceOfFunction, optionFunctionsOpeningBrace, valueNextLineUnlessNewlineAtSignatureEnd},
		{braceOfLambda, optionAnonymousFunctionsOpeningBrace, valueSameLine},
		{braceOfClass, optionClassesOpeningBrace, valueNextLineUnlessNewlineAtSignatureEnd},
		{braceOfAnonymousClass, optionAnonymousClassesOpeningBrace, valueSameLine},
	} {
		r.nextLine[p.at] = o.choice(p.name, p.otherwise, valueNextLineUnlessNewlineAtSignatureEnd, valueSameLine) != valueSameLine
	}
	r.emptyClassInLine = o.flag(optionAllowSingleLineEmptyAnonymousClasses, true)
	r.lambdaInLine = o.flag(optionAllowSingleLineAnonymousFunctions, true)
	return r
}

var (
	bodyControls = tokens.SetOf(token.Declare, token.Do, token.Else, token.ElseIf, token.Finally, token.For, token.Foreach,
		token.If, token.While, token.Try, token.Catch, token.Switch, token.Match)
	functionBody = tokens.SetOf(token.LeftBrace, token.Semicolon, tokens.HookOpen)
	hooksOrEnd   = functionBody.With(token.Dot, tokens.CurlyClose, token.EncapsedAndWhitespace, token.CloseTag)
	hookBefore   = tokens.SetOf(token.RightBrace, token.Semicolon, tokens.AttributeClose, tokens.HookOpen)
	returnTypes  = tokens.SetOf(tokens.TypeColon, tokens.NullableType, token.Identifier, token.NamespaceSeparator,
		tokens.ArrayTypeHint, token.Static, tokens.TypeAlternation, tokens.TypeIntersection, token.Callable,
		tokens.TypeParenOpen, tokens.TypeParenClose)
)

// braced is a body in braces: its kind, the place of what it belongs to and that of its brace.
type braced struct {
	position          bracePosition
	owner, open       int
	inLine, emptyLine bool
}

func (r bracesPosition) body(f *file, i int) (braced, bool) {
	b := braced{owner: i}
	switch t := f.At(i); {
	case t.IsClassy():
		b.open = f.NextOf(i, leftBrace)
		if f.IsAnonymousClass(i) {
			b.position, b.emptyLine = braceOfAnonymousClass, r.emptyClassInLine
		}
	case t.Is(token.Function):
		b.open = f.NextOf(i, functionBody)
		b.position = braceOfFunction
		if f.IsLambda(i) {
			b.position, b.inLine = braceOfLambda, r.lambdaInLine
		}
	case t.In(bodyControls):
		b.open = f.Next(f.headEnd(i))
		b.position = braceOfControl
	case t.Is(token.Variable):
		return f.propertyHooks(i)
	case t.Is(token.Identifier) && f.At(f.Prev(i)).In(hookBefore):
		b.open = f.Next(f.headEnd(i))
		b.position, b.inLine = braceOfControl, r.lambdaInLine
	default:
		return b, false
	}
	return b, f.At(b.open).Is(token.LeftBrace)
}

func (f *file) propertyHooks(variable int) (braced, bool) {
	b := braced{owner: variable, position: braceOfControl}
	next := f.Next(variable)
	if !f.At(next).Is(token.Equals) && !f.At(next).Is(tokens.HookOpen) {
		return b, false
	}
	if f.At(next).Is(token.Equals) {
		value := f.Next(next)
		if f.At(value).Is(tokens.ArrayBracketOpen) {
			b.owner = f.BlockEnd(value)
		} else if f.At(value).Is(token.Array) && f.At(f.Next(value)).Is(token.LeftParen) {
			b.owner = f.BlockEnd(f.Next(value))
		}
	}
	b.open = f.NextOf(b.owner, hooksOrEnd)
	return b, f.At(b.open).Is(tokens.HookOpen) && f.HasNewline(b.open, f.BlockEnd(b.open))
}

func (r bracesPosition) fix(f *file) {
	inLineUntil := tokens.None
	for i := 0; i < f.Len(); i++ { //nolint:intrange // the rule puts tokens in
		b, ok := r.body(f, i)
		if !ok {
			continue
		}
		end := f.BlockEnd(b.open)
		inLine := (b.inLine || b.emptyLine || b.owner < inLineUntil) && !f.goesOverLines(b, end)
		if inLine && inLineUntil == tokens.None {
			inLineUntil = end
		}
		if !inLine && f.needsLineAfter(b.open) &&
			f.EnsureSpaceAt(b.open+1, 0, f.Newline+f.LineIndent(b.open)) {
			end++
		}
		before := oneSpace
		if r.nextLine[b.position] && !f.closesSignatureInOwnLine(b.open) {
			before = f.Newline + f.LineIndent(b.owner)
		}
		if to := f.bracePlace(b.open, end, before == oneSpace); to != b.open {
			f.moveBrace(b.open, to)
			b.open = to
		}
		if f.EnsureSpaceAt(b.open-1, 1, before) {
			end++
			if inLineUntil != tokens.None {
				inLineUntil++
			}
		}
		if !inLine {
			f.breakBeforeEnd(b.open, end)
		}
	}
}

func hasLineEnd(t tokens.Token) bool {
	return t.IsWhitespace() && strings.ContainsAny(t.Text, token.TextCRLF)
}

func (f *file) goesOverLines(b braced, end int) bool {
	for i := b.open + 1; i < end; i++ {
		t := f.At(i)
		if b.emptyLine && !t.IsWhitespace() && !t.IsComment() || hasLineEnd(t) {
			return true
		}
	}
	return false
}

func (f *file) needsLineAfter(open int) bool {
	next := open + 1
	if t := f.At(next); t.IsWhitespace() && !hasLineEnd(t) {
		next++
	}
	return !f.At(next).IsComment() && !f.isLastInLine(open) && !f.At(f.Next(open)).Is(token.CloseTag)
}

func (f *file) isLastInLine(i int) bool {
	for i++; i < f.Len()-1; i++ {
		if t := f.At(i); !t.IsComment() {
			return hasLineEnd(t)
		}
	}
	return false
}

// closesSignatureInOwnLine tells whether the parenthesis that closes the parameters starts a line.
func (f *file) closesSignatureInOwnLine(open int) bool {
	i := f.Prev(open)
	for f.At(i).In(returnTypes) {
		i = f.Prev(i)
	}
	if !f.At(i).Is(token.RightParen) {
		return false
	}
	i--
	if f.At(i).IsComment() {
		i--
	}
	return hasLineEnd(f.At(i))
}

// bracePlace gives the place that a brace goes to because of the comments beside it.
func (f *file) bracePlace(open, end int, sameLine bool) int {
	to := open
	if sameLine {
		prev := f.Prev(open)
		for i := open - 1; i > prev; i-- {
			if !f.At(i).IsComment() {
				continue
			}
			i--
			if f.At(i).IsWhitespace() {
				to = i
			} else if i == prev {
				to = prev + 1
			}
		}
		return to
	}
	if hasLineEnd(f.At(open - 1)) {
		return to
	}
	for i := open + 1; i < end && !hasLineEnd(f.At(i)); i++ {
		if t := f.At(i); t.IsComment() && !strings.HasPrefix(t.Text, token.TextBlockCommentStart) {
			to = i + 1
		}
	}
	return to
}

func (f *file) moveBrace(open, to int) {
	step := 1
	if to < open {
		step = -1
	}
	if f.At(open + step).IsWhitespace() {
		if step < 0 && strings.ContainsAny(f.At(open-1).Text, token.TextCRLF) {
			f.SetText(open+1, withoutLineStart(f.At(open+1).Text))
		} else if f.At(open - 1).IsWhitespace() {
			f.Clear(open - 1)
		}
	}
	brace := f.At(open)
	for i := open; i != to; i += step {
		f.Set(i, f.At(i+step))
	}
	f.Set(to, brace)
	if first, second := f.At(open), f.At(open+1); first.IsWhitespace() && second.IsWhitespace() {
		f.Set(open, tokens.Space(first.Text+second.Text))
		f.Clear(open + 1)
	}
}

// withoutLineStart takes the indentation off a text, and an empty line before that.
func withoutLineStart(text string) string {
	text = strings.TrimLeft(text, token.TextBlanks)
	if n := tokens.NewlineSize(text); n > 0 {
		return strings.TrimLeft(text[n:], token.TextBlanks)
	}
	return text
}

func (f *file) breakBeforeEnd(open, end int) {
	if f.At(f.Prev(end)).Is(token.OpenTag) {
		return
	}
	if last := f.PrevNonEmpty(end); !hasLineEnd(f.At(last)) {
		f.EnsureSpaceAt(last, 1, f.Newline+f.LineIndent(open))
	}
}
