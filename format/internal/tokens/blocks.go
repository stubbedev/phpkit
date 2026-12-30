package tokens

import (
	"errors"
	"fmt"

	"github.com/stubbedev/phpkit/token"
)

const (
	msgUnbalanced = "a block has no other end"
	errUnbalanced = "%w: token %d %q"
)

// ErrUnbalanced is what a rule stops with that looks for the end of a block where there is none.
var ErrUnbalanced = errors.New(msgUnbalanced)

var closes = [...]struct{ open, close token.Kind }{
	{token.LeftBrace, token.RightBrace},
	{token.LeftParen, token.RightParen},
	{token.LeftBracket, token.RightBracket},
	{ArrayBracketOpen, ArrayBracketClose},
	{DynamicPropOpen, DynamicPropClose},
	{DynamicVarOpen, DynamicVarClose},
	{GroupImportOpen, GroupImportClose},
	{DestructuringOpen, DestructuringClose},
	{NewOpen, NewClose},
	{TypeParenOpen, TypeParenClose},
	{DynamicConstOpen, DynamicConstClose},
	{token.DollarOpenCurlyBraces, DollarCurlyClose},
	{HookOpen, HookClose},
	{token.Attribute, AttributeClose},
}

var (
	closeOf, openOf        = pairKinds()
	BlockStarts, BlockEnds = edges()
)

func pairKinds() (closing, opening [int(numKinds)]token.Kind) {
	for _, c := range closes {
		closing[c.open] = c.close
		opening[c.close] = c.open
	}
	return closing, opening
}

func edges() (starts, ends Set) {
	for _, c := range closes {
		starts = starts.With(c.open)
		ends = ends.With(c.close)
	}
	return starts, ends
}

// OpensBlock tells whether the token starts a block, whose end is at BlockEnd.
func (t Token) OpensBlock() bool {
	return BlockStarts.Has(t.Kind)
}

func (t Token) ClosesBlock() bool {
	return BlockEnds.Has(t.Kind)
}

// BlockEnd gives the place that ends the block which starts at a place.
func (l *List) BlockEnd(start int) int {
	if end := l.pair(start); end != None {
		return end
	}
	first := l.At(start)
	closing := closeOf[first.Kind]
	level := 0
	if closing != token.Invalid {
		for i := start; i < len(l.tokens); i++ {
			switch l.tokens[i].Kind {
			case first.Kind:
				level++
			case closing:
				level--
				if level == 0 {
					l.join(start, i)
					return i
				}
			}
		}
	}
	panic(fmt.Errorf(errUnbalanced, ErrUnbalanced, start, first.Text))
}

// BlockStart gives the place that starts the block which ends at a place.
func (l *List) BlockStart(end int) int {
	if start := l.pair(end); start != None {
		return start
	}
	last := l.At(end)
	opening := openOf[last.Kind]
	level := 0
	if opening != token.Invalid {
		for i := end; i >= 0; i-- {
			switch l.tokens[i].Kind {
			case last.Kind:
				level++
			case opening:
				level--
				if level == 0 {
					l.join(i, end)
					return i
				}
			}
		}
	}
	panic(fmt.Errorf(errUnbalanced, ErrUnbalanced, end, last.Text))
}

func (l *List) pair(i int) int {
	if i < 0 || i >= len(l.pairs) {
		return None
	}
	return int(l.pairs[i]) - 1
}

func (l *List) join(start, end int) {
	if len(l.pairs) != len(l.tokens) {
		if cap(l.pairs) < len(l.tokens) {
			l.pairs = make([]int32, len(l.tokens))
		} else {
			l.pairs = l.pairs[:len(l.tokens)]
			clear(l.pairs)
		}
	}
	l.pairs[start] = int32(end + 1)
	l.pairs[end] = int32(start + 1)
}
