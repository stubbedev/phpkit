package composer

import "path/filepath"

const (
	userProfileEnv  = "USERPROFILE"
	appDataEnv      = "APPDATA"
	appDataHomeDir  = "Composer"
	localAppDataEnv = "LOCALAPPDATA"
	numHomeProbes   = 0
)

func (l *locator) userDir() (string, bool) {
	if v, ok := l.env(userHomeEnv); ok {
		return v, true
	}
	return l.env(userProfileEnv)
}

func (l *locator) envValue(name string) string {
	if name == userHomeEnv {
		v, _ := l.userDir()
		return v
	}
	v, _ := l.env(name)
	return v
}

func (l *locator) defaultHome() homeLookup {
	appData, ok := l.env(appDataEnv)
	if !ok {
		return homeLookup{}
	}
	return homeLookup{dir: filepath.Join(appData, appDataHomeDir), found: true}
}

func (l *locator) platformDataDir(home string) string { return home }

func (l *locator) platformCacheDir(home string) string {
	if local, ok := l.env(localAppDataEnv); ok {
		return filepath.Join(local, appDataHomeDir)
	}
	return filepath.Join(home, cacheSubdir)
}
