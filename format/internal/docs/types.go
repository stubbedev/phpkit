package docs

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	unionGlue        = string(rune(token.CharVerticalBar))
	intersectionGlue = string(rune(token.CharAmpersand))
	msgType          = "a type that cannot be read"
	errType          = "%w: %q"
	covariant        = "covariant"
	contravariant    = "contravariant"
	wordOf           = "of"
	wordAs           = "as"
	wordIs           = "is"
	wordNot          = "not"
	methodTag        = phpdoc.TextTagMark + TagMethod
	prefixBinary     = "0b"
	prefixOctal      = "0o"
	prefixHex        = "0x"
)

// ErrType is what a rule stops with that makes a type which cannot be read.
var ErrType = errors.New(msgType)

// Type is a type of a docblock as it is written, with the types in it.
type Type struct {
	Text string
	// Glue is | or & when the type is a union or an intersection.
	Glue  string
	inner []innerType
}

type innerType struct {
	start int
	of    Type
}

// ParseType reads a type that Annotation.Types gives.
func ParseType(text string) Type {
	t := Type{Text: text}
	type part struct {
		start, end int
		glue       string
		next       int
	}
	var parts []part
	var only match
	union := false
	for at := 0; ; {
		p := part{start: at}
		var m match
		ok := matchType(text, at, &m, func(end int) bool {
			p.end = end
			if end == len(text) {
				p.glue, p.next = token.TextNone, end
				return true
			}
			glue := SkipBlanks(text, end)
			if glue == len(text) || !isGlue(text[glue]) {
				return false
			}
			p.glue, p.next = text[glue:glue+1], SkipBlanks(text, glue+1)
			return p.next < len(text)
		})
		if !ok {
			panic(fmt.Errorf(errType, ErrType, text))
		}
		parts = append(parts, p)
		union = union || p.glue == unionGlue
		if p.next == len(text) {
			only = m
			break
		}
		at = p.next
	}
	if len(parts) == 1 {
		for _, s := range only.innerSpans(text) {
			t.inner = append(t.inner, innerType{start: s.Start, of: ParseType(text[s.Start:s.End])})
		}
		return t
	}
	t.Glue = intersectionGlue
	if union {
		t.Glue = unionGlue
	}
	for i := 0; i < len(parts); i++ {
		start := parts[i].start
		for parts[i].glue != token.TextNone && parts[i].glue != t.Glue {
			i++
		}
		t.inner = append(t.inner, innerType{start: start, of: ParseType(text[start:parts[i].end])})
	}
	return t
}

func isGlue(c byte) bool {
	return c == token.CharVerticalBar || c == token.CharAmpersand
}

func (t Type) IsComposite() bool {
	return t.Glue != token.TextNone
}

func (t Type) IsUnion() bool {
	return t.Glue == unionGlue
}

// Types gives the parts of a union or an intersection, or the type itself.
func (t Type) Types() []string {
	if !t.IsComposite() {
		return []string{t.Text}
	}
	all := make([]string, len(t.inner))
	for i, in := range t.inner {
		all[i] = in.of.Text
	}
	return all
}

// Map gives the type with what a function makes of each type in it, from the inside out.
func (t Type) Map(to func(Type) Type) Type {
	text := t.Text
	moved := 0
	for _, in := range t.inner {
		now := in.of.Map(to)
		if now.Text == in.of.Text {
			continue
		}
		start := in.start + moved
		text = text[:start] + now.Text + text[start+len(in.of.Text):]
		moved += len(now.Text) - len(in.of.Text)
	}
	if text != t.Text {
		t = ParseType(text)
	}
	return to(t)
}

// Walk calls a function with each type in the type, from the inside out, and with the type itself.
func (t Type) Walk(visit func(Type)) {
	for _, in := range t.inner {
		in.of.Walk(visit)
	}
	visit(t)
}

