package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type orderedTraits struct {
	onKind
	compare func(a, b string) int
}

func newOrderedTraits(o *options) fixer {
	return orderedTraits{onKind: onKind(tokens.UseTrait), compare: textOrder(o)}
}

func (r orderedTraits) fix(f *file) {
	var uses []tokens.Span
	for i := 1; i < f.Len(); i++ {
		t := f.At(i)
		if t.IsWhitespace() || t.IsComment() {
			continue
		}
		if !t.Is(tokens.UseTrait) {
			r.sort(f, uses)
			uses = uses[:0]
			continue
		}
		start := f.NextNonSpace(f.Prev(i))
		names := f.traitNames(i)
		i = f.NextOf(i, bodyOrEnd)
		if f.At(i).Is(token.LeftBrace) {
			i = f.BlockEnd(i)
		}
		r.sort(f, names)
		uses = append(uses, tokens.Span{Start: start, End: i})
	}
}

// traitNames gives where the names of the traits are that a use has.
func (f *file) traitNames(use int) []tokens.Span {
	var names []tokens.Span
	inName := false
	for i := use + 1; ; i++ {
		t := f.At(i)
		switch {
		case t.In(nameKinds):
			if !inName {
				names = append(names, tokens.Span{Start: i})
				inName = true
			}
			names[len(names)-1].End = i
		case t.Is(token.Comma):
			inName = false
		case t.In(bodyOrEnd):
			return names
		}
	}
}

// sort puts spans that follow each other in order and leaves what is between them where it is.
func (r orderedTraits) sort(f *file, spans []tokens.Span) {
	if len(spans) < 2 {
		return
	}
	type use struct {
		name string
		span tokens.Span
	}
	uses := make([]use, len(spans))
	for i, s := range spans {
		uses[i] = use{name: f.traitName(s), span: s}
	}
	slices.SortStableFunc(uses, func(a, b use) int { return r.compare(a.name, b.name) })
	start, end := spans[0].Start, spans[len(spans)-1].End
	sorted := make([]tokens.Token, 0, end-start+1)
	for i, u := range uses {
		if i > 0 {
			sorted = append(sorted, f.Copy(spans[i-1].End+1, spans[i].Start-1)...)
		}
		sorted = append(sorted, f.Copy(u.span.Start, u.span.End)...)
	}
	f.Override(start, end, sorted)
}

func (f *file) traitName(s tokens.Span) string {
	var name strings.Builder
	for i := s.Start; i <= s.End && !f.At(i).In(bodyOrEnd); i++ {
		if t := f.At(i); t.In(nameKinds) {
			name.WriteString(t.Text)
		}
	}
	return strings.TrimLeft(name.String(), token.TextNamespaceSeparator)
}
