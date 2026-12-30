package csfixer

type switchCaseSpace struct{ onKind }

func (switchCaseSpace) fix(f *file) {
	for _, c := range f.Controls(switchOnly) {
		if d := c.Default; d != nil && f.At(d.Index+1).IsWhitespace() && f.At(d.Index+2).In(colonOrSemicolon) {
			f.Clear(d.Index + 1)
		}
		for _, k := range c.Cases {
			if value := f.PrevNonSpace(k.Open); value != k.Open-1 && !f.At(value).IsComment() {
				f.Clear(value + 1)
			}
		}
	}
}