// Sort gives the type with the parts of each union and intersection in it sorted.
func (t Type) Sort(compare func(a, b Type) int) Type {
	return t.Map(func(t Type) Type {
		if !t.IsComposite() {
			return t
		}
		sorted := slices.Clone(t.inner)
		slices.SortStableFunc(sorted, func(a, b innerType) int { return compare(a.of, b.of) })
		if slices.EqualFunc(sorted, t.inner, func(a, b innerType) bool { return a.of.Text == b.of.Text }) {
			return t
		}
		return t.withParts(sorted)
	})
}

// Unique gives the type without parts of a union or an intersection that are there before.
func (t Type) Unique() Type {
	return t.Map(func(t Type) Type {
		if !t.IsComposite() {
			return t
		}
		var seen []string
		return t.withParts(slices.DeleteFunc(slices.Clone(t.inner), func(in innerType) bool {
			text := in.of.Sort(func(a, b Type) int { return strings.Compare(a.Text, b.Text) }).Text
			if slices.Contains(seen, text) {
				return true
			}
			seen = append(seen, text)
			return false
		}))
	})
}

func (t Type) withParts(parts []innerType) Type {
	texts := make([]string, len(parts))
	for i, in := range parts {
		texts[i] = in.of.Text
	}
	if text := strings.Join(texts, t.Glue); text != t.Text {
		return ParseType(text)
	}
	return t
}

// match is what a single type was read as: its own parts and the places of the types in it.
type match struct {
	variance int
	start    int
	base     int
	baseEnd  int
	end      int
	inner    []tokens.Span
}

// innerSpans gives the places of the types in it, whose end is not included.
func (m match) innerSpans(text string) []tokens.Span {
	switch {
	case m.variance > m.start:
		return nil
	case m.base > m.variance:
		return []tokens.Span{{Start: m.base, End: len(text)}}
	case m.end > m.baseEnd:
		return []tokens.Span{{Start: m.start, End: m.baseEnd}}
	default:
		return m.inner
	}
}

// TypesEnd gives where the type from a place on ends for which follows holds, or -1.
func TypesEnd(s string, i int, follows func(end int) bool) int {
	found := tokens.None
	matchType(s, i, &match{}, func(end int) bool {
		end = moreTypes(s, end)
		if follows(end) {
			found = end
			return true
		}
		return false
	})
	return found
}

func anyEnd(int) bool { return true }

// innerTypes gives where the type within another one ends, or -1.
func innerTypes(s string, i int) int {
	return TypesEnd(s, i, anyEnd)
}

func moreTypes(s string, end int) int {
	for {
		i := SkipBlanks(s, end)
		if i == len(s) || !isGlue(s[i]) {
			return end
		}
		next := tokens.None
		matchType(s, SkipBlanks(s, i+1), &match{}, func(e int) bool {
			next = e
			return true
		})
		if next < 0 {
			return end
		}
		end = next
	}
}

// matchType reads one type from a place on, and calls follows with each end that it may have until
// that holds.
func matchType(s string, i int, m *match, follows func(end int) bool) bool {
	for _, word := range [...]string{covariant, contravariant} {
		if !strings.HasPrefix(s[i:], word) {
			continue
		}
		after := SkipBlanks(s, i+len(word))
		if after > i+len(word) && matchNullable(s, i, after, m, follows) {
			return true
		}
	}
	return matchNullable(s, i, i, m, follows)
}

func matchNullable(s string, start, i int, m *match, follows func(end int) bool) bool {
	base := i
	if base < len(s) && s[base] == token.CharQuestion {
		base++
	}
	base = SkipBlanks(s, base)
	return matchBase(s, base, func(end int, inner []tokens.Span) bool {
		return longestArray(s, end, func(last int) bool {
			*m = match{start: start, variance: i, base: base, baseEnd: end, end: last, inner: inner}
			return follows(last)
		})
	})
}

// longestArray tries the ends of a type with all [] after it, one less and so on down to none.
func longestArray(s string, end int, try func(end int) bool) bool {
	if open, ok := skipChar(s, end, token.CharLeftBracket); ok {
		if next, ok := skipChar(s, open, token.CharRightBracket); ok && longestArray(s, next, try) {
			return true
		}
	}
	return try(end)
}

