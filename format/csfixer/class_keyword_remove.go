package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type classKeywordRemove struct{ onKind }

var relativeClasses = map[string]bool{token.TextSelf: true, token.TextParent: true}

func (classKeywordRemove) fix(f *file) {
	imports := f.Imports()
	for i := f.Len() - 1; i > 0; i-- {
		if !f.At(i).Is(tokens.ClassConstant) {
			continue
		}
		last := f.Prev(f.Prev(i))
		if t := f.At(last); !t.Is(token.Identifier) || relativeClasses[token.ToLowerASCII(t.Text)] {
			continue
		}
		start := f.Next(f.PrevNotOf(last, nameKinds))
		if f.At(f.Prev(start)).Is(tokens.NamespaceOperator) {
			continue
		}
		name := f.importedClass(f.Text(start, last), start, imports)
		for at := start; at <= i; at++ {
			if t := f.At(at); !t.IsComment() && (!t.IsWhitespace() || !t.HasNewline()) {
				f.Clear(at)
			}
		}
		f.Insert(start, tokens.Token{Kind: token.ConstantString, Text: singleQuoteText + name + singleQuoteText})
	}
}

// importedClass gives the whole name of a class that is written at a place.
func (f *file) importedClass(name string, at int, imports []tokens.Import) string {
	if whole, ok := strings.CutPrefix(name, token.TextNamespaceSeparator); ok {
		return whole
	}
	n, _ := f.NamespaceAt(at)
	first, _, _ := strings.Cut(name, token.TextNamespaceSeparator)
	for _, use := range imports {
		if use.Kind == tokens.ImportClass && n.Contains(use.Start) && token.EqualFoldASCII(use.Short, first) {
			return strings.TrimPrefix(use.Name, token.TextNamespaceSeparator) + name[len(first):]
		}
	}
	return strings.TrimPrefix(n.Name+token.TextNamespaceSeparator+name, token.TextNamespaceSeparator)
}
