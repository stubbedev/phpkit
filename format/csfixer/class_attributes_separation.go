package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	valueTraitImport = "trait_import"
	valueOnlyIfMeta  = "only_if_meta"
)

type classAttributesSeparation struct {
	onAny
	spacing map[tokens.ElementKind]string
}

var separatedKinds = map[string]tokens.ElementKind{
	valueConst:       tokens.ElementConst,
	valueMethod:      tokens.ElementMethod,
	valueProperty:    tokens.ElementProperty,
	valueTraitImport: tokens.ElementTrait,
	valueCase:        tokens.ElementCase,
}

func newClassAttributesSeparation(o *options) fixer {
	r := classAttributesSeparation{onAny: onAny(tokens.Classy), spacing: map[tokens.ElementKind]string{
		tokens.ElementConst:    valueOne,
		tokens.ElementMethod:   valueOne,
		tokens.ElementProperty: valueOne,
		tokens.ElementTrait:    valueNone,
		tokens.ElementCase:     valueNone,
	}}
	given := o.table(optionElements)
	if given == nil {
		return r
	}
	r.spacing = make(map[tokens.ElementKind]string, len(given))
	spacings := []string{valueNone, valueOne, valueOnlyIfMeta}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		kind, known := separatedKinds[name]
		spacing, isText := given[name].(string)
		if !known || !isText || !slices.Contains(spacings, spacing) {
			o.refuse(optionIs, name, given[name])
			continue
		}
		r.spacing[kind] = spacing
	}
	return r
}

// separatedClass is a class with some of its elements, from the last to the first.
type separatedClass struct {
	index, open, end int
	elements         []separatedElement
}

type separatedElement struct {
	kind       tokens.ElementKind
	start, end int
}

func (r classAttributesSeparation) fix(f *file) {
	run := separationRun{classAttributesSeparation: r, file: f}
	c := separatedClass{index: tokens.None}
	for _, e := range slices.Backward(f.Elements()) {
		if e.Class != c.index {
			run.separate(c)
			open := f.NextOf(e.Class, leftBrace)
			c = separatedClass{index: e.Class, open: open, end: f.BlockEnd(open)}
		}
		c.elements = append(c.elements, separatedElement{
			kind: e.Kind, start: f.elementStart(e.Index, c.open), end: f.elementEnd(e),
		})
	}
	run.separate(c)
}

type separationRun struct {
	classAttributesSeparation
	*file
}

func (r separationRun) separate(c separatedClass) {
	if len(c.elements) == 0 {
		return
	}
	last := c.elements[0]
	if _, wanted := r.spacing[last.kind]; wanted && r.NextNonSpace(last.end) == c.end {
		r.setLineBreaks(last.end, c.end, 1)
	}
	for i, e := range c.elements {
		if _, wanted := r.spacing[e.kind]; wanted {
			r.separateFromAbove(c, i)
		}
	}
}

func breaksIn(t tokens.Token) int {
	return strings.Count(t.Text, token.TextNewline)
}

func (r separationRun) separateFromAbove(c separatedClass, i int) {
	start := c.elements[i].start
	aboveEnd := 0
	if i+1 < len(c.elements) {
		aboveEnd = c.elements[i+1].end
	}
	above := r.PrevNonSpace(start)
	switch {
	case above == c.open:
		r.setLineBreaks(above, start, 1)
	case r.At(above).Is(token.Comment) && above != aboveEnd:
		r.separateFromComment(c.open, above, start, aboveEnd)
	case r.At(above).In(documentation):
		r.setLineBreaks(above, start, 1)
		first := r.commentsStart(above, aboveEnd)
		before := r.PrevNonSpace(first)
		breaks := 2
		if before == c.open {
			breaks = 1
		}
		r.setLineBreaks(before, first, breaks)
	default:
		r.setLineBreaks(above, start, r.wantedBreaks(c, i))
	}
}

func (r separationRun) separateFromComment(open, comment, start, aboveEnd int) {
	before, after := r.spaceBreaks(comment-1), r.spaceBreaks(comment+1)
	if after > 1 || start-comment != 1 && before == 0 && after == 0 {
		r.setLineBreaks(comment, start, 2)
		return
	}
	r.setLineBreaks(comment, start, 1)
	first := r.commentsStart(comment, aboveEnd)
	above := r.PrevNonSpace(first)
	if above != open {
		r.setLineBreaks(above, first, 2)
	} else if r.spaceBreaks(above-1) > 0 {
		r.setLineBreaks(above, first, 1)
	}
}

