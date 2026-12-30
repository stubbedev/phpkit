package csfixer

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/docs"
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	numberCharacters = "+-.0123456789Ee"
	floatBits        = 64
)

type phpdocTypesOrder struct {
	onKind
	alphabetic, caseSensitive bool
	null                      nullOrder
}

// nullOrder is where null goes among types: how it compares with any other.
type nullOrder int

func newPhpdocTypesOrder(o *options) fixer {
	r := phpdocTypesOrder{onKind: onDoc, caseSensitive: o.flag(optionCaseSensitive, false)}
	r.alphabetic = o.choice(optionSortAlgorithm, valueAlpha, valueAlpha, valueNone) == valueAlpha
	switch o.choice(optionNullAdjustment, valueAlwaysFirst, valueAlwaysFirst, valueAlwaysLast, valueNone) {
	case valueAlwaysFirst:
		r.null = -1
	case valueAlwaysLast:
		r.null = 1
	}
	return r
}

func (r phpdocTypesOrder) fix(f *file) {
	f.eachDocBlock(func(b *docs.Block) {
		for _, a := range b.Tagged(docs.TagsWithTypes...) {
			if t := a.Type(); t != nil {
				a.SetTypes(t.Sort(r.compare).Types())
			}
			line := b.Lines[a.Start]
			if at, ok := line.MethodSignature(); ok {
				sorted := docs.ParseType(string(line[at.Start:at.End])).Sort(r.compare)
				b.Lines[a.Start] = line[:at.Start] + docs.Line(strings.Join(sorted.Types(), phpdoc.TextUnion)) + line[at.End:]
			}
		}
	})
}

func (r phpdocTypesOrder) compare(a, b docs.Type) int {
	x, y := bareType(a.Text), bareType(b.Text)
	xNull, yNull := token.EqualFoldASCII(x, token.TextNull), token.EqualFoldASCII(y, token.TextNull)
	switch {
	case r.null != 0 && xNull != yNull:
		if xNull {
			return int(r.null)
		}
		return -int(r.null)
	case !r.alphabetic:
		return 0
	case r.caseSensitive:
		return compareAsPHP(x, y)
	default:
		return token.CompareFoldASCII(x, y)
	}
}

// bareType gives a type without what may be before its name.
func bareType(name string) string {
	name = strings.TrimLeft(name, token.TextLeftParen)
	name = strings.TrimPrefix(name, string(rune(token.CharQuestion)))
	return strings.TrimPrefix(name, token.TextNamespaceSeparator)
}

// compareAsPHP compares texts as <=> of PHP does: by their value when both are numbers.
func compareAsPHP(a, b string) int {
	x, isNumber := phpNumber(a)
	y, areNumbers := phpNumber(b)
	if isNumber && areNumbers {
		return cmp.Compare(x, y)
	}
	return strings.Compare(a, b)
}

func phpNumber(s string) (float64, bool) {
	s = strings.Trim(s, tokens.Blanks)
	if strings.Trim(s, numberCharacters) != token.TextNone {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, floatBits)
	return n, err == nil
}
