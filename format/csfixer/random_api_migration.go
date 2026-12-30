package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	functionRand         = "rand"
	functionSrand        = "srand"
	functionGetrandmax   = "getrandmax"
	functionMtRand       = "mt_rand"
	functionMtSrand      = "mt_srand"
	functionMtGetrandmax = "mt_getrandmax"
	functionRandomInt    = "random_int"
)

type replacement struct{ function, by string }

type randomAPIMigration struct {
	onKind
	replacements []replacement
}

// randomArguments has how many arguments a function may have to be replaced.
var randomArguments = map[string][]int{
	functionMtGetrandmax: {0},
	functionGetrandmax:   {0},
	functionMtRand:       {1, 2},
	functionRand:         {0, 2},
	functionSrand:        {0, 1},
	functionMtSrand:      {0, 1},
	functionRandomInt:    {0, 2},
}

func newRandomAPIMigration(o *options) fixer {
	r := randomAPIMigration{onKind: onKind(token.Identifier)}
	table := o.table(optionReplacements)
	if table == nil {
		r.replacements = []replacement{
			{functionGetrandmax, functionMtGetrandmax},
			{functionRand, functionMtRand},
			{functionSrand, functionMtSrand},
		}
		return r
	}
	for _, function := range o.tableNames(optionReplacements) {
		by, isText := table[function].(string)
		if randomArguments[function] == nil || !isText {
			o.refuse(optionIsNot, optionReplacements, function, strings.Join(slices.Sorted(maps.Keys(randomArguments)), listSeparator))
			continue
		}
		r.replacements = append(r.replacements, replacement{function, by})
	}
	return r
}

func (r randomAPIMigration) fix(f *file) {
	for _, to := range r.replacements {
		if to.function != to.by {
			f.replaceRandom(to)
		}
	}
}

// replaceRandom stops at the first call with as many arguments as the function does not take, as the tool
// does.
func (f *file) replaceRandom(to replacement) {
	at := 0
	for {
		name, open, end, found := f.FindCall(to.function, at, f.Len()-1)
		if !found {
			return
		}
		arguments := len(f.Arguments(open, end))
		if !slices.Contains(randomArguments[to.function], arguments) {
			return
		}
		at = open
		f.Set(name, tokens.Name(to.by))
		if arguments == 0 && to.by == functionRandomInt {
			f.Insert(open+1, tokens.Token{Kind: token.IntegerLiteral, Text: zeroText}, tokens.Of(token.Comma), tokens.Space(oneSpace),
				tokens.Name(functionGetrandmax), tokens.Of(token.LeftParen), tokens.Of(token.RightParen))
			at += 6
		}
	}
}
