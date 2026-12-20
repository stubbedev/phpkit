package composer

import "path/filepath"

const (
	libraryDir = "Library"
	cachesDir  = "Caches"
)

func (l *locator) platformCacheDir(home string) string {
	user, _ := l.userDir()
	return filepath.Join(user, libraryDir, cachesDir, xdgComposerDir)
}
