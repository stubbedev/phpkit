package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

// braces is several other rules together, in their order.
type braces struct {
	always
	parts []fixer
}

func newBraces(o *options) fixer {
	onNextLine := func(name, otherwise string) bool {
		return o.choice(name, otherwise, valueNext, valueSame) == valueNext
	}
	declared := onNextLine(optionPositionAfterFunctionsAndOopConstructs, valueNext)
	control := onNextLine(optionPositionAfterControlStructures, valueSame)
	anonymous := onNextLine(optionPositionAfterAnonymousConstructs, valueSame)
	return braces{parts: []fixer{
		spacesAroundConstructs(nil, []string{valueUseLambda},
			[]string{valueElseif, valueFor, valueForeach, valueIf, valueMatch, valueWhile, valueUseLambda}),
		controlStructureBraces{},
		controlStructureContinuationPosition{onAny: onAny(continuations), nextLine: control},
		declareParentheses{onKind(token.Declare)},
		noMultipleStatementsPerLine{onKind(token.Semicolon)},
		bracesPosition{
			onKind: onKind(token.LeftBrace),
			nextLine: [numBracePositions]bool{
				braceOfControl: control, braceOfFunction: declared, braceOfClass: declared,
				braceOfLambda: anonymous, braceOfAnonymousClass: anonymous,
			},
			emptyClassInLine: o.flag(optionAllowSingleLineAnonymousClassWithEmptyBody, false),
			lambdaInLine:     o.flag(optionAllowSingleLineClosure, false),
		},
		statementIndentation{ofBraces: true},
		noExtraBlankLines{onAny(tokens.SetOf(blankLinePlaces[valueCurlyBraceBlock].kind))},
	}}
}

func (r braces) fix(f *file) {
	for _, part := range r.parts {
		if part.candidate(f.List) {
			part.fix(f)
		}
	}
}
