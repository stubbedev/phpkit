package tokens

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

type elements struct {
	l     *List
	found []Element
}

func (e *elements) sorted() []Element {
	slices.SortStableFunc(e.found, func(a, b Element) int { return a.Index - b.Index })
	return slices.CompactFunc(e.found, func(a, b Element) bool { return a.Index == b.Index })
}

func (e *elements) add(index, class int, kind ElementKind) {
	e.found = append(e.found, Element{Index: index, Class: class, Kind: kind})
}

// read adds what the class at a place declares, starting after another place, and gives where it ends.
func (e *elements) read(class, i int) int {
	l := e.l
	braces, parens := 0, 0
	for i++; i < len(l.tokens); i++ {
		switch l.tokens[i].Kind {
		case token.Class:
			i = e.nested(i)
			continue
		case token.LeftParen:
			parens++
			continue
		case token.RightParen:
			parens--
			continue
		case token.LeftBrace:
			braces++
			continue
		case token.RightBrace:
			braces--
			if braces == 0 {
				return i
			}
			continue
		}
		if braces != 1 {
			continue
		}
		switch l.tokens[i].Kind {
		case token.Variable:
			if parens == 0 {
				e.add(i, class, ElementProperty)
			}
		case HookOpen:
			i = l.NextOf(i, SetOf(HookClose))
		case token.Attribute:
			i = l.BlockEnd(i)
		case token.Function:
			if name := l.Next(i); !l.tokens[name].Is(token.LeftParen) {
				e.add(i, class, ElementMethod)
				e.promoted(name, class)
			}
		case token.Const:
			e.add(i, class, ElementConst)
		case UseTrait:
			e.add(i, class, ElementTrait)
		case token.Case:
			e.add(i, class, ElementCase)
		}
	}
	return i
}

func (e *elements) nested(class int) int {
	l := e.l
	i := l.Next(class)
	if !l.At(i).Is(token.LeftParen) {
		return e.read(class, class)
	}
	level := 1
	for i++; i < len(l.tokens); i++ {
		switch l.tokens[i].Kind {
		case token.LeftParen:
			level++
		case token.RightParen:
			level--
			if level == 0 {
				return e.read(class, i)
			}
		case token.Class:
			i = e.read(i, i)
		}
	}
	return i
}

var promotedModifiers = Promotions.Or(SetScopes).With(token.Readonly, token.Final)

func (e *elements) promoted(name, class int) {
	l := e.l
	if l.tokens[name].Text != token.TextConstructor {
		return
	}
	open := l.Next(name)
	end := l.BlockEnd(open)
	for i := l.NextOf(open, promotedModifiers); i != None && i < end; i = l.NextOf(i, promotedModifiers) {
		e.add(l.NextOf(i, SetOf(token.Variable)), class, ElementPromoted)
	}
}
