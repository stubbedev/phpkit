// Package phpedit has what the edits of PHP source have in common.
package phpedit

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	Blanks = " \t"
	Spaces = " \t\r\n"
	Space  = " "
	// Step is one step of indentation.
	Step     = "    "
	And      = ", "
	Nullable = "?"
	union    = "|"
	and      = "&"
	// NotDone is the statement of code that somebody has to write.
	NotDone = `throw new \LogicException('Not implemented');`
)

func Removal(at ast.Span) ast.TextEdit { return ast.TextEdit{Span: at} }

func Insertion(at uint32, text string) ast.TextEdit {
	return ast.TextEdit{Span: ast.Span{Start: at, End: at}, Text: text}
}

// Indentation gives the white space that the line of an offset starts with.
func Indentation(src string, at uint32) string {
	line := src[:at]
	line = line[strings.LastIndex(line, token.TextNewline)+1:]
	return line[:len(line)-len(strings.TrimLeft(line, Blanks))]
}

// After widens a place by the white space of a set after it.
func After(src string, at ast.Span, set string) ast.Span {
	rest := src[at.End:]
	at.End += uint32(len(rest) - len(strings.TrimLeft(rest, set)))
	return at
}

// Lines widens a place to the whole of its lines where they hold nothing else.
func Lines(src string, at ast.Span) ast.Span {
	before := strings.TrimRight(src[:at.Start], Blanks)
	after := strings.TrimLeft(src[at.End:], Blanks)
	after, ends := strings.CutPrefix(strings.TrimPrefix(after, string(rune(token.CharCarriageReturn))), token.TextNewline)
	if !ends || !strings.HasSuffix(before, token.TextNewline) {
		return After(src, at, Blanks)
	}
	return ast.Span{Start: uint32(len(before)), End: uint32(len(src) - len(after))}
}

// Indented puts white space before each line of a text but those that are empty.
func Indented(text, by string) string {
	var out strings.Builder
	for line := range strings.Lines(text) {
		if strings.TrimSpace(line) != token.TextNone {
			out.WriteString(by)
		}
		out.WriteString(line)
	}
	return out.String()
}

// Alone tells of the expressions that bind as tightly as a call.
func Alone(e ast.Expr) bool { return BindsAlone(e.Kind()) || e.Parenthesized() }

// BindsAlone is Alone for an expression without parentheses.
func BindsAlone(kind ast.Kind) bool {
	switch kind {
	case ast.KindVariable, ast.KindCall, ast.KindMethodCall, ast.KindStaticCall, ast.KindPropertyFetch, ast.KindStaticPropertyFetch, ast.KindArrayDimFetch,
		ast.KindArray, ast.KindLiteral, ast.KindClassConstFetch, ast.KindConstFetch, ast.KindInterpolatedString, ast.KindMagicConst:
		return true
	}
	return false
}

// native are the types that PHP has a word for, in the order in which a union has them.
type native struct {
	classes                                                               []string
	object, array, iterable, callable, text, number, float, yes, no, null bool
	void, never, mixed, static                                            bool
}

// Native writes the type that PHP enforces for the values of types, and false when it has none
// that is no wider. Name writes that of a class.
func Native(version token.Version, name func(class string) string, of ...types.Type) (string, bool) {
	var n native
	for _, t := range of {
		if t.IsNil() {
			return token.TextNone, false
		}
		for atom := range t.Atoms() {
			if !n.add(atom, name) {
				return token.TextNone, false
			}
		}
	}
	return n.written(version)
}

func (n *native) add(t types.Type, name func(string) string) bool {
	switch t.Kind() {
	case types.KindBool:
		n.yes, n.no = true, true
	case types.KindTrue:
		n.yes = true
	case types.KindFalse:
		n.no = true
	case types.KindInt, types.KindIntLit:
		n.number = true
	case types.KindFloat, types.KindFloatLit:
		n.float = true
	case types.KindString, types.KindStringLit, types.KindClassString, types.KindClassStringLit:
		n.text = true
	case types.KindArrayKey:
		n.number, n.text = true, true
	case types.KindScalar:
		n.number, n.float, n.text, n.yes, n.no = true, true, true, true, true
	case types.KindArray, types.KindList, types.KindShape:
		n.array = true
	case types.KindIterable:
		n.iterable = true
	case types.KindObject, types.KindObjectShape:
		n.object = true
	case types.KindCallable:
		if t.Form() == types.Closure {
			n.class(name(token.TextClosure))
		} else {
			n.callable = true
		}
	case types.KindNamed, types.KindEnumCase:
		if t.Late() != types.Exact {
			n.static = true
		} else {
			n.class(name(t.Class()))
		}
	case types.KindIntersection:
		return n.intersection(t, name)
	case types.KindNull:
		n.null = true
	case types.KindVoid:
		n.void = true
	case types.KindNever:
		n.never = true
	case types.KindMixed:
		n.mixed = true
	default:
		return false
	}
	return true
}

