//go:build !windows

package composer

import (
	"path/filepath"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	xdgConfigEnv   = "XDG_CONFIG_HOME"
	xdgConfigDir   = ".config"
	xdgComposerDir = "composer"
	legacyHomeDir  = ".composer"
)

func (l locator) userDir() (string, bool) { return l.env(userHomeEnv) }

func (l locator) envValue(name string) string {
	v, _ := l.env(name)
	return v
}

func (l locator) defaultHome() (string, bool) {
	user, ok := l.userDir()
	if !ok {
		return token.TextNone, false
	}
	xdg, ok := l.env(xdgConfigEnv)
	if !ok {
		xdg = filepath.Join(user, xdgConfigDir)
	}
	for _, dir := range []string{filepath.Join(xdg, xdgComposerDir), filepath.Join(user, legacyHomeDir)} {
		if hostfs.IsDir(l.host.FS, dir) {
			return dir, true
		}
	}
	return token.TextNone, false
}
