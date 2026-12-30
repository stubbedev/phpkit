package csfixer

import (
	"maps"
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type operatorSpace uint8

const (
	spaceSingle operatorSpace = iota
	spaceAtLeastSingle
	spaceNone
	spaceAligned
	spaceAlignedSingle
	spaceAlignedMinimal
)

// operatorSpacing is what a rule wants around an operator. What is aligned is so within lines that
// follow each other, or within all lines of a scope.
type operatorSpacing struct {
	space   operatorSpace
	byScope bool
}

var operatorSpacings = map[string]operatorSpacing{
	valueAlign:                          {space: spaceAligned},
	valueAlignByScope:                   {space: spaceAligned, byScope: true},
	valueAlignSingleSpace:               {space: spaceAlignedSingle},
	valueAlignSingleSpaceByScope:        {space: spaceAlignedSingle, byScope: true},
	valueAlignSingleSpaceMinimal:        {space: spaceAlignedMinimal},
	valueAlignSingleSpaceMinimalByScope: {space: spaceAlignedMinimal, byScope: true},
	valueSingleSpace:                    {space: spaceSingle},
	valueNoSpace:                        {space: spaceNone},
	valueAtLeastSingleSpace:             {space: spaceAtLeastSingle},
}

var spacedOperators = [...]token.Kind{
	token.Equals, token.Asterisk, token.Slash, token.Percent, token.LessThan,
	token.GreaterThan, token.BitwiseOr, token.BitwiseXor, token.Plus, token.Minus, token.Ampersand, token.AndEqual,
	token.BooleanAnd, token.BooleanOr, token.ConcatEqual, token.DivEqual, token.DoubleArrow, token.IsEqual,
	token.IsGreaterOrEqual, token.IsIdentical, token.IsNotEqual, token.IsNotIdentical, token.IsSmallerOrEqual,
	token.And, token.Or, token.Xor, token.MinusEqual, token.ModEqual, token.MulEqual, token.OrEqual, token.PlusEqual,
	token.ShiftLeft, token.ShiftLeftEqual, token.ShiftRight, token.ShiftRightEqual, token.XorEqual, token.Pow,
	token.PowEqual, token.Spaceship, token.Coalesce, token.CoalesceEqual,
}

type binaryOperatorSpaces struct {
	always
	operators map[string]operatorSpacing
}

func newBinaryOperatorSpaces(o *options) fixer {
	allowed := slices.Sorted(maps.Keys(operatorSpacings))
	supported := make([]string, 0, len(spacedOperators)+1)
	for _, kind := range spacedOperators {
		supported = append(supported, kind.Text())
	}
	supported = append(supported, token.TextIsNotEqualAlternative)
	operators := make(map[string]operatorSpacing, len(supported))
	if v, given := o.value(optionDefault); !given || v != nil {
		spacing := operatorSpacings[o.choice(optionDefault, valueSingleSpace, allowed...)]
		for _, operator := range supported {
			operators[operator] = spacing
		}
	}
	for operator, v := range o.table(optionOperators) {
		name, _ := v.(string)
		spacing, known := operatorSpacings[name]
		switch {
		case !slices.Contains(supported, operator):
			o.refuse(optionUnknown, operator)
		case v == nil:
			delete(operators, operator)
		case !known:
			o.refuse(optionIs, operator, v)
		default:
			operators[operator] = spacing
		}
	}
	return binaryOperatorSpaces{operators: operators}
}

func (r binaryOperatorSpaces) fix(f *file) {
	a := aligner{file: f}
	for i := f.Len() - 2; i > 0; i-- {
		if !f.IsBinary(i) {
			continue
		}
		if declare := f.declareOf(i); declare != tokens.None {
			i = declare - 1
			continue
		}
		operator := token.ToLowerASCII(f.At(i).Text)
		if spacing, ok := r.operators[operator]; ok {
			f.spaceOperator(i, spacing.space)
			if spacing.space >= spaceAligned {
				a.add(alignedOperator{operator, spacing})
			}
		}
		i--
	}
	for _, operator := range a.operators {
		a.align(operator)
	}
}

// declareOf gives the place of the declare that the = at a place is part of, or None.
func (f *file) declareOf(i int) int {
	if !f.At(i).Is(token.Equals) {
		return tokens.None
	}
	name := f.Prev(i)
	open := f.Prev(name)
	declare := f.Prev(open)
	if !f.At(name).Is(token.Identifier) || !f.At(open).Is(token.LeftParen) || !f.At(declare).Is(token.Declare) {
		return tokens.None
	}
	return declare
}

func (f *file) spaceOperator(i int, space operatorSpace) {
	switch space {
	case spaceSingle:
		f.putOneSpace(i+1, i+1, i+2)
		f.putOneSpace(i-1, i, i-2)
	case spaceNone:
		f.clearSpaceBeside(i+1, i+2)
		f.clearSpaceBeside(i-1, i-2)
	case spaceAtLeastSingle:
		f.needSpace(i+1, i+1)
		f.needSpace(i-1, i)
	case spaceAlignedSingle:
		f.needSpace(i+1, i+1)
	case spaceAlignedMinimal:
		f.EnsureSpaceAt(i+1, 0, oneSpace)
	}
}

func (f *file) clearSpaceBeside(at, beyond int) {
	if t := f.At(at); t.IsWhitespace() && !t.HasNewline() && !f.At(beyond).IsComment() {
		f.Clear(at)
	}
}

func (f *file) needSpace(at, insert int) {
	if !f.At(at).IsWhitespace() {
		f.Insert(insert, tokens.Space(oneSpace))
	}
}
