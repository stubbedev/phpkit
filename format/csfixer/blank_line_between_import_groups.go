package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type blankLineBetweenImportGroups struct{ onKind }

func (blankLineBetweenImportGroups) fix(f *file) {
	for _, uses := range slices.Backward(f.usesByNamespace()) {
		next := token.Invalid
		for _, use := range slices.Backward(uses) {
			start := f.Next(use + 1)
			kind := f.At(start).Kind
			if kind != tokens.ConstImport && kind != tokens.FunctionImport {
				kind = token.Class
			}
			if next != token.Invalid && next != kind {
				f.blankLineAfterImport(f.NextOf(start, statementEnds) + 1)
			}
			next = kind
		}
	}
}

// usesByNamespace gives the places of the use statements, together for each namespace.
func (f *file) usesByNamespace() [][]int {
	all := [][]int{nil}
	for i := 0; i < f.Len(); i++ {
		switch f.At(i).Kind {
		case token.Namespace:
			if end := f.NextOf(i, bodyOrEnd); f.At(end).Is(token.LeftBrace) {
				i = end
			}
			all = append(all, nil)
		case token.Use:
			last := len(all) - 1
			all[last] = append(all[last], i)
		}
	}
	return all
}

func (f *file) blankLineAfterImport(i int) {
	for ; i < f.Len()-1; i++ {
		t := f.At(i)
		if !t.IsWhitespace() && !t.IsComment() {
			i--
			break
		}
		if t.HasNewline() {
			break
		}
	}
	f.EnsureSpaceAt(i, 1, f.Newline+f.Newline+f.DetectIndent(i))
}
