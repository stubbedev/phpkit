package token

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	integerKeyCases = "integer_keys.txt"
	errIntegerKey   = "%q is the key %d, %t"
)

func TestIntegerKey(t *testing.T) {
	for _, c := range casefile.Fixed(t, integerKeyCases, 3) {
		got, ok := IntegerKey(c[0])
		if ok != casefile.Bool(t, c[2]) || ok && got != int64(casefile.Int(t, c[1])) {
			t.Errorf(errIntegerKey, c[0], got, ok)
		}
	}
}
