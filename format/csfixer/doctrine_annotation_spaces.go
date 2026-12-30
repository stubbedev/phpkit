package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// spacing is what to do with the space on one side of an operator.
type spacing uint8

const (
	spacingKept spacing = iota
	spacingAdded
	spacingRemoved
)

func (o *options) spacing(name string, otherwise bool) spacing {
	if v, ok := o.value(name); ok && v == nil {
		return spacingKept
	}
	if o.flag(name, otherwise) {
		return spacingAdded
	}
	return spacingRemoved
}

type assignmentSpacing struct {
	before, after spacing
}

type doctrineAnnotationSpaces struct {
	doctrineAnnotations
	parentheses, commas                bool
	argument, arrayEquals, arrayColons assignmentSpacing
}

func newDoctrineAnnotationSpaces(o *options) fixer {
	return doctrineAnnotationSpaces{
		doctrineAnnotations: newDoctrineAnnotations(o),
		parentheses:         o.flag(optionAroundParentheses, true),
		commas:              o.flag(optionAroundCommas, true),
		argument: assignmentSpacing{
			before: o.spacing(optionBeforeArgumentAssignments, false),
			after:  o.spacing(optionAfterArgumentAssignments, false),
		},
		arrayEquals: assignmentSpacing{
			before: o.spacing(optionBeforeArrayAssignmentsEquals, true),
			after:  o.spacing(optionAfterArrayAssignmentsEquals, true),
		},
		arrayColons: assignmentSpacing{
			before: o.spacing(optionBeforeArrayAssignmentsColon, true),
			after:  o.spacing(optionAfterArrayAssignmentsColon, true),
		},
	}
}

func (r doctrineAnnotationSpaces) fix(f *file) {
	r.each(f, func(l doctrineTokens) doctrineTokens {
		if r.parentheses {
			l.trimParentheses()
		}
		if r.commas {
			l = l.spaceCommas()
		}
		return r.spaceOperators(l)
	})
}

func (l doctrineTokens) clearText(i int) {
	if l.is(i, doctrineText) {
		l[i].text = token.TextNone
	}
}

func (l doctrineTokens) trimParentheses() {
	end := tokens.None
	for i := range l {
		switch {
		case end == tokens.None:
			if l[i].kind == doctrineAt {
				end = l.annotationEnd(i)
			}
		case i == end+1:
			end = tokens.None
		case l[i].kind == doctrineOpenParen:
			l.clearText(i - 1)
			l.clearSpace(i + 1)
		case l[i].kind == doctrineCloseParen:
			l.clearSpace(i - 1)
		}
	}
}

// clearSpace clears text that is on one line.
func (l doctrineTokens) clearSpace(i int) {
	if i < len(l) && !l[i].hasNewline() {
		l.clearText(i)
	}
}

// spaceCommas looks for the end of an annotation where it was before spaces were put in, as the tool does.
func (l doctrineTokens) spaceCommas() doctrineTokens {
	end := tokens.None
	for i := 0; i < len(l); i++ {
		switch {
		case end == tokens.None:
			if l[i].kind == doctrineAt {
				end = l.annotationEnd(i)
			}
		case i == end:
			end = tokens.None
		case l[i].kind == doctrineComma:
			l.clearText(i - 1)
			if i < len(l)-1 && !startsWithSpace(l[i+1].text) {
				l = slices.Insert(l, i+1, doctrineToken{text: oneSpace})
			}
		}
	}
	return l
}

func (r doctrineAnnotationSpaces) spaceOperators(l doctrineTokens) doctrineTokens {
	var ends []doctrineKind
	for i := 0; i < len(l); i++ {
		end := doctrineText
		if len(ends) > 0 {
			end = ends[len(ends)-1]
		}
		switch kind := l[i].kind; {
		case len(ends) > 0 && kind == end:
			ends = ends[:len(ends)-1]
		case kind == doctrineAt:
			ends = append(ends, doctrineCloseParen)
		case kind == doctrineOpenBrace:
			ends = append(ends, doctrineCloseBrace)
		case end == doctrineCloseParen && kind == doctrineEquals:
			l = l.space(i, r.argument)
		case end == doctrineCloseBrace && kind == doctrineEquals:
			l = l.space(i, r.arrayEquals)
		case end == doctrineCloseBrace && kind == doctrineColon:
			l = l.space(i, r.arrayColons)
		}
	}
	return l
}

func (l doctrineTokens) space(operator int, s assignmentSpacing) doctrineTokens {
	return l.spaceAt(operator+1, operator+1, s.after).spaceAt(operator-1, operator, s.before)
}

// spaceAt changes the text at a place, or puts a space in at another when there is no text.
func (l doctrineTokens) spaceAt(i, insert int, s spacing) doctrineTokens {
	switch {
	case s == spacingAdded && l.is(i, doctrineText):
		l[i].text = oneSpace
	case s == spacingAdded:
		return slices.Insert(l, insert, doctrineToken{text: oneSpace})
	case s == spacingRemoved:
		l.clearText(i)
	}
	return l
}

func startsWithSpace(text string) bool {
	return text != token.TextNone && docs.IsSpaceAt(text, 0)
}
