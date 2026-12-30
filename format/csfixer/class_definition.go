package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type classDefinition struct {
	onAny
	multiLineExtends, singleItemSingleLine, singleLine, spaceBeforeParenthesis, inlineArguments bool
}

func newClassDefinition(o *options) fixer {
	return classDefinition{
		onAny:                  onAny(tokens.Classy),
		multiLineExtends:       o.flag(optionMultiLineExtendsEachSingleLine, false),
		singleItemSingleLine:   o.flag(optionSingleItemSingleLine, false),
		singleLine:             o.flag(optionSingleLine, false),
		spaceBeforeParenthesis: o.flag(optionSpaceBeforeParenthesis, false),
		inlineArguments:        o.flag(optionInlineConstructorArguments, true),
	}
}

func (r classDefinition) fix(f *file) {
	for i := f.Len() - 4; i > 0; i-- {
		if f.At(i).IsClassy() {
			run := classDefinitionRun{classDefinition: r, file: f}
			run.fixHead(i)
		}
	}
}

type classDefinitionRun struct {
	classDefinition
	*file
}

// inheritance is an extends or implements with the names after it. Its start is None without one.
type inheritance struct {
	start, count int
	multiLine    bool
}

func (h inheritance) exists() bool { return h.start != tokens.None }

var (
	inheritanceStarts = tokens.SetOf(token.Extends, token.Implements)
	inheritanceEnds   = inheritanceStarts.With(token.LeftBrace)
	inheritanceParts  = inheritanceStarts.With(token.Comma)
	argumentsOrClass  = tokens.SetOf(token.RightParen, token.Class)
	commaOrParen      = tokens.SetOf(token.Comma, token.RightParen)
)

func (r classDefinitionRun) fixHead(class int) {
	open := r.NextOf(class, leftBrace)
	extends, implements := inheritance{start: tokens.None}, inheritance{start: tokens.None}
	anonymous := false
	kind := r.At(class).Kind
	if kind != token.Trait {
		extends = r.inheritance(token.Extends, class, open)
	}
	if kind != token.Trait && kind != token.Interface {
		implements = r.inheritance(token.Implements, class, open)
		anonymous = r.IsAnonymousClass(class)
	}
	modifiers := r.ClassModifiers(class)
	start := class
	if anonymous {
		start = r.PrevOf(class, tokens.SetOf(token.New))
	} else {
		for _, m := range [...]int{modifiers.Final, modifiers.Abstract, modifiers.Readonly} {
			if m != tokens.None {
				start = min(start, m)
			}
		}
	}

	if implements.exists() {
		implements.multiLine = r.layOut(implements, open, true)
	}
	if extends.exists() {
		end := open
		if implements.exists() {
			end = implements.start
		}
		extends.multiLine = r.layOut(extends, end, r.multiLineExtends)
	}
	last := extends
	if implements.exists() {
		last = implements
	}
	open = r.spaceBody(class, anonymous && !last.multiLine)
	end := last.start
	if !last.exists() {
		end = r.PrevNonSpace(open)
	}
	if anonymous && !r.inlineArguments {
		end = r.joinUpToArguments(end)
	}
	r.join(start, end)
	if !anonymous {
		r.orderReadonly(modifiers)
	}
}

func (r classDefinitionRun) inheritance(kind token.Kind, class, open int) inheritance {
	start := r.NextOf(class, tokens.SetOf(kind, token.LeftBrace))
	if start == open {
		return inheritance{start: tokens.None}
	}
	h := inheritance{start: start, count: 1}
	end := r.NextOf(start+1, inheritanceEnds)
	if r.At(end).Is(token.LeftBrace) {
		end = r.PrevNonSpace(end)
	}
	for i := start + 1; i < end; i++ {
		t := r.At(i)
		if t.Is(token.Comma) {
			h.count++
		} else if t.HasNewline() {
			h.multiLine = true
		}
	}
	return h
}

// layOut puts the names of an inheritance on one line, or, when it has several and split tells so,
// each on its own. It tells whether they are on several lines then.
func (r classDefinitionRun) layOut(h inheritance, before int, split bool) bool {
	end := r.PrevNonSpace(before)
	if r.singleLine || !h.multiLine || r.singleItemSingleLine && h.count == 1 {
		r.join(h.start, end)
		return false
	}
	if split {
		r.splitNames(h.start, end)
	}
	return true
}

