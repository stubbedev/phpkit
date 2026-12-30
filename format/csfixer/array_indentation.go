package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type arrayIndentation struct{ onAny }

var (
	arrayWords     = tokens.SetOf(token.Array, token.List)
	arrayBrackets  = tokens.SetOf(tokens.ArrayBracketOpen, tokens.DestructuringOpen)
	itemBlockStart = arrayBrackets.With(token.LeftParen, token.LeftBrace)
)

// arrayScope is an array, or an item of one, that the lines at a place are in.
type arrayScope struct {
	item bool
	end  int
	// was is the indent that the lines have that the scope starts on, and now the one that an item gets.
	was, now string
}

type arrayIndenter struct {
	*file
	scopes []arrayScope
	// lineIndent is the indent of the line, and was and now that of the last line of an array.
	lineIndent, was, now string
}

func (arrayIndentation) fix(f *file) {
	r := arrayIndenter{file: f}
	for i := range f.Len() {
		r.visit(i)
	}
}

func (r *arrayIndenter) visit(i int) {
	t := r.At(i)
	switch {
	case t.IsComment():
		return
	case t.In(arrayBrackets), t.Is(token.LeftParen) && r.At(r.Prev(i)).In(arrayWords):
		r.scopes = append(r.scopes, arrayScope{end: r.BlockEnd(i), was: r.lineIndent})
		return
	case r.HasLineBreak(i):
		r.lineIndent = tokens.TrailingIndent(r.LineBreakText(i))
	}
	if len(r.scopes) == 0 {
		return
	}
	scope := r.scopes[len(r.scopes)-1]
	switch {
	case t.IsWhitespace():
		if tokens.Newlines(t.Text) > 0 {
			r.indent(i, scope)
		}
	case i == scope.end:
		for len(r.scopes) > 0 && r.scopes[len(r.scopes)-1].end == i {
			r.scopes = r.scopes[:len(r.scopes)-1]
		}
	case !scope.item && !t.Is(token.Comma):
		if end := r.itemEnd(i, scope.end); end != i {
			r.scopes = append(r.scopes, arrayScope{item: true, end: end, was: r.was, now: r.now})
		}
	}
}

func (r *arrayIndenter) indent(i int, scope arrayScope) {
	space := r.At(i).Text
	if scope.item {
		space = swapLastIndent(space, scope.was, scope.now, atLastLine)
	} else {
		indent := scope.was
		if r.startsItem(i, scope.end) {
			indent += r.Indent
		}
		r.was = tokens.TrailingIndent(space)
		space = setLastIndent(space, indent)
		r.now = tokens.TrailingIndent(space)
	}
	r.SetText(i, space)
	r.lineIndent = tokens.TrailingIndent(space)
}

// startsItem tells whether the line that starts at a place has more in it than the end of the array.
func (r *arrayIndenter) startsItem(i, end int) bool {
	for i++; i < end; i++ {
		t := r.At(i)
		if t.IsWhitespace() {
			if tokens.Newlines(t.Text) > 0 {
				return true
			}
		} else if !t.IsComment() {
			return true
		}
	}
	return false
}

func (r *arrayIndenter) itemEnd(i, arrayEnd int) int {
	for i++; i < arrayEnd; i++ {
		t := r.At(i)
		if t.In(itemBlockStart) {
			i = r.BlockEnd(i)
		} else if t.Is(token.Comma) {
			return r.Prev(i)
		}
	}
	return r.Prev(arrayEnd)
}
