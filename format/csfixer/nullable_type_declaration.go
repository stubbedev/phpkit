package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type nullableTypeDeclaration struct {
	onKind
	union bool
}

func newNullableTypeDeclaration(o *options) fixer {
	if o.choice(optionSyntax, valueQuestionMark, valueUnion) == valueUnion {
		return nullableTypeDeclaration{onKind(tokens.NullableType), true}
	}
	return nullableTypeDeclaration{onKind(tokens.TypeAlternation), false}
}

const (
	intersectionSign = string(rune(token.CharAmpersand))
	unionSign        = string(rune(token.CharVerticalBar))
)

func (r nullableTypeDeclaration) fix(f *file) {
	if f.Version < token.PHP80 {
		return
	}
	properties, functions := f.typedDeclarations()
	for _, i := range slices.Backward(functions) {
		r.function(f, i)
	}
	for _, e := range slices.Backward(properties) {
		if e.Kind == tokens.ElementMethod {
			r.function(f, e.Index)
		} else {
			r.property(f, e.Index)
		}
	}
}

// typedDeclarations gives the properties and methods of classes, and the places of the functions that
// are none.
func (f *file) typedDeclarations() (members []tokens.Element, functions []int) {
	methods := map[int]bool{}
	members = slices.DeleteFunc(f.Elements(), func(e tokens.Element) bool {
		methods[e.Index] = e.Kind == tokens.ElementMethod
		return e.Kind != tokens.ElementMethod && e.Kind != tokens.ElementProperty
	})
	for i := range f.Len() {
		if f.At(i).In(tokens.Functions) && !methods[i] {
			functions = append(functions, i)
		}
	}
	return members, functions
}

func (r nullableTypeDeclaration) property(f *file, variable int) {
	modifier := f.PrevOf(variable, memberModifiers)
	r.normalize(f, f.TypeBetween(modifier, variable))
}

func (r nullableTypeDeclaration) function(f *file, i int) {
	r.normalize(f, f.ReturnType(i))
	for _, p := range slices.Backward(f.Parameters(i)) {
		r.normalize(f, p.Type)
	}
}

func (r nullableTypeDeclaration) normalize(f *file, t *tokens.Type) {
	if t == nil || !t.Nullable || token.EqualFoldASCII(t.Name, token.TextNull) ||
		strings.Contains(t.Name, intersectionSign) || strings.Contains(t.Name, unionSign) == r.union {
		return
	}
	var written []tokens.Token
	if r.union {
		written = append(written, tokens.Name(token.TextNull), tokens.Token{Kind: tokens.TypeAlternation, Text: unionSign})
		written = append(written, singleTypeTokens(t.Name)...)
	} else {
		name, ok := withoutNull(t.Name)
		if !ok {
			return
		}
		written = append(written, tokens.Of(token.Question).WithKind(tokens.NullableType))
		written = append(written, singleTypeTokens(name)...)
	}
	f.Override(t.Start, t.End, written)
	if before := f.At(t.Start - 1); !before.IsWhitespace() && !before.Is(token.LeftParen) {
		f.EnsureSpaceAt(t.Start-1, 1, oneSpace)
	}
}

// withoutNull gives the other type of a union of null and one more, or false when it is no such.
func withoutNull(union string) (string, bool) {
	if strings.Count(union, unionSign) != 1 {
		return union, false
	}
	first, last, _ := strings.Cut(union, unionSign)
	if token.EqualFoldASCII(first, token.TextNull) {
		return last, true
	}
	return first, token.EqualFoldASCII(last, token.TextNull)
}

func singleTypeTokens(name string) []tokens.Token {
	switch token.ToLowerASCII(name) {
	case token.TextArray:
		return []tokens.Token{{Kind: tokens.ArrayTypeHint, Text: name}}
	case token.TextCallable:
		return []tokens.Token{{Kind: token.Callable, Text: name}}
	case token.TextStatic:
		return []tokens.Token{{Kind: token.Static, Text: name}}
	default:
		return tokens.NameTokens(name)
	}
}
