package composertest

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/token"
)

const msgNoPasswd = "the isolated host has no passwd entry"

var errNoPasswd = errors.New(msgNoPasswd)

func Host(tb testing.TB, fsys fs.FS) composer.Host {
	tb.Helper()
	return composer.Host{
		FS:         fsys,
		Environ:    composer.Environ([]string{composer.HomeEnv + string(rune(token.CharEquals)) + tb.TempDir()}),
		PasswdHome: func() (string, error) { return token.TextNone, errNoPasswd },
	}
}
