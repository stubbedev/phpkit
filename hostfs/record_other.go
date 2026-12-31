//go:build !linux

package hostfs

import (
	"io/fs"
	"time"
)

func versionOf(info fs.FileInfo) (version, time.Time) { return plainVersion(info) }
