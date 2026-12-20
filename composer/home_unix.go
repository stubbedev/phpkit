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
)

func (l *locator) userDir() (string, bool) { return l.env(userHomeEnv) }

func (l *locator) envValue(name string) string {
	v, _ := l.env(name)
	return v
}

func (l *locator) defaultHome() homeLookup {
	var h homeLookup
	user, ok := l.userDir()
	if !ok {
		return h
	}
	xdg, ok := l.env(xdgConfigEnv)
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
