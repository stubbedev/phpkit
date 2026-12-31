package token

import "strconv"

const (
	keyBase = 10
	keyBits = 64
)

// IntegerKey gives the integer that PHP makes of a string that is the key of an array, such as '1'
// and '-1'. Any other, as '01' or '-0', stays a string.
func IntegerKey(key string) (int64, bool) {
	digits := key
	if digits != TextNone && digits[0] == CharMinus {
		digits = digits[1:]
	}
	if digits == TextNone || (digits[0] == CharDigitZero && len(key) > 1) {
		return 0, false
	}
	for i := range len(digits) {
		if !IsDigit(digits[i]) {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(key, keyBase, keyBits)
	return n, err == nil
}
