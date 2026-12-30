package csfixer

import (
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	binaryNumberPrefix = "0b"
	numberSigns        = "+-"
	exponentMarks      = "eE"
	floatMarks         = token.TextCurrentDir + exponentMarks

	digitsInGroup       = 3
	binaryDigitsInGroup = 8
	hexDigitsInGroup    = 2
)

type numericLiteralSeparator struct {
	onAny
	separate, override bool
}

func newNumericLiteralSeparator(o *options) fixer {
	return numericLiteralSeparator{
		onAny:    onAny(numberLiterals),
		override: o.flag(optionOverrideExisting, false),
		separate: o.choice(optionStrategy, valueUseSeparator, valueUseSeparator, valueNoSeparator) == valueUseSeparator,
	}
}

func (r numericLiteralSeparator) fix(f *file) {
	for i := range f.Len() {
		t := f.At(i)
		if !t.In(numberLiterals) {
			continue
		}
		number := t.Text
		if !r.separate || r.override {
			number = strings.ReplaceAll(number, digitSeparator, token.TextNone)
		}
		if r.separate && !strings.Contains(number, digitSeparator) {
			number = withDigitGroups(number)
		}
		f.SetText(i, number)
	}
}

func withDigitGroups(number string) string {
	for _, base := range [...]struct {
		prefix string
		size   int
	}{
		{binaryNumberPrefix, binaryDigitsInGroup},
		{token.TextHexPrefix, hexDigitsInGroup},
		{octalPrefix, digitsInGroup},
	} {
		if size := len(base.prefix); len(number) > size && token.EqualFoldASCII(number[:size], base.prefix) {
			return number[:size] + groupedFromRight(number[size:], base.size)
		}
	}
	if strings.HasPrefix(number, zeroText) && !strings.ContainsAny(number, floatMarks) {
		return zeroText + groupedFromRight(number[len(zeroText):], digitsInGroup)
	}
	mantissa, exponent := number, token.TextNone
	if at := strings.IndexAny(number, exponentMarks); at >= 0 {
		digits := at + 1 + len(number[at+1:]) - len(strings.TrimLeft(number[at+1:], numberSigns))
		mantissa, exponent = number[:at], number[at:digits]+groupedFromRight(number[digits:], digitsInGroup)
	}
	integer, decimals, ok := strings.Cut(mantissa, token.TextCurrentDir)
	number = groupedFromRight(integer, digitsInGroup)
	if ok {
		number += token.TextCurrentDir + groupedFromLeft(decimals, digitsInGroup)
	}
	return number + exponent
}

func groupedFromRight(digits string, size int) string {
	first := len(digits) % size
	if first == 0 || len(digits) <= size {
		return groupedFromLeft(digits, size)
	}
	return digits[:first] + digitSeparator + groupedFromLeft(digits[first:], size)
}

func groupedFromLeft(digits string, size int) string {
	if len(digits) <= size {
		return digits
	}
	var b strings.Builder
	for ; len(digits) > size; digits = digits[size:] {
		b.WriteString(digits[:size])
		b.WriteString(digitSeparator)
	}
	b.WriteString(digits)
	return b.String()
}
