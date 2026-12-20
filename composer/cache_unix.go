//go:build !windows && !darwin

package composer

import (
	"path/filepath"

	"github.com/stubbedev/phpkit/hostfs"
)

const (
	xdgCacheEnv = "XDG_CACHE_HOME"
	xdgCacheDir = ".cache"
)

func (l *locator) platformCacheDir(home string) string {
	user, _ := l.userDir()
	if home == filepath.Join(user, legacyHomeDir) {
		l.cacheProbe = filepath.Join(home, cacheSubdir)
		if hostfs.IsDir(l.host.FS, l.cacheProbe) {
			return l.cacheProbe
		}
	}
	cache, ok := l.env.truthy(xdgCacheEnv)
	if !ok {
		cache = filepath.Join(user, xdgCacheDir)
	}
	return filepath.Join(cache, xdgComposerDir)
}
