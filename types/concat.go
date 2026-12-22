package types

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/lexer"
	"github.com/stubbedev/phpkit/token"
)

const ScalarsLimit = 128

const (
	castTrue    = "1"
	minusInf    = string(rune(token.CharMinus)) + token.TextInf
	exponents   = "eE"
	expSigns    = "+-"
	fractionDot = string(rune(token.CharDot))
)

type stringSet struct {
	constants      []string
	typed          bool
	typedPrefix    string
	flags          StringFlags
	digits         bool
	whitespaceFree bool
}

func (a *Arena) Concat(l, r Type) Type {
	left, okLeft := stringSetOf(l)
	right, okRight := stringSetOf(r)
	if !okLeft || !okRight {
		if Truthiness(l) == AlwaysTruthy || Truthiness(r) == AlwaysTruthy {
			return a.prefixedString(NonEmpty, left.prefix(), token.TextNone)
		}
		return a.prefixedString(0, left.prefix(), token.TextNone)
	}
	switch {
	case left.emptyString():
		return a.stringsOf(right)
	case right.emptyString():
		return a.stringsOf(left)
	case !left.typed && !right.typed && len(left.constants)*len(right.constants) <= ScalarsLimit:
		mark := len(a.parts)
		defer a.drop(mark)
		for _, x := range left.constants {
			for _, y := range right.constants {
				a.parts = append(a.parts, a.StringLit(x+y))
			}
		}
		return a.Union(a.parts[mark:]...)
	}
	if whole, ok := left.single(); ok {
		return a.prefixedString(concatFlags(left, right), whole, right.prefix())
	}
	return a.prefixedString(concatFlags(left, right), left.prefix(), token.TextNone)
}

func (a *Arena) ToString(t Type) Type {
	if !t.IsNil() && onlyKinds(t, stringKinds) {
		return t
	}
	s, ok := stringSetOf(t)
	if t.IsNil() || !ok {
		return a.String(0)
	}
	return a.stringsOf(s)
}

func onlyKinds(t Type, ks kindSet) bool {
	for atom := range t.Atoms() {
		if !ks.has(atom.Kind()) {
			return false
		}
	}
	return true
}

func concatFlags(left, right stringSet) StringFlags {
	var f StringFlags
	switch {
	case left.has(NonEmpty) && right.has(NonEmpty), left.has(NonFalsy), right.has(NonFalsy):
		f |= NonFalsy
	case left.has(NonEmpty), right.has(NonEmpty):
		f |= NonEmpty
	}
	for _, both := range [...]StringFlags{Literal, Lowercase, Uppercase} {
		if left.has(both) && right.has(both) {
			f |= both
		}
	}
	if left.numericOrEmpty() && (left.has(NonEmpty) || right.has(NonEmpty)) && !left.canEndInWhitespace() && right.numberSuffix(left.has(DecimalInt)) {
		f |= Numeric
	}
	return f
}

func stringSetOf(t Type) (stringSet, bool) {
	var s stringSet
	for i := range t.NumAtoms() {
		switch atom := t.Atom(i); atom.Kind() {
		case KindStringLit, KindClassStringLit:
			v, _ := atom.StringValue()
			s.add(v)
		case KindIntLit:
			s.add(strconv.FormatInt(atom.IntValue(), decimal))
		case KindFloatLit:
			text, _ := consteval.FloatValue(atom.FloatValue()).StringCast()
			s.add(text)
		case KindTrue:
			s.add(castTrue)
		case KindFalse, KindNull:
			s.add(token.TextNone)
		case KindBool:
			s.add(token.TextNone)
			s.add(castTrue)
		case KindInt:
			s.addInts(atom.Range())
		case KindFloat:
			s.add(token.TextInf)
			s.add(minusInf)
			s.add(token.TextNan)
			s.addTyped(Numeric|Uppercase, false, true, token.TextNone)
		case KindString:
			f := atom.StringFlags()
			s.addTyped(f, false, f&DecimalInt != 0, atom.typedPrefix())
		case KindClassString:
			s.addTyped(NonFalsy, false, false, atom.typedPrefix())
		default:
			return stringSet{}, false
		}
	}
	return s, true
}

