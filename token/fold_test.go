package token

import (
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	foldCases   = "fold.txt"
	withinCases = "within.txt"
	affixCases  = "affixes.txt"
	errAffix    = "%q begins and ends with %q: want %v and %v"
	errContains = "ContainsFold(%q, %q) = %v"
	errCompare  = "CompareFoldASCII(%q, %q) = %d, want %d"
	errEqual    = "EqualFoldASCII(%q, %q) = %v, want %v"
	errLower    = "AppendLowerASCII(%q) = %q, want %q"
	caseCases   = "ascii_case.txt"
	errCaseText = "ToUpperASCII(%q) = %q, ToLowerASCII = %q, want %q %q"
	errCase     = "%q: UpperASCII %q LowerASCII %q IsUpperASCII %v IsLowerASCII %v, want %q %q %v %v"
	errLetter   = "IsLetterASCII(%q) = %v, want %v"
	errToLower  = "ToLowerASCII(%q) = %q, want %q"
	errLowerNew = "ToLowerASCII(%q) allocated %v times for text that is already lowercase"
)

var lowered string

func TestFoldASCII(t *testing.T) {
	prefix := []byte(foldCases)
	for _, c := range casefile.Fixed(t, foldCases, 4) {
		a, b, want, lower := c[0], c[1], casefile.Int(t, c[2]), c[3]
		if got := CompareFoldASCII(a, []byte(b)); got != want {
			t.Errorf(errCompare, a, b, got, want)
		}
		if got := EqualFoldASCII([]byte(a), b); got != (want == 0) {
			t.Errorf(errEqual, a, b, got, want == 0)
		}
		if got := AppendLowerASCII(prefix, a); string(got[len(prefix):]) != lower || string(got[:len(prefix)]) != foldCases {
			t.Errorf(errLower, a, got, lower)
		}
		if got := ToLowerASCII(a); got != lower {
			t.Errorf(errToLower, a, got, lower)
		}
		if allocs := testing.AllocsPerRun(1, func() { lowered = ToLowerASCII(lower) }); allocs != 0 {
			t.Errorf(errLowerNew, lower, allocs)
		}
	}
}

func TestCaseASCII(t *testing.T) {
	for _, c := range casefile.Fixed(t, caseCases, 6) {
		b, upper, lower := c[0][0], c[1][0], c[2][0]
		isUpper, isLower, isLetter := casefile.Bool(t, c[3]), casefile.Bool(t, c[4]), casefile.Bool(t, c[5])
		gotUpper, gotLower, gotIsUpper, gotIsLower := UpperASCII(b), LowerASCII(b), IsUpperASCII(b), IsLowerASCII(b)
		if ToUpperASCII(c[0]) != c[1] || ToLowerASCII(c[0]) != c[2] {
			t.Errorf(errCaseText, c[0], ToUpperASCII(c[0]), ToLowerASCII(c[0]), c[1], c[2])
		}
		if gotUpper != upper || gotLower != lower || gotIsUpper != isUpper || gotIsLower != isLower {
			t.Errorf(errCase, b, gotUpper, gotLower, gotIsUpper, gotIsLower, upper, lower, isUpper, isLower)
		}
		if got := IsLetterASCII(b); got != isLetter {
			t.Errorf(errLetter, b, got, isLetter)
		}
	}
}

func TestAffixFold(t *testing.T) {
	for _, c := range casefile.Fixed(t, affixCases, 4) {
		text, part, prefix, suffix := c[0], c[1], casefile.Bool(t, c[2]), casefile.Bool(t, c[3])
		if HasPrefixFold(text, part) != prefix || HasSuffixFold(text, part) != suffix {
			t.Errorf(errAffix, text, part, prefix, suffix)
		}
	}
}

func TestContainsFold(t *testing.T) {
	for _, c := range casefile.Fixed(t, withinCases, 2) {
		text, folded := c[0], ToLowerASCII(c[0])
		for from := range len(text) + 1 {
			for to := from; to <= len(text); to++ {
				for _, sub := range [...]string{text[from:to], folded[from:to], ToUpperASCII(text[from:to]), text[from:to] + c[1]} {
					if got := ContainsFold(text, sub); got != strings.Contains(folded, ToLowerASCII(sub)) {
						t.Errorf(errContains, text, sub, got)
					}
				}
			}
		}
	}
}