// spaceBody sets the white space before the { of the class at a place, which it gives the place of.
func (r classDefinitionRun) spaceBody(class int, sameLine bool) int {
	open := r.NextOf(class, leftBrace)
	before := r.At(open - 1)
	space := r.Newline
	if sameLine {
		space = oneSpace
	}
	switch {
	case !sameLine && before.HasNewline():
	case !before.IsWhitespace():
		r.Insert(open, tokens.Space(space))
		open++
	case !sameLine || !r.At(r.PrevNonSpace(open-1)).IsComment():
		r.Set(open-1, tokens.Space(space))
	}
	return open
}

// joinUpToArguments joins what is after the arguments of an anonymous class, and gives where those
// start, or the place of the class when it has none.
func (r classDefinitionRun) joinUpToArguments(end int) int {
	for !r.At(end).In(argumentsOrClass) {
		start := r.Prev(end)
		r.join(start, end)
		end = start
	}
	if r.At(end).Is(token.RightParen) {
		return r.BlockStart(end)
	}
	return end
}

// join puts what is from one place up to another on one line, but for comments and attributes that
// are on a line of their own.
func (r classDefinitionRun) join(start, end int) {
	for i := end; i >= start; i-- {
		t, before, after := r.At(i), r.At(i-1), r.At(i+1)
		switch {
		case t.IsWhitespace():
			r.joinSpace(i, before, after)
		case t.Is(token.Comma) && !after.IsWhitespace(),
			r.spaceBeforeParenthesis && t.Is(token.Class) && !after.IsWhitespace():
			r.Insert(i+1, tokens.Space(oneSpace))
		case t.IsComment():
			if !after.IsWhitespace() && !after.IsComment() && !t.HasNewline() {
				r.Insert(i+1, tokens.Space(oneSpace))
			}
			if !before.IsWhitespace() && !before.IsComment() {
				r.Insert(i, tokens.Space(oneSpace))
			}
		}
	}
}

func (r classDefinitionRun) joinSpace(i int, before, after tokens.Token) {
	single := tokens.Space(oneSpace)
	switch {
	case r.At(i).HasNewline() && keepsLineBreak(before, after):
	case before.IsComment():
		if !strings.HasPrefix(before.Text, token.TextLineComment) && before.Text[0] != token.CharHash {
			r.Set(i, single)
		}
	case after.IsComment():
		if !strings.HasPrefix(after.Text, token.TextLineComment) {
			r.Set(i, single)
		}
	case before.Is(token.Class) && after.Is(token.LeftParen):
		if r.spaceBeforeParenthesis {
			r.Set(i, single)
		} else {
			r.Clear(i)
		}
	case !before.Is(token.Comma) && after.In(commaOrParen), before.Is(token.LeftParen):
		r.Clear(i)
	default:
		r.Set(i, single)
	}
}

const attributeEnd = string(rune(token.CharRightBracket))

func keepsLineBreak(before, after tokens.Token) bool {
	return before.Is(tokens.AttributeClose) || after.Is(token.Attribute) ||
		before.IsComment() && strings.HasSuffix(before.Text, attributeEnd) ||
		after.IsComment() && strings.HasPrefix(after.Text, token.TextAttribute) ||
		before.Is(token.DocComment) || after.Is(token.DocComment)
}

func (r classDefinitionRun) splitNames(start, end int) {
	for i := end; i > start; {
		before := r.PrevOf(i, inheritanceParts)
		name := r.Next(before)
		r.join(name, i)
		if !r.HasNewline(before+1, name) {
			r.EnsureSpaceAt(name-1, 1, r.Newline+r.Indent)
		}
		i = before
	}
}

// orderReadonly puts a readonly after a final or abstract.
func (r classDefinitionRun) orderReadonly(m tokens.Modifiers) {
	if m.Readonly == tokens.None {
		return
	}
	for _, other := range [...]int{m.Final, m.Abstract} {
		if other > m.Readonly {
			readonly := r.At(m.Readonly)
			r.Set(m.Readonly, r.At(other))
			r.Set(other, readonly)
			return
		}
	}
}
