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
	return versionOfStat(st, info.Mode().Type())
}

func versionOfStat(st *syscall.Stat_t, kind fs.FileMode) (version, time.Time) {
	return version{uint64(kind), uint64(st.Size), uint64(st.Mtim.Nano()), uint64(st.Ctim.Nano()), uint64(st.Dev), st.Ino}, time.Unix(st.Ctim.Unix()) //nolint:unconvert // the size of a device number is that of the platform
}