type baseFollows func(end int, inner []tokens.Span) bool

func matchBase(s string, i int, follows baseFollows) bool {
	if i >= len(s) {
		return false
	}
	name := nameEnd(s, i)
	if name > 0 {
		of := tokens.Span{Start: i, End: name}
		if end, inner := arrayShape(s, of); end > 0 && follows(end, inner) {
			return true
		}
		if callable(s, of, follows) {
			return true
		}
		if end, inner := generic(s, of); end > 0 && follows(end, inner) {
			return true
		}
		if strings.HasPrefix(s[name:], token.TextDoubleColon) {
			for _, end := range slices.Backward(constantEnds(s, name+len(token.TextDoubleColon))) {
				if follows(end, []tokens.Span{of}) {
					return true
				}
			}
		}
	}
	for _, end := range literalEnds(s, i) {
		if follows(end, nil) {
			return true
		}
	}
	if end := selfEnd(s, i); end > 0 && follows(end, nil) {
		return true
	}
	if name > 0 && follows(name, nil) {
		return true
	}
	end, inner := parenthesized(s, i)
	return end > 0 && follows(end, inner)
}

func isIdentifierChar(c byte) bool {
	return c >= token.CharDigitZero && c <= token.CharDigitNine || c >= token.CharUpperA && c <= token.CharUpperZ ||
		c >= token.CharLowerA && c <= token.CharLowerZ || c == token.CharUnderscore || c > token.CharTilde+1
}

// IdentifierEnd gives where the identifier from a place on ends, or -1. It starts with no digit, but
// for after a *.
func IdentifierEnd(s string, i int) int {
	if i >= len(s) || !isIdentifierChar(s[i]) {
		return tokens.None
	}
	if s[i] >= token.CharDigitZero && s[i] <= token.CharDigitNine && (i == 0 || s[i-1] != token.CharAsterisk) {
		return tokens.None
	}
	for i < len(s) && isIdentifierChar(s[i]) {
		i++
	}
	return i
}

func nameEnd(s string, i int) int {
	if i < len(s) && s[i] == token.CharBackslash {
		i++
	}
	end := IdentifierEnd(s, i)
	if end < 0 {
		return tokens.None
	}
	for end < len(s) && (s[end] == token.CharBackslash || s[end] == token.CharMinus) {
		next := IdentifierEnd(s, end+1)
		if next < 0 {
			break
		}
		end = next
	}
	return end
}

// constantEnds gives where the name of a constant from a place on may end, in which * stands for any
// text: before and after each * and at its end.
func constantEnds(s string, i int) []int {
	ends := []int{i}
	for {
		if i < len(s) && s[i] == token.CharAsterisk {
			i++
			ends = append(ends, i)
		}
		i = IdentifierEnd(s, i)
		if i < 0 {
			return ends
		}
		ends = append(ends, i)
	}
}

func selfEnd(s string, i int) int {
	if s[i] != token.CharAt && s[i] != token.CharDollar {
		return tokens.None
	}
	for _, word := range [...]string{token.TextThis, token.TextSelf, token.TextStatic} {
		if hasWord(s, i+1, word) {
			return i + 1 + len(word)
		}
	}
	return tokens.None
}

func hasWord(s string, i int, word string) bool {
	return len(s) >= i+len(word) && token.EqualFoldASCII(s[i:i+len(word)], word)
}

func skipChar(s string, i int, c byte) (int, bool) {
	at := SkipBlanks(s, i)
	if at < len(s) && s[at] == c {
		return at + 1, true
	}
	return i, false
}

// SkipLines skips white space, ends of lines and the * at the start of a line.
func SkipLines(s string, i int) int {
	for i = SkipSpaces(s, i); i < len(s) && s[i] == token.CharAsterisk; {
		i = SkipSpaces(s, i+1)
	}
	return i
}

