package csfixer

type stringLineEnding struct{ onAny }

func (stringLineEnding) fix(f *file) {
	for i := range f.Len() {
		if t := f.At(i); t.In(textContents) {
			f.SetText(i, withNewlines(t.Text, f.Newline))
		}
	}
}
