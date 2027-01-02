//go:build amd64 || arm64

package hostfs

import (
	"io/fs"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

func hostStat(abs string) (fileInfo, error) { return statHost(abs, 0) }

func hostLstat(abs string) (fileInfo, error) { return statHost(abs, unix.AT_SYMLINK_NOFOLLOW) }

// statHost is infoOf a file of the host without memory for each, as a record has one for each file of a project.
//
//nolint:gosec // path is NUL-terminated, and neither it nor st is used by anybody else during the call.
func statHost(abs string, flags uintptr) (fileInfo, error) {
	if strings.IndexByte(abs, nul) >= 0 {
		return fileInfo{}, unix.EINVAL
	}
	var buf [pathBuffer]byte
	path := append(append(buf[:0], abs...), nul)
	var st syscall.Stat_t
	at := unix.AT_FDCWD
	for {
		_, _, errno := unix.Syscall6(unix.SYS_NEWFSTATAT, uintptr(at), uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&st)), flags, 0, 0)
		if errno == 0 {
			break
		}
		if errno != unix.EINTR {
			return fileInfo{}, errno
		}
	}
	kind := kindOf(st.Mode)
	is, latest := versionOfStat(&st, kind)
	return fileInfo{kind, is, latest}, nil
}

// kindOf gives the type of a file as package os does.
func kindOf(mode uint32) fs.FileMode {
	switch mode & unix.S_IFMT {
	case unix.S_IFDIR:
		return fs.ModeDir
	case unix.S_IFLNK:
		return fs.ModeSymlink
	case unix.S_IFIFO:
		return fs.ModeNamedPipe
	case unix.S_IFSOCK:
		return fs.ModeSocket
	case unix.S_IFBLK:
		return fs.ModeDevice
	case unix.S_IFCHR:
		return fs.ModeDevice | fs.ModeCharDevice
	}
	return 0
}
