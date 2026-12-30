package csfixer

import "github.com/stubbedev/phpkit/token"

// cleanNamespace is about names with white space or comments in them, which PHP reads only before 8.0.
type cleanNamespace struct{ onKind }

func (cleanNamespace) fix(f *file) {
	if f.Version >= token.PHP80 {
		return
	}
	for i := 0; i < f.Len(); i++ {
		if !f.At(i).Is(token.NamespaceSeparator) {
			continue
		}
		start := i
		if before := f.Prev(i); f.At(before).Is(token.Identifier) {
			start = before
		}
		end := i
		for next := i; f.At(next).In(nameKinds); next = f.Next(next) {
			end = next
		}
		for at := start; at < end; at++ {
			if t := f.At(at); t.IsWhitespace() || t.IsComment() {
				f.Clear(at)
			}
		}
		i = end + 1
	}
}
