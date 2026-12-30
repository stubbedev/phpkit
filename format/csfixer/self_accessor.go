package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type selfAccessor struct{ onAny }

var (
	beforeOtherName = tokens.ObjectOperators.With(token.Identifier, token.DoubleColon)
	beforeNewClass  = tokens.SetOf(token.InstanceOf, token.New)
	beforeSignature = tokens.SetOf(token.LeftParen, token.Comma, tokens.NullableType, tokens.TypeAlternation, tokens.TypeColon)
)

func (selfAccessor) fix(f *file) {
	for _, n := range f.Namespaces() {
		for i := n.Start; i < n.ScopeEnd; i++ {
			if !f.At(i).In(classOrInterface) || f.IsAnonymousClass(i) {
				continue
			}
			name := f.NextOf(i, tokens.SetOf(token.Identifier))
			open := f.NextOf(name, leftBrace)
			i = f.BlockEnd(open)
			f.useSelf(n.Name, f.At(name).Text, open, i)
		}
	}
}

func (f *file) useSelf(namespace, class string, open, end int) {
	signatureEnd := open
	for i := open; i < end; i++ {
		t := f.At(i)
		switch {
		case f.IsAnonymousClass(i), t.Is(token.Function) && f.IsLambda(i):
			i = f.BlockEnd(f.NextOf(i, leftBrace))
			continue
		case t.Is(token.Fn):
			i = f.Next(f.ArrowFunctionEnd(i))
			continue
		case t.Is(token.Function):
			i = f.NextOf(i, leftParen)
			signatureEnd = f.NextOf(i, bodyOrEnd)
			continue
		case !t.IsWord(token.Identifier, class):
			continue
		}
		after := f.At(f.Next(i))
		start := i
		if f.At(f.Prev(i)).Is(token.NamespaceSeparator) {
			start = f.qualifiedStart(i, namespace)
		}
		if after.Is(token.NamespaceSeparator) || start == tokens.None {
			continue
		}
		before := f.At(f.Prev(start))
		if before.In(beforeOtherName) ||
			!before.In(beforeNewClass) && !after.Is(token.DoubleColon) && (i >= signatureEnd || !before.In(beforeSignature)) {
			continue
		}
		for part := start; part < i; part++ {
			f.ClearMerging(part)
		}
		f.Set(i, tokens.Name(token.TextSelf))
	}
}

// qualifiedStart gives where the whole name starts of which the last part is at a place, or None when
// what is before that part is not the namespace.
func (f *file) qualifiedStart(i int, namespace string) int {
	i = f.Prev(i)
	if namespace == token.TextNone {
		return i
	}
	for _, part := range slices.Backward(strings.Split(namespace, token.TextNamespaceSeparator)) {
		if i = f.Prev(i); !f.At(i).IsWord(token.Identifier, part) {
			return tokens.None
		}
		if i = f.Prev(i); !f.At(i).Is(token.NamespaceSeparator) {
			return tokens.None
		}
	}
	return i
}
