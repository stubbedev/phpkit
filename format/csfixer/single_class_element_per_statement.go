package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type singleClassElementPerStatement struct {
	onAny
	constants, properties bool
}

func newSingleClassElementPerStatement(o *options) fixer {
	all := []string{valueConst, valueProperty}
	elements := o.texts(optionElements, all, all)
	return singleClassElementPerStatement{
		onAny:      onAny(tokens.Classy),
		constants:  slices.Contains(elements, valueConst),
		properties: slices.Contains(elements, valueProperty),
	}
}

const breakCharacters = token.TextCRLF

var (
	memberEdges      = tokens.SetOf(token.Semicolon, token.LeftBrace, token.RightBrace)
	propertyEnds     = tokens.SetOf(token.Semicolon, tokens.HookOpen)
	arrayOrParenEnds = tokens.SetOf(token.RightParen, tokens.ArrayBracketClose)
	repeatedParts    = memberModifiers.Without(token.Abstract).Or(memberTypeParts).With(token.Whitespace, token.Invalid)
)

func (r singleClassElementPerStatement) fix(f *file) {
	for _, e := range slices.Backward(f.Elements()) {
		switch {
		case e.Kind == tokens.ElementConst && r.constants, e.Kind == tokens.ElementProperty && r.properties:
		default:
			continue
		}
		if !f.declaresSeveral(e.Index) {
			continue
		}
		start := f.Next(f.PrevOf(e.Index, memberEdges))
		end := f.NextOf(e.Index, semicolon)
		f.splitElements(e.Kind, start, end)
	}
}

func (f *file) declaresSeveral(i int) bool {
	for {
		i = f.Next(i)
		switch t := f.At(i); {
		case t.Is(token.Array):
			i = f.BlockEnd(f.NextOf(i, leftParen))
		case t.Is(tokens.ArrayBracketOpen):
			i = f.BlockEnd(i)
		case t.In(propertyEnds):
			return false
		case t.Is(token.Comma):
			return true
		}
	}
}

func (f *file) splitElements(kind tokens.ElementKind, start, end int) {
	division := token.TextNone
	if space := f.At(start - 1); space.IsWhitespace() {
		division = singleBreak(space.Text)
	}
	for i := end - 1; i > start; i-- {
		t := f.At(i)
		if t.In(arrayOrParenEnds) {
			i = f.BlockStart(i)
			continue
		}
		if !t.Is(token.Comma) {
			continue
		}
		f.Set(i, tokens.Of(token.Semicolon))
		if f.At(i + 1).IsWhitespace() {
			f.Clear(i + 1)
		}
		if division != token.TextNone {
			f.Insert(i+1, tokens.Space(division))
		}
		if kind == tokens.ElementConst {
			f.Insert(i+2, f.constantHead(start)...)
		} else {
			f.Insert(i+2, f.propertyHead(start, end)...)
		}
	}
}

// singleBreak keeps only the first line break of the white space before an element.
func singleBreak(space string) string {
	at := strings.IndexByte(space, token.CharNewline)
	if at < 0 {
		return space
	}
	newline := token.TextNewline
	if at > 0 && space[at-1] == token.CharCarriageReturn {
		newline = token.TextCRLF
	}
	return newline + strings.Trim(space, breakCharacters)
}

func (f *file) constantHead(start int) []tokens.Token {
	name := f.Prev(f.NextOf(start, tokens.SetOf(token.Equals)))
	return slices.DeleteFunc(f.Copy(start, name-1), tokens.Token.IsComment)
}

func (f *file) propertyHead(start, end int) []tokens.Token {
	var head []tokens.Token
	for i := start; i < end-1; i++ {
		t := f.At(i)
		if t.IsComment() {
			continue
		}
		if !t.In(repeatedParts) {
			break
		}
		head = append(head, t)
	}
	return head
}
