package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

var (
	// unknownVariables are what may use a variable without its name.
	unknownVariables  = inclusions.With(tokens.DynamicVarOpen, token.Eval, token.Global)
	assignmentEdges   = tokens.SetOf(token.Equals, token.Semicolon, token.LeftBrace, token.RightBrace, token.OpenTag, token.OpenTagWithEcho)
	beforeAssignment  = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace)
	anonymousClassEnd = nameKinds.Or(inheritanceParts)
	varTags           = []string{docs.TagVar, psalmPrefix + docs.TagVar, phpstanPrefix + docs.TagVar}
)

type returnAssignment struct {
	onAll
	skipNamed bool
}

func newReturnAssignment(o *options) fixer {
	return returnAssignment{
		onAll:     onAll{token.Function, token.Return, token.Variable},
		skipNamed: o.flag(optionSkipNamedVarTags, false),
	}
}

func (r returnAssignment) fix(f *file) {
	for i := 1; i < f.Len(); i++ {
		if !f.At(i).Is(token.Function) || f.At(f.Next(i)).Is(tokens.ReturnRef) {
			continue
		}
		open := f.NextOf(i, bodyOrEnd)
		if f.At(open).Is(token.Semicolon) {
			i = open - 1
			continue
		}
		body := returningFunction{file: f, start: i, open: open, end: f.BlockEnd(open)}
		for {
			added := r.fixFunction(body)
			if added == 0 {
				break
			}
			body.end += added
		}
		i = body.end
	}
}

// returningFunction is a function: the places of its keyword and of the braces of its body.
type returningFunction struct {
	*file
	start, open, end int
}

// fixFunction returns what is assigned to a variable that is returned right after, also in the functions
// within, and gives how many tokens it put in.
func (r returnAssignment) fixFunction(b returningFunction) int {
	inserted := 0
	unclear := b.At(b.Next(b.start)).Is(tokens.ReturnRef)
	for i := b.start + 1; i < b.open && !unclear; i++ {
		unclear = b.At(i).IsAmpersand()
	}
	var returns []int
	for i := b.open + 1; i < b.end; i++ {
		if b.At(i).Is(token.Function) {
			open := b.NextOf(i, bodyOrEnd)
			if b.At(open).Is(token.Semicolon) {
				i = open - 1
				continue
			}
			end := b.BlockEnd(open)
			added := r.fixFunction(returningFunction{file: b.file, start: i, open: open, end: end})
			i = end + added
			b.end += added
			inserted += added
		}
		switch {
		case unclear:
		case b.At(i).Is(token.Return):
			returns = append(returns, i)
		default:
			unclear = b.sharesVariables(i)
		}
	}
	if unclear {
		return inserted
	}
	for _, i := range slices.Backward(returns) {
		if a, ok := b.assignmentBefore(i); ok && (!r.skipNamed || !b.hasNamedVar(a.variable)) && !b.usedAfterTry(a.returned) {
			inserted += b.returnAssigned(a)
		}
	}
	return inserted
}

// sharesVariables tells whether the token at a place may give another access to the variables of a
// function.
func (f *file) sharesVariables(i int) bool {
	switch t := f.At(i); {
	case t.IsAmpersand(), t.In(unknownVariables):
		return true
	case t.Is(token.Static):
		return !f.At(f.Next(i)).Is(token.Function)
	case t.Is(token.Dollar):
		return f.At(f.Next(i)).Is(token.Variable)
	default:
		return f.IsSuperGlobal(i)
	}
}

// returnedAssignment has the places of a variable, of the = after it, and of the return of the variable
// with what ends that.
type returnedAssignment struct {
	variable, operator, keyword, returned, end int
}

func (f *file) assignmentBefore(keyword int) (returnedAssignment, bool) {
	a := returnedAssignment{keyword: keyword, returned: f.Next(keyword)}
	a.end = f.Next(a.returned)
	last := f.Prev(keyword)
	if !f.At(a.returned).Is(token.Variable) || !f.At(a.end).In(statementEnds) || !f.At(last).Is(token.Semicolon) {
		return a, false
	}
	for closing := f.Prev(last); f.At(closing).Is(token.RightParen); closing = f.Prev(last) {
		last = f.BlockStart(closing)
	}
	a.operator = f.PrevOf(last, assignmentEdges)
	if f.At(a.operator).Is(token.RightBrace) {
		a.operator = f.Prev(f.expressionOfBody(f.BlockStart(a.operator)))
	}
	a.variable = f.Prev(a.operator)
	return a, f.At(a.operator).Is(token.Equals) && f.At(a.variable).IsWord(token.Variable, f.At(a.returned).Text) &&
		f.At(f.Prev(a.variable)).In(beforeAssignment)
}