func (n *native) intersection(t types.Type, name func(string) string) bool {
	parts := make([]string, 0, t.Len())
	for part := range t.Elems() {
		if part.Kind() != types.KindNamed || part.Late() != types.Exact {
			return false
		}
		parts = append(parts, name(part.Class()))
	}
	n.class(token.TextLeftParen + strings.Join(parts, and) + token.TextRightParen)
	return true
}

func (n *native) class(name string) {
	for _, known := range n.classes {
		if strings.EqualFold(known, name) {
			return
		}
	}
	n.classes = append(n.classes, name)
}

func (n *native) words() []string {
	words := n.classes
	if n.object {
		words = nil
	}
	for _, w := range [...]struct {
		has  bool
		text string
	}{
		{n.object, token.TextObject},
		{n.static && !n.object, token.TextStatic},
		{n.iterable, token.TextIterable},
		{n.array && !n.iterable, token.TextArray},
		{n.callable, token.TextCallable},
		{n.number, token.TextInt},
		{n.float, token.TextFloat},
		{n.text, token.TextString},
		{n.yes && n.no, token.TextBool},
		{n.yes && !n.no, token.TextTrue},
		{n.no && !n.yes, token.TextFalse},
	} {
		if w.has {
			words = append(words, w.text)
		}
	}
	return words
}

func (n *native) written(version token.Version) (string, bool) {
	if version < token.PHP82 && (n.yes != n.no) {
		n.yes, n.no = true, true
	}
	words := n.words()
	switch {
	case n.mixed:
		return token.TextMixed, version >= token.PHP80
	case n.never:
		return token.TextNever, version >= token.PHP81 && len(words) == 0 && !n.null && !n.void
	case n.void:
		return token.TextVoid, len(words) == 0 && !n.null
	case len(words) == 0:
		return token.TextNull, n.null && version >= token.PHP82
	case n.static && version < token.PHP80:
		return token.TextNone, false
	case len(words) == 1:
		one := words[0]
		both := strings.HasPrefix(one, token.TextLeftParen)
		if !n.null {
			return strings.Trim(one, token.TextLeftParen+token.TextRightParen), !both || version >= token.PHP81
		}
		if both {
			return one + union + token.TextNull, version >= token.PHP82
		}
		return Nullable + one, true
	}
	if n.null {
		words = append(words, token.TextNull)
	}
	text := strings.Join(words, union)
	return text, version >= token.PHP80 && (version >= token.PHP82 || !strings.Contains(text, token.TextLeftParen))
}

// Told writes a type for a docblock where it says more than what PHP makes sure of. It is that
// of the kind of values, as those of the moment are no promise.
func Told(arena *types.Arena, known, enforced types.Type) string {
	if known.IsNil() || types.HasTemplate(known) {
		return token.TextNone
	}
	known = usual(arena, known)
	if vague(known) || !enforced.IsNil() && !contains(known) && types.Equal(known, usual(arena, enforced)) {
		return token.TextNone
	}
	return string(known.AppendSource(nil))
}

// vague tells whether a type is or has a mixed of which a docblock would tell nothing.
func vague(t types.Type) bool {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindMixed:
			return true
		case types.KindArray, types.KindList:
			if vague(atom.Value()) {
				return true
			}
		}
	}
	return false
}

// contains tells whether a type has others in it, which PHP has no words for.
func contains(t types.Type) bool {
	for atom := range t.Atoms() {
		switch atom.Kind() {
		case types.KindArray, types.KindList, types.KindIterable, types.KindCallable, types.KindShape:
			return true
		}
		if atom.Len() > 0 {
			return true
		}
	}
	return false
}

func usual(arena *types.Arena, t types.Type) types.Type {
	if t.Benevolent() {
		t = arena.Union(slices.Collect(t.Atoms())...)
	}
	return arena.MapWider(arena.GeneralizeLessSpecific(t), func(atom types.Type) (types.Type, bool) {
		switch atom.Kind() {
		case types.KindArray:
			return arena.Array(atom.Key(), usual(arena, atom.Value()), types.MaybeEmpty), true
		case types.KindList:
			return arena.List(usual(arena, atom.Value()), types.MaybeEmpty), true
		case types.KindMixed:
			return arena.Mixed(types.MixedAny), true
		case types.KindObject:
			// A docblock has no words for what an object is not.
			return arena.Object(), true
		}
		return types.Type{}, false
	})
}
