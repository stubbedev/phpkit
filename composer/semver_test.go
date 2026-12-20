package composer

import (
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	versionCases      = "versions.txt"
	verdictValid      = "valid"
	verdictInvalid    = "invalid"
	checkNormalize    = "normalize"
	checkConstraints  = "parseConstraints"
	errVersionVerdict = "%s(%q): %s, Composer finds it %s"
)

func TestVersionParser(t *testing.T) {
	for _, c := range casefile.Fixed(t, versionCases, 3) {
		for _, check := range []struct {
			name, want string
			err        error
		}{
			{checkNormalize, c[0], normalizeVersion(c[2])},
			{checkConstraints, c[1], parseConstraints(c[2])},
		} {
			if got := verdictOf(check.err); got != check.want {
				t.Errorf(errVersionVerdict, check.name, c[2], got, check.want)
			}
		}
	}
}

func verdictOf(err error) string {
	if err != nil {
		return verdictInvalid
	}
	return verdictValid
}
