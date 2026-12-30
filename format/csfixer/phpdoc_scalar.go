package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const arraySuffix = "[]"

var (
	scalarAliases = map[string]string{
		valueBoolean:               token.TextBool,
		valueCallback:              token.TextCallable,
		valueDouble:                token.TextFloat,
		valueInteger:               token.TextInt,
		phpdoc.KeywordNeverReturn:  token.TextNever,
		phpdoc.KeywordNeverReturns: token.TextNever,
		phpdoc.KeywordNoReturn:     token.TextNever,
		valueReal:                  token.TextFloat,
		valueStr:                   token.TextString,
	}
	scalarDefaults = []string{valueBoolean, valueCallback, valueDouble, valueInteger, valueReal, valueStr}
)

type phpdocScalar struct {
	onKind
	types map[string]string
}

func newPhpdocScalar(o *options) fixer {
	r := phpdocScalar{onKind: onDoc, types: map[string]string{}}
	allowed := []string{phpdoc.KeywordNeverReturn, phpdoc.KeywordNeverReturns, phpdoc.KeywordNoReturn}
	for _, name := range o.texts(optionTypes, scalarDefaults, append(allowed, scalarDefaults...)) {
		r.types[name] = scalarAliases[name]
	}
	return r
}

func (r phpdocScalar) fix(f *file) {
	f.replaceDocTypes(func(name string) string {
		of := name
		for strings.HasSuffix(of, arraySuffix) {
			of = strings.TrimSuffix(of, arraySuffix)
		}
		if known, ok := r.types[of]; ok {
			return known + name[len(of):]
		}
		return name
	})
}