func digitsEnd(s string, i int, base byte) int {
	isDigit := func(c byte) bool {
		if c >= token.CharDigitZero && c <= token.CharDigitNine {
			return c-token.CharDigitZero < base
		}
		c |= token.CharSpace
		return base > token.CharDigitNine-token.CharDigitZero+1 && c >= token.CharLowerA && c <= token.CharLowerF
	}
	end := tokens.None
	for i < len(s) && isDigit(s[i]) {
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		end = i
		if i < len(s) && s[i] == token.CharUnderscore {
			i++
		}
	}
	return end
}

const (
	baseBinary  = 2
	baseOctal   = 8
	baseDecimal = 10
	baseHex     = 16
)

func literalEnds(s string, i int) []int {
	if c := s[i]; c == token.CharSingleQuote || c == token.CharDoubleQuote {
		for at := i + 1; at < len(s); at++ {
			switch s[at] {
			case c:
				return []int{at + 1}
			case token.CharBackslash:
				at++
				if at < len(s) && s[at] == token.CharNewline {
					return nil
				}
			}
		}
		return nil
	}
	if s[i] == token.CharPlus || s[i] == token.CharMinus {
		i++
	}
	var ends []int
	for _, p := range [...]struct {
		prefix string
		base   byte
	}{{prefixBinary, baseBinary}, {prefixOctal, baseOctal}, {prefixHex, baseHex}} {
		if hasWord(s, i, p.prefix) {
			if end := digitsEnd(s, i+len(p.prefix), p.base); end > 0 {
				ends = append(ends, end)
			}
		}
	}
	end := digitsEnd(s, i, baseDecimal)
	if end < 0 {
		if i+1 >= len(s) || s[i] != token.CharDot || digitsEnd(s, i+1, baseDecimal) < 0 {
			return ends
		}
		end = i
	}
	if end < len(s) && s[end] == token.CharDot {
		if fraction := digitsEnd(s, end+1, baseDecimal); fraction > 0 {
			end = fraction
		} else {
			end++
		}
	}
	if end < len(s) && s[end]|token.CharSpace == token.CharLowerE {
		exponent := end + 1
		if exponent < len(s) && (s[exponent] == token.CharPlus || s[exponent] == token.CharMinus) {
			exponent++
		}
		if e := digitsEnd(s, exponent, baseDecimal); e > 0 {
			end = e
		}
	}
	return append(ends, end)
}

func arrayShape(s string, name tokens.Span) (int, []tokens.Span) {
	size := 0
	for _, word := range [...]string{token.TextArray, token.TextList, token.TextObject} {
		if hasWord(s, name.Start, word) {
			size = len(word)
		}
	}
	if name.End != name.Start+size {
		return tokens.None, nil
	}
	i, ok := skipChar(s, name.End, token.CharLeftBrace)
	if !ok {
		return tokens.None, nil
	}
	i = SkipLines(s, i)
	inner := []tokens.Span{name}
	if value, found := shapeItem(s, i); found {
		inner = append(inner, value)
		i = value.End
		for {
			comma, more := skipChar(s, i, token.CharComma)
			if !more {
				break
			}
			value, found = shapeItem(s, SkipLines(s, comma))
			if !found {
				break
			}
			inner = append(inner, value)
			i = value.End
		}
		if comma, more := skipChar(s, i, token.CharComma); more {
			i = comma
		} else if strings.HasPrefix(s[SkipBlanks(s, i):], token.TextEllipsis) {
			return tokens.None, nil
		}
	}
	if rest := SkipBlanks(s, i); strings.HasPrefix(s[rest:], token.TextEllipsis) {
		i = rest + len(token.TextEllipsis)
		if end, types := unsealed(s, i); end > 0 {
			i = end
			inner = append(inner, types...)
		}
	}
	i = SkipLines(s, i)
	if i == len(s) || s[i] != token.CharRightBrace {
		return tokens.None, nil
	}
	return i + 1, inner
}

