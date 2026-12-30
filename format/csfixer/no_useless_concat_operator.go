package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noUselessConcatOperator struct {
	onKind
	juggle bool
}

func newNoUselessConcatOperator(o *options) fixer {
	return noUselessConcatOperator{onKind(token.Dot), o.flag(optionJuggleSimpleStrings, false)}
}

var stringStarts = tokens.SetOf(token.ConstantString, token.DoubleQuote)

func (r noUselessConcatOperator) candidate(l *tokens.List) bool {
	return r.onKind.candidate(l) && l.FoundAny(stringStarts)
}

// quoting is how a string is written. When two that differ are merged, the result is written as the
// later one of these.
type quoting uint8

const (
	quotedSingle quoting = iota
	quotedDouble
	quotedDoubleWithVariables
)

type quotedString struct {
	tokens.Span
	quoting
}

const (
	quotingSpecials = token.TextVariablePrefix + doubleQuoteText + singleQuoteText + token.TextNamespaceSeparator
	minusSign       = string(rune(token.CharMinus))
)

func (r noUselessConcatOperator) fix(f *file) {
	for dot := f.Len() - 1; dot > 0; dot-- {
		if !f.At(dot).Is(token.Dot) {
			continue
		}
		next, prev := f.Next(dot), f.Prev(dot)
		if f.breaksAfter(dot, next) || f.breaksAfter(prev, dot) {
			continue
		}
		second, ok := f.stringFrom(next)
		if !ok {
			continue
		}
		if first, ok := f.stringUpTo(prev); ok {
			r.merge(f, first, dot, second)
		}
	}
}

// breaksAfter tells whether a token after one place and up to another goes over a line.
func (f *file) breaksAfter(after, last int) bool {
	for i := after + 1; i <= last; i++ {
		if tokens.Newlines(f.At(i).Text) > 0 {
			return true
		}
	}
	return false
}

func (f *file) stringFrom(i int) (quotedString, bool) {
	if f.isPlainQuote(i) {
		end := f.NextOf(i, tokens.SetOf(token.DoubleQuote))
		return quotedString{tokens.Span{Start: i, End: end}, quotedDoubleWithVariables}, true
	}
	return f.constantString(i)
}

func (f *file) stringUpTo(i int) (quotedString, bool) {
	if f.isPlainQuote(i) {
		start := f.PrevOf(i, tokens.SetOf(token.DoubleQuote))
		return quotedString{tokens.Span{Start: start, End: i}, quotedDoubleWithVariables}, f.isPlainQuote(start)
	}
	return f.constantString(i)
}

func (f *file) isPlainQuote(i int) bool {
	return f.At(i) == tokens.Of(token.DoubleQuote)
}

func (f *file) constantString(i int) (quotedString, bool) {
	t := f.At(i)
	if !t.Is(token.ConstantString) || hasBinaryPrefix(t.Text) {
		return quotedString{}, false
	}
	s := quotedString{tokens.Span{Start: i, End: i}, quotedSingle}
	if t.Text[0] == token.CharDoubleQuote {
		s.quoting = quotedDouble
	}
	return s, true
}

func (r noUselessConcatOperator) merge(f *file, first quotedString, dot int, second quotedString) {
	if first.quoting == second.quoting && first.quoting != quotedDoubleWithVariables {
		f.mergeConstantStrings(first, dot, second)
		return
	}
	subject, other := first, second
	if second.quoting > first.quoting {
		subject, other = second, first
	}
	if other.quoting == quotedSingle && (!r.juggle || strings.ContainsAny(f.unquoted(other), quotingSpecials)) {
		return
	}
	if subject.quoting == quotedDouble {
		f.mergeConstantStrings(first, dot, second)
		return
	}
	if f.wouldExtendVariable(subject, other) {
		return
	}
	f.mergeStringsWithVariables(first, dot, second)
}

func (f *file) unquoted(s quotedString) string {
	text := f.Text(s.Start, s.End)
	return text[1 : len(text)-1]
}

// wouldExtendVariable tells whether a string ends in a variable that what follows might become part of.
func (f *file) wouldExtendVariable(s, by quotedString) bool {
	if !f.At(s.End - 1).Is(token.Variable) {
		return false
	}
	text := f.unquoted(by)
	return !strings.HasPrefix(text, oneSpace) &&
		(!strings.HasPrefix(text, minusSign) || strings.HasPrefix(text, token.TextObjectOperator))
}

func (f *file) mergeConstantStrings(first quotedString, dot int, second quotedString) {
	quote := singleQuoteText
	if first.quoting == quotedDouble || second.quoting == quotedDouble {
		quote = doubleQuoteText
	}
	f.SetText(first.Start, quote+f.unquoted(first)+f.unquoted(second)+quote)
	f.clearConcat(dot)
	f.ClearMerging(second.Start)
}

func (f *file) mergeStringsWithVariables(first quotedString, dot int, second quotedString) {
	content := f.meaningfulContent(first) + f.meaningfulContent(second)
	for i := second.End; i >= second.Start; i = f.Prev(i) {
		f.ClearMerging(i)
	}
	f.clearConcat(dot)
	for i := first.End; i > first.Start; i = f.Prev(i) {
		f.ClearMerging(i)
	}
	merged := tokens.Lex(codeStart+doubleQuoteText+content+doubleQuoteText+statementEnd, f.Version)
	f.Override(first.Start, first.Start, merged.Copy(1, merged.Len()-2))
}

// meaningfulContent gives what is between the quotes of a string, without the white space and the
// comments that its expressions have.
func (f *file) meaningfulContent(s quotedString) string {
	var text strings.Builder
	for i := s.Start; i != tokens.None && i <= s.End; i = f.Next(i) {
		text.WriteString(f.At(i).Text)
	}
	return text.String()[1 : text.Len()-1]
}

func (f *file) clearConcat(dot int) {
	if f.At(dot + 1).IsWhitespace() {
		f.ClearMerging(dot + 1)
	}
	f.ClearMerging(dot)
	if f.At(dot - 1).IsWhitespace() {
		f.ClearMerging(dot - 1)
	}
}
