package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var classConstant = tokens.Of(token.Class).WithKind(tokens.ClassConstant)

// clearQualifier clears the \ before a name.
func (f *file) clearQualifier(name int) {
	if before := f.Prev(name); f.At(before).Is(token.NamespaceSeparator) {
		f.Clear(before)
	}
}

// clearParentheses clears a pair of parentheses and what is between them, but no comments.
func (f *file) clearParentheses(open int) {
	for i := f.BlockEnd(open); i >= open; i-- {
		if !f.At(i).In(spaceOrComment) {
			f.ClearMerging(i)
		}
	}
}
