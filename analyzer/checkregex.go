package analyzer

import (
	"github.com/stubbedev/phpkit/pcre"
	"github.com/stubbedev/phpkit/types"
)

const functionPregFilter = "preg_filter"

type patternPlace uint8

const (
	patternInString patternPlace = 1 << iota
	patternInValues
	patternInKeys
)

var patternPlaces = map[string]patternPlace{
	functionPregMatch:                patternInString,
	functionPregMatchAll:             patternInString,
	functionPregSplit:                patternInString,
	functionPregGrep:                 patternInString,
	functionPregReplace:              patternInString | patternInValues,
	functionPregReplaceCallback:      patternInString | patternInValues,
	functionPregFilter:               patternInString | patternInValues,
	functionPregReplaceCallbackArray: patternInKeys,
}

type regexChecking struct{}

func (regexChecking) Callees() []Callee { return calleesOf(patternPlaces) }

func (regexChecking) CheckCall(c Call) {
	a := c.from
	fn, ok := a.cb.Function(c.Callee.Name)
	if !ok || !a.enabled.has(InvalidRegex) {
		return
	}
	bound, ok := boundArguments(fn, c.args)
	if !ok || len(bound) == 0 || bound[pregPatternArg] == unboundArgument {
		return
	}
	at := bound[pregPatternArg]
	place := patternPlaces[c.Callee.Name]
	check := func(pattern types.Type) {
		patterns, literal := literalStrings(pattern)
		if !literal {
			return
		}
		for _, p := range patterns {
			if err := pcre.Check(p); err != nil {
				c.Report(InvalidRegex, WholeCall, p, err.Error())
			}
		}
	}
	pattern := c.Args[at]
	if place&patternInString != 0 {
		check(pattern)
	}
	for atom := range pattern.Atoms() {
		if atom.Kind() != types.KindShape {
			continue
		}
		for item := range atom.Elems() {
			if place&patternInValues != 0 {
				check(item.Value())
			}
			if place&patternInKeys != 0 {
				check(item.Key())
			}
		}
	}
}
