package hostfs

import (
	"io/fs"
	"syscall"
	"time"
)

// versionOf gives the version of a file, and when it began. The time of its last change of any kind is that of the clock,
// also where a program gave the file an older one.
func versionOf(info fs.FileInfo) (version, time.Time) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return plainVersion(info)
	}
	changed := time.Unix(st.Ctim.Unix())
	return version{uint64(info.Mode().Type()), uint64(st.Size), uint64(st.Mtim.Nano()), uint64(st.Ctim.Nano()), uint64(st.Dev), st.Ino}, changed //nolint:unconvert // the size of a device number is that of the platform
}
