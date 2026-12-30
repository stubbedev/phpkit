package csfixer

import "github.com/stubbedev/phpkit/token"

type doctrineAnnotationArrayAssignment struct {
	doctrineAnnotations
	operator string
}

func newDoctrineAnnotationArrayAssignment(o *options) fixer {
	equals := token.Equals.Text()
	return doctrineAnnotationArrayAssignment{
		newDoctrineAnnotations(o), o.choice(optionOperator, equals, equals, token.Colon.Text()),
	}
}

func (r doctrineAnnotationArrayAssignment) fix(f *file) {
	r.each(f, func(l doctrineTokens) doctrineTokens {
		var open []doctrineKind
		for i, t := range l {
			switch {
			case t.opens():
				open = append(open, t.kind)
			case len(open) == 0:
			case t.closes():
				open = open[:len(open)-1]
			case open[len(open)-1] == doctrineOpenBrace && (t.kind == doctrineEquals || t.kind == doctrineColon):
				l[i].text = r.operator
			}
		}
		return l
	})
}
