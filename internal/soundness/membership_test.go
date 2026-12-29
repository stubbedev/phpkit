package soundness

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	numericPattern   = `^[ \t\n\r\v\f]*[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?[ \t\n\r\v\f]*$`
	uppercasePattern = `[A-Z]`
	lowercasePattern = `[a-z]`
	lineageSeparator = "|"
	anonymousClass   = "@anonymous"
	callablePair     = 2
	errUnsure        = "no membership rule for %s"
)

var (
	numeric   = regexp.MustCompile(numericPattern)
	uppercase = regexp.MustCompile(uppercasePattern)
	lowercase = regexp.MustCompile(lowercasePattern)
)

func isDecimalInt(s string) bool {
	i, err := strconv.ParseInt(s, decimal, bits64)
	return err == nil && strconv.FormatInt(i, decimal) == s
}

// membership decides whether a type describes a value from the meaning of the
// type alone. It shares nothing with the subtype check of package types.
type membership struct {
	t  *testing.T
	cb session.Declarations
	// assumes lets values lie outside a type where the analyzer is documented to assume
	// that they do not: integers that overflow, and strings that become integers as keys.
	assumes bool
}

func (m *membership) holdsKey(t types.Type, key value) bool {
	return m.holds(t, key) || m.assumes && key.kind == intValue && m.holds(t, value{kind: stringValue, text: strconv.FormatInt(key.integer, decimal)})
}

func (m *membership) overflown(v value) bool {
	return m.assumes && v.kind == floatValue && math.Abs(v.float) >= math.MaxInt64
}

func (m *membership) isA(class, ancestor string) bool {
	for name := range strings.SplitSeq(class, lineageSeparator) {
		if strings.EqualFold(name, ancestor) || m.cb.Extends(name, ancestor) {
			return true
		}
	}
	return false
}

func (m *membership) holds(t types.Type, v value) bool {
	if t.IsNil() || v.kind == unknownValue {
		return true
	}
	if t.IsUnion() {
		for atom := range t.Atoms() {
			if m.holds(atom, v) {
				return true
			}
		}
		return false
	}
	switch t.Kind() {
	case types.KindMixed:
		return !m.subtracts(t, v) && inMixed(t.Mixed(), v) || m.overflown(v) && m.holds(t, value{kind: intValue, integer: math.MaxInt64})
	case types.KindNever:
		return false
	case types.KindTemplate:
		return m.holds(t.Bound(), v)
	case types.KindRecursive:
		return m.holds(types.NewArena().Unfold(t), v)
	case types.KindIntersection:
		for part := range t.Elems() {
			if !m.holds(part, v) {
				return false
			}
		}
		return true
	case types.KindArray, types.KindList, types.KindShape, types.KindIterable:
		return m.inContainer(t, v)
	case types.KindObject, types.KindObjectShape, types.KindNamed, types.KindEnumCase:
		return m.inObject(t, v)
	case types.KindCallable:
		if t.Form() == types.Closure {
			return v.kind == objectValue && v.text == token.TextClosure
		}
		return v.callable || v.kind == objectValue || v.kind == arrayValue && len(v.keys) == callablePair
	case types.KindClassString, types.KindClassStringLit:
		return v.kind == stringValue && m.inClassString(t, v.text)
	}
	return m.inScalar(t, v)
}

func (m *membership) subtracts(t types.Type, v value) bool {
	s, exact := t.Subtracted(), membership{t: m.t, cb: m.cb}
	return !s.IsNil() && isPlain(s) && exact.holds(s, v)
}

func inMixed(k types.MixedKind, v value) bool {
	switch k {
	case types.MixedNonNull:
		return v.kind != nullValue
	case types.MixedTruthy:
		return v.truthy()
	case types.MixedFalsy:
		return !v.truthy()
	}
	return true
}

