package csfixer

import (
	"slices"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	leastTokensOfMethod = 11
	variableSelf        = token.TextVariablePrefix + token.TextSelf
	variableStatic      = token.TextVariablePrefix + token.TextStatic
	annotationThis      = phpdoc.TextTagMark + token.TextThis
	annotationSelf      = phpdoc.TextTagMark + token.TextSelf
	annotationStatic    = phpdoc.TextTagMark + token.TextStatic
)

var (
	selfReferences = map[string]string{
		token.TextThis:   phpdoc.TextThis,
		annotationThis:   phpdoc.TextThis,
		variableSelf:     token.TextSelf,
		annotationSelf:   token.TextSelf,
		variableStatic:   token.TextStatic,
		annotationStatic: token.TextStatic,
	}
	selfTypes       = []string{phpdoc.TextThis, token.TextStatic, token.TextSelf}
	methodModifiers = tokens.SetOf(token.Static, token.Final, token.Abstract, token.Private, token.Protected, token.Public)
)

type phpdocReturnSelfReference struct {
	replacements map[string]string
}

func newPhpdocReturnSelfReference(o *options) fixer {
	table := o.table(optionReplacements)
	if table == nil {
		return phpdocReturnSelfReference{selfReferences}
	}
	r := phpdocReturnSelfReference{make(map[string]string, len(table))}
	for from, to := range table {
		name := token.ToLowerASCII(from)
		as, _ := to.(string)
		if _, known := selfReferences[name]; !known || !slices.Contains(selfTypes, as) {
			o.refuse(replacedBy, optionReplacements, from, to)
			continue
		}
		r.replacements[name] = as
	}
	return r
}

func (phpdocReturnSelfReference) candidate(l *tokens.List) bool {
	return l.Len() >= leastTokensOfMethod && l.FoundAll(token.DocComment, token.Function) && l.FoundAny(tokens.Classy)
}

func (r phpdocReturnSelfReference) fix(f *file) {
	for _, e := range f.Elements() {
		if e.Kind == tokens.ElementMethod {
			r.fixMethod(f, e.Index)
		}
	}
}

func (r phpdocReturnSelfReference) fixMethod(f *file, start int) {
	for before := f.Prev(start); f.At(before).In(methodModifiers); before = f.Prev(start) {
		start = before
	}
	at := f.PrevNonSpace(start)
	doc := f.At(at)
	if !doc.Is(token.DocComment) {
		return
	}
	b := docs.Parse(doc.Text)
	returns := b.Tagged(docs.TagReturn)
	if len(returns) == 0 {
		return
	}
	types := returns[0].TypeList()
	changed := false
	for i, name := range types {
		if to, ok := r.replacements[token.ToLowerASCII(name)]; ok && to != name {
			types[i], changed = to, true
		}
	}
	if changed {
		returns[0].SetTypes(types)
		f.SetText(at, b.String())
	}
}
