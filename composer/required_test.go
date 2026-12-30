package composer_test

import (
	"errors"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/token"
)

const (
	phpVersionCases    = "php_versions.txt"
	failsNoRelease     = "none"
	failsFormat        = "format"
	failsConstraint    = "constraint"
	failsFutureVersion = "future"

	errPHPVersion = "PHP of %s: %v, %v, want %s"
)

var phpVersionErrors = map[string]error{
	failsNoRelease:     composer.ErrNoRelease,
	failsFormat:        composer.ErrFormat,
	failsConstraint:    composer.ErrConstraint,
	failsFutureVersion: token.ErrFutureVersion,
}

func TestPHPVersion(t *testing.T) {
	for _, c := range casefile.Fixed(t, phpVersionCases, 2) {
		got, err := composer.PHPVersion([]byte(c[1]))
		want, fails := phpVersionErrors[c[0]]
		if !errors.Is(err, want) || !fails && got.String() != c[0] {
			t.Errorf(errPHPVersion, c[1], got, err, c[0])
		}
	}
}