func (s *stringSet) addInts(r Range) {
	if r.HasMin && r.HasMax && uint64(r.Max-r.Min) <= ScalarsLimit {
		for v := r.Min; ; v++ {
			s.add(strconv.FormatInt(v, decimal))
			if v == r.Max {
				return
			}
		}
	}
	f := DecimalInt
	if r.HasMin && r.Min > 0 || r.HasMax && r.Max < 0 {
		f |= NonFalsy
	}
	s.addTyped(f, r.HasMin && r.Min >= 0, true, token.TextNone)
}

func (s *stringSet) add(v string) {
	if !slices.Contains(s.constants, v) {
		s.constants = append(s.constants, v)
	}
}

func (s *stringSet) addTyped(f StringFlags, digits, whitespaceFree bool, prefix string) {
	f = normalFlags(f)
	if !s.typed {
		s.typed, s.flags, s.digits, s.whitespaceFree, s.typedPrefix = true, f, digits, whitespaceFree, prefix
		return
	}
	s.flags &= f
	s.digits = s.digits && digits
	s.whitespaceFree = s.whitespaceFree && whitespaceFree
	s.typedPrefix = commonPrefix(s.typedPrefix, prefix)
}

func (a *Arena) stringsOf(s stringSet) Type {
	mark := len(a.parts)
	defer a.drop(mark)
	for _, c := range s.constants {
		a.parts = append(a.parts, a.StringLit(c))
	}
	if s.typed {
		a.parts = append(a.parts, a.prefixedString(s.flags, s.typedPrefix, token.TextNone))
	}
	return a.Union(a.parts[mark:]...)
}

func (s stringSet) single() (string, bool) {
	if s.typed || len(s.constants) != 1 {
		return token.TextNone, false
	}
	return s.constants[0], true
}

func (s stringSet) emptyString() bool {
	text, ok := s.single()
	return ok && text == token.TextNone
}

func (s stringSet) prefix() string {
	common := s.typedPrefix
	if !s.typed && len(s.constants) > 0 {
		common = s.constants[0]
	}
	for _, c := range s.constants {
		common = commonPrefix(common, c)
	}
	return common
}

func (s stringSet) has(f StringFlags) bool {
	for _, c := range s.constants {
		if literalFlags(c)&f != f {
			return false
		}
	}
	return !s.typed || s.flags&f == f
}

func (s stringSet) numericOrEmpty() bool {
	for _, c := range s.constants {
		if c != token.TextNone && !lexer.IsNumeric(c) {
			return false
		}
	}
	return !s.typed || s.flags&Numeric != 0
}

func (s stringSet) canEndInWhitespace() bool {
	for _, c := range s.constants {
		if c != token.TextNone && lexer.IsNumericSpace(c[len(c)-1]) {
			return true
		}
	}
	return s.typed && !s.whitespaceFree
}

func (s stringSet) numberSuffix(afterInteger bool) bool {
	for _, c := range s.constants {
		if c != token.TextNone && !numberSuffix(c, afterInteger) {
			return false
		}
	}
	return !s.typed || s.digits
}

func numberSuffix(v string, afterInteger bool) bool {
	rest := strings.TrimLeft(v, decimalDigits)
	if len(rest) == len(v) {
		return false
	}
	if !afterInteger || rest == token.TextNone {
		return rest == token.TextNone
	}
	if after, ok := strings.CutPrefix(rest, fractionDot); ok {
		rest = strings.TrimLeft(after, decimalDigits)
	}
	if rest == token.TextNone {
		return true
	}
	if !strings.ContainsRune(exponents, rune(rest[0])) {
		return false
	}
	exponent := strings.TrimLeft(rest[1:], expSigns)
	if len(rest[1:])-len(exponent) > 1 {
		return false
	}
	return exponent != token.TextNone && strings.TrimLeft(exponent, decimalDigits) == token.TextNone
}