// shapeItem reads an item of a shape and gives the place of its value.
func shapeItem(s string, i int) (tokens.Span, bool) {
	if i >= len(s) {
		return tokens.Span{}, false
	}
	keys := append(literalEnds(s, i), IdentifierEnd(s, i), nameEnd(s, i))
	for _, key := range keys {
		if key < 0 {
			continue
		}
		if optional, ok := skipChar(s, key, token.CharQuestion); ok {
			key = optional
		}
		value, ok := skipChar(s, key, token.CharColon)
		if !ok {
			continue
		}
		value = SkipBlanks(s, value)
		if end := innerTypes(s, value); end > 0 {
			return tokens.Span{Start: value, End: end}, true
		}
	}
	end := innerTypes(s, i)
	return tokens.Span{Start: i, End: end}, end > 0
}

func unsealed(s string, i int) (int, []tokens.Span) {
	i, ok := skipChar(s, i, token.CharLessThan)
	if !ok {
		return tokens.None, nil
	}
	var types []tokens.Span
	i = SkipBlanks(s, i)
	end := innerTypes(s, i)
	if end < 0 {
		return tokens.None, nil
	}
	types = append(types, tokens.Span{Start: i, End: end})
	if comma, more := skipChar(s, end, token.CharComma); more {
		i = SkipBlanks(s, comma)
		second := innerTypes(s, i)
		if second < 0 {
			return tokens.None, nil
		}
		types = append(types, tokens.Span{Start: i, End: second})
		end = second
	}
	end, ok = skipChar(s, end, token.CharGreaterThan)
	if !ok {
		return tokens.None, nil
	}
	return end, types
}

func generic(s string, name tokens.Span) (int, []tokens.Span) {
	i, ok := skipChar(s, name.End, token.CharLessThan)
	if !ok {
		return tokens.None, nil
	}
	inner := []tokens.Span{name}
	i = SkipLines(s, i)
	for {
		end := innerTypes(s, i)
		if end < 0 {
			if len(inner) == 1 {
				return tokens.None, nil
			}
			break
		}
		inner = append(inner, tokens.Span{Start: i, End: end})
		comma, more := skipChar(s, end, token.CharComma)
		i = comma
		if !more {
			break
		}
		i = SkipLines(s, comma)
	}
	i = SkipLines(s, i)
	if i == len(s) || s[i] != token.CharGreaterThan {
		return tokens.None, nil
	}
	return i + 1, inner
}

func callable(s string, name tokens.Span, follows baseFollows) bool {
	i := name.End
	end, bounds := templates(s, i)
	if end > 0 {
		i = end
	}
	i, ok := skipChar(s, i, token.CharLeftParen)
	if !ok {
		return false
	}
	inner := append([]tokens.Span{name}, bounds...)
	i = SkipBlanks(s, i)
	for {
		end := innerTypes(s, i)
		if end < 0 {
			break
		}
		inner = append(inner, tokens.Span{Start: i, End: end})
		end = parameterEnd(s, end)
		comma, more := skipChar(s, end, token.CharComma)
		if !more {
			i = end
			break
		}
		i = SkipBlanks(s, comma)
	}
	i, ok = skipChar(s, i, token.CharRightParen)
	if !ok {
		return false
	}
	if colon, returns := skipChar(s, i, token.CharColon); returns {
		start := SkipBlanks(s, colon)
		if matchType(s, start, &match{}, func(end int) bool {
			return follows(end, append(inner, tokens.Span{Start: start, End: end}))
		}) {
			return true
		}
	}
	return follows(i, inner)
}

// MethodSignature gives where the name of the method is that the line has an @method for, with its
// parameters and what it returns after them.
func (l Line) MethodSignature() (tokens.Span, bool) {
	s := string(l)
	for i := range len(s) {
		if s[i] != token.CharAsterisk {
			continue
		}
		tag := SkipBlanks(s, i+1)
		if !strings.HasPrefix(s[tag:], methodTag) {
			continue
		}
		start := SkipBlanks(s, tag+len(methodTag))
		if start == tag+len(methodTag) {
			continue
		}
		var signature tokens.Span
		if TypesEnd(s, start, func(end int) bool {
			signature.Start = SkipBlanks(s, end)
			name := nameEnd(s, signature.Start)
			return signature.Start > end && name > 0 && callable(s, tokens.Span{Start: signature.Start, End: name},
				func(end int, _ []tokens.Span) bool {
					signature.End = end
					return true
				})
		}) > 0 {
			return signature, true
		}
	}
	return tokens.Span{}, false
}

