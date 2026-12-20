package composer

import (
	"path/filepath"
	"strings"
)

const (
	userProfileEnv  = "USERPROFILE"
	appDataEnv      = "APPDATA"
	appDataHomeDir  = "Composer"
	localAppDataEnv = "LOCALAPPDATA"
	numHomeProbes   = 0
)

func envKey(name string) string { return strings.ToUpper(name) }

func (l *locator) userDirectory() (string, bool) {
	if v, ok := l.env.get(userHomeEnv); ok {
		return v, true
	}
	return l.env.get(userProfileEnv)
}

func (l *locator) envValue(name string) string {
	if name == userHomeEnv {
		if v, ok := l.env.truthy(userHomeEnv); ok {
			return v
		}
		name = userProfileEnv
	}
	v, _ := l.env.get(name)
	return v
}

func (l *locator) defaultHome() homeLookup {
	appData, ok := l.env.truthy(appDataEnv)
	if !ok {
		return homeLookup{}
	}
	return homeLookup{dir: filepath.Join(appData, appDataHomeDir), found: true}
}

func (l *locator) platformDataDir(home string) string { return home }

func (l *locator) platformCacheDir(home string) string {
	if local, ok := l.env.truthy(localAppDataEnv); ok {
		return filepath.Join(local, appDataHomeDir)
	}
	return filepath.Join(home, cacheSubdir)
}