func (r separationRun) spaceBreaks(i int) int {
	if t := r.At(i); t.IsWhitespace() {
		return breaksIn(t)
	}
	return 0
}

var documentation = tokens.SetOf(token.DocComment, tokens.AttributeClose)

func (r separationRun) wantedBreaks(c separatedClass, i int) int {
	e := c.elements[i]
	switch r.spacing[e.kind] {
	case valueOne:
		return 2
	case valueNone:
		if i+1 == len(c.elements) || c.elements[i+1].kind != e.kind {
			return 2
		}
		e = c.elements[i+1]
	}
	if r.At(r.PrevNonSpace(e.start)).In(documentation) {
		return 2
	}
	return 1
}

func (r separationRun) setLineBreaks(after, before, want int) {
	start := after + 1
	if start == before {
		r.Insert(start, tokens.Space(strings.Repeat(r.Newline, want)))
		return
	}
	have := 0
	for i := start; i < before; i++ {
		have += breaksIn(r.At(i))
	}
	text := r.At(start).Text
	switch {
	case have < want:
		r.Set(start, tokens.Space(strings.Repeat(r.Newline, want-have)+text))
	case have > want && before-start == 1:
		r.Set(start, tokens.Space(withoutBreaks(text, have-want)))
	}
}

// withoutBreaks takes the first line breaks out of a text.
func withoutBreaks(text string, breaks int) string {
	var out strings.Builder
	for ; breaks > 0; breaks-- {
		line, rest, _ := strings.Cut(text, token.TextNewline)
		out.WriteString(strings.TrimSuffix(line, carriageReturn))
		text = rest
	}
	out.WriteString(text)
	return out.String()
}

const carriageReturn = string(rune(token.CharCarriageReturn))

// commentsStart gives the place of the first of the comments and attributes that belong to an element.
func (f *file) commentsStart(start, aboveEnd int) int {
	for i := start; i > aboveEnd; i-- {
		t := f.At(i)
		switch {
		case t.Is(tokens.AttributeClose):
			i = f.BlockStart(i)
			start = i
		case t.IsComment():
			start = i
		case !t.IsWhitespace(), breaksIn(t) > 1:
			return start
		}
	}
	return start
}

var elementHeadParts = memberModifiers.Or(memberTypeParts)

func (f *file) elementStart(i, open int) int {
	for i > open {
		before := f.Prev(i)
		if !f.At(before).In(elementHeadParts) {
			break
		}
		i = before
	}
	return i
}

func (f *file) elementEnd(e tokens.Element) int {
	end := f.declarationEnd(e)
	for i := e.Index + 1; i < end; i++ {
		if f.At(i).HasNewline() {
			return end
		}
	}
	last := end
	for {
		t := f.At(last + 1)
		if t.HasNewline() || !t.IsComment() && !t.IsWhitespace() || !f.Has(last+1) {
			break
		}
		last++
	}
	if f.At(last).IsWhitespace() {
		return f.PrevNonSpace(last)
	}
	return last
}

func (f *file) declarationEnd(e tokens.Element) int {
	body := leftBrace
	semicolon := semicolon
	switch {
	case e.Kind == tokens.ElementMethod && !f.At(e.Class).Is(token.Interface):
		if f.MethodModifiers(e.Index).Abstract != tokens.None {
			return f.NextOf(e.Index, semicolon)
		}
		return f.BlockEnd(f.NextOf(e.Index, body))
	case e.Kind == tokens.ElementTrait:
		if end := f.NextOf(e.Index, bodyOrEnd); f.At(end).Is(token.Semicolon) {
			return end
		}
		return f.BlockEnd(f.NextOf(e.Index, body))
	case e.Kind == tokens.ElementProperty:
		end := f.NextOf(e.Index, propertyEnds)
		if f.At(end).Is(tokens.HookOpen) {
			return f.BlockEnd(end)
		}
		return end
	default:
		return f.NextOf(e.Index, bodyOrEnd)
	}
}
