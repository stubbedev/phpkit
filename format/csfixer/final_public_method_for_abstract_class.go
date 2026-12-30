package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type finalPublicMethodForAbstractClass struct{ onAll }

var classOrFunction = tokens.SetOf(token.Class, token.Function)

func (finalPublicMethodForAbstractClass) fix(f *file) {
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).Is(token.Abstract) {
			continue
		}
		if class := f.NextOf(i, classOrFunction); f.At(class).Is(token.Class) {
			f.makePublicMethodsFinal(f.NextOf(class, leftBrace))
		}
	}
}

func (f *file) makePublicMethodsFinal(class int) {
	for i := f.BlockEnd(class) - 1; i > class; i-- {
		switch f.At(i).Kind {
		case token.RightBrace:
			i = f.BlockStart(i)
			continue
		case token.Public:
		default:
			continue
		}
		function := f.Next(i)
		if f.At(function).Is(token.Static) {
			function = f.Next(function)
		}
		if !f.At(function).Is(token.Function) || isOverridableMagic(f.At(f.Next(function)).Text) {
			continue
		}
		before := f.Prev(i)
		if f.At(before).Is(token.Static) {
			i, before = before, f.Prev(before)
		}
		if t := f.At(before); t.Is(token.Abstract) || t.Is(token.Final) {
			i = before
			continue
		}
		f.Insert(i, tokens.Of(token.Final), tokens.Space(oneSpace))
	}
}

// isOverridableMagic tells whether PHP calls a method by itself. The tool leaves out the two newest.
func isOverridableMagic(method string) bool {
	switch name := magicMethods[token.ToLowerASCII(method)]; name {
	case token.TextNone, token.TextSerializeMethod, token.TextUnserializeMethod:
		return false
	default:
		return true
	}
}
