package csfixer

import (
	"math"
	"slices"

	"github.com/stubbedev/phpkit/format/internal/tokens"
	"github.com/stubbedev/phpkit/token"
)

type switchContinueToBreak struct{}

func (switchContinueToBreak) candidate(l *tokens.List) bool {
	return l.FoundAll(token.Switch, token.Continue) && !l.HasAlternativeSyntax()
}

func (switchContinueToBreak) fix(f *file) {
	r := continueRun{file: f}
	for i := 1; i < f.Len()-1; i++ {
		i = r.fixAt(i, false)
	}
}

// continueRun knows the loops and switches around a place: how many, and which are a switch.
type continueRun struct {
	*file
	depth    int
	switches []int
}

// fixAt handles what starts at a place and gives where that ends.
func (r *continueRun) fixAt(i int, inSwitch bool) int {
	switch t := r.At(i); {
	case t.In(conditionedLoops):
		i = r.NextOf(r.afterCondition(i), statementEdges)
		if !r.At(i).Is(token.LeftBrace) {
			return i
		}
		return r.fixInside(i, false)
	case t.Is(token.Do):
		return r.fixInside(r.mustNextOf(i, leftBrace), false)
	case t.Is(token.Switch):
		r.switches = append(r.switches, r.depth+1)
		end := r.fixInside(r.mustNextOf(i, leftBrace), true)
		r.switches = r.switches[:len(r.switches)-1]
		return end
	case t.Is(token.Continue):
		return r.fixContinue(i, inSwitch)
	default:
		return i
	}
}

func (r *continueRun) fixInside(open int, isSwitch bool) int {
	end := r.BlockEnd(open)
	r.depth++
	for i := open + 1; i < end; i++ {
		i = r.fixAt(i, isSwitch)
	}
	r.depth--
	return end
}

func (r *continueRun) fixContinue(i int, inSwitch bool) int {
	levels := r.Next(i)
	if inSwitch && r.At(levels).Is(token.Semicolon) {
		r.Set(i, tokens.Of(token.Break))
		return levels
	}
	if !r.At(levels).Is(token.IntegerLiteral) {
		return levels
	}
	end := r.Next(levels)
	if !r.At(end).Is(token.Semicolon) {
		return end
	}
	jump, ok := integerValue(r.At(levels).Text)
	if ok && (inSwitch && jump <= 1 || slices.Contains(r.switches, r.depth-jump+1)) {
		r.Set(i, tokens.Of(token.Break))
	}
	return end
}

const (
	baseBinary  = 2
	baseOctal   = 8
	baseDecimal = 10
	baseHex     = 16
)

// integerValue gives the value of an integer literal, and false when it is larger than PHP can have.
// As the tool does, it takes one with a prefix in upper case or with 0o for octal.
func integerValue(literal string) (int, bool) {
	base := baseDecimal
	switch {
	case len(literal) > 2 && literal[1] == token.CharLowerX:
		base = baseHex
	case len(literal) > 2 && literal[1] == token.CharLowerB:
		base = baseBinary
	case len(literal) > 1 && literal[0] == token.CharDigitZero:
		base = baseOctal
	}
	value := 0
	for i := range len(literal) {
		digit := digitValue(literal[i])
		if digit >= base {
			continue
		}
		if value > (math.MaxInt-digit)/base {
			return 0, false
		}
		value = value*base + digit
	}
	return value, true
}

func digitValue(c byte) int {
	c = token.LowerASCII(c)
	switch {
	case token.IsDigit(c):
		return int(c - token.CharDigitZero)
	case c >= token.CharLowerA && c <= token.CharLowerF:
		return int(c-token.CharLowerA) + baseDecimal
	default:
		return math.MaxInt8
	}
}
