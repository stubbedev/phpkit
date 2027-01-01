package codex_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/types"
)

const (
	longTextCases = "longtexts.txt"
	longTextFile  = "testdata/longtexts.php"
	errKept       = "%s of %d bytes is no literal but %s"
	errLongText   = "%s of %d bytes is %s, want %s"
	errLongHeld   = "%s of %d bytes is held in %d"
)

func TestLongTextsAreNotKept(t *testing.T) {
	for _, c := range casefile.Fixed(t, longTextCases, 3) {
		scanned := func(length int) (*codex.File, types.Type) {
			f := scan(t, longTextFile, fmt.Sprintf(c[0], strings.Repeat(c[1], length/len(c[1]))))
			for constant := range f.Constants() {
				return f, constant.Value()
			}
			return f, types.Type{}
		}
		if _, value := scanned(types.TextLimit); value.Kind() != types.KindStringLit {
			t.Errorf(errKept, c[0], types.TextLimit, show(value))
		}
		const longer = 2 * types.TextLimit
		f, value := scanned(longer)
		if got := show(value); got != c[2] {
			t.Errorf(errLongText, c[0], longer, got, c[2])
		}
		if held := f.EncodedSize(); held > types.TextLimit {
			t.Errorf(errLongHeld, c[0], longer, held)
		}
	}
}
