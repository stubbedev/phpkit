package csfixer

import (
	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpUnitWill = "will"

	// phpUnitWillReturn has the methods that make what a mock returns, each followed by the one of the mock.
	phpUnitWillReturn = `
returnargument willReturnArgument
returncallback willReturnCallback
returnself willReturnSelf
returnvalue willReturn
returnvaluemap willReturnMap
`
)

var phpUnitWillReturnOf = wordPairs(phpUnitWillReturn)

type phpUnitMockShortWillReturn struct{ onAll }

func (phpUnitMockShortWillReturn) fix(f *file) {
	f.eachTestCase(func(open, end int) {
		for i := open; i < end; i++ {
			if f.At(i).IsObjectOperator() {
				f.shortenWill(f.Next(i))
			}
		}
	})
}

func (f *file) shortenWill(will int) {
	open := f.Next(will)
	if !f.At(will).IsWord(token.Identifier, phpUnitWill) || !f.At(open).Is(token.LeftParen) {
		return
	}
	this := f.Next(open)
	operator := f.Next(this)
	returned := f.Next(operator)
	short, ok := phpUnitWillReturnOf[token.ToLowerASCII(f.At(returned).Text)]
	if !ok || !f.IsOwnCall(returned) {
		return
	}
	innerOpen := f.Next(returned)
	if f.At(f.Next(innerOpen)).Is(tokens.FirstClassCallable) {
		return
	}
	closing := f.BlockEnd(innerOpen)
	f.Set(will, tokens.Name(short))
	for _, i := range [...]int{this, operator, returned, innerOpen, closing} {
		f.ClearMerging(i)
	}
	if comma := f.Next(closing); f.At(comma).Is(token.Comma) {
		f.ClearMerging(comma)
	}
}
