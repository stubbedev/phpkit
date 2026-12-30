package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type classReferenceNameCasing struct{ onKind }

var (
	notClassReferenceBefore = tokens.Classy.Or(tokens.ObjectOperators).With(tokens.UseTrait, token.As, token.Case,
		token.Const, token.DoubleArrow, token.DoubleColon, token.Function)
	listItemStarts         = tokens.BlockStarts.With(token.Comma)
	listItemEnds           = tokens.BlockEnds.With(token.Comma)
	notClassReferenceAfter = tokens.SetOf(token.LeftParen, token.Semicolon, token.Equals, token.CloseTag)
)

func (classReferenceNameCasing) fix(f *file) {
	classes := nativeNamesOf(f.Version).classes
	for _, n := range f.Namespaces() {
		for i := n.Start; i < n.ScopeEnd; i++ {
			t := f.At(i)
			if !t.Is(token.Identifier) {
				continue
			}
			name, ok := classes[token.ToLowerASCII(t.Text)]
			if !ok || name == t.Text || !f.isClassReference(i, n) || f.importsClassAs(n, t.Text) {
				continue
			}
			f.SetText(i, name)
		}
	}
}

func (f *file) importsClassAs(n tokens.Namespace, name string) bool {
	return slices.ContainsFunc(f.ImportsIn(n), func(use tokens.Import) bool { return token.EqualFoldASCII(use.Short, name) })
}

func (f *file) isClassReference(i int, n tokens.Namespace) bool {
	after := f.At(f.Next(i))
	if after.Is(token.NamespaceSeparator) {
		return false
	}
	prev := f.Prev(i)
	before := f.At(prev)
	if before.Is(token.NamespaceSeparator) {
		before = f.At(f.Prev(prev))
		if before.Is(token.Identifier) {
			return false
		}
	} else if !n.IsGlobal() || before.In(notClassReferenceBefore) {
		return false
	}
	if before.In(listItemStarts) && after.In(listItemEnds) {
		return false
	}
	return before.Is(token.New) || !after.In(notClassReferenceAfter)
}
