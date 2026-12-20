//go:build !windows

package composer

import (
	"path/filepath"

	"github.com/stubbedev/phpkit/hostfs"
)

const (
	xdgConfigEnv   = "XDG_CONFIG_HOME"
	xdgConfigDir   = ".config"
	xdgComposerDir = "composer"
	legacyHomeDir  = ".composer"
	numHomeProbes  = 2
	xdgDataEnv     = "XDG_DATA_HOME"
	localDir       = ".local"
	shareDir       = "share"
)

func envKey(name string) string { return name }

func (l *locator) userDir() (string, bool) { return l.env.truthy(userHomeEnv) }

func (l *locator) userDirectory() (string, bool) { return l.env.get(userHomeEnv) }

func (l *locator) envValue(name string) string {
	v, _ := l.env.get(name)
	return v
}

func (l *locator) defaultHome() homeLookup {
	var h homeLookup
	user, ok := l.userDir()
	if !ok {
		return h
	}
	xdg, ok := l.env.truthy(xdgConfigEnv)
	if !ok {
		xdg = filepath.Join(user, xdgConfigDir)
	}
	for i, dir := range (homeProbes{filepath.Join(xdg, xdgComposerDir), filepath.Join(user, legacyHomeDir)}) {
		h.probes[i] = dir
		if hostfs.IsDir(l.host.FS, dir) {
			h.dir, h.found = dir, true
			return h
		}
	}
	return h
}

func (l *locator) platformDataDir(home string) string {
	user, _ := l.userDir()
	if home == filepath.Join(user, legacyHomeDir) {
		return home
	}
	data, ok := l.env.truthy(xdgDataEnv)
	if !ok {
		data = filepath.Join(user, localDir, shareDir)
	}
	return filepath.Join(data, xdgComposerDir)
}
