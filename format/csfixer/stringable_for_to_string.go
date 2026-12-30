package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type stringableForToString struct{ onAll }

const (
	stringableClass     = "Stringable"
	stringableFolded    = "stringable"
	stringableQualified = token.TextNamespaceSeparator + stringableFolded
)

var (
	implementsOrBody = tokens.SetOf(token.LeftBrace, token.Implements)
	stringableName   = []tokens.Token{tokens.Of(token.NamespaceSeparator), tokens.Name(stringableClass)}
)

func (stringableForToString) fix(f *file) {
	if f.Version < token.PHP80 {
		return
	}
	names := []string{stringableFolded}
	uses := f.SingleImports()
	var inserts []tokens.Slice
	for i := 1; i < f.Len(); i++ {
		switch f.At(i).Kind {
		case token.Namespace:
			names = nil
		case token.Use:
			at := slices.IndexFunc(uses, func(use tokens.Import) bool { return use.Start == i })
			if at >= 0 && token.EqualFoldASCII(strings.TrimPrefix(uses[at].Name, token.TextNamespaceSeparator), stringableClass) {
				names = append(names, token.ToLowerASCII(uses[at].Short))
			}
		case token.Class:
			open := f.NextOf(i, leftBrace)
			if f.hasToString(open) && !f.isStringable(i, open, names) {
				inserts = append(inserts, f.implementStringable(i))
			}
		}
	}
	f.InsertAll(inserts)
}

func (f *file) hasToString(open int) bool {
	for i, end := open+1, f.BlockEnd(open); i < end; i++ {
		switch t := f.At(i); {
		case t.Is(token.LeftBrace):
			i = f.BlockEnd(i)
		case t.Is(token.Function) && f.At(f.Next(i)).IsWord(token.Identifier, token.TextToString):
			return true
		}
	}
	return false
}

// isStringable tells whether a class says that it implements the interface, by its whole name or by one
// of others in lower case.
func (f *file) isStringable(class, open int, names []string) bool {
	var name strings.Builder
	for i := f.Next(f.NextOf(class, implementsOrBody)); i <= open; i = f.Next(i) {
		if i < open && !f.At(i).Is(token.Comma) {
			name.WriteString(token.ToLowerASCII(f.At(i).Text))
			continue
		}
		if is := name.String(); is == stringableQualified || slices.Contains(names, is) {
			return true
		}
		name.Reset()
	}
	return false
}

func (f *file) implementStringable(class int) tokens.Slice {
	space := tokens.Space(oneSpace)
	at := f.NextOf(class, implementsOrBody)
	if f.At(at).Is(token.Implements) {
		return tokens.Slice{Index: f.Next(at), Tokens: slices.Concat(stringableName, []tokens.Token{tokens.Of(token.Comma), space})}
	}
	return tokens.Slice{
		Index:  f.Prev(at) + 1,
		Tokens: slices.Concat([]tokens.Token{space, tokens.Of(token.Implements), space}, stringableName),
	}
}
