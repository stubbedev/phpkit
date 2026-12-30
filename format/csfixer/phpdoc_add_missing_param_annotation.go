package csfixer

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	docParamStart = asteriskText + oneSpace + phpdoc.TextTagMark + docs.TagParam + oneSpace
	orNull        = token.TextNull + phpdoc.TextUnion
)

type phpdocAddMissingParam struct {
	onKind
	onlyUntyped bool
}

func newPhpdocAddMissingParam(o *options) fixer {
	return phpdocAddMissingParam{onKind: onDoc, onlyUntyped: o.flag(optionOnlyUntyped, true)}
}

func (r phpdocAddMissingParam) fix(f *file) {
	for i := 0; i < f.Len(); i++ {
		doc := f.At(i)
		if !doc.Is(token.DocComment) || containsFold(doc.Text, tagInheritdoc) || !doc.HasNewline() {
			continue
		}
		at := i
		i = f.Next(i)
		for f.At(i).In(methodModifiers) {
			i = f.Next(i)
		}
		if i == tokens.None {
			return
		}
		if !f.At(i).Is(token.Function) {
			continue
		}
		if parameters := r.documentable(f, i); len(parameters) > 0 {
			f.SetText(at, withParameters(doc.Text, parameters, f.Newline))
		}
		i = f.BlockEnd(f.NextOf(i, leftParen))
	}
}

type docParameter struct{ name, of string }

// documentable gives the parameters of a function to document, with the type for each.
func (r phpdocAddMissingParam) documentable(f *file, function int) []docParameter {
	var all []docParameter
	for _, p := range f.Parameters(function) {
		of := f.parameterType(p)
		if r.onlyUntyped && of != token.TextNone {
			continue
		}
		if of == token.TextNone {
			of = token.TextMixed
		}
		if token.EqualFoldASCII(p.Default, token.TextNull) && !strings.HasPrefix(of, nullableMark) {
			of = orNull + of
		}
		all = append(all, docParameter{p.Name, of})
	}
	return all
}

// parameterType gives the type of a parameter as a docblock has it, or nothing when it has none.
func (f *file) parameterType(p tokens.Parameter) string {
	of := token.TextNone
	if p.Type != nil {
		of = p.Type.Name
		if f.At(p.Type.Start).Is(tokens.NullableType) {
			of = nullableMark + of
		}
	}
	switch {
	case !f.At(f.Prev(p.Index)).Is(token.Ellipsis):
		return of
	case of == token.TextNone:
		return token.TextArray
	default:
		return of + arraySuffix
	}
}

// withParameters adds a @param for each parameter that a docblock has none for, after the last one or
// at the end.
func withParameters(doc string, parameters []docParameter, newline string) string {
	b := docs.Parse(doc)
	last := 0
	for _, a := range b.Tagged(docs.TagParam) {
		name := firstVariable(a.String())
		parameters = slices.DeleteFunc(parameters, func(p docParameter) bool { return p.name == name })
		last = a.End
	}
	if len(parameters) == 0 {
		return doc
	}
	end := len(b.Lines) - 1
	if last > 0 {
		end = min(last+1, len(b.Lines))
	}
	closing := string(b.Lines[len(b.Lines)-1])
	indent := closing[:docs.SkipSpaces(closing, 0)]
	added := make([]docs.Line, len(parameters))
	for i, p := range parameters {
		added[i] = docs.Line(indent + docParamStart + p.of + oneSpace + p.name + newline)
	}
	b.Lines = slices.Insert(b.Lines, end, added...)
	return b.String()
}

// firstVariable gives the name at the first $ of a text, or nothing.
func firstVariable(text string) string {
	start := strings.IndexByte(text, token.CharDollar)
	if start <= 0 {
		return token.TextNone
	}
	return text[start:wordEnd(text, start+1)]
}