func parameterEnd(s string, i int) int {
	if reference, ok := skipChar(s, i, token.CharAmpersand); ok {
		i = reference
	}
	if variadic := SkipBlanks(s, i); strings.HasPrefix(s[variadic:], token.TextEllipsis) {
		i = variadic + len(token.TextEllipsis)
	}
	if name, ok := skipChar(s, i, token.CharDollar); ok {
		if end := IdentifierEnd(s, name); end > 0 {
			i = end
		}
	}
	if optional, ok := skipChar(s, i, token.CharEquals); ok {
		i = optional
	}
	return i
}

// templates reads the templates of a callable and gives the places of their bounds and defaults.
func templates(s string, i int) (int, []tokens.Span) {
	i, ok := skipChar(s, i, token.CharLessThan)
	if !ok {
		return tokens.None, nil
	}
	var types []tokens.Span
	for {
		i = IdentifierEnd(s, SkipBlanks(s, i))
		if i < 0 {
			return tokens.None, nil
		}
		if word := SkipBlanks(s, i); word > i && (hasWord(s, word, wordOf) || hasWord(s, word, wordAs)) {
			start := SkipBlanks(s, word+len(wordOf))
			if end := innerTypes(s, start); start > word+len(wordOf) && end > 0 {
				types = append(types, tokens.Span{Start: start, End: end})
				i = end
			}
		}
		if equals, more := skipChar(s, i, token.CharEquals); more {
			start := SkipBlanks(s, equals)
			if end := innerTypes(s, start); end > 0 {
				types = append(types, tokens.Span{Start: start, End: end})
				i = end
			}
		}
		comma, more := skipChar(s, i, token.CharComma)
		if !more {
			break
		}
		i = comma
	}
	i, ok = skipChar(s, i, token.CharGreaterThan)
	if !ok {
		return tokens.None, nil
	}
	if _, ok = skipChar(s, i, token.CharLeftParen); !ok {
		return tokens.None, nil
	}
	return i, types
}

func parenthesized(s string, i int) (int, []tokens.Span) {
	if s[i] != token.CharLeftParen {
		return tokens.None, nil
	}
	start := SkipBlanks(s, i+1)
	first := innerTypes(s, start)
	if first > 0 {
		if end, ok := skipChar(s, first, token.CharRightParen); ok {
			return end, []tokens.Span{{Start: start, End: first}}
		}
	}
	var inner []tokens.Span
	at := first
	if start < len(s) && s[start] == token.CharDollar {
		if end := IdentifierEnd(s, start+1); end > 0 {
			at = end
		}
	} else if first > 0 {
		inner = append(inner, tokens.Span{Start: start, End: first})
	}
	if at < 0 {
		return tokens.None, nil
	}
	word := SkipBlanks(s, at)
	if word == at || !hasWord(s, word, wordIs) {
		return tokens.None, nil
	}
	at = word + len(wordIs)
	if not := SkipBlanks(s, at); not > at && hasWord(s, not, wordNot) && SkipBlanks(s, not+len(wordNot)) > not+len(wordNot) {
		at = not + len(wordNot)
	}
	if SkipBlanks(s, at) == at {
		return tokens.None, nil
	}
	for _, after := range [...]byte{token.CharQuestion, token.CharColon, token.CharRightParen} {
		at = SkipBlanks(s, at)
		end := innerTypes(s, at)
		if end < 0 {
			return tokens.None, nil
		}
		inner = append(inner, tokens.Span{Start: at, End: end})
		next, ok := skipChar(s, end, after)
		if !ok {
			return tokens.None, nil
		}
		at = next
	}
	return at, inner
}
