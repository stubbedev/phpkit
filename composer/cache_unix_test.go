//go:build !windows && !darwin

package composer_test

import "testing"

const cacheCases = "cache_unix.txt"

func TestCacheDir(t *testing.T) {
	checkLocations(t, globalLocations(t, cacheCases))
}
