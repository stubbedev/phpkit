package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type noNullPropertyInitialization struct{}

var (
	classOrTrait   = tokens.SetOf(token.Class, token.Trait)
	propertyStarts = tokens.SetOf(token.Public, token.Protected, token.Private, token.Var, token.Static)
)

func (noNullPropertyInitialization) candidate(l *tokens.List) bool {
	return l.FoundAny(classOrTrait) && l.FoundAny(propertyStarts)
}

func (noNullPropertyInitialization) fix(f *file) {
	var braces []int
	for i := 0; i < f.Len(); i++ {
		t := f.At(i)
		if t.In(classOrTrait) {
			braces = append(braces, 1)
			i = f.NextOf(i, leftBrace)
			continue
		}
		if len(braces) == 0 {
			continue
		}
		open := &braces[len(braces)-1]
		switch {
		case t.Is(token.LeftBrace):
			*open++
		case t.Is(token.RightBrace):
			*open--
			if *open == 0 {
				braces = braces[:len(braces)-1]
			}
		case *open == 1 && t.In(propertyStarts):
			i = f.clearNullDefaults(i)
		}
	}
}

// clearNullDefaults takes = null away from the properties that follow a modifier, and gives where it
// stopped.
func (f *file) clearNullDefaults(i int) int {
	for {
		i = f.Next(i)
		if f.At(i).Is(token.Static) {
			i = f.Next(i)
		}
		if !f.At(i).Is(token.Variable) {
			return i
		}
		variable := i
		i = f.Next(i)
		if f.At(i).Is(token.Equals) {
			i = f.Next(i)
			if f.At(i).Is(token.NamespaceSeparator) {
				i = f.Next(i)
			}
			if f.At(i).IsWord(token.Identifier, token.TextNull) {
				f.clearDefault(variable+1, i)
			}
			i++
		}
		if !f.At(i).Is(token.Comma) {
			return i
		}
	}
}

func (f *file) clearDefault(start, end int) {
	for i := start; i <= end; i++ {
		if t := f.At(i); !t.IsComment() && (!t.IsWhitespace() || !t.HasNewline()) {
			f.Clear(i)
		}
	}
}
