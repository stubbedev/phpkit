package composer

import (
	"path/filepath"

	"github.com/stubbedev/phpkit/token"
)

const (
	userProfileEnv = "USERPROFILE"
	appDataEnv     = "APPDATA"
	appDataHomeDir = "Composer"
)

func (l locator) userDir() (string, bool) {
	if v, ok := l.env(userHomeEnv); ok {
		return v, true
	}
	return l.env(userProfileEnv)
}

func (l locator) envValue(name string) string {
	if name == userHomeEnv {
		v, _ := l.userDir()
		return v
	}
	v, _ := l.env(name)
	return v
}

func (l locator) defaultHome() (string, bool) {
	appData, ok := l.env(appDataEnv)
	if !ok {
		return token.TextNone, false
	}
	return filepath.Join(appData, appDataHomeDir), true
}
