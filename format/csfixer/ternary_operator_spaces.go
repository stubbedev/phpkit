package csfixer

import "github.com/stubbedev/phpkit/token"

type ternaryOperatorSpaces struct{ onAll }

func (ternaryOperatorSpaces) fix(f *file) {
	switchColons := f.SwitchColons()
	for i := f.Len() - 1; i >= 0; i-- {
		switch f.At(i).Kind {
		case token.Question:
			if f.At(f.NextNonSpace(i)).Is(token.Colon) {
				f.EnsureSpaceAt(i+1, 0, token.TextNone)
			} else {
				f.putOneSpace(i+1, i+1, i)
			}
			f.putOneSpace(i-1, i, i-2)
		case token.Colon:
			if f.isOtherColon(i, switchColons) {
				continue
			}
			f.putOneSpace(i+1, i+1, i)
			if !f.At(f.PrevNonSpace(i)).Is(token.Question) {
				f.putOneSpace(i-1, i, i-2)
			}
		}
	}
}

// isOtherColon tells whether the colon at a place is one of a switch, of the alternative syntax or of a
// label, and not that of an operator.
func (f *file) isOtherColon(i int, switchColons map[int]bool) bool {
	return switchColons[i] || f.IsAlternativeColon(i) || f.IsLabelColon(i)
}