// expressionOfBody gives where the closure, the anonymous class or the match starts whose body opens at a
// place, or None when it is something else.
func (f *file) expressionOfBody(open int) int {
	before := f.Prev(open)
	if f.At(before).Is(token.RightParen) {
		if start := f.closureStart(before); start != tokens.None {
			return start
		}
	}
	class := before
	for f.At(class).In(anonymousClassEnd) {
		class = f.Prev(class)
	}
	if f.At(class).Is(token.RightParen) {
		class = f.Prev(f.BlockStart(class))
	}
	if f.IsAnonymousClass(class) {
		return f.PrevOf(class, tokens.SetOf(token.New))
	}
	if f.At(before).Is(token.RightParen) {
		if keyword := f.Prev(f.BlockStart(before)); f.At(keyword).Is(token.Match) {
			return keyword
		}
	}
	return tokens.None
}

// closureStart gives the first token of the closure whose head ends with the parenthesis at a place.
func (f *file) closureStart(closing int) int {
	i := f.Prev(f.BlockStart(closing))
	if f.At(i).Is(tokens.UseLambda) {
		i = f.Prev(f.BlockStart(f.PrevOf(i, tokens.SetOf(token.RightParen))))
	}
	if f.At(i).Is(tokens.ReturnRef) {
		i = f.Prev(i)
	}
	if !f.At(i).Is(token.Function) {
		return tokens.None
	}
	if static := f.Prev(i); f.At(static).Is(token.Static) {
		return static
	}
	return i
}

// hasNamedVar tells whether the last docblock in the function before a place names a variable.
func (b returningFunction) hasNamedVar(variable int) bool {
	doc := b.PrevOf(variable, tokens.SetOf(token.DocComment))
	return doc > b.open && slices.ContainsFunc(docs.Parse(b.At(doc).Text).Tagged(varTags...), func(a *docs.Annotation) bool {
		return a.Variable() != token.TextNone
	})
}

// usedAfterTry tells whether a catch or the finally of the try before a place has the variable there.
func (b returningFunction) usedAfterTry(variable int) bool {
	try := b.PrevOf(variable, tokens.SetOf(token.Try))
	if try <= b.open {
		return false
	}
	next := b.Next(b.BlockEnd(b.NextOf(try, leftBrace)))
	for ; b.At(next).Is(token.Catch); next = b.Next(b.BlockEnd(b.NextOf(next, leftBrace))) {
		open := b.NextOf(next, leftBrace)
		if b.BlockEnd(open) >= b.end {
			return false
		}
		if b.hasToken(open, b.At(variable)) {
			return true
		}
	}
	return b.At(next).Is(token.Finally) && next < b.end && b.hasToken(b.NextOf(next, leftBrace), b.At(variable))
}

// hasToken tells whether a token is in the block that opens at a place.
func (f *file) hasToken(open int, t tokens.Token) bool {
	end := f.BlockEnd(open)
	for i := open + 1; i < end; i++ {
		if f.At(i) == t {
			return true
		}
	}
	return false
}

// returnAssigned makes the assignment a return and takes out the one after it.
func (f *file) returnAssigned(a returnedAssignment) int {
	indent := f.At(a.variable - 1)
	if f.At(a.end).Is(token.Semicolon) {
		f.ClearMerging(a.end)
	}
	f.clearStatement(a.keyword, a.end-1)
	if space := f.At(a.keyword - 1); space.IsWhitespace() {
		_, last, found := strings.CutLast(space.Text, token.TextNewline)
		if found {
			f.Set(a.keyword-1, tokens.Space(token.TextNewline+last))
		} else {
			f.Set(a.keyword-1, tokens.Space(oneSpace))
		}
	}
	f.clearStatement(a.variable, a.operator)
	f.Insert(a.variable, tokens.Of(token.Return))
	if indent.IsWhitespace() && f.At(a.variable-1).IsWhitespace() {
		f.Set(a.variable-1, tokens.Space(indent.Text))
	}
	inserted := 1
	if next := f.NextNonEmpty(a.variable); !f.At(next).IsWhitespace() {
		f.Insert(next, tokens.Space(oneSpace))
		inserted++
	}
	return inserted
}

// clearStatement clears what is no comment, nor white space after one, from one place up to and with another.
func (f *file) clearStatement(start, end int) {
	for i := start; i <= end; i++ {
		t := f.At(i)
		if t.IsComment() || t.IsWhitespace() && f.At(f.PrevNonSpace(i)).IsComment() {
			continue
		}
		f.ClearMerging(i)
	}
}
