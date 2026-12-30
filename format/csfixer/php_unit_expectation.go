package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitExpectException     = "expectException"
	phpUnitExpectMessage       = "expectExceptionMessage"
	phpUnitExpectCode          = "expectExceptionCode"
	phpUnitExpectMessageRegExp = "expectExceptionMessageRegExp"
	phpUnitExpectMatches       = "expectExceptionMessageMatches"
)

type phpUnitExpectation struct {
	onAll
	// methods has for each old method the one that takes its second argument.
	methods map[string]string
}

func newPhpUnitExpectation(o *options) fixer {
	target := newPhpUnitTarget(o, phpUnitNewest, phpUnit52, phpUnit56, phpUnit84, phpUnitNewest)
	methods := map[string]string{phpUnitSetExpectedException: phpUnitExpectMessage}
	if target.has(phpUnit56) {
		methods[phpUnitSetExpectedExceptionRegExp] = phpUnitExpectMessageRegExp
	}
	if target.has(phpUnit84) {
		methods[phpUnitSetExpectedExceptionRegExp] = phpUnitExpectMatches
		methods[phpUnitExpectMessageRegExp] = phpUnitExpectMatches
	}
	return phpUnitExpectation{onAll: phpUnitCandidate, methods: methods}
}

func (r phpUnitExpectation) fix(f *file) {
	f.eachTestCase(func(open, _ int) {
		for _, operator := range [...]token.Kind{token.ObjectOperator, token.NullsafeObjectOperator} {
			for this := open; this < f.Len(); this++ {
				at := f.Next(this)
				method := f.Next(at)
				if f.At(this) == phpUnitThisVariable && f.At(at).Is(operator) && f.At(method).Is(token.Identifier) {
					r.splitCall(f, this, method)
				}
			}
		}
	})
}

// splitCall makes a call of a method for all that is expected one call for each argument.
func (r phpUnitExpectation) splitCall(f *file, this, method int) {
	old := f.At(method).Text
	withMessage, ok := r.methods[old]
	if !ok {
		return
	}
	split := [...]string{phpUnitExpectException, withMessage, phpUnitExpectCode}
	open := f.NextOf(method, leftParen)
	closing := f.BlockEnd(open)
	if len(f.Arguments(open, closing)) > len(split) {
		return
	}
	f.clearTrailingComma(closing)
	arguments := f.Arguments(open, closing)
	indent := f.Newline + f.DetectIndent(this)
	multiline := false
	for n := len(arguments) - 1; n >= 1; n-- {
		start := arguments[n].Start
		comma := f.Prev(start)
		if split[n] == phpUnitExpectMessage && f.clearNullArgument(comma) {
			continue
		}
		space := f.At(start)
		multiline = multiline || space.IsWhitespace() && !space.IsWhitespaceOf(token.TextBlanks)
		call := []tokens.Token{
			tokens.Space(indent), phpUnitThisVariable, tokens.Of(token.ObjectOperator), tokens.Name(split[n]),
			tokens.Of(token.LeftParen),
		}
		ending := []tokens.Token{tokens.Of(token.RightParen), tokens.Of(token.Semicolon)}
		if multiline {
			call = append(call, tokens.Space(indent+f.Indent))
			ending = append([]tokens.Token{tokens.Space(indent)}, ending...)
		}
		if space.IsWhitespace() {
			f.Override(start, start, call)
		} else {
			f.Insert(start, call...)
		}
		f.Override(comma, comma, ending)
	}
	if old == phpUnitExpectMessageRegExp {
		f.SetText(method, withMessage)
		return
	}
	f.SetText(method, phpUnitExpectException)
}

// clearNullArgument clears a null that is the last argument, with the comma before it.
func (f *file) clearNullArgument(comma int) bool {
	argument := f.Next(comma)
	if !f.At(argument).IsWord(token.Identifier, token.TextNull) || !f.At(f.Next(argument)).Is(token.RightParen) {
		return false
	}
	if f.At(comma + 1).IsWhitespace() {
		f.ClearMerging(comma + 1)
	}
	f.ClearMerging(comma)
	f.ClearMerging(argument)
	return true
}
