package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type orderedTypes struct {
	onAny
	alphabetic bool
	// null is how null compares to any other type: 0 when it is a type like the others.
	null    int
	compare func(a, b string) int
}

func newOrderedTypes(o *options) fixer {
	r := orderedTypes{onAny: onAny(typeOperators), compare: textOrder(o)}
	r.alphabetic = o.choice(optionSortAlgorithm, valueAlpha, valueAlpha, valueNone) == valueAlpha
	switch o.choice(optionNullAdjustment, valueAlwaysFirst, valueAlwaysFirst, valueAlwaysLast, valueNone) {
	case valueAlwaysFirst:
		r.null = -1
	case valueAlwaysLast:
		r.null = 1
	}
	return r
}

const (
	groupCharacters = token.TextLeftParen + token.TextRightParen
)

var (
	caughtTypeEnds      = tokens.SetOf(token.RightParen, token.Variable)
	typedPropertyStarts = memberModifiers.Without(token.Abstract, token.Final)
)

func (r orderedTypes) fix(f *file) {
	for _, e := range f.Elements() {
		if e.Kind == tokens.ElementProperty {
			r.sortBetween(f, f.PrevOf(e.Index, typedPropertyStarts), e.Index)
		}
	}
	for i := range f.Len() {
		switch t := f.At(i); {
		case t.Is(token.Catch):
			open := f.NextOf(i, leftParen)
			r.sortBetween(f, open, f.NextOf(open, caughtTypeEnds))
		case t.In(tokens.Functions):
			for _, p := range f.Parameters(i) {
				r.sort(f, p.Type)
			}
			r.sort(f, f.ReturnType(i))
		}
	}
}

func (r orderedTypes) sortBetween(f *file, before, after int) {
	if before == tokens.None {
		return
	}
	start := f.Next(before)
	of := tokens.Type{}
	of.Start, of.End = start, start
	var name strings.Builder
	for i := start; i < after; i++ {
		if t := f.At(i); !t.IsWhitespace() && !t.IsComment() {
			name.WriteString(t.Text)
			of.End = i
		}
	}
	of.Name = name.String()
	r.sort(f, &of)
}

func (r orderedTypes) sort(f *file, of *tokens.Type) {
	if of == nil || !strings.Contains(of.Name, unionSign) && !strings.Contains(of.Name, intersectionSign) {
		return
	}
	glue := intersectionSign
	if strings.Contains(of.Name, unionSign) {
		glue = unionSign
	}
	parts := strings.Split(of.Name, glue)
	changed := false
	for i, part := range parts {
		if glue == unionSign && strings.HasPrefix(part, token.TextLeftParen) {
			group := strings.Split(strings.Trim(part, groupCharacters), intersectionSign)
			changed = r.order(group) || changed
			parts[i] = strings.Join(group, intersectionSign)
		}
	}
	if !r.order(parts) && !changed {
		return
	}
	f.Override(of.Start, of.End, typeTokens(parts, glue))
}

// order sorts types and tells whether that changed anything.
func (r orderedTypes) order(types []string) bool {
	before := slices.Clone(types)
	slices.SortStableFunc(types, func(a, b string) int {
		a, b = strings.TrimPrefix(a, token.TextNamespaceSeparator), strings.TrimPrefix(b, token.TextNamespaceSeparator)
		if nullA, nullB := token.EqualFoldASCII(a, token.TextNull), token.EqualFoldASCII(b, token.TextNull); r.null != 0 && nullA != nullB {
			if nullA {
				return r.null
			}
			return -r.null
		}
		if r.alphabetic {
			return r.compare(a, b)
		}
		return 0
	})
	return !slices.Equal(before, types)
}

func typeTokens(types []string, glue string) []tokens.Token {
	between := tokens.Token{Kind: tokens.TypeAlternation, Text: glue}
	if glue == intersectionSign {
		between.Kind = tokens.TypeIntersection
	}
	var all []tokens.Token
	for i, name := range types {
		if i > 0 {
			all = append(all, between)
		}
		if glue == unionSign && strings.Contains(name, intersectionSign) {
			all = append(all, tokens.Token{Kind: tokens.TypeParenOpen, Text: token.TextLeftParen})
			all = append(all, typeTokens(strings.Split(name, intersectionSign), intersectionSign)...)
			all = append(all, tokens.Token{Kind: tokens.TypeParenClose, Text: token.TextRightParen})
		} else {
			all = append(all, singleTypeTokens(name)...)
		}
	}
	return all
}
