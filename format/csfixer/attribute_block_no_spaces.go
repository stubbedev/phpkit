package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type attributeBlockNoSpaces struct{ onKind }

func (attributeBlockNoSpaces) fix(f *file) {
	attribute := tokens.SetOf(token.Attribute)
	for i := f.NextOf(0, attribute); i != tokens.None; i = f.NextOf(i, attribute) {
		open := i
		i = f.BlockEnd(open)
		before := f.Prev(i)
		if !f.isOnlySpace(before+1, i-1) {
			continue
		}
		if first := f.Next(open); f.isOnlySpace(open+1, first-1) {
			f.ClearRange(open+1, first-1)
		}
		f.ClearRange(before+1, i-1)
	}
}

func (f *file) isOnlySpace(start, end int) bool {
	for i := start; i <= end; i++ {
		if !f.At(i).IsWhitespace() {
			return false
		}
	}
	return true
}
