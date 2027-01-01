package token

import (
	"cmp"
	"strconv"
	"strings"
)

func IsDigit(c byte) bool { return c >= CharDigitZero && c <= CharDigitNine }

// LeadingInt gives the number of the digits that a text starts with, as PHP casts it: 0 without
// any, and the largest int where they are too many.
func LeadingInt(s string) int {
	end := 0
	for end < len(s) && IsDigit(s[end]) {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}

// AppendLowerASCII is ToLowerASCII into a buffer, which it gives back.
func AppendLowerASCII[S ~string | ~[]byte](dst []byte, s S) []byte {
	start := len(dst)
	dst = append(dst, s...)
	for i, c := range dst[start:] {
		dst[start+i] = LowerASCII(c)
	}
	return dst
}

// ToLowerASCII leaves every byte above 127 as it is, as PHP does for names. It allocates
// only when something changes.
func ToLowerASCII(s string) string { return mapASCII(s, IsUpperASCII, LowerASCII) }

func ToUpperASCII(s string) string { return mapASCII(s, IsLowerASCII, UpperASCII) }

func mapASCII(s string, changes func(byte) bool, to func(byte) byte) string {
	for first := range len(s) {
		if !changes(s[first]) {
			continue
		}
		var b strings.Builder
		b.Grow(len(s))
		b.WriteString(s[:first])
		for i := first; i < len(s); i++ {
			b.WriteByte(to(s[i]))
		}
		return b.String()
	}
	return s
}

// CompareFoldASCII orders as strings.Compare does after ToLowerASCII, without allocating.
func CompareFoldASCII[A, B ~string | ~[]byte](a A, b B) int {
	for i := range min(len(a), len(b)) {
		if x, y := LowerASCII(a[i]), LowerASCII(b[i]); x != y {
			return cmp.Compare(x, y)
		}
	}
	return cmp.Compare(len(a), len(b))
}

func HasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && EqualFoldASCII(s[:len(prefix)], prefix)
}

func HasSuffixFold(s, suffix string) bool {
	return len(s) >= len(suffix) && EqualFoldASCII(s[len(s)-len(suffix):], suffix)
}

// ContainsFold tells whether s has sub in it, in any case of ASCII letters.
func ContainsFold(s, sub string) bool { return IndexFold(s, sub) >= 0 }

// IndexFold gives where sub first is in s in any case of ASCII letters, or -1.
func IndexFold(s, sub string) int {
	if sub == TextNone {
		return 0
	}
	lower, upper := LowerASCII(sub[0]), UpperASCII(sub[0])
	nextLower, nextUpper := strings.IndexByte(s, lower), strings.IndexByte(s, upper)
	for nextLower >= 0 || nextUpper >= 0 {
		at := nextLower
		if at < 0 || nextUpper >= 0 && nextUpper < at {
			at = nextUpper
		}
		if len(s)-at < len(sub) {
			return -1
		}
		if EqualFoldASCII(s[at:at+len(sub)], sub) {
			return at
		}
		nextLower, nextUpper = nextAfter(s, lower, nextLower, at), nextAfter(s, upper, nextUpper, at)
	}
	return -1
}

// nextAfter gives where a byte that is at next comes after a place, which is there again if it did not
// come to that yet.
func nextAfter(s string, b byte, next, after int) int {
	if next != after {
		return next
	}
	if next = strings.IndexByte(s[after+1:], b); next < 0 {
		return next
	}
	return after + 1 + next
}

func EqualFoldASCII[A, B ~string | ~[]byte](a A, b B) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		if LowerASCII(a[i]) != LowerASCII(b[i]) {
			return false
		}
	}
	return true
}
