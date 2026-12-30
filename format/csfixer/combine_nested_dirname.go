package csfixer

import (
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type combineNestedDirname struct{ onKind }

// dirnameCall is a call of dirname: the places of all of it but its first argument, and how many levels
// it goes up.
type dirnameCall struct {
	parts []int
	end   int
	// number is the place of the second argument, or None.
	number int
	levels int
}

func (combineNestedDirname) fix(f *file) {
	for i := f.Len() - 1; i >= 0; i-- {
		call, ok := f.dirnameCall(i, tokens.None)
		if !ok {
			continue
		}
		before := f.Prev(call.parts[0])
		if !f.At(before).Is(token.LeftParen) {
			continue
		}
		var inner []dirnameCall
		for f.At(before).Is(token.LeftParen) {
			before = f.Prev(before)
			outer, ok := f.dirnameCall(before, call.end)
			if !ok {
				break
			}
			inner = append(inner, call)
			call = outer
			before = f.Prev(call.parts[0])
		}
		if len(inner) > 0 {
			f.combineDirnames(inner, call)
		}
		i = before
	}
}

// dirnameCall reads the call whose name is at a place. Its first argument ends at another place when
// that is known.
func (f *file) dirnameCall(i, argumentEnd int) (dirnameCall, bool) {
	call := dirnameCall{number: tokens.None, levels: 1}
	if !f.At(i).IsWord(token.Identifier, token.TextDirname) || !f.IsGlobalCall(i) {
		return call, false
	}
	if separator := f.Prev(i); f.At(separator).Is(token.NamespaceSeparator) {
		call.parts = append(call.parts, separator)
	}
	next := f.Next(i)
	call.parts = append(call.parts, i, next)
	if argumentEnd != tokens.None {
		next = f.Next(argumentEnd)
	} else {
		next = f.Next(next)
		if f.At(next).Is(token.RightParen) {
			return call, false
		}
		for !f.At(next).In(argumentEnds) {
			if f.At(next).OpensBlock() {
				next = f.BlockEnd(next)
			}
			next = f.Next(next)
		}
	}
	call.parts = append(call.parts, next)
	if f.At(next).Is(token.Comma) {
		next = f.Next(next)
		call.parts = append(call.parts, next)
	}
	if f.At(next).Is(token.RightParen) {
		call.end = next
		return call, true
	}
	if !f.At(next).Is(token.IntegerLiteral) {
		return call, false
	}
	call.number, call.levels = next, leadingNumber(f.At(next).Text)
	next = f.Next(next)
	if f.At(next).Is(token.Comma) {
		call.parts = append(call.parts, next)
		next = f.Next(next)
	}
	call.parts = append(call.parts, next)
	call.end = next
	return call, f.At(next).Is(token.RightParen)
}

// leadingNumber gives the number of the decimal digits that a text starts with, as PHP casts it.
func leadingNumber(text string) int {
	digits := len(text) - len(strings.TrimLeft(text, decimalDigits))
	n, _ := strconv.Atoi(text[:digits])
	return n
}

func (f *file) combineDirnames(inner []dirnameCall, outer dirnameCall) {
	levels := outer.levels
	for _, call := range inner {
		levels += call.levels
		for _, part := range call.parts {
			f.RemoveSpaceBefore(part, tokens.Blanks)
			f.ClearMerging(part)
		}
	}
	number := tokens.Token{Kind: token.IntegerLiteral, Text: strconv.Itoa(levels)}
	switch {
	case outer.number != tokens.None:
		f.Set(outer.number, number)
	case f.At(f.Prev(outer.end)).Is(token.Comma):
		f.Insert(outer.end, number)
	default:
		f.Insert(outer.end, tokens.Of(token.Comma), tokens.Space(oneSpace), number)
	}
}