func (m *membership) inScalar(t types.Type, v value) bool {
	switch t.Kind() {
	case types.KindVoid, types.KindNull:
		return v.kind == nullValue
	case types.KindBool:
		return v.kind == boolValue
	case types.KindTrue:
		return v.kind == boolValue && v.yes
	case types.KindFalse:
		return v.kind == boolValue && !v.yes
	case types.KindInt, types.KindIntLit:
		r := t.Range()
		return m.overflown(v) || v.kind == intValue && (!r.HasMin || v.integer >= r.Min) && (!r.HasMax || v.integer <= r.Max)
	case types.KindFloat:
		r, bounded := t.FloatRange()
		return v.kind == floatValue && (!bounded || v.float >= r.Min && v.float <= r.Max)
	case types.KindFloatLit:
		f := t.FloatValue()
		return v.kind == floatValue && (v.float == f || math.IsNaN(v.float) && math.IsNaN(f))
	case types.KindStringLit:
		s, _ := t.StringValue()
		return v.kind == stringValue && v.text == s
	case types.KindString:
		return v.kind == stringValue && inString(t, v)
	case types.KindScalar:
		return v.kind >= boolValue && v.kind <= stringValue
	case types.KindNumeric:
		return v.kind == intValue || v.kind == floatValue || v.kind == stringValue && numeric.MatchString(v.text)
	case types.KindArrayKey:
		return m.overflown(v) || v.kind == intValue || v.kind == stringValue
	case types.KindResource:
		return v.kind == resourceValue
	}
	m.t.Errorf(errUnsure, t)
	return true
}

func inString(t types.Type, v value) bool {
	if prefix, ok := t.Prefix(); ok && !strings.HasPrefix(v.text, prefix) {
		return false
	}
	flags, s := t.StringFlags(), v.text
	switch {
	case flags&types.NonEmpty != 0 && s == token.TextNone,
		flags&types.NonFalsy != 0 && !v.truthy(),
		flags&types.Numeric != 0 && !numeric.MatchString(s),
		flags&types.Lowercase != 0 && uppercase.MatchString(s),
		flags&types.Uppercase != 0 && lowercase.MatchString(s),
		flags&types.CallableString != 0 && !v.callable,
		flags&types.DecimalInt != 0 && !isDecimalInt(s),
		flags&types.NonDecimalInt != 0 && isDecimalInt(s):
		return false
	}
	return true
}

func (m *membership) inClassString(t types.Type, class string) bool {
	if t.Kind() == types.KindClassStringLit {
		return strings.EqualFold(class, t.Class())
	}
	class = strings.TrimPrefix(class, token.TextNamespaceSeparator)
	if of := t.Of(); !of.IsNil() {
		return m.holds(of, value{kind: objectValue, text: class, callable: true})
	}
	_, ok := m.cb.Class(class)
	return ok
}

func (m *membership) inObject(t types.Type, v value) bool {
	if v.kind != objectValue && v.kind != caseValue || m.subtracts(t, v) {
		return false
	}
	class, name, _ := strings.Cut(v.text, token.TextDoubleColon)
	switch t.Kind() {
	case types.KindNamed:
		return strings.Contains(class, anonymousClass) || m.isA(class, t.Class())
	case types.KindEnumCase:
		return strings.EqualFold(class, t.Class()) && name == t.Name()
	}
	return true
}

func isPlain(t types.Type) bool {
	plain := true
	t.Walk(func(u types.Type) bool {
		switch u.Kind() {
		case types.KindTemplate, types.KindCallable:
			plain = false
		case types.KindNamed:
			plain = plain && u.Len() == 0
		}
		return plain
	})
	return plain
}

func (m *membership) inContainer(t types.Type, v value) bool {
	if t.Kind() == types.KindIterable && v.kind == objectValue {
		return m.isA(v.text, token.TextTraversable)
	}
	if v.kind != arrayValue {
		return false
	}
	switch t.Kind() {
	case types.KindShape:
		return m.inShape(t, v)
	case types.KindList:
		return v.isList() && m.inArray(t, v)
	}
	return m.inArray(t, v)
}

func (m *membership) inArray(t types.Type, v value) bool {
	if t.NonEmpty() && len(v.keys) == 0 {
		return false
	}
	for i := range v.keys {
		if t.Kind() != types.KindList && !m.holdsKey(t.Key(), v.keys[i]) || !m.holds(t.Value(), v.values[i]) {
			return false
		}
	}
	return true
}

func (m *membership) inShape(t types.Type, v value) bool {
	if t.IsList() && !v.isList() || t.NonEmpty() && len(v.keys) == 0 {
		return false
	}
	known, last := make([]bool, len(v.keys)), -1
	for item := range t.Elems() {
		found := false
		for i, k := range v.keys {
			if !m.holdsKey(item.Key(), k) {
				continue
			}
			if t.KeyOrderKnown() && i < last || !m.holds(item.Value(), v.values[i]) {
				return false
			}
			found, known[i], last = true, true, i
		}
		if !found && !item.Optional() {
			return false
		}
	}
	for i := range v.keys {
		if !known[i] && (!t.Unsealed() || !m.holdsKey(t.Key(), v.keys[i]) || !m.holds(t.Value(), v.values[i])) {
			return false
		}
	}
	return true
}
