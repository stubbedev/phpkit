package hostfs

import (
	"io/fs"
	"testing"
)

const errLooks = "%s: %+v %v, want %+v %v"

// StatsAsOS looks whether what a record takes of a path of the host is what package os tells of it.
func StatsAsOS(t *testing.T, abs string) {
	t.Helper()
	for _, way := range []struct {
		host func(string) (fileInfo, error)
		os   func(fs.FS, string) (fs.FileInfo, error)
	}{{hostStat, fs.Stat}, {hostLstat, fs.Lstat}} {
		got, err := way.host(abs)
		want, wantErr := infoOf(way.os(OS(), Name(abs)))
		if (err == nil) != (wantErr == nil) || !got.latest.Equal(want.latest) || got.kind != want.kind || got.version != want.version {
			t.Errorf(errLooks, abs, got, err, want, wantErr)
		}
	}
}
