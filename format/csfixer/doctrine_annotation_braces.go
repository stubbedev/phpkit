package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/token"
)

type doctrineAnnotationBraces struct {
	doctrineAnnotations
	with bool
}

func newDoctrineAnnotationBraces(o *options) fixer {
	syntax := o.choice(optionSyntax, valueWithoutBraces, valueWithBraces, valueWithoutBraces)
	return doctrineAnnotationBraces{newDoctrineAnnotations(o), syntax == valueWithBraces}
}

func (r doctrineAnnotationBraces) fix(f *file) {
	if r.with {
		r.each(f, addDoctrineBraces)
		return
	}
	r.each(f, removeDoctrineBraces)
}

func addDoctrineBraces(l doctrineTokens) doctrineTokens {
	for i := 0; i < len(l); i++ {
		if l[i].kind == doctrineAt && !l.is(l.next(i+1), doctrineOpenParen) {
			l = slices.Insert(l, i+2, doctrineToken{doctrineOpenParen, token.LeftParen.Text()},
				doctrineToken{doctrineCloseParen, token.RightParen.Text()})
		}
	}
	return l
}

func removeDoctrineBraces(l doctrineTokens) doctrineTokens {
	for i := range l {
		if l[i].kind != doctrineAt {
			continue
		}
		open := l.next(i + 1)
		if !l.is(open, doctrineOpenParen) {
			continue
		}
		if end := l.next(open); l.is(end, doctrineCloseParen) {
			for part := i + 2; part <= end; part++ {
				l[part].text = token.TextNone
			}
		}
	}
	return l
}
